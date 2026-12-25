// Verify bounded frame parsing and separation between authenticated messages.
// Use disposable private sockets and synthetic consent, without device credentials.
package localclient

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestFrameLimits(t *testing.T) {
	for _, data := range [][]byte{{0, 0, 0, 0}, {0xff, 0xff, 0xff, 0xff}, {0, 0, 0, 4, 1}} {
		_, err := receive(bytes.NewReader(data))
		if err == nil {
			t.Fatal("malformed frame accepted")
		}
	}
	e := Endpoint{Installation: "fixture"}
	_, _ = rand.Read(e.Secret[:])
	var wire bytes.Buffer
	err := e.write(&wire, "request", []byte("challenge"), command{Method: "read"})
	if err != nil {
		t.Fatal(err)
	}
	for _, attempt := range []struct{ role, nonce string }{{"result", "challenge"}, {"request", "old"}} {
		err = e.read(bytes.NewReader(wire.Bytes()), attempt.role, []byte(attempt.nonce), new(command))
		if !errors.Is(err, ErrPeer) {
			t.Fatal("accepted replay")
		}
	}
	wire.Bytes()[5] ^= 1
	err = e.read(&wire, "request", []byte("challenge"), new(command))
	if !errors.Is(err, ErrPeer) {
		t.Fatal("accepted tampered frame")
	}
	unauthorized := new(Server).run(context.Background(), command{Method: "shell"})
	if unauthorized.Code != "invalid" {
		t.Fatal("unknown method")
	}
}

func TestPersonalFrames(t *testing.T) {
	e := Endpoint{Installation: "fixture"}
	_, _ = rand.Read(e.Secret[:])
	h := greeting{}
	_, _ = rand.Read(h.Nonce[:])
	for _, role := range []string{"input", "output"} {
		var wire bytes.Buffer
		message := string(bytes.Repeat([]byte("test"), 19000))
		err := e.writePersonal(&wire, h, role, message)
		if err != nil {
			t.Fatal(err)
		}
		var out string
		data := wire.Bytes()
		err = e.readPersonal(bytes.NewReader(data), h, role, &out)
		if err != nil || out != message {
			t.Fatal("segmented round trip", err)
		}
		for _, bad := range [][]byte{data[:len(data)-1], data[1:], append(bytes.Clone(data[:1024]), data...)} {
			err = e.readPersonal(bytes.NewReader(bad), h, role, &out)
			if err == nil {
				t.Fatal("accepted malformed segments")
			}
		}
		err = e.readPersonal(bytes.NewReader(data), h, "other", &out)
		if err == nil {
			t.Fatal("accepted reflection")
		}
	}
	err := e.writePersonal(&bytes.Buffer{}, h, "input", string(bytes.Repeat([]byte("x"), personalLimit)))
	if !errors.Is(err, ErrFrame) {
		t.Fatal("oversize personal message")
	}
}

func TestLeasePageReferences(t *testing.T) {
	var owner, other pageCommands
	count := 0
	run := func(context.Context, string) error {
		count++
		return nil
	}
	page := domain.ClusterPage{Options: []domain.ClusterOption{{Run: run}}}
	req := personalRequest{ID: owner.encode(page).Options[0].Handle}
	if req.ID == "" || other.invoke(t.Context(), req) == nil || owner.invoke(t.Context(), req) != nil || owner.invoke(t.Context(), req) == nil || count != 1 {
		t.Fatal("one-use lease binding failed")
	}
	req.ID = owner.encode(page).Options[0].Handle
	op := owner.entries[req.ID]
	op.until = time.Now().Add(-time.Second)
	owner.entries[req.ID] = op
	if owner.invoke(t.Context(), req) == nil || count != 1 {
		t.Fatal("expired action executed")
	}
}

type directoryFixture struct {
	modelSessionFixture
}

func (*directoryFixture) WorkerDirectory(context.Context) ([]domain.ClusterDevice, error) {
	return []domain.ClusterDevice{{AccessDenied: true, Admin: true, Inventory: &domain.WorkerInventory{Observed: 1}, LoginMicros: 1, LoginRelays: 1}, {Incompatible: true, Path: "Apparat mesh", LoginMicros: 12500, LoginRelays: 2}}, nil
}

func (*directoryFixture) GUIPeers(context.Context) ([]domain.PoolDevice, error) {
	return nil, nil
}

func (*directoryFixture) LocalClusterDevice() domain.PoolDevice {
	return domain.PoolDevice{}
}

func (*directoryFixture) LocalInventory() domain.WorkerInventory {
	return domain.WorkerInventory{}
}

func (*directoryFixture) ScreenName() string {
	return ""
}

