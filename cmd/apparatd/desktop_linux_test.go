// Exercise actual CLI dispatch and termination with an isolated installation.
// The test command uses the current Go test executable, never an installed node.
package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"github.com/cjtrowbridge/apparat/internal/platform"
)

func TestDesktopCLI(t *testing.T) {
	if (len(os.Args) == 6 || len(os.Args) == 7) && os.Args[2] == "--" {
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

// Run the real terminal dispatcher with a private PTY. Wait for getpass before
// writing fixture input. Never echo captured prompts in test failures.
func TestTerminalIdentitySetup(t *testing.T) {
	root := filepath.Join(t.TempDir(), "node")
	keys := identity.NewSession(filepath.Join(root, "identity"))
	err := keys.SetHostname("cli-fixture")
	if err != nil {
		t.Fatal(err)
	}
	tools := t.TempDir()
	err = os.WriteFile(filepath.Join(tools, "ip"), []byte("#!/bin/sh\necho '[]'\n"), 0700)
	if err != nil {
		t.Fatal(err)
	}
	const password = "disposable-test-input"
	type reply struct{ prompt, value string }
	operation := "identity-setup"
	runSetup := func(want int, answers ...reply) {
		t.Helper()
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, "script", "-qec", `exec "$TEST_APPARATD" '-test.run=^TestDesktopCLI$' -- `+operation+` --runtime-dir "$APPARAT_RUNTIME_DIR"`, "/dev/null")
		cmd.Env = append(os.Environ(), "PATH="+tools, "SHELL=/bin/sh", "GORACE=atexit_sleep_ms=0", "TEST_APPARATD="+os.Args[0], "APPARAT_RUNTIME_DIR="+root)
		cmd.WaitDelay = time.Second
		input, e := cmd.StdinPipe()
		if e != nil {
			t.Fatal(e)
		}
		output, e := cmd.StdoutPipe()
		if e != nil {
			t.Fatal(e)
		}
		e = cmd.Start()
		if e != nil {
			t.Fatal(e)
		}
		reader := bufio.NewReader(output)
		var transcript bytes.Buffer
		for {
			b, readErr := reader.ReadByte()
			if readErr != nil {
				break
			}
			transcript.WriteByte(b)
			if len(answers) > 0 && bytes.HasSuffix(transcript.Bytes(), []byte(answers[0].prompt)) {
				_, e = input.Write([]byte(answers[0].value + "\n"))
				if e != nil {
					break
				}
				answers = answers[1:]
			}
		}
		_ = input.Close()
		waitErr := cmd.Wait()
		if e != nil || len(answers) > 0 || cmd.ProcessState.ExitCode() != want || ctx.Err() != nil {
			t.Fatal("terminal setup", waitErr, "unanswered prompts", len(answers), "wanted", want)
		}
		if bytes.Contains(transcript.Bytes(), []byte(password)) {
			t.Fatal("terminal echoed the private input")
		}
	}
	const choose = "Enter to cancel:"
	const ask = "Password: "
	runSetup(1, reply{choose, ""})
	if keys.State() != "missing" {
		t.Fatal("cancellation selected a key")
	}
	runSetup(0, reply{choose, "2"}, reply{choose, "1"}, reply{ask, password}, reply{ask, password}, reply{choose, "2"}, reply{"none for client only", "none"})
	before, e := identity.DeviceFingerprint(filepath.Join(root, "identity"))
	if e != nil || keys.State() != "password" {
		t.Fatal("missing encrypted key")
	}
	info, e := os.Stat(filepath.Join(root, "data"))
	if e != nil || info.Mode().Perm() != 0700 {
		t.Fatal("missing private storage")
	}
	runSetup(1, reply{ask, "wrong-" + password})
	runSetup(1, reply{ask, ""})
	runSetup(0, reply{ask, password})
	operation = "identity-setup --change-password"
	lock, e := platform.Acquire(root, "apparatd", "fixture")
	if e != nil {
		t.Fatal(e)
	}
	runSetup(1)
	e = lock.Close()
	if e != nil {
		t.Fatal(e)
	}
	const replacement = "next-" + password
	runSetup(1, reply{ask, "wrong-" + password})
	runSetup(1, reply{ask, password}, reply{ask, replacement}, reply{ask, ""})
	runSetup(1, reply{ask, password}, reply{ask, replacement}, reply{ask, password})
	runSetup(0, reply{ask, password}, reply{ask, replacement}, reply{ask, replacement})
	operation = "identity-setup"
	runSetup(1, reply{ask, password})
	runSetup(0, reply{ask, replacement})
	after, e := identity.DeviceFingerprint(filepath.Join(root, "identity"))
	if e != nil || before != after {
		t.Fatal("unlock changed the node")
	}
	db, e := persistence.Open(t.Context(), filepath.Join(root, "data", "apparat.db"))
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		_ = db.Close()
	}()
	grants, e := db.TransitGrants(t.Context())
	if e != nil || len(grants) > 0 {
		t.Fatal("client only setup enabled transit")
	}
}

// A pre-existing encrypted identity can finish a failed network selection
// without opening a listener or replacing the original device key.
func TestNetworkSetupAfterIdentity(t *testing.T) {
	root := t.TempDir()
	cfg, err := config.Load(config.Options{Args: []string{"--runtime-dir", root}, DefaultMode: config.ModeHeadless})
	if err != nil {
		t.Fatal(err)
	}
	if setupNetworks(cfg, []string{"none"}) == 0 {
		t.Fatal("network setup accepted an empty root")
	}
	_, err = os.Stat(filepath.Dir(cfg.DatabasePath))
	if !os.IsNotExist(err) {
		t.Fatal("created storage without an identity")
	}
	key := identity.NewSession(cfg.IdentityDir)
	err = key.Install(nil, "", "password", "synthetic fixture", "", true)
	if err != nil {
		t.Fatal(err)
	}
	pin := identity.Fingerprint(key.Public())
	key.Lock()
	t.Setenv("PATH", t.TempDir())
	if setupNetworks(cfg, []string{"none"}) != 0 || setupNetworks(cfg, []string{"unused"}) != 0 {
		t.Fatal("client-only retry needed network discovery or changed settings")
	}
	after, err := identity.DeviceFingerprint(cfg.IdentityDir)
	if err != nil || pin != after || key.State() != "password" {
		t.Fatal("network setup changed identity")
	}
}
