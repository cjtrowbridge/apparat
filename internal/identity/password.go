// Changes a device password locally under the exclusive node lock.
// Only the active encrypted file changes. Recovery generations keep their own protection.
package identity

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
)

// ChangePassword requires an offline, locked session. No signing session is opened.
func (s *Session) ChangePassword(dialog Dialog) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	gen, dir, err := current(s.dir)
	if err != nil || gen.Mode != "password" || gen.Reference != "" || len(s.key) != 0 || Classify(s.dir) != StatusReady {
		return errors.New("use a stopped node with an existing password-protected device key")
	}
	for _, path := range []string{s.dir, dir} {
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return errors.New("invalid identity directory")
		}
	}
	path := filepath.Join(dir, "device.key.json")
	original, err := readPrivate(path)
	if err != nil {
		return errors.New("cannot read device key")
	}
	ui := setupUI{dialog}
	old, ok := ui.ask("password", "Change device password", "Enter the current node key password.", "")
	if !ok || old == "" {
		return errors.New("cancelled")
	}
	key, err := loadPair(dir, gen.Mode, []byte(old))
	if err != nil {
		return errors.New("cannot authenticate the current device key")
	}
	defer clear(key)
	next, ok := ui.password("New node key password")
	if !ok || next == old {
		return errors.New("enter a different password twice")
	}
	data, err := encryptKey(key, []byte(next))
	if err != nil {
		return errors.New("cannot protect the replacement")
	}
	var challenge [32]byte
	_, err = rand.Read(challenge[:])
	if err != nil {
		return errors.New("cannot prepare signing challenge")
	}
	public := key.Public().(ed25519.PublicKey)
	signature := Sign(key, challenge[:])
	err = atomicWriteChecked(path, data, 0600, func(staged string) error {
		reopened, err := LoadEncrypted(staged, []byte(next))
		if err != nil {
			return err
		}
		defer clear(reopened)
		active, selected, err := current(s.dir)
		manifest, mErr := readManifest(filepath.Join(dir, "device.manifest.json"))
		saved, kErr := readPrivate(path)
		if err != nil || active != gen || selected != dir || mErr != nil || manifest.Kind != "device" ||
			manifest.RevokedAt != "" || manifest.Fingerprint != Fingerprint(public) || kErr != nil || !bytes.Equal(original, saved) ||
			!Verify(reopened.Public().(ed25519.PublicKey), challenge[:], signature) || !Verify(public, challenge[:], Sign(reopened, challenge[:])) {
			return errors.New("device identity changed")
		}
		return nil
	})
	if err != nil {
		return errors.New("could not verify and save the replacement, check the original identity and directory permissions")
	}
	return nil
}
