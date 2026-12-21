// Authenticate the single public route hint independently of the relay's private directory.
// The proof is specific to one cluster, worker and relay and conveys no caller authority.
package identity

import (
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type RelayHint struct {
	Cluster, Target, Device, Host string
	Until                         int64
	User                          ed25519.PublicKey
	Signature                     []byte
}

func (h RelayHint) payload() []byte {
	h.Signature = nil
	b, _ := json.Marshal(h)
	return append([]byte("apparat/relay-hint/v1\x00"), b...)
}
func (p *Personal) SignRelayHint(h RelayHint) (RelayHint, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.key) != ed25519.PrivateKeySize {
		return RelayHint{}, errors.New("locked identity")
	}
	h.User = p.key.Public().(ed25519.PublicKey)
	h.Until = time.Now().Add(24 * time.Hour).Unix()
	h.Signature = ed25519.Sign(p.key, h.payload())
	return h, nil
}
func (h RelayHint) Valid(user, cluster, target string) bool {
	return h.Cluster == cluster && h.Target == target && h.Until > time.Now().Unix() && len(h.Device) == 43 && domain.ValidDeviceName(h.Host) && len(h.User) == ed25519.PublicKeySize && Fingerprint(h.User) == user && ed25519.Verify(h.User, h.payload(), h.Signature)
}
