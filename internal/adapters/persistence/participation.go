// Stores worker execution preferences independently of hash-service assignment.
// Missing pool preferences preserve eligibility on existing installations.
package persistence

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"slices"

	"github.com/cjtrowbridge/apparat/internal/identity"
)

const participationSchema = `CREATE TABLE inference_pool_settings(cluster TEXT NOT NULL,worker TEXT NOT NULL,pool TEXT NOT NULL,enabled INTEGER NOT NULL CHECK(enabled IN (0,1)),PRIMARY KEY(cluster,worker,pool),FOREIGN KEY(cluster,pool) REFERENCES cluster_pools(cluster,pool));
ALTER TABLE inference_jobs ADD COLUMN active_delivered INTEGER NOT NULL DEFAULT 0;
CREATE TABLE roster_history(revision TEXT PRIMARY KEY,body BLOB NOT NULL);
INSERT INTO roster_history SELECT revision,body FROM inference_membership;
CREATE TABLE deferred_results(job TEXT NOT NULL,worker TEXT NOT NULL,PRIMARY KEY(job,worker));
CREATE TABLE rejoin_ready(target TEXT PRIMARY KEY,command TEXT NOT NULL);
CREATE TABLE participation_ack(cluster TEXT NOT NULL,target TEXT NOT NULL,worker TEXT NOT NULL,command TEXT NOT NULL,PRIMARY KEY(cluster,target,worker));
CREATE TABLE device_participation(cluster TEXT NOT NULL,target TEXT NOT NULL,generation INTEGER NOT NULL,id TEXT NOT NULL,paused INTEGER NOT NULL,body BLOB NOT NULL,PRIMARY KEY(cluster,target));
UPDATE view_revision SET revision=revision+1;`

