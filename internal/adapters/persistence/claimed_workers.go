// Records acknowledged workers on a personal app and idempotent receipts on the target.
// Only a verified exact retry can recover a lost first-claim acknowledgement.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/domain"

	"errors"
	"slices"
)

const claimReceiptSchema = `
CREATE TABLE claimed_workers(worker TEXT PRIMARY KEY,cluster TEXT NOT NULL,owner TEXT NOT NULL,host TEXT NOT NULL,address TEXT NOT NULL);
CREATE TABLE claim_receipts(worker TEXT PRIMARY KEY,digest TEXT NOT NULL);
`

func (db *DB) WorkerPin(ctx context.Context, host, address string) (string, error) {
	var pin string
	var count int
	err := db.sql.QueryRowContext(ctx, "SELECT coalesce(min(worker),''),count(*) FROM claimed_workers w WHERE (host=? COLLATE NOCASE OR address=?) AND NOT EXISTS(SELECT 1 FROM device_participation t WHERE t.cluster=w.cluster AND t.target=w.worker AND json_extract(t.body,'$.Edit.Value')='retired')", host, address).Scan(&pin, &count)
	if count > 1 {
		return "", errors.New("ambiguous saved worker identity")
	}
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	return pin, err
}
func (db *DB) SaveWorkerAccess(ctx context.Context, host, address, worker string, a Access) error {
	result, err := db.sql.ExecContext(ctx, `INSERT INTO claimed_workers(worker,cluster,owner,host,address) SELECT ?,?,?,?,?
	WHERE NOT EXISTS(SELECT 1 FROM device_participation WHERE cluster=? AND target=? AND json_extract(body,'$.Edit.Value')='retired')
	AND NOT EXISTS(SELECT 1 FROM claimed_workers w WHERE worker<>? AND (host=? COLLATE NOCASE OR address=?) AND NOT EXISTS(SELECT 1 FROM device_participation t WHERE t.cluster=w.cluster AND t.target=w.worker AND json_extract(t.body,'$.Edit.Value')='retired'))
	ON CONFLICT(worker) DO UPDATE SET address=excluded.address,host=excluded.host
	WHERE owner=excluded.owner AND cluster=excluded.cluster`, worker, a.Cluster, a.User, host, address, a.Cluster, worker, worker, host, address)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return errors.New("conflicting saved worker registration")
	}
	return nil
}

func (db *DB) KnownWorkers(ctx context.Context, user string) ([]domain.ClusterDevice, error) {
	workers, err := db.WorkerSummaries(ctx, user, "")
	return domain.ActiveWorkers(workers), err
}

