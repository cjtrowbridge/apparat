// Builds ephemeral route candidates separately from the durable voting roster.
// Only a known pin can accept a route request. An authenticated worker still checks each call.
package app

import (
	"context"
	"encoding/json"
	"net"
	"net/netip"
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type meshDirectory struct {
	allowed map[string][]string
	binding identity.SignedBinding
	workers map[string]string
	gui     map[string]string
	user    string
}

func (n *Runtime) meshDirectory(ctx context.Context, cluster string) meshDirectory {
	return n.routeDirectory(ctx, cluster, false)
}

// A pending pause or rejoin can be the last registration. Keep paired GUI
// next hops for this originating control only, never as transit destinations.
func (n *Runtime) routeDirectory(ctx context.Context, cluster string, participation bool) meshDirectory {
	d := meshDirectory{workers: map[string]string{}, gui: map[string]string{}}
	if n.inference != nil {
		r, err := n.database.InferenceRoster(ctx)
		if err != nil {
			return d
		}
		if r.Cluster == cluster {
			for _, p := range r.Peers {
				d.workers[p.ID] = p.Address
			}
		}
		return d
	}
	if n.Personal == nil {
		return d
	}
	if n.config.DesktopService {
		user, err := n.Personal.StoredFingerprint()
		if n.Keys.State() != "unlocked" {
			return d
		}
		if err != nil || user == "" {
			return n.relayDirectory(ctx, cluster)
		}
		if cluster == "" {
			return d
		}
		directory, err := n.database.TransitDirectory(ctx, user, identity.Fingerprint(n.Keys.Public()), cluster)
		if err != nil || len(directory.Workers) == 0 && !participation {
			return d
		}
		return meshDirectory{user: user, binding: directory.Binding, workers: directory.Workers, gui: directory.Peers}
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.database == nil || n.Personal == nil {
		return d
	}
	d.user = n.Personal.Fingerprint()
	if d.user == "" {
		return d
	}
	workers, err := n.database.RouteWorkers(ctx, d.user, n.DeviceFingerprint(), cluster)
	if err != nil {
		return d
	}
	for _, w := range workers {
		d.workers[w.Fingerprint] = w.Address
		if n.workerAccess[d.user+"/"+w.Fingerprint].denied {
			continue
		}
		for _, p := range w.Roster {
			if !p.Worker {
				d.gui[p.ID] = p.Host
			}
		}
	}
	if len(d.workers) > 0 || participation {
		peers, _ := n.database.GUIPeers(ctx, d.user)
		for _, p := range peers {
			d.gui[p.ID] = p.Host
		}
	}
	return d
}

func (n *Runtime) permitMesh(ctx context.Context, q meshRequest, caller string, d meshDirectory) bool {
	if d.workers[q.Target] == "" {
		return false
	}
	if n.inference != nil {
		paused, err := n.database.WorkerTrafficPaused(ctx, n.inference.self, q.Target)
		if err != nil || paused {
			return false
		}
	}
	if d.allowed != nil {
		return slices.Contains(d.allowed[q.Target], caller) && q.Binding.Valid() && identity.Fingerprint(q.Binding.Binding.Device) == caller && identity.Fingerprint(q.Binding.Binding.User) == d.user
	}
	if d.workers[caller] != "" {
		if n.inference == nil {
			return true
		}
		paused, err := n.database.WorkerTrafficPaused(ctx, n.inference.self, caller)
		return err == nil && !paused
	}
	if !q.Binding.Valid() || identity.Fingerprint(q.Binding.Binding.Device) != caller {
		return false
	}
	user := identity.Fingerprint(q.Binding.Binding.User)
	if n.inference != nil {
		a, err := n.database.CurrentAccess(ctx, q.Cluster, user, caller)
		return err == nil && a.Admission == "approved"
	}
	if user != d.user {
		return false
	}
	if d.gui[caller] != "" {
		return true
	}
	if !n.config.DesktopService {
		return false
	}
	a := persistence.Access{User: user, Device: identity.Fingerprint(d.binding.Binding.Device), Cluster: q.Cluster}
	return n.database.TransitCaller(ctx, q.Target, caller, a)
}

func stableAddress(address, port string) string {
	ap, err := netip.ParseAddrPort(address)
	if err != nil || !ap.Addr().Unmap().IsGlobalUnicast() {
		return ""
	}
	return net.JoinHostPort(ap.Addr().String(), port)
}

func (n *Runtime) meshConnect(ctx context.Context, q meshRequest, d meshDirectory, forward bool) (net.Conn, error) {
	if forward {
		address := stableAddress(d.workers[q.Target], "44571")
		if n.mesh.fixture != nil {
			// A moving fixture may provide several disposable endpoints for one pin.
			address = n.mesh.fixture[q.Target+"/"+d.workers[q.Target]]
			if address == "" {
				address = n.mesh.fixture[q.Target]
			}
		}
		if address != "" {
			dialer := net.Dialer{Timeout: 1200 * time.Millisecond}
			c, err := dialer.DialContext(ctx, "tcp", address)
			if err == nil {
				return c, nil
			}
		}
	}
	if d.allowed != nil || len(q.Path) >= 4 {
		return nil, domain.ErrUnavailable
	}
	self := identity.Fingerprint(n.Keys.Public())
	q.Path = append(slices.Clone(q.Path), self)
	q.Binding = d.binding
	if n.inference == nil && n.Personal != nil && !n.config.DesktopService {
		_, binding, err := n.Personal.Credentials(n.Keys.Public())
		if err != nil || identity.Fingerprint(binding.Binding.User) != d.user {
			return nil, httpapi.ErrDenied
		}
		q.Binding = binding
	}
	hosts := map[string]string{}
	var ids []string
	for id, name := range d.gui {
		if domain.ValidDeviceName(name) {
			hosts[id] = net.JoinHostPort(name, "44572")
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	if d.user != "" && n.database != nil {
		var h identity.RelayHint
		raw := n.database.RelayHint(ctx, hintKey(d.user, q.Cluster, q.Target))
		if json.Unmarshal([]byte(raw), &h) == nil && h.Valid(d.user, q.Cluster, q.Target) && hosts[h.Device] == "" {
			hosts[h.Device] = net.JoinHostPort(h.Host, "44572")
			ids = append(ids, h.Device)
		}
	}
	var workers []string
	for id, addr := range d.workers {
		address := stableAddress(addr, "44572")
		if address != "" {
			hosts[id] = address
			workers = append(workers, id)
		}
	}
	slices.Sort(workers)
	ids = append(ids, workers...)
	key := self + "/" + d.user + "/" + q.Cluster + "/" + q.Target
	n.mesh.mu.Lock()
	hint := n.mesh.routes[key]
	n.mesh.mu.Unlock()
	now := time.Now().Round(0)
	if now.Before(hint.until) && hint.until.Sub(now) <= 30*time.Second && hosts[hint.peer] != "" {
		ids = append([]string{hint.peer}, ids...)
	}
	n.mesh.rankNeighbors(key, ids, now)
	if hint.after != "" && now.Before(hint.until) && hint.until.Sub(now) <= 5*time.Minute {
		i := slices.Index(ids, hint.after)
		if i >= 0 {
			ids = slices.Concat(ids[i+1:], ids[:i+1])
		}
	}
	type candidate struct {
		id, address string
	}
	var candidates []candidate
	for _, id := range ids {
		addr := hosts[id]
		if addr == "" || id == q.Target || slices.Contains(q.Path, id) {
			continue
		}
		delete(hosts, id)
		if n.mesh.fixture != nil {
			addr = n.mesh.fixture[id]
		}
		if addr == "" {
			continue
		}
		candidates = append(candidates, candidate{id, addr})
		if len(candidates) == 4 {
			break
		}
	}
	var last string
	for i, hop := range candidates {
		if ctx.Err() != nil {
			break
		}
		// Share the remaining dial budget across distinct viable peers. A
		// connected but silent TLS or acknowledgement stream can otherwise
		// exhaust the entire search. Unused time rolls to later candidates.
		call := ctx
		cancel := func() {}
		end, bounded := ctx.Deadline()
		left := len(candidates) - i
		if bounded && left > 1 {
			call, cancel = context.WithTimeout(ctx, time.Until(end)/time.Duration(left))
		}
		last = hop.id
		started := time.Now()
		c, err := n.meshHop(call, q, hop.id, hop.address, key)
		cancel()
		if err == nil {
			report, ok := c.(*reportedStream)
			if ok && report.stale {
				return c, nil
			}
			n.mesh.remember(key, hint, meshHint{peer: hop.id, until: time.Now().Round(0).Add(30 * time.Second)})
			return c, nil
		}
		if ctx.Err() == nil {
			n.mesh.withdrawObservation(key, hop.id, started)
		}
	}
	if last != "" && ctx.Err() != context.Canceled {
		n.mesh.remember(key, hint, meshHint{after: last, until: time.Now().Round(0).Add(5 * time.Minute)})
	}
	return nil, domain.ErrUnavailable
}

// A slower failed search must not displace a concurrent success.
func (m *meshState) remember(key string, prior, next meshHint) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if next.peer == "" && m.routes[key] != prior {
		return
	}
	if m.routes == nil {
		m.routes = map[string]meshHint{}
	}
	_, ok := m.routes[key]
	if !ok && len(m.routes) >= 256 {
		var oldest string
		for id, route := range m.routes {
			expiry := m.routes[oldest].until
			if oldest == "" || route.until.Before(expiry) || (route.until.Equal(expiry) && id < oldest) {
				oldest = id
			}
		}
		delete(m.routes, oldest)
	}
	m.routes[key] = next
}

func (p *inferencePool) peerRoute(peer domain.InferencePeer) httpapi.RouteDial {
	if p.runtime == nil {
		return nil
	}
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		dialer := net.Dialer{Timeout: 1200 * time.Millisecond}
		c, err := dialer.DialContext(ctx, network, address)
		if err == nil || ctx.Err() != nil {
			return c, err
		}
		stable := stableAddress(peer.Address, "44571")
		if stable != "" && stable != address {
			c, e := dialer.DialContext(ctx, network, stable)
			if e == nil {
				return c, nil
			}
		}
		r, e := p.db.InferenceRoster(ctx)
		if e == nil && slices.Contains(r.IDs(), peer.ID) {
			conn, routeErr := p.runtime.meshDial(ctx, r.Cluster, peer.ID)
			if routeErr == nil {
				return conn, nil
			}
		}
		return nil, err
	}
}