func setInferencePool(ctx context.Context, tx *sql.Tx, e identity.PolicyEdit) error {
	if e.Value != "enabled" && e.Value != "disabled" {
		return errors.New("invalid pool execution setting")
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO inference_pool_settings SELECT cluster,worker,?,? FROM worker_cluster WHERE cluster=? AND worker=? 
 ON CONFLICT(cluster,worker,pool) DO UPDATE SET enabled=excluded.enabled`, e.Pool, e.Value == "enabled", e.Cluster, e.Target)
	return inferenceChange(result, err)
}

func SignInferencePool(proposal identity.Proposal, previous string, authority *identity.Session) (PolicyEvent, error) {
	if !proposal.Valid() || proposal.Edit.Kind != "inference_pool" || !bytes.Equal(proposal.Device.Binding.Device, authority.Public()) {
		return PolicyEvent{}, errors.New("invalid pool execution proposal")
	}
	return signPolicyEvent(PolicyEvent{Proposal: proposal, Previous: previous}, authority)
}

// DeviceParticipation is ordered independently for each target. A retry carries the same
// signed command. Concurrent administrative edits converge by sequence and command ID.
func (db *DB) DeviceParticipation(ctx context.Context, cluster string) ([]identity.Proposal, error) {
	rows, err := db.sql.QueryContext(ctx, "SELECT body FROM device_participation WHERE cluster=? ORDER BY target", cluster)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var out []identity.Proposal
	for rows.Next() {
		var raw []byte
		err = rows.Scan(&raw)
		if err != nil {
			return nil, err
		}
		var p identity.Proposal
		err = json.Unmarshal(raw, &p)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// A worker independently checks the original signer's current administrator grant.
// An authenticated GUI stores the accepted snapshot in its personal directory.
func (db *DB) SaveParticipation(ctx context.Context, p identity.Proposal, worker bool) error {
	return db.saveParticipation(ctx, p, worker, nil)
}

// SaveParticipationChoice compares a local administrator's reviewed state
// in the write transaction. Replication continues to use signed ordering.
func (db *DB) SaveParticipationChoice(ctx context.Context, p identity.Proposal, prior identity.PolicyEdit) error {
	return db.saveParticipation(ctx, p, false, &prior)
}

func (db *DB) saveParticipation(ctx context.Context, p identity.Proposal, worker bool, prior *identity.PolicyEdit) error {
	e := p.Edit
	if !p.Valid() || e.Kind != "device_participation" || len(e.Target) != 43 || e.Base == 0 || e.Base > 1<<60 || e.Value != "paused" && e.Value != "joining" && e.Value != "active" && e.Value != "retired" {
		return errors.New("invalid signed participation change")
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	if prior != nil {
		var current bool
		binding := p.Device.Binding
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM claimed_workers w JOIN worker_replicas r ON r.worker=w.worker AND r.user=w.owner
 LEFT JOIN device_participation d ON d.cluster=w.cluster AND d.target=w.worker
 WHERE w.owner=? AND r.device=? AND w.cluster=? AND w.worker=? AND json_extract(r.body,'$.View.Admin')=1
 AND coalesce(d.generation,0)=? AND coalesce(d.id,'')=? AND coalesce(json_extract(d.body,'$.Edit.Value'),'')<>'retired')`,
			identity.Fingerprint(binding.User), identity.Fingerprint(binding.Device), e.Cluster, e.Target, prior.Base, prior.ID).Scan(&current)
		if err != nil {
			return err
		}
		if !current || e.Base != prior.Base+1 || e.Value != "paused" && e.Value != "joining" {
			return domain.ErrWorkerReviewChanged
		}
	}
	if worker {
		if e.Value == "retired" {
			var protected bool
			err = tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM worker_cluster WHERE cluster=? AND (worker=? OR authority_device=?))", e.Cluster, e.Target, e.Target).Scan(&protected)
			if err != nil || protected {
				return errors.New("cannot retire this worker or its policy authority")
			}
		}
		if e.Value == "active" {
			var allowed bool
			err = tx.QueryRowContext(ctx, `SELECT NOT EXISTS(SELECT 1 FROM worker_cluster WHERE cluster=? AND worker=?)
 OR EXISTS(SELECT 1 FROM device_participation WHERE cluster=? AND target=? AND id=? AND paused=0)
 OR EXISTS(SELECT 1 FROM device_participation t JOIN rejoin_ready r ON r.target=t.target AND r.command=t.id WHERE t.cluster=? AND t.target=? AND t.id=? AND t.generation+1=?)`, e.Cluster, e.Target, e.Cluster, e.Target, e.ID, e.Cluster, e.Target, e.Service, e.Base).Scan(&allowed)
			if err != nil || !allowed {
				return errors.New("device must catch up before resuming")
			}
		}
		err = authorizeEdit(ctx, tx, p)
		if err != nil {
			return err
		}
	}
	// A permanent retirement dominates every pause or rejoin, even if received out of order.
	var previous string
	err = tx.QueryRowContext(ctx, "SELECT id FROM device_participation WHERE cluster=? AND target=? AND json_extract(body,'$.Edit.Value')='retired'", e.Cluster, e.Target).Scan(&previous)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if previous != "" && (e.Value != "retired" || e.ID <= previous) {
		return nil
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	result, err := tx.ExecContext(ctx, `INSERT INTO device_participation VALUES(?,?,?,?,?,?) ON CONFLICT(cluster,target) DO UPDATE SET generation=excluded.generation,id=excluded.id,paused=excluded.paused,body=excluded.body WHERE json_extract(excluded.body,'$.Edit.Value')='retired' OR (excluded.generation,excluded.id)>(device_participation.generation,device_participation.id)`, e.Cluster, e.Target, e.Base, e.ID, e.Value != "active", raw)
	if err != nil {
		return err
	}
	written, err := result.RowsAffected()
	if err != nil {
		return err
	}
	err = tx.Commit()
	if err == nil && written > 0 && e.Value != "active" {
		db.interruptRoutes(e.Cluster, e.Target)
	}
	return err
}

type routeWatch struct {
	cluster                string
	peers                  [3]string
	interrupt              func()
	setupUser, setupDevice string
}

