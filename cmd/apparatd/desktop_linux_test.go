// Exercise actual CLI dispatch and termination with an isolated installation.
// The test command uses the current Go test executable, never an installed node.
package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestDesktopCLI(t *testing.T) {
	if len(os.Args) == 6 && os.Args[2] == "--" {
		os.Args = append([]string{"apparatd"}, os.Args[3:]...)
		os.Exit(run())
	}
	root, err := os.MkdirTemp("", "app-cli-")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = os.RemoveAll(root)
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	command := func(mode string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDesktopCLI$", "--", mode, "--runtime-dir", root)
		cmd.Env = append(os.Environ(), "GORACE=atexit_sleep_ms=0", "APPARAT_RUNTIME_DIR="+root)
		return cmd
	}
	err = command("desktop-status").Run()
	contents, listErr := os.ReadDir(root)
	if err == nil || listErr != nil || len(contents) != 0 {
		t.Fatal("status must not create an owner")
	}
	for round := range 2 {
		owner := command("--desktop-service")
		owner.Stderr = os.Stderr
		err = owner.Start()
		if err != nil {
			t.Fatal(err)
		}
		func() {
			defer func() {
				if owner.ProcessState == nil {
					_ = owner.Process.Kill()
					_ = owner.Wait()
				}
			}()
			for {
				_, err = os.Stat(filepath.Join(root, "client-v1.json"))
				if err == nil {
					break
				}
				select {
				case <-ctx.Done():
					t.Fatal("no status endpoint")
				case <-time.After(25 * time.Millisecond):
				}
			}
			for range 2 {
				raw, readErr := command("desktop-status").Output()
				var status domain.DesktopStatus
				if readErr != nil || json.Unmarshal(raw, &status) != nil || status.DeviceKey != "missing" || status.PersonalUnlocked || status.Transit != "setup_required" {
					t.Fatal("unexpected service report", status, readErr)
				}
			}
			err = command("--desktop-service").Run()
			if err == nil {
				t.Fatal("second owner allowed")
			}
			if round == 0 {
				err = command("prepare-upgrade").Run()
			} else {
				err = owner.Process.Signal(syscall.SIGTERM)
			}
			if err != nil || owner.Wait() != nil {
				t.Fatal("termination failed")
			}
			_, err = os.Lstat(filepath.Join(root, "client-v1.json"))
			if !os.IsNotExist(err) {
				t.Fatal("locator survived shutdown")
			}
		}()
	}
}

func TestFreshWorker(t *testing.T) {
	root := filepath.Join(t.TempDir(), "worker")
	req := firstWorker{Hostname: "fixture-test", Owner: "invalid", Interfaces: []string{}}
	err := prepareWorker(t.Context(), root, req)
	if err == nil {
		t.Fatal("accepted invalid owner")
	}
	_, err = os.Stat(root)
	if !os.IsNotExist(err) {
		t.Fatal("partial worker published")
	}
	req.Owner = identity.Fingerprint([]byte("disposable user"))
	err = prepareWorker(t.Context(), root, req)
	if err != nil {
		t.Fatal(err)
	}
	pin, err := identity.DeviceFingerprint(filepath.Join(root, "identity"))
	if err != nil || pin == "" {
		t.Fatal("missing device identity", err)
	}
	err = prepareWorker(t.Context(), root, req)
	if err == nil {
		t.Fatal("replaced existing worker")
	}
	db, err := persistence.Open(t.Context(), filepath.Join(root, "data", "apparat.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = db.Close()
	}()
	grants, err := db.TransitGrants(t.Context())
	if err != nil || len(grants) > 0 {
		t.Fatal("unexpected transit", err)
	}
	err = db.ReserveOwner(t.Context(), pin, identity.Fingerprint([]byte("other")))
	if err == nil {
		t.Fatal("owner reservation lost")
	}
}
