// Piggyback one owner-signed alternate hop on a negotiated success acknowledgement.
// Unnegotiated sessions retain the original single-byte framing.
package app

import (
	"context"
	"crypto/tls"
	"encoding/binary"
	"encoding/json"
	"io"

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

func (n *Runtime) sendHopAck(ctx context.Context, c *tls.Conn, q meshRequest, d meshDirectory) error {
	buf := []byte{1}
	if c.ConnectionState().NegotiatedProtocol == httpapi.MeshHints && d.user != "" && q.Binding.Valid() && d.user == identity.Fingerprint(q.Binding.Binding.User) && d.allowed == nil {
		raw := n.database.RelayHint(ctx, hintKey(d.user, q.Cluster, q.Target))
		var h identity.RelayHint
		if len(raw) <= 1024 && json.Unmarshal([]byte(raw), &h) == nil && h.Valid(d.user, q.Cluster, q.Target) {
			buf = append(binary.BigEndian.AppendUint16([]byte{2}, uint16(len(raw))), raw...)
		}
	}
	_, err := c.Write(buf)
	return err
}
func (n *Runtime) receiveHopAck(ctx context.Context, c *tls.Conn, q meshRequest) error {
	var ack [1]byte
	_, err := io.ReadFull(c, ack[:])
	if err != nil {
		return err
	}
	if ack[0] == 1 {
		return nil
	}
	if ack[0] != 2 || c.ConnectionState().NegotiatedProtocol != httpapi.MeshHints || !q.Binding.Valid() {
		return domain.ErrUnavailable
	}
	var size uint16
	if binary.Read(c, binary.BigEndian, &size) != nil || size > 1024 {
		return domain.ErrUnavailable
	}
	raw := make([]byte, size)
	_, err = io.ReadFull(c, raw)
	if err != nil {
		return err
	}
	user := identity.Fingerprint(q.Binding.Binding.User)
	var h identity.RelayHint
	if json.Unmarshal(raw, &h) == nil && h.Valid(user, q.Cluster, q.Target) {
		key := hintKey(user, q.Cluster, q.Target)
		canonical, _ := json.Marshal(h)
		if n.database.RelayHint(ctx, key) != string(canonical) {
			_ = n.database.SetRelayHint(ctx, key, string(canonical))
		}
	}
	return nil
}