// An empty replica means denial only when ForgetReplica recorded a reset for
// this reader. A new signed view supersedes the reset without deleting it.
func (db *DB) WorkerSummaries(ctx context.Context, user, device string) ([]domain.ClusterDevice, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT w.worker,w.host,w.address,w.cluster,coalesce((SELECT value FROM local_runtime WHERE key='alternate/'||w.owner||'/'||w.cluster||'/'||w.worker),''),coalesce(r.revision,0),coalesce(json_extract(r.body,'$.View.Thinking'),''),coalesce(json_extract(r.body,'$.View.ThinkingRevision'),0),
 coalesce(json_extract(r.body,'$.View.Governance.Head.Revision'),0),coalesce(json_extract(r.body,'$.View.Admin'),0),
 coalesce(json_array_length(r.body,'$.View.Pools'),0),coalesce(json_extract(r.body,'$.View.PollSeconds'),0),coalesce(json_extract(r.body,'$.View.Devices'),'[]'),coalesce(json_extract(r.body,'$.View.Governance.Pools'),json_extract(r.body,'$.View.Pools'),'[]'),w.hardware,w.inventory,w.heard,w.usage,w.roster_hardware,EXISTS(SELECT 1 FROM device_participation p WHERE p.cluster=w.cluster AND p.target=w.worker AND p.paused=1), EXISTS(SELECT 1 FROM device_participation t JOIN claimed_workers peer ON peer.cluster=t.cluster AND peer.owner=w.owner WHERE t.cluster=w.cluster AND t.target=w.worker AND (peer.worker=t.target OR NOT EXISTS(SELECT 1 FROM device_participation q WHERE q.cluster=t.cluster AND q.target=peer.worker AND q.paused=1)) AND NOT EXISTS(SELECT 1 FROM participation_ack ack WHERE ack.cluster=t.cluster AND ack.target=t.target AND ack.command=t.id AND ack.worker=peer.worker)),EXISTS(SELECT 1 FROM device_participation t WHERE t.cluster=w.cluster AND t.target=w.worker AND json_extract(t.body,'$.Edit.Value')='joining'),
 r.worker IS NULL AND EXISTS(SELECT 1 FROM local_runtime WHERE key='replica-reset/'||w.worker||'/'||w.owner||'/'||?1)
 FROM claimed_workers w LEFT JOIN worker_replicas r ON r.worker=w.worker AND r.user=w.owner AND r.device=?1
 WHERE w.owner=?2 AND NOT EXISTS(SELECT 1 FROM device_participation t WHERE t.cluster=w.cluster AND t.target=w.worker AND json_extract(t.body,'$.Edit.Value')='retired') ORDER BY host COLLATE NOCASE,w.worker`, device, user)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var devices []domain.ClusterDevice
	for rows.Next() {
		var d domain.ClusterDevice
		var roster, pools string
		var hardware, inventory, usage, indirect []byte
		var heard int64
		err = rows.Scan(&d.Fingerprint, &d.Host, &d.Address, &d.Cluster, &d.Alternate, &d.ReplicaRevision, &d.SystemThinking, &d.ThinkingRevision, &d.PolicyRevision, &d.Admin, &d.PoolCount, &d.PollSeconds, &roster, &pools, &hardware, &inventory, &heard, &usage, &indirect, &d.Paused, &d.ParticipationPending, &d.Joining, &d.AccessDenied)
		if err == nil && d.AccessDenied {
			devices = append(devices, d.DeniedRegistration())
			continue
		}
		if err == nil {
			err = json.Unmarshal([]byte(roster), &d.Roster)
		}
		if err != nil {
			return nil, err
		}
		err = json.Unmarshal([]byte(pools), &d.PoolNames)
		if err != nil {
			return nil, err
		}
		if len(usage) > 0 {
			err = json.Unmarshal(usage, &d.Usage)
			if err != nil {
				return nil, err
			}
		}
		if len(indirect) > 0 {
			var directory domain.RosterInventory
			err = json.Unmarshal(indirect, &directory)
			d.RosterHardware = directory.Hardware
			d.RosterUsage = directory.Usage
			if err != nil {
				return nil, err
			}
		}
		if len(hardware) > 0 {
			err = json.Unmarshal(hardware, &d.Hardware)
			if err != nil {
				return nil, err
			}
			// Older caches can contain reports from a previous administrator view.
			if d.ReplicaRevision != 0 || device == "" {
				domain.RestrictHardware(d.Hardware, d.Fingerprint, device, d.Roster)
			}
		}
		if len(inventory) > 0 {
			var v domain.WorkerInventory
			err = json.Unmarshal(inventory, &v)
			if err != nil {
				return nil, err
			}
			v.LastContact = heard
			v.Retrying = true
			d.Inventory = &v
		}
		devices = append(devices, d)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return db.filterRetiredPeers(ctx, devices)
}

// RouteWorkers reads only the active pins and device-specific rosters.
// Keep the local pin for login even when the signed replica is absent.
func (db *DB) RouteWorkers(ctx context.Context, user, device, cluster string) ([]domain.ClusterDevice, error) {
	rows, err := db.sql.QueryContext(ctx, `SELECT w.worker,w.address,coalesce(json_extract(r.body,'$.View.Devices'),'[]')
 FROM claimed_workers w LEFT JOIN worker_replicas r ON r.worker=w.worker AND r.user=w.owner AND r.device=?
 WHERE w.owner=? AND w.cluster=? AND NOT EXISTS(SELECT 1 FROM device_participation t
 WHERE t.cluster=w.cluster AND t.target=w.worker AND (t.paused=1 OR json_extract(t.body,'$.Edit.Value')='retired'))
 ORDER BY w.host COLLATE NOCASE,w.worker`, device, user, cluster)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var devices []domain.ClusterDevice
	for rows.Next() {
		d := domain.ClusterDevice{Cluster: cluster}
		var roster []byte
		err = rows.Scan(&d.Fingerprint, &d.Address, &roster)
		if err == nil {
			err = json.Unmarshal(roster, &d.Roster)
		}
		if err != nil {
			return nil, err
		}
		devices = append(devices, d)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	return db.filterRetiredPeers(ctx, devices)
}

func (db *DB) filterRetiredPeers(ctx context.Context, devices []domain.ClusterDevice) ([]domain.ClusterDevice, error) {
	retired, err := db.sql.QueryContext(ctx, "SELECT cluster,target FROM device_participation WHERE json_extract(body,'$.Edit.Value')='retired'")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = retired.Close()
	}()
	for retired.Next() {
		var cluster, target string
		err = retired.Scan(&cluster, &target)
		if err != nil {
			return nil, err
		}
		for i, d := range devices {
			if d.Cluster == cluster {
				delete(d.RosterHardware, target)
				devices[i].Roster = slices.DeleteFunc(d.Roster, func(item domain.PoolDevice) bool {
					return item.ID == target
				})
			}
		}
	}
	return devices, retired.Err()
}

// Use the same conditions before login and atomically with the pin write.
// A newer address, alternate, administration change or pause supersedes review.
const currentWorkerReview = `worker=:old AND owner=:user AND cluster=:cluster AND host=:host AND address=:saved
 AND coalesce((SELECT value FROM local_runtime WHERE key='alternate/'||:user||'/'||:cluster||'/'||:old),'')=:alternate
 AND EXISTS(SELECT 1 FROM worker_replicas WHERE worker=:old AND user=:user AND device=:device AND json_extract(body,'$.View.Admin')=1)
 AND NOT EXISTS(SELECT 1 FROM device_participation WHERE cluster=:cluster AND target IN (:old,:replacement)
   AND (paused=1 OR json_extract(body,'$.Edit.Value') IN ('retired','joining')))
 AND NOT EXISTS(SELECT 1 FROM claimed_workers other WHERE other.worker<>:old AND other.address=:address
   AND NOT EXISTS(SELECT 1 FROM device_participation p WHERE p.cluster=other.cluster AND p.target=other.worker AND json_extract(p.body,'$.Edit.Value')='retired'))`

func workerReviewArgs(w domain.ClusterDevice, user, device, pin, address string) []any {
	return []any{
		sql.Named("old", w.Fingerprint), sql.Named("user", user), sql.Named("device", device),
		sql.Named("cluster", w.Cluster), sql.Named("host", w.Host), sql.Named("saved", w.Address),
		sql.Named("alternate", w.Alternate), sql.Named("replacement", pin), sql.Named("address", address),
	}
}

func (db *DB) WorkerReviewCurrent(ctx context.Context, w domain.ClusterDevice, user, device, pin, address string) bool {
	var found bool
	args := workerReviewArgs(w, user, device, pin, address)
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM claimed_workers WHERE "+currentWorkerReview+")", args...).Scan(&found)
	return err == nil && found
}

// ReplaceWorkerPin changes one selected registration. Historical receipts remain keyed to the old signer.
func (db *DB) ReplaceWorkerPin(ctx context.Context, w domain.ClusterDevice, newPin, address string, a Access) error {
	if !a.Admin || a.Admission != "approved" || a.Cluster != w.Cluster {
		return errors.New("administrator required")
	}
	args := workerReviewArgs(w, a.User, a.Device, newPin, address)
	result, err := db.sql.ExecContext(ctx, `UPDATE claimed_workers SET worker=:replacement,address=:address,
 hardware=NULL,roster_hardware=NULL,usage=NULL,inventory=NULL,heard=0 WHERE `+currentWorkerReview, args...)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil || count != 1 {
		return domain.ErrWorkerReviewChanged
	}
	return nil
}

func (db *DB) RememberInventory(ctx context.Context, user, worker string, v *domain.WorkerInventory) error {
	if v == nil {
		_, err := db.sql.ExecContext(ctx, "UPDATE claimed_workers SET inventory=NULL,heard=0 WHERE owner=? AND worker=?", user, worker)
		return err
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = db.sql.ExecContext(ctx, "UPDATE claimed_workers SET inventory=?,heard=? WHERE owner=? AND worker=? AND heard<=?", raw, v.LastContact, user, worker, v.LastContact)
	return err
}

// SaveAlternate scopes an independently verified endpoint to this console's saved pin.
func (db *DB) SaveAlternate(ctx context.Context, user, device string, w domain.ClusterDevice, endpoint string) error {
	args := workerReviewArgs(w, user, device, w.Fingerprint, w.Address)
	res, err := db.sql.ExecContext(ctx, `INSERT INTO local_runtime
	SELECT 'alternate/'||owner||'/'||cluster||'/'||worker,:endpoint,0 FROM claimed_workers
	WHERE `+currentWorkerReview+`
	ON CONFLICT(key) DO UPDATE SET value=excluded.value`, append(args, sql.Named("endpoint", endpoint))...)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err == nil && count != 1 {
		return domain.ErrWorkerReviewChanged
	}
	return err
}

func (db *DB) RetiredPin(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM device_participation WHERE target=? AND json_extract(body,'$.Edit.Value')='retired')", id).Scan(&exists)
	return exists, err
}

func (db *DB) WorkerEndpointCurrent(ctx context.Context, w domain.ClusterDevice, user string) bool {
	var found bool
	err := db.sql.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM claimed_workers
 WHERE worker=? AND owner=? AND cluster=? AND host=? AND address=?
 AND NOT EXISTS(SELECT 1 FROM device_participation WHERE cluster=? AND target=? AND
 (paused=1 OR json_extract(body,'$.Edit.Value') IN ('retired','joining'))))`,
		w.Fingerprint, user, w.Cluster, w.Host, w.Address, w.Cluster, w.Fingerprint).Scan(&found)
	return err == nil && found
}

