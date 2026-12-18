// Recognize Linux lifecycle installations independently of application state.
// An incomplete or stale generation must never become an embedded GUI owner.
package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
)

func ManagedDirectory() (string, error) {
	if runtime.GOOS != "linux" {
		return "", nil
	}
	path, err := os.Executable()
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(path)
	name := filepath.Base(dir)
	_, err = os.Lstat(filepath.Join(dir, "manifest.json"))
	if os.IsNotExist(err) && !regexp.MustCompile(`^[0-9]+[.][0-9]+[.][0-9]+-(desktop|headless)$`).MatchString(name) {
		return "", nil
	}
	return dir, err
}

func ManagedRoot(dir string) (string, error) {
	var receipt struct {
		Format                            int
		GUI                               bool
		Target, Installation, Phase, Root string
		Catalog                           string `json:"catalog_sha256"`
	}
	home := filepath.Dir(dir)
	fail := errors.New("incomplete managed installation")
	_, err := os.Lstat(filepath.Join(home, "transaction.json"))
	if !os.IsNotExist(err) {
		return "", fail
	}
	target, err := os.Readlink(filepath.Join(home, "current"))
	if err != nil || target != filepath.Base(dir) {
		return "", fail
	}
	path := filepath.Join(home, "accepted.json")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 65536 {
		return "", fail
	}
	body, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(body, &receipt) != nil || receipt.Format != 1 || !receipt.GUI || receipt.Phase != "offline-verified" || receipt.Target != target {
		return "", fail
	}
	root := receipt.Root
	resolved, err := filepath.EvalSymlinks(root)
	digest := sha256.Sum256([]byte(root))
	if err != nil || !filepath.IsAbs(root) || resolved != root || receipt.Installation != hex.EncodeToString(digest[:]) {
		return "", fail
	}
	manifest := filepath.Join(dir, "manifest.json")
	info, err = os.Lstat(manifest)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 32768 {
		return "", fail
	}
	body, err = os.ReadFile(manifest)
	digest = sha256.Sum256(body)
	if err != nil || receipt.Catalog != hex.EncodeToString(digest[:]) {
		return "", fail
	}
	return root, nil
}
