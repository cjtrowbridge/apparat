// Uses only temporary identities and fixed synthetic credentials.
// Checks password replacement, including legacy roots and failures before promotion.
package identity

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDevicePasswordChange(t *testing.T) {
	for _, layout := range []string{"legacy", "generation"} {
		t.Run(layout, func(t *testing.T) {
			root := t.TempDir()
			s := NewSession(root)
			if layout == "legacy" {
				_, err := RotateDevice(root, []byte("before"))
				if err != nil {
					t.Fatal(err)
				}
			} else {
				err := s.Install(nil, "", "password", "before", "", true)
				if err != nil {
					t.Fatal(err)
				}
				s.Lock()
			}
			_, dir, err := current(root)
			if err != nil {
				t.Fatal(err)
			}
			read := func(name string) []byte {
				t.Helper()
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					t.Fatal(err)
				}
				return data
			}
			const file = "device.key.json"
			const manifest = "device.manifest.json"
			original, metadata := read(file), read(manifest)
			key, err := loadPair(dir, "password", []byte("before"))
			if err != nil {
				t.Fatal(err)
			}
			change := func(interrupt bool) error {
				answers := []string{"before", "after", "after"}
				return s.ChangePassword(func(packet string) string {
					var q request
					if json.Unmarshal([]byte(packet), &q) != nil || q.Op != "password" || q.Value != "" || len(answers) == 0 {
						t.Fatal("unexpected prompt")
					}
					answer, _ := json.Marshal(answers[0])
					answers = answers[1:]
					if interrupt && len(answers) == 0 {
						err := RevokeManifest(filepath.Join(dir, manifest))
						if err != nil {
							t.Fatal(err)
						}
					}
					return string(answer)
				})
			}
			if change(true) == nil || !bytes.Equal(read(file), original) {
				t.Fatal("changed a revoked identity")
			}
			matches, err := filepath.Glob(filepath.Join(dir, ".identity-*"))
			if err != nil || len(matches) != 0 {
				t.Fatal("staging file left behind")
			}
			err = atomicWrite(filepath.Join(dir, manifest), metadata, 0600)
			if err != nil {
				t.Fatal(err)
			}
			err = change(false)
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(read(file), original) || !bytes.Equal(read(manifest), metadata) || s.State() != "password" {
				t.Fatal("unexpected persisted state")
			}
			restart := NewSession(root)
			if restart.Unlock("before") == nil || restart.Unlock("after") != nil || !bytes.Equal(restart.Public(), key[32:]) {
				t.Fatal("restart did not preserve the device under the new password")
			}
			defer restart.Lock()
			msg := []byte("device continuity")
			signature, err := restart.Sign(msg)
			if err != nil || !Verify([]byte(key[32:]), msg, signature) {
				t.Fatal("signature changed identity")
			}
		})
	}
}

func TestDevicePasswordModes(t *testing.T) {
	for _, mode := range []string{"missing", "system", "plain", "password"} {
		s := NewSession(t.TempDir())
		if mode != "missing" {
			err := s.Install(nil, "", mode, "fixture", "ref", true)
			if err != nil {
				t.Fatal(err)
			}
			if mode != "password" {
				s.Lock()
			}
		}
		if s.ChangePassword(func(string) string {
			t.Fatal("unexpected password prompt")
			return ""
		}) == nil {
			t.Fatal("accepted", mode)
		}
		s.Lock()
	}
}

// BenchmarkDeviceUnlock times only opening a saved password-protected device.
// Keep enrollment, locking and comparison outside the measured interval.
func BenchmarkDeviceUnlock(b *testing.B) {
	root := b.TempDir()
	created := NewSession(root)
	const secret = "fixture password"
	err := created.Install(nil, "", "password", secret, "", true)
	if err != nil {
		b.Fatal(err)
	}
	want := bytes.Clone(created.Public())
	created.Lock()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		b.StopTimer()
		s := NewSession(root)
		b.StartTimer()
		err = s.Unlock(secret)
		b.StopTimer()
		if err != nil || !bytes.Equal(want, s.Public()) {
			b.Fatal("unlock did not preserve the device")
		}
		s.Lock()
		b.StartTimer()
	}
}
