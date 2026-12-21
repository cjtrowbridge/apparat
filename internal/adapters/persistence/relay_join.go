// Store device-only routing state outside the personal directory and worker roster.
// Keep learned next hops separate from peers permitted to call this installation.
package persistence

import (
	"context"
	"database/sql"
	"errors"
	"time"
)

const relayRecord = "device_relay_v1"

func (db *DB) RelayGrant(ctx context.Context) (string, error) {
	var value string
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", relayRecord).Scan(&value)
	return value, err
}

// The first grant pins the issuing installation. A renewal cannot change owners.
func (db *DB) InstallRelay(ctx context.Context, prior, grant string) error {
	res, err := db.sql.ExecContext(ctx, `INSERT INTO local_runtime(key,value,updated_at_ms)
 SELECT ?,?,? WHERE NOT EXISTS(SELECT 1 FROM personal_device_bindings)
 AND NOT EXISTS(SELECT 1 FROM worker_cluster)
 AND NOT EXISTS(SELECT 1 FROM claimed_workers)
 ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at_ms=excluded.updated_at_ms
 WHERE local_runtime.value=?`, relayRecord, grant, time.Now().UnixMilli(), prior)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n != 1 {
		return errors.New("relay requires a dedicated installation")
	}
	return nil
}

// All v1 hints have the same signed 24-hour lifetime. Compare expiration
// atomically so delayed replies cannot displace a newer verified candidate.
func (db *DB) SetRelayHint(ctx context.Context, key, value string) error {
	_, err := db.sql.ExecContext(ctx, `INSERT INTO local_runtime(key,value,updated_at_ms) VALUES(?,?,?)
 ON CONFLICT(key) DO UPDATE SET value=excluded.value,updated_at_ms=excluded.updated_at_ms
 WHERE CASE WHEN json_valid(local_runtime.value)
 THEN coalesce(json_extract(local_runtime.value,'$.Until'),0) ELSE 0 END < json_extract(excluded.value,'$.Until')`, "relay_hint_v1/"+key, value, time.Now().UnixMilli())
	return err
}

func (db *DB) RelayHint(ctx context.Context, key string) string {
	var value string
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", "relay_hint_v1/"+key).Scan(&value)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return ""
	}
	return value
}

// A device block covers both types of incoming request across daemon restarts.
func (db *DB) BlockDeviceRequests(ctx context.Context, device string) error {
	_, err := db.sql.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime(key,value,updated_at_ms) VALUES(?, '1',?)", "request_block_v1/"+device, time.Now().UnixMilli())
	return err
}

func (db *DB) RequestsAllowed(ctx context.Context, device string) bool {
	var blocked bool
	err := db.sql.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM local_runtime WHERE key=?)", "request_block_v1/"+device).Scan(&blocked)
	return err == nil && !blocked
}
