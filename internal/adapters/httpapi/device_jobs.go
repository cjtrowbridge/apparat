// Route user requests through existing device-bound login and worker operations
// through the authenticated certificate pin and explicit owner-side service grant.
package httpapi

import (
	"crypto/ed25519"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type jobRoute struct{ action, pool, id string }

func (q jobRoute) peer() bool {
	return q.action == "claims" || q.action == "heartbeat" || q.action == "complete"
}

func queuePath(pool string) string {
	return "/v1/queues/" + base64.RawURLEncoding.EncodeToString([]byte(pool))
}

func parseJobRoute(path string) jobRoute {
	if path == "/v1/jobs" {
		return jobRoute{action: "jobs"}
	}
	if strings.HasPrefix(path, "/v1/jobs/") {
		rest := strings.TrimPrefix(path, "/v1/jobs/")
		id, cancel := strings.CutSuffix(rest, "/cancel")
		if domain.ValidID(id) {
			if cancel {
				return jobRoute{action: "cancel", id: id}
			}
			return jobRoute{action: "status", id: id}
		}
	}
	if !strings.HasPrefix(path, "/v1/queues/") || len(path) > 256 {
		return jobRoute{}
	}
	fields := strings.Split(strings.TrimPrefix(path, "/v1/queues/"), "/")
	raw, err := base64.RawURLEncoding.Strict().DecodeString(fields[0])
	if err != nil || len(raw) == 0 || len(raw) > 128 || !utf8.Valid(raw) {
		return jobRoute{}
	}
	if len(fields) == 2 && (fields[1] == "jobs" || fields[1] == "claims") {
		return jobRoute{action: fields[1], pool: string(raw)}
	}
	if len(fields) == 4 && fields[1] == "leases" && domain.ValidID(fields[2]) && (fields[3] == "heartbeat" || fields[3] == "complete") {
		return jobRoute{fields[3], string(raw), fields[2]}
	}
	return jobRoute{}
}

func jobResponse(w http.ResponseWriter, code int, body any, err error) {
	if err == nil {
		respond(w, code, body)
	} else if errors.Is(err, persistence.ErrJobDenied) {
		respond(w, 403, map[string]string{"error": "job_unavailable"})
	} else {
		respond(w, 409, map[string]string{"error": "job_conflict"})
	}
}

func (a *workerAuth) userJobs(w http.ResponseWriter, r *http.Request, owner string, access persistence.Access, q jobRoute) {
	ctx := r.Context()
	key := r.Header.Get("Idempotency-Key")
	switch q.action {
	case "jobs":
		var j persistence.DeviceJob
		if r.Method == http.MethodPost && boundedJSON(w, r, &j) && j.Valid() && j.Owner == owner && j.ID == key && j.Cluster == access.Cluster && (q.pool == "" || q.pool == j.Pool) {
			err := a.db.SubmitDeviceJob(ctx, access, j)
			if err == nil {
				w.Header().Set("Location", "/v1/jobs/"+j.ID)
			}
			jobResponse(w, 202, map[string]string{"ID": j.ID}, err)
			return
		}
	case "cancel", "status":
		cancel := q.action == "cancel"
		code := 200
		if cancel {
			code = 202
		}
		if (cancel && r.Method == http.MethodPost && key == q.id && r.ContentLength == 0) || (!cancel && r.Method == http.MethodGet) {
			status, err := a.db.DeviceJobStatus(ctx, access, owner, q.id, cancel)
			jobResponse(w, code, status, err)
			return
		}
	}
	respond(w, 400, map[string]string{"error": "invalid_job_request"})
}

type JobPoll struct {
	Poll    string `json:"-"`
	Version int
	Service string
	Slots   int
}

type LeaseUpdate struct {
	Fence, Until int64
	Result       *persistence.DeviceResult `json:",omitempty"`
}

func updateKey(id string, u LeaseUpdate) string {
	if u.Result != nil {
		return id
	}
	return id + "-" + strconv.FormatInt(u.Until, 10)
}

func (a *workerAuth) peerJobs(w http.ResponseWriter, r *http.Request, owner string, q jobRoute) {
	if r.TLS == nil || len(r.TLS.PeerCertificates) != 2 {
		respond(w, 403, map[string]string{"error": "peer_credentials_required"})
		return
	}
	pub, ok := r.TLS.PeerCertificates[1].PublicKey.(ed25519.PublicKey)
	if !ok || verifyPeerChain(*r.TLS, identity.Fingerprint(pub), x509.ExtKeyUsageClientAuth) != nil {
		respond(w, 403, map[string]string{"error": "invalid_peer_identity"})
		return
	}
	peer := identity.Fingerprint(pub)
	key := r.Header.Get("Idempotency-Key")
	if r.Method == http.MethodPost && q.action == "claims" {
		var poll JobPoll
		if boundedJSON(w, r, &poll) && poll.Version == 1 && poll.Service == persistence.DirectHash && poll.Slots == 1 && domain.ValidID(key) {
			lease, err := a.db.ClaimDeviceJob(r.Context(), owner, peer, q.pool, key, time.Now())
			if errors.Is(err, sql.ErrNoRows) {
				w.WriteHeader(204)
				return
			}
			jobResponse(w, 200, lease, err)
			return
		}
	} else if r.Method == http.MethodPost {
		var u LeaseUpdate
		if boundedJSON(w, r, &u) && key == updateKey(q.id, u) && u.Fence > 0 && ((q.action == "complete" && u.Result != nil && u.Until == 0) || (q.action == "heartbeat" && u.Result == nil && u.Until > 0)) {
			err := a.db.UpdateDeviceLease(r.Context(), owner, peer, q.pool, q.id, u.Fence, u.Until, u.Result, time.Now())
			jobResponse(w, 202, map[string]string{"Lease": q.id}, err)
			return
		}
	}
	respond(w, 400, map[string]string{"error": "invalid_lease_request"})
}
