// Carries a pinned worker connection inside authenticated, bounded neighbor streams.
// The next hop selects its own destination from local membership. No wire address is accepted.
package app

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type meshRequest struct {
	Version                int
	Cluster, Target, Nonce string
	Expires                int64
	Path                   []string
	Binding                identity.SignedBinding
}

type meshState struct {
	mu         sync.Mutex
	seen       map[string]int64
	routes     map[string]meshHint
	observed   map[string]meshObservation
	sequence   int64
	forwarding int
	draining   bool
	// Isolated integration tests use disposable ports on loopback.
	fixture map[string]string
}

type meshHint struct {
	peer  string
	after string
	until time.Time
}

func (n *Runtime) serveMesh(ctx context.Context) {
	path := filepath.Join(filepath.Dir(n.config.DatabasePath), "mesh.sock")
	info, err := os.Lstat(path)
	if err == nil && info.Mode()&os.ModeSocket != 0 {
		probe, e := net.DialTimeout("unix", path, time.Second)
		if e == nil {
			_ = probe.Close()
			return
		}
		_ = os.Remove(path)
	}
	l, err := net.Listen("unix", path)
	if err != nil {
		return
	}
	defer func() {
		_ = l.Close()
	}()
	err = os.Chmod(path, 0600)
	if err == nil {
		n.acceptMesh(ctx, l)
	}
}

func (n *Runtime) acceptMesh(ctx context.Context, l net.Listener) {
	ctx, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(ctx, func() {
		_ = l.Close()
	})
	defer stop()
	slots := make(chan struct{}, 16)
	var tasks sync.WaitGroup
	defer tasks.Wait()
	// If Accept fails while the parent is healthy, release the streams
	// before waiting so the supervisor can replace this listener.
	defer cancel()
	for {
		c, err := l.Accept()
		if err != nil {
			return
		}
		select {
		case slots <- struct{}{}:
			tasks.Go(func() {
				defer func() {
					<-slots
				}()
				n.forwardMesh(ctx, c)
			})
		default:
			_ = c.Close()
		}
	}
}

func (m *meshState) admit(q meshRequest, caller, self string) bool {
	now := time.Now().Unix()
	if q.Version != 1 || q.Expires <= now || q.Expires > now+15 || len(q.Nonce) != 32 || len(q.Path) < 1 || len(q.Path) > 4 || q.Path[len(q.Path)-1] != caller || q.Target == self || q.Target == "" || q.Cluster == "" {
		return false
	}
	nonce, err := hex.DecodeString(q.Nonce)
	if err != nil {
		return false
	}
	q.Nonce = hex.EncodeToString(nonce)
	for i, id := range q.Path {
		if id == "" || id == self || id == q.Target || slices.Contains(q.Path[:i], id) {
			return false
		}
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.seen == nil {
		m.seen = map[string]int64{}
	}
	for id, expires := range m.seen {
		if expires <= now {
			delete(m.seen, id)
		}
	}
	if len(m.seen) >= 2048 || m.seen[q.Nonce] != 0 {
		return false
	}
	m.seen[q.Nonce] = q.Expires
	return true
}

// Filter all local sources together, including independently paired peers.
// A signed alternate loaded later must respect the same exclusions.
func (n *Runtime) activeRoutes(ctx context.Context, cluster string, d meshDirectory) meshDirectory {
	inactive, err := n.database.InactiveRoutePeers(ctx, cluster)
	if err != nil || inactive[n.DeviceFingerprint()] {
		return meshDirectory{}
	}
	d.db = n.database
	d.inactive = inactive
	for id := range inactive {
		delete(d.gui, id)
		delete(d.workers, id)
	}
	return d
}

func (d meshDirectory) permitsNext(next net.Conn) bool {
	hop, ok := next.(*reportedStream)
	return !ok || !d.inactive[hop.peer]
}

// Reserve a permitted hop before dialing. No mesh lock spans network I/O.
func (m *meshState) beginForward() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.draining {
		return false
	}
	m.forwarding++
	return true
}

func (m *meshState) endForward() {
	m.mu.Lock()
	m.forwarding--
	m.mu.Unlock()
}

func (n *Runtime) forwardMesh(ctx context.Context, raw net.Conn) {
	defer func() {
		_ = raw.Close()
	}()
	stop := context.AfterFunc(ctx, func() {
		_ = raw.Close()
	})
	defer stop()
	_ = raw.SetDeadline(time.Now().Add(8 * time.Second))
	c, err := httpapi.MeshTLS(raw, n.Keys, true, false)
	if err != nil || c.HandshakeContext(ctx) != nil {
		return
	}
	if c.ConnectionState().NegotiatedProtocol == httpapi.RelayJoin {
		n.serveDeviceRequest(ctx, c)
		return
	}
	caller := identity.Fingerprint(httpapi.PairDeviceKey(c))
	self := identity.Fingerprint(n.Keys.Public())
	var q meshRequest
	decoder := json.NewDecoder(io.LimitReader(c, 4096))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&q)
	if err != nil || !n.mesh.admit(q, caller, self) {
		return
	}
	directory := n.meshDirectory(ctx, q.Cluster)
	if !n.permitMesh(ctx, q, caller, directory) || !n.mesh.beginForward() {
		return
	}
	defer n.mesh.endForward()
	release, err := directory.db.WatchRoute(ctx, q.Cluster, [3]string{self, caller, q.Target}, func() {
		_ = raw.Close()
	})
	if err != nil {
		return
	}
	defer release()
	call, cancel := context.WithDeadline(ctx, time.Unix(q.Expires, 0))
	next, err := n.meshConnect(call, q, directory, true)
	cancel()
	if err != nil {
		return
	}
	defer func() {
		_ = next.Close()
	}()
	// The next hop may have taken the entire dial budget. Refresh permission
	// before returning a route report or starting the forwarding loop.
	current := n.meshDirectory(ctx, q.Cluster)
	if ctx.Err() != nil || time.Now().Unix() >= q.Expires || identity.Fingerprint(n.Keys.Public()) != self || !current.permitsNext(next) || !n.permitMesh(ctx, q, caller, current) {
		return
	}
	err = n.sendHopAck(ctx, c, q, current, next)
	if err != nil {
		return
	}
	pumpMesh(ctx, raw, c, next, 2*time.Minute, func() bool {
		fresh := n.meshDirectory(ctx, q.Cluster)
		return identity.Fingerprint(n.Keys.Public()) == self && fresh.permitsNext(next) && n.permitMesh(ctx, q, caller, fresh)
	})
}

