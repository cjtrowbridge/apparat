// A stopped installation can request a scoped relay grant or an encrypted identity.
// A trusted installer supplies the administrator's device pin, never a password.
package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/keydialog"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"github.com/cjtrowbridge/apparat/internal/platform"
)

func RequestDevice(ctx context.Context, cfg config.Config, kind, host, pin string) error {
	if len(pin) != 43 || host == "" || kind != "relay" && kind != "identity" {
		return errRequest
	}
	lock, err := platform.Acquire(cfg.RootDir, "apparatd", "device enrollment")
	if err != nil {
		return errors.New("stop the local node before requesting enrollment")
	}
	defer func() {
		_ = lock.Close()
	}()
	dir := filepath.Join(cfg.RootDir, "user-identity")
	_, statErr := os.Lstat(filepath.Join(dir, "user.json"))
	if !os.IsNotExist(statErr) {
		return errors.New("an existing identity must be preserved")
	}
	keys := identity.NewSession(cfg.IdentityDir)
	defer keys.Lock()
	if unlockForTransit(ctx, keys, deviceCredential) != "device_ready" {
		return errors.New("initialize the device and unlock its system keyring first")
	}
	db, err := persistence.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return errRequest
	}
	defer func() {
		_ = db.Close()
	}()
	if db.Migrate(ctx) != nil {
		return errRequest
	}
	prior, e := db.RelayGrant(ctx)
	if !errors.Is(e, sql.ErrNoRows) {
		var old relayGrant
		if e != nil || kind != "relay" || json.Unmarshal([]byte(prior), &old) != nil || !old.valid(identity.Fingerprint(keys.Public()), pin) {
			return errRequest
		}
	}
	d := net.Dialer{Timeout: 5 * time.Second}
	conn, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, "44572"))
	if err != nil {
		return errors.New("cannot reach the administrator's permitted listener")
	}
	defer func() {
		_ = conn.Close()
	}()
	reply, err := requestDevice(ctx, conn, keys, pin, kind)
	if err != nil {
		return errRequest
	}
	if kind == "relay" {
		if prior != "" {
			var old relayGrant
			if json.Unmarshal([]byte(prior), &old) != nil || old.Scope.Owner != reply.Grant.Scope.Owner {
				return errRequest
			}
		}
		data, _ := json.Marshal(reply.Grant)
		return db.InstallRelay(ctx, prior, string(data))
	}
	defer clear(reply.Identity)
	dialog := func(packet string) string {
		return keydialog.Run(ctx, packet)
	}
	password, ok := nativeQuestion(dialog, "password", "Unlock paired identity", "Enter the recovery password on this device.")
	if !ok {
		return errRequest
	}
	person := identity.NewPersonal(dir)
	defer person.Lock()
	devices, err := person.AcceptPair(reply.Identity, []byte(password), keys.Public())
	if err != nil {
		return errRequest
	}
	profile, binding, err := person.Credentials(keys.Public())
	if err != nil {
		return errRequest
	}
	return db.RememberPairedDevice(ctx, profile, binding, devices)
}
