// Batches one reader's policy snapshot and pool queue cursors over authenticated TLS.
// Unchanged cursors return an empty object, including when executor usage is unchanged.
package httpapi

import (
	"context"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"net/http"
	"slices"
	"sort"
	"strconv"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

// At most 16 full pools fit even when every byte of each 128-byte task
// identifier expands to a six-byte JSON escape. Keep the public limit at 32.
const syncBatchPools = 16

// Older readers can ask for 32 pools. When their response would overflow,
// give every pool an ordered prefix. Keep one full page when possible so
// existing readers know to poll again immediately. Sign only the final rows.
func boundQueueReply(queues map[string][]persistence.QueueChange) error {
	count := 0
	full := ""
	for pool, rows := range queues {
		count += len(rows)
		if len(rows) == 64 && (full == "" || pool < full) {
			full = pool
		}
	}
	if count <= syncBatchPools*64 {
		return nil
	}
	raw, err := json.Marshal(queues)
	// Reserve room for the envelope, signature and two usage counters.
	if err != nil || len(raw) <= (1<<20)-512 {
		return err
	}
	for pool, rows := range queues {
		if pool != full && len(rows) > 32 {
			queues[pool] = rows[:32]
		}
	}
	return nil
}

// A 403 purges the console's authorized replica. A worker behind the
// reader or unable to read storage cannot establish a withdrawal.
func syncReadError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrDenied):
		respond(w, http.StatusForbidden, map[string]string{"error": "access_denied"})
	case errors.Is(err, persistence.ErrQueueAhead):
		respond(w, http.StatusConflict, map[string]string{"error": "queue_cursor_ahead"})
	default:
		respond(w, http.StatusServiceUnavailable, map[string]string{"error": "sync_unavailable"})
	}
}

func (a *workerAuth) reconcile(w http.ResponseWriter, r *http.Request, access persistence.Access, keys *identity.Session) {
	var cursor persistence.SyncCursor
	if r.Method != http.MethodPost || !boundedJSON(w, r, &cursor) || len(cursor.Queues) > 32 {
		respond(w, 400, map[string]string{"error": "invalid_sync_request"})
		return
	}
	for _, after := range cursor.Queues {
		if after < 0 {
			respond(w, http.StatusBadRequest, map[string]string{"error": "invalid_sync_request"})
			return
		}
	}
	view, err := a.db.ReadReplica(r.Context(), access, identity.Fingerprint(keys.Public()), cursor.Revision, r.Header.Get("Apparat-Device-Directory") == "1")
	if err != nil {
		syncReadError(w, err)
		return
	}
	page := persistence.SyncPage{}
	if view != nil {
		if r.Header.Get("Apparat-Thinking-Default") != "1" {
			view.Thinking = ""
			view.ThinkingRevision = 0
		}
		if r.Header.Get("Apparat-Participation") != "1" {
			for i := range view.Devices {
				view.Devices[i].PoolControls = false
				view.Devices[i].DisabledPools = nil
			}
		}
		body, err := json.Marshal(view)
		if err != nil {
			respond(w, 500, map[string]string{"error": "snapshot_unavailable"})
			return
		}
		sig, err := keys.Sign(body)
		if err != nil {
			respond(w, 503, map[string]string{"error": "worker_locked"})
			return
		}
		page.Snapshot = &persistence.SignedReplica{View: *view, Key: keys.Public(), Signature: sig}
	} else {
		page.Queues = map[string][]persistence.QueueChange{}
		for pool, after := range cursor.Queues {
			changes, err := a.db.QueueAfter(r.Context(), access, pool, after)
			if err != nil {
				syncReadError(w, err)
				return
			}
			if len(changes) > 0 {
				page.Queues[pool] = changes
			}
		}
	}
	if len(page.Queues) > syncBatchPools {
		err = boundQueueReply(page.Queues)
		if err != nil {
			respond(w, 500, map[string]string{"error": "snapshot_unavailable"})
			return
		}
	}
	if len(page.Queues) > 0 && r.Header.Get("Apparat-Queue-Pages") == "1" {
		body, err := queuePageBody(access, cursor, page)
		if err != nil {
			respond(w, 500, map[string]string{"error": "snapshot_unavailable"})
			return
		}
		page.QueueSignature, err = keys.Sign(body)
		if err != nil {
			respond(w, 503, map[string]string{"error": "worker_locked"})
			return
		}
	}
	usageHead := r.Header.Get("Apparat-Device-Usage")
	if usageHead != "" {
		page.Usage, err = a.db.DeviceUsage(r.Context(), identity.Fingerprint(keys.Public()))
		if err != nil {
			respond(w, 503, map[string]string{"error": "usage_unavailable"})
			return
		}
		if strconv.FormatUint(page.Usage.Prompts, 10) == usageHead {
			page.Usage = nil
		}
	}
	respond(w, 200, page)
}

