// Stores installed capacity separately from live availability and model inventory.
// GUI reports bind to their authenticated device and are returned under directory visibility rules.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"maps"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func (db *DB) MemberHardware(ctx context.Context, a Access, report domain.HardwareCapacity) (map[string]domain.HardwareCapacity, error) {
	if report.Threads > 0 {
		raw, err := json.Marshal(report)
		if err != nil {
			return nil, err
		}
		_, err = db.sql.ExecContext(ctx, "UPDATE cluster_devices_authorized SET hardware=? WHERE cluster=? AND user_id=? AND device_id=? AND hardware IS NOT ?", raw, a.Cluster, a.User, a.Device, raw)
		if err != nil {
			return nil, err
		}
	}
	rows, err := db.sql.QueryContext(ctx, "SELECT d.device_id,d.hardware"+approvedDevices+" AND (? OR d.user_id=?) AND d.hardware IS NOT NULL", a.Cluster, a.Admin, a.User)
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	out := map[string]domain.HardwareCapacity{}
	for rows.Next() {
		var id string
		var raw []byte
		err = rows.Scan(&id, &raw)
		if err != nil {
			return nil, err
		}
		var h domain.HardwareCapacity
		err = json.Unmarshal(raw, &h)
		if err != nil {
			return nil, err
		}
		out[id] = h
	}
	return out, rows.Err()
}

func writeHardware(ctx context.Context, tx *sql.Tx, worker string, a Access, reports map[string]domain.HardwareCapacity) error {
	raw, err := json.Marshal(reports)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE claimed_workers SET hardware=? WHERE worker=? AND owner=? AND cluster=? AND hardware IS NOT ?", raw, worker, a.User, a.Cluster, raw)
	return err
}

// Remove hidden reports in the transaction that installs the new signed view.
func pruneHardware(ctx context.Context, tx *sql.Tx, worker string, a Access, devices []domain.PoolDevice) error {
	var raw []byte
	err := tx.QueryRowContext(ctx, "SELECT hardware FROM claimed_workers WHERE worker=? AND owner=? AND cluster=?", worker, a.User, a.Cluster).Scan(&raw)
	if err == sql.ErrNoRows || err == nil && len(raw) == 0 {
		return nil
	}
	if err != nil {
		return err
	}
	var reports map[string]domain.HardwareCapacity
	err = json.Unmarshal(raw, &reports)
	if err != nil {
		// A damaged optional cache must not prevent an authority change.
		_, err = tx.ExecContext(ctx, "UPDATE claimed_workers SET hardware=NULL WHERE worker=? AND owner=? AND cluster=?", worker, a.User, a.Cluster)
		return err
	}
	before := len(reports)
	domain.RestrictHardware(reports, worker, a.Device, devices)
	if before == len(reports) {
		return nil
	}
	return writeHardware(ctx, tx, worker, a, reports)
}

func (db *DB) SaveHardware(ctx context.Context, worker string, a Access, reports map[string]domain.HardwareCapacity) error {
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	// A response can predate a demotion or device removal. Use the installed
	// view at write time, while allowing first contact before the first sync.
	var roster []byte
	var reset bool
	err = tx.QueryRowContext(ctx, `SELECT (SELECT coalesce(json_extract(body,'$.View.Devices'),'[]')
 FROM worker_replicas WHERE worker=? AND user=? AND device=?),
 EXISTS(SELECT 1 FROM local_runtime WHERE key=?)`, worker, a.User, a.Device, replicaResetKey(worker, a)).Scan(&roster, &reset)
	if err != nil || roster == nil && reset {
		return err
	}
	if roster != nil {
		var devices []domain.PoolDevice
		err = json.Unmarshal(roster, &devices)
		if err != nil {
			return err
		}
		reports = maps.Clone(reports)
		domain.RestrictHardware(reports, worker, a.Device, devices)
	}
	err = writeHardware(ctx, tx, worker, a, reports)
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (db *DB) SaveRosterInventory(ctx context.Context, worker string, a Access, reports domain.RosterInventory) error {
	raw, err := json.Marshal(reports)
	if err != nil {
		return err
	}
	_, err = db.sql.ExecContext(ctx, "UPDATE claimed_workers SET roster_hardware=? WHERE worker=? AND owner=? AND cluster=? AND roster_hardware IS NOT ?", raw, worker, a.User, a.Cluster, raw)
	return err
}
