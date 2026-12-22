// Restrict diagnostic reads to a single unlocked installation and a short-lived
// owner credential. Only the local control channel may request a new token.
package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"net/netip"
	"strings"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/identity"
)

type LocalAccess struct {
	keys         *identity.Session
	owner        *identity.Personal
	ownerEpoch   uint64
	requireOwner bool
	granted      func(context.Context) bool
	now          func() time.Time
	mu           sync.Mutex
	verifier     [32]byte
	epoch        uint64
	expires      time.Time
	read         bool
}

func NewLocalAccess(keys *identity.Session, owner *identity.Personal, granted func(context.Context) bool) *LocalAccess {
	return &LocalAccess{keys: keys, owner: owner, granted: granted, now: time.Now}
}

// Issue rotates the previous verifier. No HTTP operation calls this method.
func (a *LocalAccess) Issue(ctx context.Context) (string, error) {
	return a.IssueForSession(ctx, 0, 0)
}

// IssueForSession binds a display approval to uninterrupted device and owner
// sessions. Only the account control path passes two zero epochs.
func (a *LocalAccess) IssueForSession(ctx context.Context, device, owner uint64) (string, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	_, epoch, protected, ok := a.keys.DiagnosticIdentity()
	ownerEpoch := a.owner.UnlockEpoch()
	display := device != 0 || owner != 0
	if display && (device != epoch || owner == 0 || owner != ownerEpoch) {
		return "", errors.New("local session changed")
	}
	if ctx.Err() != nil || !ok || (protected && ownerEpoch == 0) || epoch == 0 || !a.granted(ctx) {
		return "", errors.New("local diagnostics unavailable")
	}
	var key [32]byte
	_, _ = rand.Read(key[:])
	token := base64.RawURLEncoding.EncodeToString(key[:])
	a.verifier = sha256.Sum256([]byte(token))
	a.epoch = epoch
	a.ownerEpoch = ownerEpoch
	a.requireOwner = display || protected
	a.expires = a.now().Add(5 * time.Minute)
	a.read = true
	return token, nil
}

func (a *LocalAccess) authorized(r *http.Request) (bool, bool) {
	headers := r.Header.Values("Authorization")
	if len(headers) != 1 || len(headers[0]) != len("Bearer ")+base64.RawURLEncoding.EncodedLen(32) || !strings.EqualFold(headers[0][:7], "Bearer ") {
		return false, false
	}
	hash := sha256.Sum256([]byte(headers[0][7:]))
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.now().Before(a.expires) || subtle.ConstantTimeCompare(hash[:], a.verifier[:]) != 1 {
		return false, false
	}
	_, epoch, protected, valid := a.keys.DiagnosticIdentity()
	if (protected || a.requireOwner) && (a.ownerEpoch == 0 || a.ownerEpoch != a.owner.UnlockEpoch()) {
		return false, false
	}
	return valid && epoch != 0 && a.epoch == epoch, a.read
}

func (a *LocalAccess) admit(w http.ResponseWriter, r *http.Request) bool {
	if r.URL.Path == "/v1/identity/public-key" {
		m, _, _, ok := a.keys.DiagnosticIdentity()
		if !ok {
			localError(w, 503, "identity_unavailable")
			return false
		}
		respond(w, 200, map[string]string{"algorithm": "Ed25519", "encoding": "base64", "public_key": m.PublicKey, "fingerprint": m.Fingerprint})
		return false
	}
	valid, read := a.authorized(r)
	if !valid {
		w.Header().Set("WWW-Authenticate", "Bearer")
		localError(w, 401, "authentication_required")
		return false
	}
	if r.URL.Path == "/v1" {
		respond(w, 200, map[string]any{"api_version": "v1", "authenticated": true})
		return false
	}
	if !read {
		localError(w, 403, "insufficient_scope")
		return false
	}
	return true
}

func localError(w http.ResponseWriter, status int, code string) {
	message := http.StatusText(status)
	if status == 401 {
		message = "Authentication is needed to use the API."
	}
	respond(w, status, map[string]any{"error": map[string]string{"code": code, "message": message}})
}

func (a *LocalAccess) allowed(r *http.Request) bool {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	return err == nil && peer.Addr().IsLoopback() && a.granted(r.Context())
}