// WatchRoute registers before checking durable state so an exclusion
// committed during setup cannot be missed. The caller releases on close.
func (db *DB) WatchRoute(ctx context.Context, cluster string, peers [3]string, interrupt func()) (func(), error) {
	return db.watchRoute(ctx, &routeWatch{cluster: cluster, peers: peers, interrupt: interrupt})
}

// WatchModelSetup keeps withdrawal sticky from admission through completion.
// The request may disconnect without cancelling the worker's accepted attempt.
func (db *DB) WatchModelSetup(ctx context.Context, a Access, worker string) (context.Context, func(), error) {
	grant, cancel := context.WithCancel(context.Background())
	w := &routeWatch{cluster: a.Cluster, peers: [3]string{worker}, interrupt: cancel, setupUser: a.User, setupDevice: a.Device}
	release, err := db.watchRoute(ctx, w)
	if err != nil {
		cancel()
		return nil, nil, err
	}
	closeGrant := func() {
		release()
		cancel()
	}
	current, err := db.CurrentAccess(ctx, a.Cluster, a.User, a.Device)
	if err != nil || !a.Admin || !current.Admin || grant.Err() != nil {
		closeGrant()
		return nil, nil, domain.ErrSetupDenied
	}
	return grant, closeGrant, nil
}

func (db *DB) watchRoute(ctx context.Context, w *routeWatch) (func(), error) {
	cluster, peers := w.cluster, w.peers
	db.routeMu.Lock()
	if db.routes == nil {
		db.routes = make(map[*routeWatch]struct{})
	}
	db.routes[w] = struct{}{}
	db.routeMu.Unlock()
	release := func() {
		db.routeMu.Lock()
		delete(db.routes, w)
		db.routeMu.Unlock()
	}
	var inactive bool
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM device_participation WHERE cluster=? AND paused=1 AND target IN (?,?,?))", cluster, peers[0], peers[1], peers[2]).Scan(&inactive)
	if err != nil || inactive {
		release()
		return nil, domain.ErrUnavailable
	}
	return release, nil
}

// Never invoke the transport while holding the registry lock or SQL transaction.
func (db *DB) interruptRoutes(cluster, peer string) {
	db.interruptMatching(func(w *routeWatch) bool {
		return cluster == "" || w.cluster == cluster && slices.Contains(w.peers[:], peer)
	})
}

// Called after the signed policy transaction commits. Only setup cancellation
// functions can match. Transit sockets do not carry administrator identity.
func (db *DB) interruptSetups(edit identity.PolicyEdit) {
	demoted := edit.Kind == "user_role" && edit.Value != "admin"
	if !demoted && edit.Kind != "revoke_device" {
		return
	}
	db.interruptMatching(func(w *routeWatch) bool {
		if w.cluster != edit.Cluster || w.setupUser == "" {
			return false
		}
		if demoted {
			return w.setupUser == edit.Target
		}
		return w.setupDevice == edit.Target
	})
}

func (db *DB) interruptMatching(matches func(*routeWatch) bool) {
	db.routeMu.Lock()
	var affected []*routeWatch
	for w := range db.routes {
		if matches(w) {
			affected = append(affected, w)
			delete(db.routes, w)
		}
	}
	db.routeMu.Unlock()
	for _, w := range affected {
		w.interrupt()
	}
}

// InactiveRoutePeers selects only the exclusion keys for one cluster.
// SaveParticipation marks paused, joining and retired installations inactive.
func (db *DB) InactiveRoutePeers(ctx context.Context, cluster string) (map[string]bool, error) {
	rows, err := db.sql.QueryContext(ctx, "SELECT target FROM device_participation WHERE cluster=? AND paused=1", cluster)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var inactive map[string]bool
	for rows.Next() {
		var id string
		err = rows.Scan(&id)
		if err != nil {
			return nil, err
		}
		if inactive == nil {
			inactive = make(map[string]bool)
		}
		inactive[id] = true
	}
	return inactive, rows.Err()
}

func (db *DB) IsPaused(ctx context.Context, cluster, target string) (bool, error) {
	var paused bool
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM device_participation WHERE cluster=? AND target=? AND paused=1)", cluster, target).Scan(&paused)
	return paused, err
}