// Each direction has one blocking writer. Charge bytes against a moving
// deadline so a slow destination never accumulates more than one burst.
type meshWriter struct {
	dst     io.Writer
	idle    *time.Timer
	timeout time.Duration
	due     time.Time
}

func (w *meshWriter) Write(p []byte) (int, error) {
	const rate = 8 << 20
	const burst = 256 << 10
	now := time.Now()
	if w.due.Before(now) {
		w.due = now
	}
	w.due = w.due.Add(time.Duration(len(p)) * time.Second / rate)
	time.Sleep(time.Until(w.due) - burst*time.Second/rate)
	n, err := w.dst.Write(p)
	if n > 0 {
		w.idle.Reset(w.timeout)
	}
	return n, err
}

func pumpMesh(ctx context.Context, raw net.Conn, inner io.ReadWriter, next net.Conn, timeout time.Duration, allowed func() bool) {
	deadline := time.Now().Add(5 * time.Minute)
	_ = raw.SetDeadline(deadline)
	_ = next.SetDeadline(deadline)
	idle := time.NewTimer(timeout)
	defer idle.Stop()
	done := make(chan struct{}, 2)
	copyStream := func(dst io.Writer, src io.Reader) {
		w := &meshWriter{dst: dst, idle: idle, timeout: timeout}
		_, _ = io.Copy(w, io.LimitReader(src, 32<<20))
		done <- struct{}{}
	}
	go copyStream(next, inner)
	go copyStream(inner, next)
	tick := time.NewTicker(2 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-done:
			_ = raw.Close()
			_ = next.Close()
			<-done
			return
		case <-ctx.Done():
		case <-idle.C:
		case <-tick.C:
			if allowed() {
				continue
			}
		}
		_ = raw.Close()
		_ = next.Close()
		<-done
		<-done
		return
	}
}

func (n *Runtime) meshDial(ctx context.Context, cluster, target string) (net.Conn, error) {
	return n.meshWorkerDial(ctx, cluster, target, false)
}

func (n *Runtime) meshWorkerDial(ctx context.Context, cluster, target string, participation bool) (net.Conn, error) {
	var nonce [16]byte
	_, err := rand.Read(nonce[:])
	if err != nil {
		return nil, err
	}
	call, cancel := context.WithTimeout(ctx, 7*time.Second)
	defer cancel()
	q := meshRequest{Version: 1, Cluster: cluster, Target: target, Expires: time.Now().Unix() + 9, Nonce: hex.EncodeToString(nonce[:])}
	d := n.routeDirectory(call, cluster, participation)
	if d.inactive[target] && !participation {
		return nil, domain.ErrUnavailable
	}
	d.control = participation
	return n.meshConnect(call, q, d, false)
}

type watchedHop struct {
	net.Conn
	release func()
}

func (h *watchedHop) Close() error {
	h.release()
	return h.Conn.Close()
}

func (n *Runtime) meshHop(ctx context.Context, q meshRequest, directory meshDirectory, id, address, scope string) (net.Conn, error) {
	started := time.Now()
	d := net.Dialer{Timeout: 1200 * time.Millisecond}
	socket, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	peers := [3]string{n.DeviceFingerprint(), id, q.Target}
	if directory.control {
		// A pending pause or rejoin can still reach the affected worker.
		peers[2] = ""
	}
	release, err := directory.db.WatchRoute(ctx, q.Cluster, peers, func() {
		_ = socket.Close()
	})
	if err != nil {
		_ = socket.Close()
		return nil, err
	}
	raw := &watchedHop{Conn: socket, release: release}
	stop := context.AfterFunc(ctx, func() {
		_ = raw.Close()
	})
	defer stop()
	end, _ := ctx.Deadline()
	_ = raw.SetDeadline(end)
	c, err := httpapi.MeshTLS(raw, n.Keys, false, false)
	if err != nil || c.HandshakeContext(ctx) != nil || identity.Fingerprint(httpapi.PairDeviceKey(c)) != id {
		_ = raw.Close()
		return nil, httpapi.ErrDenied
	}
	err = json.NewEncoder(c).Encode(q)
	if err == nil {
		stream, ackErr := n.receiveHopAck(ctx, c, q, id, scope, started)
		if ackErr == nil {
			_ = raw.SetDeadline(time.Time{})
			report, ok := stream.(*reportedStream)
			if !ok {
				report = &reportedStream{Conn: stream}
			}
			report.peer = id
			return report, nil
		}
	}
	_ = raw.Close()
	return nil, domain.ErrUnavailable
}
