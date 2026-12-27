// Resolves an explicit alternate independently of multicast and the saved LAN address.
// Only authentication is retried. Application operations keep their existing receipts.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"net"
	"net/netip"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func endpointAddresses(ctx context.Context, input string) ([]string, error) {
	host, port, err := net.SplitHostPort(input)
	bad := errors.New("enter hostname:port or [IPv6]:port")
	if err != nil || host == "" || len(host) > 253 || strings.ContainsAny(host, "/@?# \t\n") {
		return nil, bad
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return nil, bad
	}
	literal, parseErr := netip.ParseAddr(host)
	if parseErr == nil && (literal.IsUnspecified() || literal.IsMulticast()) {
		return nil, bad
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, &net.OpError{Op: "resolve", Net: "tcp", Err: err}
	}
	var out []string
	for _, ip := range ips {
		if ip.IsUnspecified() || ip.IsMulticast() {
			continue
		}
		out = append(out, netip.AddrPortFrom(ip.Unmap(), uint16(number)).String())
		if len(out) == 4 {
			break
		}
	}
	if len(out) == 0 {
		return nil, bad
	}
	return out, nil
}

func (n *Runtime) openWorkerPaths(ctx context.Context, w domain.ClusterDevice) (*httpapi.WorkerClient, error) {
	reads := n.beginWorkerReads()
	paths := []string{w.Address}
	if w.Alternate != "" && w.Alternate != w.Address {
		paths = append(paths, w.Alternate)
		if w.Path == "alternate" {
			paths[0], paths[1] = paths[1], paths[0]
		}
	}
	stable := stableAddress(w.Address, "44571")
	if stable != "" && stable != w.Address && stable != w.Alternate {
		paths = append(paths, stable)
	}
	var last error
	for _, path := range paths {
		call, cancel := context.WithTimeout(ctx, 4*time.Second)
		started := time.Now()
		client, err := n.openEndpoint(call, w, path)
		elapsed := time.Since(started)
		cancel()
		if err == nil {
			label := "saved address"
			if path == w.Alternate {
				label = "alternate"
			}
			// Administrators can deliver pause and rejoin controls without
			// changing the registration. Roster-only peers have no saved host.
			if path == stable && path != w.Address && path != w.Alternate && w.Host != "" && !w.Paused && !w.Joining {
				return reads.saveRecoveredPath(ctx, w, client, path, label, elapsed)
			}
			reads.recordPath(client, label, elapsed, 0)
			return client, nil
		}
		if ctx.Err() != nil || !domain.ContactInterrupted(err) {
			return nil, err
		}
		last = err
	}
	if n.database != nil && ctx.Err() == nil {
		recovered, recoveryErr := reads.recoverWorkerName(ctx, w)
		if recovered != nil || recoveryErr != nil {
			return recovered, recoveryErr
		}
		// The final login connection can use a different relay than the
		// challenge. Copy only its reported count after worker approval.
		var preference atomic.Pointer[meshPreference]
		dial := func(call context.Context, _, _ string) (net.Conn, error) {
			control := w.Paused && w.Admin && (w.Joining || w.ParticipationPending)
			conn, err := n.meshWorkerDial(call, w.Cluster, w.Fingerprint, control)
			report, ok := conn.(*reportedStream)
			if err == nil && ok && !report.stale {
				choice := report.preference
				preference.Store(&choice)
			} else {
				preference.Store(nil)
			}
			return conn, err
		}
		started := time.Now()
		client, err := httpapi.OpenRoutedWorker(ctx, w.Address, w.Fingerprint, n.Personal, n.Keys, dial, &n.observations)
		if err == nil {
			if client.Access.Cluster != w.Cluster || client.Access.User != n.Personal.Fingerprint() {
				return nil, httpapi.ErrDenied
			}
			relays := 0
			choice := preference.Load()
			if choice != nil {
				relays = choice.hops
			}
			reads.recordPath(client, "Apparat mesh", time.Since(started), relays)
			return client, nil
		}
		if ctx.Err() == nil && domain.ContactInterrupted(err) {
			n.mesh.interruptLogin(preference.Load())
		}
		if !errors.Is(err, domain.ErrUnavailable) {
			return nil, err
		}
	}
	return nil, last
}

