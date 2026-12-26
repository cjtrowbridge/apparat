// Piggyback one owner-signed alternate hop on a negotiated success acknowledgement.
// Unnegotiated sessions retain the original single-byte framing.
package app

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func hintKey(user, cluster, target string) string {
	return user + "/" + cluster + "/" + target
}
func (n *Runtime) publishRelay(ctx context.Context, owner string, t relayTarget, peer domain.PoolDevice) {
	h, err := n.Personal.SignRelayHint(identity.RelayHint{Cluster: t.Cluster, Target: t.Worker, Device: peer.ID, Host: peer.Host})
	if err == nil && h.Valid(owner, t.Cluster, t.Worker) {
		b, _ := json.Marshal(h)
		_ = n.database.SetRelayHint(ctx, hintKey(owner, t.Cluster, t.Worker), string(b))
	}
}

func (n *Runtime) sendHopAck(ctx context.Context, c *tls.Conn, q meshRequest, d meshDirectory, next net.Conn) error {
	buf := []byte{1}
	protocol := c.ConnectionState().NegotiatedProtocol
	var hint []byte
	if (protocol == httpapi.MeshHints || protocol == httpapi.MeshRoutes) && d.user != "" && q.Binding.Valid() && d.user == identity.Fingerprint(q.Binding.Binding.User) && d.allowed == nil {
		raw := n.database.RelayHint(ctx, hintKey(d.user, q.Cluster, q.Target))
		var h identity.RelayHint
		if len(raw) <= 1024 && json.Unmarshal([]byte(raw), &h) == nil && h.Valid(d.user, q.Cluster, q.Target) && !d.inactive[h.Device] {
			hint = []byte(raw)
		}
	}
	if protocol == httpapi.MeshRoutes {
		report := n.routeReport(q, d, next)
		report.Hint = hint
		raw, err := json.Marshal(report)
		if err != nil || len(raw) > maxRouteReport {
			return domain.ErrUnavailable
		}
		buf = append(binary.BigEndian.AppendUint16([]byte{3}, uint16(len(raw))), raw...)
	} else if len(hint) != 0 {
		buf = append(binary.BigEndian.AppendUint16([]byte{2}, uint16(len(hint))), hint...)
	}
	_, err := c.Write(buf)
	return err
}
func (n *Runtime) receiveHopAck(ctx context.Context, c *tls.Conn, q meshRequest, id, scope string, started time.Time) (net.Conn, error) {
	var ack [1]byte
	_, err := io.ReadFull(c, ack[:])
	if err != nil {
		return nil, err
	}
	protocol := c.ConnectionState().NegotiatedProtocol
	limit := uint16(1024)
	if protocol == httpapi.MeshRoutes {
		if ack[0] != 3 {
			return nil, domain.ErrUnavailable
		}
		limit = maxRouteReport
	} else if ack[0] == 1 {
		return c, nil
	} else if ack[0] != 2 || protocol != httpapi.MeshHints || !q.Binding.Valid() {
		return nil, domain.ErrUnavailable
	}
	var size uint16
	if binary.Read(c, binary.BigEndian, &size) != nil || size == 0 || size > limit {
		return nil, domain.ErrUnavailable
	}
	raw := make([]byte, size)
	_, err = io.ReadFull(c, raw)
	if err != nil {
		return nil, err
	}
	var stream net.Conn = c
	if protocol == httpapi.MeshRoutes {
		report, valid := readRouteReport(raw, q, id, time.Now())
		if !valid {
			return nil, domain.ErrUnavailable
		}
		if !n.mesh.observeRoute(scope, report, started, time.Now()) {
			// The stream may still authenticate the worker, but this sample
			// cannot change preferences or propagate stale route evidence.
			return &reportedStream{Conn: c, stale: true}, nil
		}
		stream = &reportedStream{Conn: c, hops: report.Hops}
		raw = report.Hint
	}
	if len(raw) > 0 && len(raw) <= 1024 && q.Binding.Valid() {
		n.saveHopHint(ctx, q, raw)
	}
	return stream, nil
}

func (n *Runtime) saveHopHint(ctx context.Context, q meshRequest, raw []byte) {
	user := identity.Fingerprint(q.Binding.Binding.User)
	var h identity.RelayHint
	if json.Unmarshal(raw, &h) == nil && h.Valid(user, q.Cluster, q.Target) {
		key := hintKey(user, q.Cluster, q.Target)
		canonical, _ := json.Marshal(h)
		if n.database.RelayHint(ctx, key) != string(canonical) {
			_ = n.database.SetRelayHint(ctx, key, string(canonical))
		}
	}
}