func (*directoryFixture) ProjectHostname() string {
	return ""
}

func TestDirectoryStatusNegotiation(t *testing.T) {
	server := Server{service: &directoryFixture{}}
	negotiated := server.handlePersonal(t.Context(), nil, personalRequest{Action: "directory", Variant: directoryStatus, Name: directoryLogin})
	wire, err := json.Marshal(negotiated.Directory)
	if err != nil || negotiated.Failed {
		t.Fatal("login sample unavailable")
	}
	var received directoryView
	err = json.Unmarshal(wire, &received)
	rows := received.devices()
	if err != nil || len(rows) != 2 || rows[0].LoginMicros != 0 || rows[0].LoginRelays != 0 || rows[1].LoginMicros != 12500 || rows[1].LoginRelays != 2 {
		t.Fatal("incorrect login sample")
	}
	if rows[0].Admin || rows[0].Inventory != nil || received.Workers[0].Admin || received.Workers[0].Inventory != nil {
		t.Fatal("denial retained worker report")
	}
	received.Workers[0].Admin = true
	received.Workers[0].Inventory = &domain.WorkerInventory{Observed: 1}
	stale := received.devices()[0]
	if stale.Admin || stale.Inventory != nil {
		t.Fatal("older display data bypassed denial")
	}
	public, err := json.Marshal(rows)
	if err != nil || bytes.Contains(public, []byte("Login")) {
		t.Fatal("local login sample entered public worker JSON")
	}
	for _, variant := range []string{"", "other", directoryStatus} {
		reply := server.handlePersonal(t.Context(), nil, personalRequest{Action: "directory", Variant: variant})
		data, err := json.Marshal(reply.Directory)
		if err != nil || reply.Failed {
			t.Fatal("directory unavailable", err)
		}
		if bytes.Contains(data, []byte("Login")) {
			t.Fatal("old display received login metrics")
		}
		want := variant == directoryStatus
		if bytes.Contains(data, []byte("AccessDenied")) != want || bytes.Contains(data, []byte("Incompatible")) != want {
			t.Fatal("wrong response shape", variant)
		}
		var v directoryView
		err = json.Unmarshal(data, &v)
		rows := v.devices()
		if err != nil || len(rows) != 2 || rows[0].AccessDenied != want || rows[1].Incompatible != want || rows[1].Path != "Apparat mesh" {
			t.Fatal("directory lost status or route", variant, err)
		}
	}
}

type modelSessionFixture struct {
	domain.WindowService
	personalService
	job  domain.InferenceCommand
	fail error
}

func (s *modelSessionFixture) DirectoryOwner() string {
	return "fixture"
}

func (s *modelSessionFixture) ModelOperation(_ context.Context, _ string, q domain.InferenceCommand) error {
	s.job = q
	return s.fail
}

func TestPersonalSessionBoundaryModelAction(t *testing.T) {
	fixture := &modelSessionFixture{fail: domain.ErrSetupBusy}
	server := Server{service: fixture}
	req := personalRequest{Action: "install-model", Source: "peer", Variant: "pin", Registry: true}
	reply := server.handlePersonal(t.Context(), nil, req)
	if !reply.Failed || reply.Notice != domain.ErrSetupBusy.Error() || fixture.job.Variant != "pin" || !fixture.job.Registry || fixture.job.Source != "peer" {
		t.Fatal(reply.Notice, fixture.job)
	}
	fixture.fail = errors.New("private provider details")
	req = personalRequest{Action: "cancel-model", ID: "attempt"}
	reply = server.handlePersonal(t.Context(), nil, req)
	if !reply.Failed || reply.Notice != domain.ErrSetupUnavailable.Error() || fixture.job.ID != "attempt" {
		t.Fatal("unexpected detail or lost cancel target")
	}
}

