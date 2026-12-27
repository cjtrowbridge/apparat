// Reconciles a signed-in personal installation's worker views on activity and policy timers.
// A single goroutine coalesces triggers and owns each worker's retry deadline.
package app

import (
	"context"
	"errors"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func (n *Runtime) RequestSync() {
	select {
	case n.inventoryHint <- struct{}{}:
	default:
	}
	select {
	case n.syncHint <- struct{}{}:
	default:
	}
}

// Coalesce requests at the end of the quiet period. Keep earlier
// page deadlines and ignore bursts during a failed poll's cooldown.
func activityDeadline(now, last, next time.Time, failed bool) time.Time {
	ready := last.Add(5 * time.Second)
	if ready.Before(next) && (!failed || !now.Before(ready)) {
		return ready
	}
	return next
}

func (n *Runtime) reconcile(ctx context.Context, db *persistence.DB) {
	type schedule struct {
		next, last      time.Time
		failures        int
		paused, joining bool
	}
	peers := map[string]schedule{}
	timer := time.NewTimer(0)
	defer timer.Stop()
	for {
		activity := false
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		case <-n.syncHint:
			activity = true
		}
		user := n.Personal.Fingerprint()
		next := time.Now().Add(5 * time.Minute)
		if user != "" && len(n.Keys.Public()) > 0 {
			workers, err := n.WorkerDirectory(ctx)
			if err == nil {
				for _, worker := range workers {
					if worker.Paused && !worker.Joining && (!worker.Admin || !worker.ParticipationPending) {
						continue
					}
					key := user + "/" + worker.Fingerprint
					s := peers[key]
					now := time.Now()
					transition := s.paused != worker.Paused || s.joining != worker.Joining
					if activity && !worker.Paused {
						s.next = activityDeadline(now, s.last, s.next, s.failures > 0)
						peers[key] = s
					}
					if transition || !now.Before(s.next) {
						s.paused, s.joining = worker.Paused, worker.Joining
						request, cancel := context.WithTimeout(ctx, 25*time.Second)
						delay, err := n.syncOne(request, db, worker, user)
						cancel()
						s.last = now
						if err != nil {
							s.failures = min(s.failures+1, 6)
							delay = time.Second * time.Duration(5<<s.failures)
						} else {
							s.failures = 0
						}
						jitter := time.Duration(rand.Int64N(max(1, int64(delay/20))))
						s.next = time.Now().Add(delay + jitter)
						peers[key] = s
					}
					if s.next.Before(next) {
						next = s.next
					}
				}
			}
		}
		timer.Reset(max(time.Second, time.Until(next)))
	}
}

func (n *Runtime) syncOne(ctx context.Context, db *persistence.DB, w domain.ClusterDevice, user string) (time.Duration, error) {
	a := persistence.Access{Cluster: w.Cluster, User: user, Device: identity.Fingerprint(n.Keys.Public())}
	reads := n.beginWorkerReads()
	if w.Joining || w.Paused {
		// Control traffic observes the same denial boundary as normal sync.
		// Capture the reader before login so late failures cannot erase a
		// newer admission. A failed connection alone leaves the cache intact.
		if w.Joining {
			err := n.finishRejoin(ctx, w, a)
			return time.Second, reads.syncFailure(ctx, w.Fingerprint, a, err)
		}
		err := n.confirmPause(ctx, db, w, user)
		return time.Minute, reads.syncFailure(ctx, w.Fingerprint, a, err)
	}
	c, err := n.openSavedWorker(ctx, w)
	if err == nil && c.Access.Cluster == a.Cluster && c.Access.User == a.User && c.Access.Device == a.Device {
		if c.Access.Admission != "approved" {
			err = httpapi.ErrDenied
		} else {
			if !reads.refreshWorkerRole(w.Fingerprint, c.Access) {
				return 0, domain.ErrWorkerSessionExpired
			}
			if c.ParticipationSupported || slices.ContainsFunc(w.Roster, func(d domain.PoolDevice) bool {
				return d.Worker && d.PoolControls
			}) {
				err = syncParticipation(ctx, db, c)
				if err != nil {
					return 0, reads.syncFailure(ctx, w.Fingerprint, a, err)
				}
				if n.pausedPeer(ctx, w.Cluster, w.Fingerprint) {
					return time.Minute, nil
				}
			}
			_, _ = n.syncGlobalModel(ctx, c)
			for range 8 {
				var seconds int
				seconds, err = c.Sync(ctx, db)
				if err != nil {
					break
				}
				if !reads.admitWorker(user + "/" + w.Fingerprint) {
					return 0, domain.ErrWorkerSessionExpired
				}
				if seconds > 0 {
					return time.Duration(seconds) * time.Second, nil
				}
				// A new replica can add or remove devices while Status is open.
				n.notifyInventory()
				select {
				case n.inventoryHint <- struct{}{}:
				default:
				}
			}
			if err == nil {
				return time.Second, nil
			}
		}
	}
	var change *httpapi.ChangedWorker
	if errors.As(err, &change) {
		n.notifyReplacement(w, change)
	}
	if err == nil {
		err = errors.New("worker identity mismatch")
	}
	return 0, reads.syncFailure(ctx, w.Fingerprint, a, err)
}