func (n *Runtime) openEndpoint(ctx context.Context, w domain.ClusterDevice, endpoint string) (*httpapi.WorkerClient, error) {
	addresses, err := endpointAddresses(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	for _, address := range addresses {
		var client *httpapi.WorkerClient
		dialer := net.Dialer{Timeout: 1200 * time.Millisecond}
		client, err = httpapi.OpenRoutedWorker(ctx, address, w.Fingerprint, n.Personal, n.Keys, dialer.DialContext, &n.observations)
		if err == nil {
			if client.Access.Cluster != w.Cluster || client.Access.User != n.Personal.Fingerprint() {
				return nil, httpapi.ErrDenied
			}
			return client, nil
		}
		if !domain.ContactInterrupted(err) {
			return nil, err
		}
	}
	return nil, err
}

func (n *Runtime) endpointPage(ctx context.Context, r domain.ClusterRoute) (domain.ClusterPage, error) {
	var page domain.ClusterPage
	reads := n.beginWorkerReads()
	user, device := n.PlanningUser(), n.ChatTerminalDevice()
	rows, err := n.KnownWorkers(ctx)
	if err != nil {
		return page, err
	}
	for _, w := range rows {
		if w.Fingerprint != r.Worker || w.Cluster != r.Target || !w.Admin {
			continue
		}
		page.Title = "Alternate endpoint"
		page.Detail = w.DisplayName() + " · This console only. Enter a trusted host and port. An approved Linux Tailscale worker listens on 44571. Clear the field to forget the alternate."
		page.InitialValue = w.Alternate
		page.Options = []domain.ClusterOption{{Label: "Verify and save", Input: "Host and port", Run: func(ctx context.Context, input string) error {
			n.mu.Lock()
			valid := reads.controlCurrent(user, device, w.Fingerprint) && n.database.WorkerReviewCurrent(ctx, w, user, device, w.Fingerprint, w.Address)
			n.mu.Unlock()
			if !valid {
				return domain.ErrWorkerReviewChanged
			}
			endpoint := strings.TrimSpace(input)
			if endpoint != "" {
				client, err := n.openEndpoint(ctx, w, endpoint)
				if err != nil {
					return err
				}
				if !client.Access.Admin || client.Access.Admission != "approved" {
					return httpapi.ErrDenied
				}
			}
			n.mu.Lock()
			if !reads.controlCurrent(user, device, w.Fingerprint) {
				n.mu.Unlock()
				return domain.ErrWorkerReviewChanged
			}
			err := n.database.SaveAlternate(ctx, user, device, w, endpoint)
			n.mu.Unlock()
			if err == nil {
				n.workspaceConnection.mu.Lock()
				clear(n.workspaceConnection.entries)
				n.workspaceConnection.mu.Unlock()
				n.RequestSync()
				n.notifyInventory()
			}
			return err
		}}}
		return page, nil
	}
	return page, httpapi.ErrDenied
}

// The worker receives only selections against its own current profile snapshot.
func (n *Runtime) NetworkInterfaces(ctx context.Context, worker string, selection *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	var state domain.NetworkInterfaces
	if worker != "" {
		c, err := n.workspaceClient(ctx, "worker-"+worker)
		if err != nil {
			return state, err
		}
		reply, err := c.Inference(ctx, domain.InferenceCommand{Operation: "network-interfaces", Interfaces: selection})
		if err != nil || reply.Interfaces == nil {
			return state, errors.New("worker interface selection unavailable")
		}
		return *reply.Interfaces, nil
	}
	if runtime.GOOS != "linux" || n.config.DatabasePath == "" {
		return state, errors.New("interface selection requires Linux")
	}
	if n.config.DesktopService || n.config.ManagedWorker {
		return n.desktopNetworks(ctx, selection)
	}
	args := []string{"interfaces", n.config.DatabasePath}
	if selection != nil {
		args = append(args, "save")
	}
	cmd := discovery.Command(ctx, args...)
	if selection != nil {
		raw, err := json.Marshal(selection)
		if err != nil {
			return state, err
		}
		cmd.Stdin = bytes.NewReader(raw)
	}
	raw, err := cmd.Output()
	if err != nil {
		return state, errors.New("interface settings changed or are unavailable")
	}
	if selection == nil {
		err = json.Unmarshal(raw, &state)
	}
	return state, err
}

// A saved label supplies candidates only. Probe without personal credentials
// before using the normal pinned login. Do not offer pin replacement for DNS.
func (n workerReads) recoverWorkerName(ctx context.Context, w domain.ClusterDevice) (*httpapi.WorkerClient, error) {
	n.mu.Lock()
	db := n.database
	n.mu.Unlock()
	if !domain.ValidDeviceName(w.Host) || db == nil || w.Paused || w.Joining || w.AccessDenied {
		return nil, nil
	}
	lookup := n.workerNameLookup
	if lookup == nil {
		if stableAddress(w.Address, "44571") == "" {
			return nil, nil
		}
		lookup = workerNameAddresses
	}
	call, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if !db.WorkerEndpointCurrent(call, w, n.Personal.Fingerprint()) {
		return nil, nil
	}
	addresses := lookup(call, w.Host)
	limit := min(4, len(addresses))
	for i, addr := range addresses[:limit] {
		if addr == w.Address || addr == w.Alternate || addr == stableAddress(w.Address, "44571") || call.Err() != nil {
			continue
		}
		end, _ := call.Deadline()
		attempt, release := context.WithTimeout(call, time.Until(end)/time.Duration(limit-i))
		pin, err := httpapi.ProbeWorker(attempt, addr)
		release()
		if err != nil || pin != w.Fingerprint {
			continue
		}
		started := time.Now()
		c, err := n.openEndpoint(call, w, addr)
		elapsed := time.Since(started)
		if err != nil {
			if errors.Is(err, httpapi.ErrDenied) {
				return nil, err
			}
			continue
		}
		return n.saveRecoveredPath(call, w, c, addr, "saved address", elapsed)
	}
	return nil, nil
}

func workerNameAddresses(ctx context.Context, host string) []string {
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil
	}
	return workerNameCandidates(ips)
}

