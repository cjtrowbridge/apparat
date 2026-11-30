//go:build linux && !android

// Exercises local account access, shell selection, yolo auto-dispatch and receipt replay with a disposable checkout.
package terminal

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestLocalHostShellGrantsAndRecovery(t *testing.T) {
	root, checkout := t.TempDir(), t.TempDir()
	h := Host{}
	defer h.Close()
	newID := func() string {
		id, err := domain.NewID(time.Now(), nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	thread, shell, job := newID(), newID(), newID()
	q := domain.WorkspaceRequest{ProjectID: "global", Thread: thread, ID: shell}
	call := func(device, action, arg string) (domain.WorkspaceView, error) {
		q.Action = "chat-terminal-" + action
		q.Argument = arg
		return h.Do(context.Background(), root, checkout, "user", device, q, func() bool {
			return true
		})
	}
	_, err := call("peer", "start", "host-account")
	if err == nil {
		t.Fatal("worker grant opened a host-account shell")
	}
	_, err = call("local", "start", "host-account")
	if err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"take", "input", "screen", "stop", "history"} {
		_, err = call("peer", action, "")
		if err == nil {
			t.Fatal("peer accessed host-account terminal", action)
		}
	}
	v, err := call("local", "permissions", "")
	if err != nil || v.Detail != "read-only" || v.Text != shell {
		t.Fatal(v, err)
	}
	ready := filepath.Join(root, "global", "user", "chats", thread, shell, "integration", "ready")
	until := time.Now().Add(5 * time.Second)
	for time.Now().Before(until) {
		b, _ := os.ReadFile(ready)
		if len(b) > 0 {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	_, err = call("local", "permission-set", "yolo")
	if err != nil {
		t.Fatal(err)
	}
	q.RelatedRun = shell
	q.ID = job
	q.Deadline = time.Now().Add(time.Minute)
	command := "printf x >> receipt-test; sleep 0.1; pwd"
	v, err = call("local", "shared-command", command)
	if err != nil || v.Detail != "Running" {
		t.Fatal("yolo automatic command did not run on the host account", v, err)
	}
	for time.Now().Before(until) {
		v, err = call("local", "result", command)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(v.Detail, "Exited") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if v.Detail != "Exited 0" {
		t.Fatal(v)
	}
	_, err = call("local", "permission-set", "always-ask")
	if err != nil {
		t.Fatal(err)
	}
	q.Approved = false
	_, err = call("local", "shared-command", command)
	if err == nil {
		t.Fatal("always-ask accepted a command without approval")
	}
	q.Approved = true
	v, err = call("local", "shared-command", command)
	if err != nil || v.Detail != "Exited 0" {
		t.Fatal(v, err)
	}
	for time.Now().Before(until) {
		v, err = call("local", "result", command)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasPrefix(v.Detail, "Exited") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if v.Detail != "Exited 0" {
		t.Fatal(v)
	}
	v, err = call("local", "shared-command", command)
	if err != nil || v.Detail != "Exited 0" {
		t.Fatal(v, err)
	}
	data, err := os.ReadFile(filepath.Join(checkout, "receipt-test"))
	if err != nil || string(data) != "x" {
		t.Fatal("command execution count", string(data), err)
	}
	q.RelatedRun = newID()
	_, err = call("local", "shared-command", command)
	if err == nil {
		t.Fatal("replayed receipt against a different terminal")
	}
	q.RelatedRun, q.ID = shell, newID()
	command = "printf y >> receipt-test"
	q.Approved = false
	_, err = call("local", "remember-command", command)
	if err == nil {
		t.Fatal("saved a rule without an explicit decision")
	}
	for _, action := range []string{"remember-command", "repeat-command"} {
		q.ID = newID()
		q.Approved = action == "remember-command"
		v, err = call("local", action, command)
		if err != nil || v.Detail != "Running" {
			t.Fatal(action, v, err)
		}
		for end := time.Now().Add(3 * time.Second); time.Now().Before(end); {
			v, err = call("local", "result", command)
			if err != nil || v.Detail == "Exited 0" {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err != nil || v.Detail != "Exited 0" {
			t.Fatal(action, v, err)
		}
	}
	data, err = os.ReadFile(filepath.Join(checkout, "receipt-test"))
	if err != nil || string(data) != "xyy" {
		t.Fatal("remember and repeat execution count", string(data), err)
	}
	v, err = call("local", "permissions", "")
	if err != nil || len(v.Choices) != 1 || v.Choices[0].ID != domain.TerminalCommandKey(shell, command) {
		t.Fatal("persisted exact approvals", v, err)
	}
	v, err = call("peer", "permissions", "")
	if err != nil || len(v.Choices) != 0 {
		t.Fatal("approval crossed device boundary", v, err)
	}
	q.ID = newID()
	for _, changed := range []string{command + " ", command + "; pwd", "printf z >> receipt-test"} {
		_, err = call("local", "repeat-command", changed)
		if err == nil {
			t.Fatal("accepted changed command", changed)
		}
	}
	q.RelatedRun = newID()
	_, err = call("local", "repeat-command", command)
	if err == nil {
		t.Fatal("accepted approval for another terminal")
	}
	q.RelatedRun = shell
	_, err = call("local", "permission-set", "read-only")
	if err != nil {
		t.Fatal(err)
	}
	_, err = call("local", "repeat-command", command)
	if err == nil {
		t.Fatal("read-only accepted remembered command")
	}

}

func TestGlobalHostTerminalStartAndRecovery(t *testing.T) {
	root, checkout := filepath.Join(t.TempDir(), "terminal"), t.TempDir()
	h := &Host{}
	defer h.Close()
	thread, _ := domain.NewID(time.Now(), nil)
	job, _ := domain.NewID(time.Now(), nil)
	q := domain.WorkspaceRequest{ProjectID: "global", Thread: thread, ID: thread}
	alive := func() bool {
		return true
	}
	call := func(action, arg string) domain.WorkspaceView {
		t.Helper()
		q.Action, q.Argument = "global-chat-terminal-"+action, arg
		v, err := h.Do(t.Context(), root, checkout, "user", "test-device", q, alive)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	old := filepath.Join(root, "global", "user", "chats", thread)
	err := setChatPermission(old, "yolo")
	if err != nil {
		t.Fatal(err)
	}
	v := call("permissions", "")
	if v.Detail != "read-only" {
		t.Fatal("sandbox permission reused", v)
	}
	v = call("start", "")
	if domain.ChatShellMode(v.ComparedBase) != "host-account" {
		t.Fatal(v)
	}
	call("permission-set", "always-ask")
	q.ID, q.RelatedRun, q.Approved, q.Deadline = job, thread, true, time.Now().Add(time.Minute)
	command := "pwd > global-host-check"
	for i := 0; i < 100; i++ {
		q.Action, q.Argument = "global-chat-terminal-shared-command", command
		_, err := h.Do(t.Context(), root, checkout, "user", "test-device", q, alive)
		if err == nil {
			break
		}
		if !strings.Contains(err.Error(), "busy") {
			t.Fatal(err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	for i := 0; i < 100; i++ {
		v = call("result", command)
		if v.Detail == "Exited 0" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	data, err := os.ReadFile(filepath.Join(checkout, "global-host-check"))
	if err != nil || strings.TrimSpace(string(data)) != checkout {
		t.Fatal("command did not use real host checkout", err, string(data))
	}
	h.Close()
	h = &Host{}
	defer h.Close()
	q.ID, _ = domain.NewID(time.Now(), nil)
	for range 2 {
		v = call("open", "")
		if v.Detail != "Running" || domain.ChatShellMode(v.ComparedBase) != "host-account" {
			t.Fatal("recovery", v)
		}
	}
}
