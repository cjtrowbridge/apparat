// Verify managed GUI root selection without starting either program.
// A changed catalog, uncommitted transaction or foreign root blocks launch.
package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestManagedRoot(t *testing.T) {
	home := t.TempDir()
	root := t.TempDir()
	name := "0.2.1-desktop"
	dir := filepath.Join(home, name)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(os.Mkdir(dir, 0700))
	check(os.Symlink(name, filepath.Join(home, "current")))
	hash := func(text string) string {
		sum := sha256.Sum256([]byte(text))
		return hex.EncodeToString(sum[:])
	}
	manifest := filepath.Join(dir, "manifest.json")
	check(os.WriteFile(manifest, []byte("catalog"), 0600))
	entry := map[string]any{"format": 1, "phase": "offline-verified", "gui": true, "root": root, "installation": hash(root), "target": name, "catalog_sha256": hash("catalog")}
	write := func() {
		body, err := json.Marshal(entry)
		check(err)
		check(os.WriteFile(filepath.Join(home, "accepted.json"), body, 0600))
	}
	write()
	got, err := ManagedRoot(dir)
	check(err)
	if got != root {
		t.Fatal("incorrect installation")
	}
	deny := func() {
		_, err := ManagedRoot(dir)
		if err == nil {
			t.Fatal("unsafe installation accepted")
		}
	}
	entry["root"] = home
	write()
	deny()
	entry["root"] = root
	write()
	check(os.WriteFile(manifest, []byte("another catalog"), 0600))
	deny()
	check(os.WriteFile(manifest, []byte("catalog"), 0600))
	check(os.WriteFile(filepath.Join(home, "transaction.json"), []byte("{}"), 0600))
	deny()
}