func (c *WorkerClient) Sync(ctx context.Context, db *persistence.DB) (int, error) {
	r, cursor, err := db.LocalReplica(ctx, c.Worker, c.Access)
	if err != nil {
		return 0, err
	}
	pools := append([]string(nil), r.View.Pools...)
	sort.Strings(pools)
	more := false
	for start := 0; start == 0 || start < len(pools); start += syncBatchPools {
		batch := persistence.SyncCursor{Revision: cursor.Revision, Queues: map[string]int64{}}
		batch.UsageHead = cursor.UsageHead
		if batch.UsageHead == "" {
			batch.UsageHead = "unknown"
		}
		hasControls := slices.ContainsFunc(r.View.Devices, func(d domain.PoolDevice) bool {
			return d.ID == c.Worker && d.PoolControls
		})
		if c.ParticipationSupported && !hasControls || c.directory && len(r.View.Devices) == 0 {
			batch.Revision = 0
		}
		for _, pool := range pools[start:min(start+syncBatchPools, len(pools))] {
			batch.Queues[pool] = cursor.Queues[pool]
		}
		var page persistence.SyncPage
		err = c.call(ctx, "POST", "/v1/sync", batch, &page)
		if err != nil {
			return 0, err
		}
		if len(page.Queues) > 0 && c.queuePages {
			err = verifyQueuePage(r.Key, c.Access, batch, page)
			if err != nil {
				return 0, err
			}
		}
		access := c.Access
		// A role change can race the login. Install a signed downgrade
		// immediately, but never promote a session from a snapshot.
		if page.Snapshot != nil && !page.Snapshot.View.Admin {
			access.Admin = false
		}
		err = db.ApplyReplica(ctx, c.Worker, access, cursor, page)
		if err != nil {
			return 0, err
		}
		if access.Admin != c.Access.Admin {
			return 0, errors.New("administrator access changed, reconnect to refresh permissions")
		}
		if page.Snapshot != nil {
			return 0, nil
		}
		// A continuously busy pool must not starve later pools or receipts.
		for _, changes := range page.Queues {
			if len(changes) == 64 {
				more = true
			}
		}
	}
	if r.View.Admin && r.View.Governance != nil {
		start, err := db.ReplicaPolicyCursor(ctx, c.Worker, c.Access)
		if err != nil {
			return 0, err
		}
		if start != r.View.Governance.Head {
			page, err := c.Policy(ctx, start)
			if err != nil {
				return 0, err
			}
			err = db.ApplyReceiptPage(ctx, c.Worker, c.Access, r, start, page)
			if err != nil {
				return 0, err
			}
			return 0, nil
		}
	}
	if more {
		return 0, nil
	}
	return r.View.PollSeconds, nil
}

// A policy revision alone cannot distinguish two readers or concurrent pages.
// LocalReplica has already verified the signing key against the pinned worker.
func queuePageBody(a persistence.Access, cursor persistence.SyncCursor, page persistence.SyncPage) ([]byte, error) {
	return json.Marshal(struct {
		Domain, Cluster, User, Device string
		Cursor                        persistence.SyncCursor
		Queues                        map[string][]persistence.QueueChange
	}{"apparat/queue-page/v1", a.Cluster, a.User, a.Device, cursor, page.Queues})
}

func verifyQueuePage(key ed25519.PublicKey, a persistence.Access, cursor persistence.SyncCursor, page persistence.SyncPage) error {
	if page.Snapshot != nil || len(key) != ed25519.PublicKeySize {
		return errors.New("missing queue authorization")
	}
	for pool, rows := range page.Queues {
		_, requested := cursor.Queues[pool]
		if !requested || len(rows) == 0 || len(rows) > 64 {
			return errors.New("unexpected queue page")
		}
	}
	body, err := queuePageBody(a, cursor, page)
	if err != nil || !ed25519.Verify(key, body, page.QueueSignature) {
		return errors.New("invalid worker queue page")
	}
	return nil
}
