// Stores verified public profiles and user-signed device bindings in a single transaction.
// A public binding identifies its owner; service authorization requires separate policy.
package persistence

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

const personalSchema = `
CREATE TABLE personal_profiles (
    user_id TEXT PRIMARY KEY, revision INTEGER NOT NULL CHECK(revision>0), signed_profile BLOB NOT NULL
);
CREATE TABLE personal_device_bindings (
    user_id TEXT NOT NULL REFERENCES personal_profiles(user_id),
    device_id TEXT NOT NULL, signed_binding BLOB NOT NULL, PRIMARY KEY(user_id,device_id)
);
`

func (db *DB) RememberDevice(ctx context.Context, profile identity.SignedProfile, binding identity.SignedBinding) error {
	return db.RememberPairedDevice(ctx, profile, binding, nil)
}

func (db *DB) RememberPairedDevice(ctx context.Context, profile identity.SignedProfile, binding identity.SignedBinding, workers []domain.ClusterDevice) error {
	return db.rememberPair(ctx, profile, binding, workers, "")
}

const pendingIdentity = "pending-identity/v1"

// The pending record never confers membership. It permits a stopped receiver
// to retry the same sender and user after a local directory write failed.
func (db *DB) BeginIdentitySave(ctx context.Context, sender, device, user string) error {
	if len(sender) != 43 || len(device) != 43 || len(user) != 43 {
		return errors.New("invalid identity receipt")
	}
	_, err := db.sql.ExecContext(ctx, "INSERT OR REPLACE INTO local_runtime VALUES(?,?,0)", pendingIdentity, sender+"/"+device+"/"+user)
	return err
}

func (db *DB) IdentitySavePending(ctx context.Context, sender, device, user string) bool {
	var marker string
	err := db.sql.QueryRowContext(ctx, "SELECT value FROM local_runtime WHERE key=?", pendingIdentity).Scan(&marker)
	return err == nil && marker == sender+"/"+device+"/"+user
}

func (db *DB) FinishIdentitySave(ctx context.Context, sender string, profile identity.SignedProfile, binding identity.SignedBinding, workers []domain.ClusterDevice) error {
	if len(sender) != 43 {
		return errors.New("invalid sender")
	}
	return db.rememberPair(ctx, profile, binding, workers, sender)
}

func (db *DB) rememberPair(ctx context.Context, profile identity.SignedProfile, binding identity.SignedBinding, workers []domain.ClusterDevice, sender string) error {
	if !profile.Valid() || !binding.Valid() || !bytes.Equal(profile.Profile.Public, binding.Binding.User) {
		return errors.New("invalid personal credentials")
	}
	user := identity.Fingerprint(profile.Profile.Public)
	device := identity.Fingerprint(binding.Binding.Device)
	public, _ := json.Marshal(profile)
	signed, _ := json.Marshal(binding)
	tx, err := db.sql.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		_ = tx.Rollback()
	}()
	var old []byte
	var revision uint64
	err = tx.QueryRowContext(ctx, "SELECT revision,signed_profile FROM personal_profiles WHERE user_id=?", user).Scan(&revision, &old)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	if revision == profile.Profile.Revision && !bytes.Equal(old, public) {
		return errors.New("conflicting personal profile revision")
	}
	if revision < profile.Profile.Revision {
		_, err = tx.ExecContext(ctx, "INSERT INTO personal_profiles(user_id,revision,signed_profile) VALUES(?,?,?) ON CONFLICT(user_id) DO UPDATE SET revision=excluded.revision,signed_profile=excluded.signed_profile", user, profile.Profile.Revision, public)
		if err != nil {
			return err
		}
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO personal_device_bindings(user_id,device_id,signed_binding) VALUES(?,?,?) ON CONFLICT(user_id,device_id) DO NOTHING", user, device, signed)
	if err != nil {
		return err
	}
	for _, worker := range workers {
		var stored string
		err = tx.QueryRowContext(ctx, "SELECT worker FROM claimed_workers WHERE host=? COLLATE NOCASE", worker.Host).Scan(&stored)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil && stored != worker.Fingerprint {
			return errors.New("paired directory conflicts with an existing saved hostname")
		}
		_, err = tx.ExecContext(ctx, "INSERT INTO claimed_workers(worker,cluster,owner,host,address) VALUES(?,?,?,?,?) ON CONFLICT(worker) DO NOTHING", worker.Fingerprint, worker.Cluster, user, worker.Host, worker.Address)
		if err != nil {
			return err
		}
	}
	if sender != "" {
		result, e := tx.ExecContext(ctx, "DELETE FROM local_runtime WHERE key=? AND value=?", pendingIdentity, sender+"/"+device+"/"+user)
		if e != nil {
			return e
		}
		count, e := result.RowsAffected()
		if e != nil || count != 1 {
			return errors.New("identity save is no longer pending")
		}
	}
	return tx.Commit()
}