func workerNameCandidates(ips []netip.Addr) []string {
	var out []string
	for _, ip := range ips {
		ip = ip.Unmap()
		if !ip.IsGlobalUnicast() || ip.Zone() != "" {
			continue
		}
		address := netip.AddrPortFrom(ip, 44571).String()
		if !slices.Contains(out, address) {
			out = append(out, address)
		}
		if len(out) == 4 {
			break
		}
	}
	return out
}

// One in-memory sample for the last approved sign-in, never a live route grant.
type workerPath struct {
	name   string
	micros int64
	relays int
}

func (n workerReads) recordPath(c *httpapi.WorkerClient, name string, elapsed time.Duration, relays int) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.recordPathLocked(c, name, elapsed, relays)
}

func (n workerReads) recordPathLocked(c *httpapi.WorkerClient, name string, elapsed time.Duration, relays int) {
	key := c.Access.User + "/" + c.Worker
	if c.Access.Admission == "approved" && n.currentAccess(key) {
		n.workerPaths.Store(key, workerPath{name, max(1, elapsed.Microseconds()), relays})
	}
}

// Publish a recovered path only after the same reader and registration
// accept the address. A stale login must not escape to the caller.
func (n workerReads) saveRecoveredPath(ctx context.Context, w domain.ClusterDevice, client *httpapi.WorkerClient, address, label string, elapsed time.Duration) (*httpapi.WorkerClient, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if client.Access.Admission != "approved" {
		return nil, httpapi.ErrDenied
	}
	if n.database == nil || !n.currentAccess(client.Access.User+"/"+w.Fingerprint) {
		return nil, domain.ErrUnavailable
	}
	err := n.database.MoveWorkerAddress(ctx, w, client.Access, address)
	if err != nil {
		return nil, err
	}
	n.recordPathLocked(client, label, elapsed, 0)
	if n.serviceManager != nil {
		n.serviceManager.notify()
	}
	return client, nil
}
