//go:build linux && !android

// Exercises the isolated PTY through the same session actions used by the GUI.
// Verifies process output, viewer/controller separation and persisted output after termination.
package terminal

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestIsolatedSession(t *testing.T) {
	if prerequisite() != "" {
		t.Skip(prerequisite())
	}
	probe := exec.Command("/usr/bin/bwrap", "--unshare-all", "--unshare-user", "--disable-userns", "--ro-bind", "/", "/", "/bin/true")
	if probe.Run() != nil {
		t.Skip("host disallows isolated user namespaces")
	}
	h := Host{}
	defer h.Close()
	root := t.TempDir()
	project := t.TempDir()
	id, _ := domain.NewID(time.Now(), nil)
	q := domain.WorkspaceRequest{ProjectID: id, ID: id, Action: "terminal-start"}
	call := func(device string) (domain.WorkspaceView, error) {
		return h.Do(context.Background(), root, project, "owner", device, q, func() bool {
			return true
		})
	}
	_, err := call("desktop")
	if err != nil {
		t.Fatal(err)
	}
	q.Action = "terminal-input"
	q.Argument = "printf 'marker-%d' 9184\r"
	_, err = call("phone")
	if err == nil {
		t.Fatal("viewer sent input")
	}
	q.Action = "terminal-take"
	_, err = call("phone")
	if err != nil {
		t.Fatal(err)
	}
	q.Action = "terminal-input"
	_, err = call("phone")
	if err != nil {
		t.Fatal(err)
	}
	q.Action = "terminal-screen"
	deadline := time.Now().Add(5 * time.Second)
	for {
		view, err := call("desktop")
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(view.Report, "marker-9184") {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(view.Report)
		}
		time.Sleep(20 * time.Millisecond)
	}
	// Paste a command in two operations. Its side effect must wait for Enter.
	input := func(value string) {
		t.Helper()
		q.Action, q.Argument = "terminal-input", value
		_, err := call("phone")
		if err != nil {
			t.Fatal(err)
		}
	}
	screen := func() string {
		t.Helper()
		q.Action = "terminal-screen"
		view, err := call("phone")
		if err != nil {
			t.Fatal(err)
		}
		return view.Report
	}
	waitFor := func(marker string) {
		t.Helper()
		until := time.Now().Add(5 * time.Second)
		for !strings.Contains(screen(), marker) {
			if time.Now().After(until) {
				t.Fatalf("missing %q in disposable shell", marker)
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	input("printf 'paste-%d\\n' 517; sleep 30")
	waitFor("sleep 30")
	if strings.Contains(screen(), "paste-517") {
		t.Fatal("paste submitted prematurely")
	}
	input("\r")
	waitFor("paste-517")
	ready := filepath.Join(root, id, "owner", id, "integration", "ready")
	previous, err := os.ReadFile(ready)
	if err != nil {
		t.Fatal(err)
	}
	input("\x03")
	until := time.Now().Add(5 * time.Second)
	for {
		now, readErr := os.ReadFile(ready)
		if readErr == nil && len(now) > 0 && string(now) != string(previous) {
			break
		}
		if time.Now().After(until) {
			t.Fatal("shell did not return to its prompt after interrupt")
		}
		time.Sleep(10 * time.Millisecond)
	}
	input("printf 'interrupt-%d\\n' 518\r")
	waitFor("interrupt-518")
	q.Action = "terminal-resize"
	q.Argument = "100x28"
	_, err = call("phone")
	if err != nil {
		t.Fatal(err)
	}
	q.Action = "terminal-stop"
	_, err = call("phone")
	if err != nil {
		t.Fatal(err)
	}
	q.Action = "terminal-screen"
	for time.Now().Before(deadline) {
		v, err := call("desktop")
		if err == nil && v.Detail == "Ended" {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal(os.ErrDeadlineExceeded)
}

func TestChatTerminalIsolation(t *testing.T) {
	root := t.TempDir()
	project, _ := domain.NewID(time.Now(), nil)
	chat, _ := domain.NewID(time.Now(), nil)
	other, _ := domain.NewID(time.Now(), nil)
	id, _ := domain.NewID(time.Now(), nil)
	writeScreen := func(dir, contents string) {
		t.Helper()
		err := os.MkdirAll(dir, 0700)
		if err != nil {
			t.Fatal(err)
		}
		err = os.WriteFile(filepath.Join(dir, "screen"), []byte(contents), 0600)
		if err != nil {
			t.Fatal(err)
		}
	}
	base := filepath.Join(root, project, "owner")
	writeScreen(filepath.Join(base, id), "legacy")
	writeScreen(filepath.Join(base, "chats", chat, id), "conversation")
	h := Host{}
	defer h.Close()
	call := func(action, thread string) (domain.WorkspaceView, error) {
		q := domain.WorkspaceRequest{ProjectID: project, ID: id, Action: action, Thread: thread}
		return h.Do(context.Background(), root, "", "owner", "desktop", q, func() bool {
			return true
		})
	}
	for _, tc := range []struct{ action, thread, want string }{
		{"terminal-screen", "", "legacy"}, {"chat-terminal-screen", chat, "conversation"},
	} {
		v, err := call(tc.action, tc.thread)
		if err != nil || v.Report != tc.want {
			t.Fatalf("%s: %q, %v", tc.action, v.Report, err)
		}
	}
	for _, thread := range []string{other, "", "../" + chat} {
		_, err := call("chat-terminal-screen", thread)
		if err == nil {
			t.Fatal("read screen outside chat")
		}
	}
	v, err := call("chat-terminal-list", chat)
	if err != nil || len(v.Choices) != 1 || v.Choices[0].ID != id {
		t.Fatal(v, err)
	}
	v, err = call("chat-terminal-list", other)
	if err != nil || len(v.Choices) != 0 {
		t.Fatal(v, err)
	}
}

func TestApprovedChatCommand(t *testing.T) {
	if prerequisite() != "" {
		t.Skip(prerequisite())
	}
	probe := exec.Command("/usr/bin/bwrap", "--unshare-all", "--unshare-user", "--disable-userns", "--ro-bind", "/", "/", "/bin/true")
	if probe.Run() != nil {
		t.Skip("host disallows isolated user namespaces")
	}
	root, project := t.TempDir(), t.TempDir()
	h := Host{}
	defer h.Close()
	thread, _ := domain.NewID(time.Now(), nil)
	job, _ := domain.NewID(time.Now(), nil)
	q := domain.WorkspaceRequest{ProjectID: thread, Thread: thread, ID: job, Deadline: time.Now().Add(time.Minute), Approved: true, RelatedRun: thread}
	command := "printf 'verified terminal result\\n'; (exit 7)"
	call := func(action, arg string) (domain.WorkspaceView, error) {
		q.Action = "chat-terminal-" + action
		q.Argument = arg
		return h.Do(context.Background(), root, project, "user", "device", q, func() bool {
			return true
		})
	}
	v, err := call("permissions", "")
	if err != nil || v.Detail != "read-only" {
		t.Fatal(v, err)
	}
	q.ID = thread
	_, err = call("start", "")
	if err != nil {
		t.Fatal(err)
	}
	ready := filepath.Join(root, thread, "user", "chats", thread, thread, "integration", "ready")
	waitPrompt := func(before string) {
		t.Helper()
		end := time.Now().Add(5 * time.Second)
		for time.Now().Before(end) {
			data, _ := os.ReadFile(ready)
			if len(data) > 0 && string(data) != before {
				return
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("shell did not reach its next prompt")
	}
	waitPrompt("")
	first, _ := os.ReadFile(ready)
	_, err = call("input", "cd /tmp && CHAT_MARKER=shared-shell\r")
	if err != nil {
		t.Fatal(err)
	}
	waitPrompt(string(first))
	command = "printf 'verified terminal result %s %s\\n' \"$PWD\" \"$CHAT_MARKER\"; (exit 7)"
	q.ID = job
	_, err = call("shared-command", command)
	if err == nil {
		t.Fatal("read-only accepted a command")
	}
	_, err = call("permission-set", "always-ask")
	if err != nil {
		t.Fatal(err)
	}
	q.Approved = false
	_, err = call("shared-command", command)
	if err == nil {
		t.Fatal("accepted missing approval")
	}
	q.Approved = true
	_, err = call("shared-command", command)
	if err != nil {
		t.Fatal(err)
	}
	_, err = call("shared-command", "echo changed")
	if err == nil {
		t.Fatal("accepted changed command for same invocation")
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		v, err = call("result", command)
		if err != nil {
			t.Fatal(err)
		}
		if v.Detail == "Exited 7" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if v.Detail != "Exited 7" || !strings.Contains(v.Report, "verified terminal result /tmp shared-shell") {
		t.Fatal(v)
	}
	v, err = call("shared-command", command)
	if err != nil || v.Detail != "Exited 7" {
		t.Fatal("did not return the existing receipt", v, err)
	}
	_, err = call("permission-set", "read-only")
	if err != nil {
		t.Fatal(err)
	}
	_, err = call("shared-command", command)
	if err == nil {
		t.Fatal("accepted revoked permission")
	}
	q.Approved = false
	q.ID, _ = domain.NewID(time.Now(), nil)
	_, err = call("shared-command", command)
	if err == nil {
		t.Fatal("read-only accepted automatic dispatch")
	}
	_, err = call("permission-set", "yolo")
	if err != nil {
		t.Fatal(err)
	}
	_, err = call("shared-command", command)
	if err != nil {
		t.Fatal("yolo failed to start", err)
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		v, err = call("result", command)
		if err != nil {
			t.Fatal(err)
		}
		if v.Detail == "Exited 7" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if v.Detail != "Exited 7" || !strings.Contains(v.Report, "verified terminal result /tmp shared-shell") {
		t.Fatal(v)
	}
	_, err = call("permission-set", "always-ask")
	if err != nil {
		t.Fatal(err)
	}
	_, err = call("shared-command", command)
	if err == nil {
		t.Fatal("accepted stale automatic dispatch after switching to Always Ask")
	}

	// End the selected shell, then exercise recovery through the same host API as the HUD.
	q.ID = thread
	_, err = call("stop", "")
	if err != nil {
		t.Fatal(err)
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		v, err = call("list", "")
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Choices) == 1 && v.Choices[0].State == "Ended" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	q.ID, _ = domain.NewID(time.Now(), nil)
	_, err = call("open", "")
	if err == nil {
		t.Fatal("opened a shell without approval")
	}
	q.Approved = true
	v, err = call("open", "")
	if err != nil || v.Detail != "Running" || !strings.Contains(v.ComparedBase, "Isolated") {
		t.Fatal("agent recovery failed", v, err)
	}
	v, err = call("open", "")
	if err != nil || v.Detail != "Running" {
		t.Fatal("repeated recovery did not find its own shell", v, err)
	}
	v, err = call("permissions", "")
	if err != nil || v.Text != q.ID {
		t.Fatal("replacement shell was not selected", v, err)
	}
	q.RelatedRun = q.ID
	ready = filepath.Join(root, thread, "user", "chats", thread, q.ID, "integration", "ready")
	waitPrompt("")
	q.ID, _ = domain.NewID(time.Now(), nil)
	_, err = call("open", "")
	if err == nil {
		t.Fatal("replaced a running shell")
	}
	_, err = call("shared-command", "pwd")
	if err != nil {
		t.Fatal("command on recovered shell failed", err)
	}
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); {
		v, err = call("result", "pwd")
		if err != nil || v.Detail == "Exited 0" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if err != nil || v.Detail != "Exited 0" || !strings.Contains(v.Report, "/project") {
		t.Fatal("missing recovered shell result", v, err)
	}
	q.ID = thread
	v, err = call("observe", "")
	if err != nil || v.Detail != "Ended" || !strings.Contains(v.Report, "verified terminal result") {
		t.Fatal("lost original screen", v, err)
	}

}
