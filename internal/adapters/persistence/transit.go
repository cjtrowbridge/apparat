// Read only the public authorization data needed by a non-compute relay.
// Never return a user secret, workload credential or private project payload.
package persistence

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/cjtrowbridge/apparat/internal/identity"
)

type TransitDirectory struct {
	Binding identity.SignedBinding
	Workers map[string]string
	Peers   map[string]string
}

func (db *DB) TransitDirectory(ctx context.Context, user, device, cluster string) (TransitDirectory, error) {
	var empty TransitDirectory
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return empty, err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	var raw []byte
	err = tx.QueryRowContext(ctx, "SELECT signed_binding FROM personal_device_bindings WHERE user_id=? AND device_id=?", user, device).Scan(&raw)
	if err != nil {
		return empty, err
	}
	d := TransitDirectory{Workers: map[string]string{}, Peers: map[string]string{}}
	err = json.Unmarshal(raw, &d.Binding)
	b := d.Binding.Binding
	if err != nil || !d.Binding.Valid() || identity.Fingerprint(b.User) != user || identity.Fingerprint(b.Device) != device {
		return empty, errors.New("no valid local transit binding")
	}
	rows, err := tx.QueryContext(ctx, `
 WITH blocked AS (
 SELECT target FROM device_participation WHERE cluster=? AND
 (paused=1 OR json_extract(body,'$.Edit.Value') IN ('retired','joining'))
 )
 SELECT 'worker',worker,address FROM claimed_workers
 WHERE owner=? AND cluster=? AND worker NOT IN blocked AND ? NOT IN blocked
 UNION ALL
 SELECT 'gui',device,host FROM paired_gui_devices
 WHERE owner=? AND device NOT IN blocked AND device<>?`, cluster, user, cluster, device, user, device)
	if err != nil {
		return empty, err
	}
	defer func() {
		_ = rows.Close()
	}()
	for rows.Next() {
		var kind, id, address string
		err = rows.Scan(&kind, &id, &address)
		if err != nil {
			return empty, err
		}
		if kind == "worker" {
			d.Workers[id] = address
		} else {
			d.Peers[id] = address
		}
	}
	if rows.Err() != nil {
		return empty, rows.Err()
	}
	return d, nil
}

// TransitGrants reads the legacy selections in a single snapshot. A missing
// transit grant never inherits the broader bootstrap permission.
func (db *DB) TransitGrants(ctx context.Context) (map[string]bool, error) {
	rows, err := db.sql.QueryContext(ctx, "SELECT key,value FROM local_runtime WHERE key IN ('bootstrap_grants_v1','bootstrap_enabled','mesh_transit')")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()
	var saved, transit []string
	enabled := true
	for rows.Next() {
		var key, value string
		err = rows.Scan(&key, &value)
		if err != nil {
			return nil, err
		}
		switch key {
		case "bootstrap_enabled":
			enabled = value == "1"
		case "bootstrap_grants_v1":
			err = json.Unmarshal([]byte(value), &saved)
		case "mesh_transit":
			err = json.Unmarshal([]byte(value), &transit)
		}
		if err != nil {
			return nil, err
		}
	}
	if rows.Err() != nil || !enabled {
		return nil, rows.Err()
	}
	inbound := map[string]bool{}
	for _, key := range saved {
		inbound[key] = true
	}
	grants := map[string]bool{}
	for _, key := range transit {
		if key != "" && inbound[key] {
			grants[key] = true
		}
	}
	return grants, nil
}

// TransitCaller checks only the destination's signed view for this installation.
// Directory membership neither creates a pairing nor supplies a dial address.
func (db *DB) TransitCaller(ctx context.Context, target, caller string, a Access) bool {
	if caller == "" || caller == a.Device || caller == target {
		return false
	}
	var revision uint64
	var raw []byte
	err := db.sql.QueryRowContext(ctx, `
 SELECT r.revision,r.body FROM worker_replicas r
 JOIN claimed_workers w ON w.worker=r.worker AND w.owner=r.user
 WHERE r.worker=? AND r.user=? AND r.device=? AND w.cluster=?
 AND NOT EXISTS (SELECT 1 FROM device_participation p
 WHERE p.cluster=w.cluster AND p.target IN (w.worker,r.device,?)
 AND (p.paused=1 OR json_extract(p.body,'$.Edit.Value') IN ('retired','joining')))`,
		target, a.User, a.Device, a.Cluster, caller).Scan(&revision, &raw)
	if err != nil {
		return false
	}
	var snapshot SignedReplica
	err = json.Unmarshal(raw, &snapshot)
	if err != nil || snapshot.View.Revision != revision || !snapshot.Valid(target, a) {
		return false
	}
	for _, peer := range snapshot.View.Devices {
		if !peer.Worker && peer.ID == caller {
			return true
		}
	}
	return false
}
