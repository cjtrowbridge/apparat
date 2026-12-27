// Reports are bound to the pinned neighbor TLS session and this request.
// They rank existing candidates only. Never add a member from a route report.
package app

import (
	"bytes"
	"cmp"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/identity"
)

const maxRouteReport = 2048

type reportedStream struct {
	net.Conn
	peer       string
	hops       int
	stale      bool
	preference meshPreference
}

type routeReport struct {
	Version                              int
	Origin, Cluster, Target, Nonce, Role string
	Path                                 []string
	Hops                                 int
	Sequence, Observed, Expires          int64
	Hint                                 json.RawMessage `json:",omitempty"`
}

func (n *Runtime) routeReport(q meshRequest, d meshDirectory, next net.Conn) routeReport {
	self := identity.Fingerprint(n.Keys.Public())
	role := "console"
	if n.inference != nil {
		role = "worker"
	} else if d.allowed != nil {
		role = "relay"
	}
	// Count relays without exposing downstream directory entries. A legacy
	// acknowledgement leaves distance unknown, including for upstream peers.
	hops := 1
	switch child := next.(type) {
	case *reportedStream:
		hops = 0
		if child.hops > 0 {
			hops = child.hops + 1
		}
	case *tls.Conn:
		hops = 0
	}
	now := time.Now()
	n.mesh.mu.Lock()
	n.mesh.sequence = max(now.UnixNano(), n.mesh.sequence+1)
	sequence := n.mesh.sequence
	n.mesh.mu.Unlock()
	return routeReport{
		Version: 1, Origin: self, Cluster: q.Cluster, Target: q.Target, Nonce: q.Nonce,
		Role: role, Path: append(slices.Clone(q.Path), self), Hops: hops,
		Sequence: sequence, Observed: now.UnixMilli(), Expires: now.Add(30 * time.Second).UnixMilli(),
	}
}

func readRouteReport(raw []byte, q meshRequest, id string, now time.Time) (routeReport, bool) {
	var r routeReport
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if len(raw) > maxRouteReport || decoder.Decode(&r) != nil || decoder.Decode(new(any)) != io.EOF || len(r.Hint) > 1024 {
		return routeReport{}, false
	}
	if r.Version != 1 || r.Nonce != q.Nonce || r.Cluster != q.Cluster || r.Origin != id || r.Target != q.Target || id == q.Target {
		return routeReport{}, false
	}
	if r.Role != "console" && r.Role != "worker" && r.Role != "relay" {
		return routeReport{}, false
	}
	if len(q.Path) < 1 || len(q.Path) > 4 || slices.Contains(q.Path, id) || !slices.Equal(r.Path, append(slices.Clone(q.Path), id)) || r.Hops < 0 || r.Hops > 5-len(q.Path) {
		return routeReport{}, false
	}
	if r.Sequence <= 0 || r.Observed > now.Add(15*time.Second).UnixMilli() || r.Expires <= now.UnixMilli() || r.Expires-r.Observed != 30000 {
		return routeReport{}, false
	}
	return r, true
}

type meshObservation struct {
	sequence                   int64
	received, until, withdrawn time.Time
	hops                       int
	cost                       time.Duration
}

func (m *meshState) observeRoute(scope string, r routeReport, start, now time.Time) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := scope + "/" + r.Origin
	old, exists := m.observed[key]
	if exists && now.Before(old.until) && (old.sequence >= r.Sequence || !start.After(old.withdrawn) && !old.withdrawn.IsZero()) {
		return false
	}
	ttl := min(30*time.Second, time.UnixMilli(r.Expires).Sub(now))
	m.storeObservation(key, meshObservation{sequence: r.Sequence, received: now, until: now.Round(0).Add(ttl), hops: r.Hops, cost: now.Sub(start).Round(100 * time.Millisecond)})
	return true
}

// Caller holds m.mu. Failure watermarks and successful samples share one bound.
func (m *meshState) storeObservation(key string, v meshObservation) {
	if m.observed == nil {
		m.observed = map[string]meshObservation{}
	}
	_, exists := m.observed[key]
	if !exists && len(m.observed) >= 256 {
		var oldest string
		for id, v := range m.observed {
			expiry := m.observed[oldest].until
			if oldest == "" || v.until.Before(expiry) || (v.until.Equal(expiry) && id < oldest) {
				oldest = id
			}
		}
		delete(m.observed, oldest)
	}
	m.observed[key] = v
}

func (m *meshState) withdrawObservation(scope, id string, start time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.withdrawLocked(scope, id, start)
}

func (m *meshState) withdrawLocked(scope, id string, start time.Time) bool {
	key := scope + "/" + id
	v := m.observed[key]
	if !v.received.After(start) && !v.withdrawn.After(start) {
		v.received = time.Time{}
		v.withdrawn = start
		v.until = start.Round(0).Add(30 * time.Second)
		m.storeObservation(key, v)
		return true
	}
	return false
}

func (m *meshState) rankNeighbors(scope string, ids []string, now time.Time) {
	m.mu.Lock()
	defer m.mu.Unlock()
	priority := func(id string) (int, time.Duration) {
		v := m.observed[scope+"/"+id]
		if v.received.IsZero() || !now.Before(v.until) || v.until.Sub(now) > 30*time.Second {
			return 6, 0
		}
		if v.hops == 0 {
			return 5, v.cost
		}
		return v.hops, v.cost
	}
	slices.SortStableFunc(ids, func(a, b string) int {
		ah, ac := priority(a)
		bh, bc := priority(b)
		return cmp.Or(cmp.Compare(ah, bh), cmp.Compare(ac, bc))
	})
}

// Only an interrupted worker sign-in can displace its own relay acknowledgement.
// Never retry a request here or replace a newer successful dial.
type meshPreference struct {
	scope    string
	hint     meshHint
	accepted time.Time
	hops     int
}

func (m *meshState) interruptLogin(p *meshPreference) {
	if p == nil || p.scope == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.routes[p.scope] != p.hint {
		return
	}
	if !m.withdrawLocked(p.scope, p.hint.peer, p.accepted) {
		return
	}
	m.routes[p.scope] = meshHint{after: p.hint.peer, until: time.Now().Round(0).Add(5 * time.Minute)}
}