func (db *DB) WorkerTrafficPaused(ctx context.Context, self, peer string) (bool, error) {
	var paused bool
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM worker_cluster w JOIN device_participation p ON p.cluster=w.cluster WHERE w.worker=? AND p.target IN (?,?) AND p.paused=1)", self, self, peer).Scan(&paused)
	return paused, err
}

func (db *DB) PausedRegistration(ctx context.Context, user, id string) (bool, error) {
	var paused bool
	err := db.sql.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM claimed_workers w JOIN device_participation p ON p.cluster=w.cluster AND p.target=w.worker WHERE w.owner=? AND w.worker=? AND p.paused=1)`, user, id).Scan(&paused)
	return paused, err
}

// A finished call stays undelivered until each deferred replica receives its receipt.
func (db *DB) InferenceDelivered(ctx context.Context, c domain.InferenceClaim, rosters ...domain.InferenceRoster) error {
	raw, err := json.Marshal(c)
	if err != nil {
		return err
	}
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	for _, r := range rosters {
		for _, peer := range r.Inactive {
			_, err = tx.ExecContext(ctx, "INSERT OR IGNORE INTO deferred_results VALUES(?,?)", c.Job, peer.ID)
			if err != nil {
				return err
			}
		}
		for _, peer := range r.Peers {
			_, err = tx.ExecContext(ctx, "DELETE FROM deferred_results WHERE job=? AND worker=?", c.Job, peer.ID)
			if err != nil {
				return err
			}
		}
	}
	result, err := tx.ExecContext(ctx, `UPDATE inference_jobs SET active_delivered=1, delivered=NOT EXISTS(SELECT 1 FROM deferred_results WHERE job=?) WHERE id=? AND claim=? AND state='finished'`, c.Job, c.Job, raw)
	// A stale claim must also roll back the per-replica changes above.
	err = inferenceChange(result, err)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) RejoinReady(ctx context.Context, target, id string) error {
	_, err := db.sql.ExecContext(ctx, "INSERT INTO rejoin_ready VALUES(?,?) ON CONFLICT(target) DO UPDATE SET command=excluded.command", target, id)
	return err
}

func (db *DB) AcknowledgeParticipation(ctx context.Context, worker string, p identity.Proposal) error {
	_, err := db.sql.ExecContext(ctx, "INSERT INTO participation_ack VALUES(?,?,?,?) ON CONFLICT(cluster,target,worker) DO UPDATE SET command=excluded.command", p.Edit.Cluster, p.Edit.Target, worker, p.Edit.ID)
	return err
}

func (db *DB) RosterAt(ctx context.Context, revision string) (domain.InferenceRoster, error) {
	var r domain.InferenceRoster
	var raw []byte
	err := db.sql.QueryRowContext(ctx, "SELECT body FROM roster_history WHERE revision=?", revision).Scan(&raw)
	if err == nil {
		err = json.Unmarshal(raw, &r)
	}
	return r, err
}

// PendingPause selects only the current unacknowledged pause addressed to
// the worker itself. Never send the rest of the directory to a paused pin.
func (db *DB) PendingPause(ctx context.Context, cluster, target string) (identity.Proposal, error) {
	var p identity.Proposal
	var raw []byte
	err := db.sql.QueryRowContext(ctx, `SELECT body FROM device_participation d
 WHERE cluster=? AND target=? AND json_extract(body,'$.Edit.Value')='paused'
 AND NOT EXISTS(SELECT 1 FROM participation_ack a WHERE a.cluster=d.cluster AND a.target=d.target
 AND a.worker=d.target AND a.command=d.id)`, cluster, target).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return p, err
	}
	err = json.Unmarshal(raw, &p)
	if err != nil || !p.Valid() || p.Edit.Target != target || p.Edit.Cluster != cluster || p.Edit.Value != "paused" {
		return identity.Proposal{}, errors.New("invalid stored pause request")
	}
	return p, nil
}