func TestPersonalHistoryLimit(t *testing.T) {
	e := Endpoint{Installation: "fixture"}
	_, _ = rand.Read(e.Secret[:])
	h := greeting{}
	_, _ = rand.Read(h.Nonce[:])
	session := &domain.ChatSession{}
	for range 128 {
		session.Turns = append(session.Turns, domain.ChatTurn{Input: "fixture", Reply: strings.Repeat("文", 10600)})
	}
	message := personalResult{Planning: domain.PlanningView{Session: session}}
	body, err := json.Marshal(message)
	if err != nil || len(body) >= personalLimit {
		t.Fatal("history fixture no longer fits")
	}
	session.Turns[0].Reply += strings.Repeat("x", personalLimit-len(body))
	var wire bytes.Buffer
	err = e.writePersonal(&wire, h, "output", message)
	if err != nil {
		t.Fatal(err)
	}
	out := personalResult{ID: "previous"}
	err = e.readPersonal(bytes.NewReader(wire.Bytes()[:wire.Len()-1]), h, "output", &out)
	if !errors.Is(err, ErrFrame) || out.ID != "previous" || out.Planning.Session != nil {
		t.Fatal("incomplete history replaced the previous result")
	}
	out = personalResult{}
	err = e.readPersonal(&wire, h, "output", &out)
	if err != nil || wire.Len() != 0 || out.Planning.Session == nil || len(out.Planning.Session.Turns) != len(session.Turns) {
		t.Fatal("history did not recover at the frame limit", err)
	}
	for i, turn := range out.Planning.Session.Turns {
		if turn.Reply != session.Turns[i].Reply {
			t.Fatal("history changed across a segment boundary", i)
		}
	}
	session.Turns[0].Reply += "x"
	err = e.writePersonal(&wire, h, "output", message)
	if !errors.Is(err, ErrFrame) || wire.Len() != 0 {
		t.Fatal("oversized history published a partial response")
	}
}

type displayConsent struct {
	domain.WindowService
	calls       atomic.Int32
	released    chan struct{}
	waiting     chan struct{}
	proceed     chan struct{}
	interrupted chan struct{}
}

func (d *displayConsent) DirectoryOwner() string {
	return "owner"
}

func (d *displayConsent) DesktopStatus() domain.DesktopStatus {
	return domain.DesktopStatus{Version: "fixture"}
}

func (d *displayConsent) BeginDesktopSession(ctx context.Context, _ int) (string, func(), error) {
	switch d.calls.Add(1) {
	case 1:
		return "", nil, ErrUnavailable
	case 6:
		close(d.interrupted)
		<-ctx.Done()
		return "", nil, ctx.Err()
	case 5:
		close(d.waiting)
		select {
		case <-d.proceed:
		case <-ctx.Done():
			return "", nil, ctx.Err()
		}
	}
	return d.DirectoryOwner(), func() {
		d.released <- struct{}{}
	}, nil
}

func TestPersonalDisplayCapacity(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	dir := t.TempDir()
	err := os.Chmod(dir, 0700)
	if err != nil {
		t.Fatal(err)
	}
	e := Endpoint{Path: filepath.Join(dir, "display.sock"), Installation: "test"}
	_, _ = rand.Read(e.Secret[:])
	d := &displayConsent{interrupted: make(chan struct{}), released: make(chan struct{}, 10), waiting: make(chan struct{}), proceed: make(chan struct{})}
	server, err := Listen(ctx, e, d)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	open := func() net.Conn {
		var control net.Conn
		_, _ = e.request(ctx, command{Method: "authorize"}, &control, nil)
		return control
	}
	if open() != nil {
		t.Fatal("denied display received a grant")
	}
	closeControl := func(c net.Conn) {
		_ = c.Close()
	}
	var first net.Conn
	for i := range 3 {
		control := open()
		if control == nil {
			t.Fatal("display refused", i)
		}
		defer closeControl(control)
		if i == 0 {
			first = control
		}
	}
	fourth := make(chan net.Conn, 1)
	go func() {
		fourth <- open()
	}()
	select {
	case <-d.waiting:
	case <-ctx.Done():
		t.Fatal("missing fourth consent")
	}
	extra := open()
	if extra != nil {
		_ = extra.Close()
		t.Error("extra display took the pending slot")
	}
	close(d.proceed)
	control := <-fourth
	if control == nil {
		t.Fatal("pending display lost its reservation")
	}
	defer closeControl(control)
	if open() != nil || d.calls.Load() != 5 {
		t.Fatal("full server requested another approval")
	}
	status, err := e.Status(ctx)
	if err != nil || status.Version != "fixture" {
		t.Fatal("display limit blocked status")
	}
	_ = first.Close()
	select {
	case <-d.released:
	case <-ctx.Done():
		t.Fatal("disconnect did not release display")
	}
	pending, abort := context.WithCancel(ctx)
	defer abort()
	done := make(chan struct{})
	go func() {
		defer close(done)
		for pending.Err() == nil {
			var c net.Conn
			_, _ = e.request(pending, command{Method: "authorize"}, &c, nil)
			if c != nil {
				_ = c.Close()
				return
			}
			time.Sleep(time.Millisecond)
		}
	}()
	select {
	case <-d.interrupted:
		abort()
	case <-ctx.Done():
		t.Fatal("missing replacement prompt")
	}
	<-done
	for ctx.Err() == nil {
		replacement := open()
		if replacement != nil {
			_ = replacement.Close()
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("replacement display could not attach")
}