// Silence delayed observations until a fresh authorized sync succeeds.
// Ordinary contact loss and session expiry preserve last-known state.
func (n workerReads) syncFailure(ctx context.Context, worker string, a persistence.Access, err error) error {
	if !errors.Is(err, httpapi.ErrDenied) || errors.Is(err, domain.ErrWorkerSessionExpired) {
		return err
	}
	a.Admission = ""
	key := a.User + "/" + worker
	n.mu.Lock()
	if !n.currentAccess(key) {
		n.mu.Unlock()
		return err
	}
	n.workspaceConnection.refreshRole(worker, a)
	n.setWorkerDenied(key, true)
	n.workerPaths.Delete(key)
	n.peerInventory.Delete(key)
	n.peerInference.Delete(key)
	if n.database != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
		err = errors.Join(err, n.database.ForgetReplica(cleanup, worker, a))
		cancel()
	}
	n.mu.Unlock()
	n.notifyInventory()
	return err
}

// A read can outlive an entire block and readmission cycle.
// Capture once before issuing network requests, including fan-out to
// workers not known when the inventory cycle started. Only a change to
// the specific user and worker invalidates an outstanding observation.
type workerReads struct {
	*Runtime
	revision uint64
}

type workerAccessState struct {
	changed uint64
	denied  bool
}

func (n *Runtime) beginWorkerReads() workerReads {
	n.mu.Lock()
	defer n.mu.Unlock()
	return workerReads{n, n.accessRevision}
}

// The following three helpers require the runtime lock.
func (n workerReads) currentAccess(key string) bool {
	return n.workerAccess[key].changed <= n.revision
}

func (n workerReads) canObserve(key string) bool {
	return n.currentAccess(key) && !n.workerAccess[key].denied
}

func (n *Runtime) setWorkerDenied(key string, denied bool) {
	if n.workerAccess[key].denied == denied {
		return
	}
	if n.workerAccess == nil {
		n.workerAccess = make(map[string]workerAccessState)
	}
	n.accessRevision++
	n.workerAccess[key] = workerAccessState{changed: n.accessRevision, denied: denied}
}

func (n workerReads) refreshWorkerRole(worker string, a persistence.Access) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.currentAccess(a.User + "/" + worker) {
		return false
	}
	n.workspaceConnection.refreshRole(worker, a)
	return true
}

// Only a successful sync begun after the denial may reopen observations.
// The same sync can continue receiving further pages after admission.
func (n *workerReads) admitWorker(key string) bool {
	n.mu.Lock()
	defer n.mu.Unlock()
	if !n.currentAccess(key) {
		return false
	}
	n.setWorkerDenied(key, false)
	n.revision = max(n.revision, n.workerAccess[key].changed)
	return true
}
