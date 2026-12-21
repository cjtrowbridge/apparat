// Route device requests on a separate negotiated protocol over the granted listener.
// Only the authorized client can resolve a pending request, never the requesting socket.
package app

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type deviceReply struct {
	Grant    *relayGrant `json:",omitempty"`
	Identity []byte      `json:",omitempty"`
}

func (n *Runtime) serveDeviceRequest(ctx context.Context, c *tls.Conn) {
	if !n.config.DesktopService || n.DirectoryOwner() == "" {
		return
	}
	var op [1]byte
	_, err := io.ReadFull(c, op[:])
	if err != nil {
		return
	}
	kind := map[byte]string{1: "relay", 2: "identity"}[op[0]]
	peer := httpapi.PairedPeer(c)
	p, err := n.queueDevice(ctx, peer, c.RemoteAddr(), kind, time.Now())
	if err != nil {
		return
	}
	_ = c.SetDeadline(p.until)
	call, cancel := context.WithDeadline(ctx, p.until)
	defer cancel()
	if !n.awaitDevice(call, c, p) {
		return
	}
	workers, err := n.KnownWorkers(call)
	if err != nil || call.Err() != nil || p.owner != n.DirectoryOwner() {
		return
	}
	var response deviceReply
	if kind == "identity" {
		response.Identity, err = n.Personal.PairOffer(httpapi.PairDeviceKey(c), workers)
		defer clear(response.Identity)
	} else {
		targets := n.approvedTargets(call, p.owner, workers)
		var grant relayGrant
		grant, err = n.signRelay(p.owner, peer.ID, targets)
		response.Grant = &grant
	}
	if err != nil || call.Err() != nil || p.owner != n.DirectoryOwner() || !n.database.RequestsAllowed(call, peer.ID) || !p.live(time.Now()) {
		return
	}
	if json.NewEncoder(c).Encode(response) != nil {
		return
	}
	if kind == "relay" {
		for _, target := range response.Grant.Scope.Targets {
			n.publishRelay(call, p.owner, target, peer)
		}
	} else {
		_ = n.database.RememberGUIPeer(call, p.owner, peer)
	}
}

func requestDevice(ctx context.Context, conn net.Conn, keys *identity.Session, pin, kind string) (deviceReply, error) {
	var reply deviceReply
	op := map[string]byte{"relay": 1, "identity": 2}[kind]
	if op == 0 || len(pin) != 43 {
		return reply, errRequest
	}
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stop()
	_ = conn.SetDeadline(time.Now().Add(8 * time.Second))
	c, err := httpapi.MeshTLS(conn, keys, false, true)
	if err != nil || c.HandshakeContext(ctx) != nil || c.ConnectionState().NegotiatedProtocol != httpapi.RelayJoin || identity.Fingerprint(httpapi.PairDeviceKey(c)) != pin {
		return reply, errRequest
	}
	_ = c.SetDeadline(time.Now().Add(requestLifetime + 5*time.Second))
	_, err = c.Write([]byte{op})
	if err != nil {
		return reply, err
	}
	dec := json.NewDecoder(io.LimitReader(c, 384<<10))
	dec.DisallowUnknownFields()
	if dec.Decode(&reply) != nil || ctx.Err() != nil {
		return deviceReply{}, errRequest
	}
	if kind == "relay" {
		if reply.Grant == nil || len(reply.Identity) != 0 || !reply.Grant.valid(identity.Fingerprint(keys.Public()), pin) {
			return deviceReply{}, errRequest
		}
	} else if len(reply.Identity) == 0 || reply.Grant != nil {
		return deviceReply{}, errRequest
	}
	return reply, nil
}