// MoveWorkerAddress only replaces the endpoint observed by this login. A later
// registration, participation change or address collision takes precedence.
func (db *DB) MoveWorkerAddress(ctx context.Context, w domain.ClusterDevice, a Access, address string) error {
	if a.Cluster != w.Cluster || a.Admission != "approved" || address == "" {
		return domain.ErrUnavailable
	}
	res, err := db.sql.ExecContext(ctx, `UPDATE claimed_workers SET address=?
 WHERE worker=? AND owner=? AND cluster=? AND host=? AND address IN (?,?)
 AND NOT EXISTS(SELECT 1 FROM claimed_workers other WHERE other.worker<>? AND other.address=?
 AND NOT EXISTS(SELECT 1 FROM device_participation p WHERE p.cluster=other.cluster AND p.target=other.worker AND json_extract(p.body,'$.Edit.Value')='retired'))
 AND NOT EXISTS(SELECT 1 FROM device_participation WHERE cluster=? AND target=? AND
 (paused=1 OR json_extract(body,'$.Edit.Value') IN ('retired','joining')))`, address, w.Fingerprint, a.User, w.Cluster, w.Host, w.Address, address, w.Fingerprint, address, w.Cluster, w.Fingerprint)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil || count != 1 {
		return domain.ErrUnavailable
	}
	return nil
}
