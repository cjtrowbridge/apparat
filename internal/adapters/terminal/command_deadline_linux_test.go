//go:build linux && !android

// Cross a real command deadline in the isolated PTY. An expired wait does
// not mean that the command exited, and a restart must not launch it again.
package terminal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestCommandDeadlineRecovery(t *testing.T) {
	if prerequisite() != "" {
		t.Skip(prerequisite())
	}
	probe := exec.Command("/usr/bin/bwrap", "--unshare-all", "--unshare-user", "--disable-userns", "--ro-bind", "/", "/", "/bin/true")
	if probe.Run() != nil {
		t.Skip("isolated namespaces unavailable")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	root, project := t.TempDir(), t.TempDir()
	newID := func() string {
		id, err := domain.NewID(time.Now(), nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	thread, job := newID(), newID()
	h := new(Host)
	defer func() {
		h.Close()
	}()
	request := func(action, id, arg string, deadline time.Time) (domain.WorkspaceView, error) {
		q := domain.WorkspaceRequest{Action: "chat-terminal-" + action, Thread: thread, ProjectID: thread, ID: id, RelatedRun: thread, Argument: arg, Deadline: deadline, Approved: true}
		return h.Do(ctx, root, project, "user", "device", q, func() bool {
			return true
		})
	}
	call := func(action, id, arg string, deadline time.Time) domain.WorkspaceView {
		t.Helper()
		v, err := request(action, id, arg, deadline)
		if err != nil {
			t.Fatal(action, err)
		}
		return v
	}
	until := func(label string, ok func() bool) {
		t.Helper()
		for !ok() {
			select {
			case <-ctx.Done():
				t.Fatal(label)
			case <-time.After(10 * time.Millisecond):
			}
		}
	}
	var zero time.Time
	call("start", thread, "", zero)
	ready := filepath.Join(root, thread, "user", "chats", thread, thread, "integration", "ready")
	until("shell prompt unavailable", func() bool {
		data, _ := os.ReadFile(ready)
		return len(data) > 0
	})
	call("permission-set", thread, "always-ask", zero)
	const command = `printf 'entered-%s\n' once && read -t 10 answer`
	deadline := time.Now().Add(time.Second)
	call("shared-command", job, command, deadline)
	call("shared-command", job, command, deadline)
	until("no entry marker", func() bool {
		return strings.Contains(call("screen", thread, "", zero).Report, "entered-once")
	})
	if !time.Now().Before(deadline) {
		t.Fatal("command did not start within its deadline")
	}
	time.Sleep(time.Until(deadline) + 20*time.Millisecond)
	result := call("result", job, command, zero)
	if !strings.Contains(result.Detail, "timed out") || strings.Count(result.Report, "entered-once") != 1 {
		t.Fatal("expected one running command after wait expired")
	}
	if call("result", job, command, deadline).Detail != "Running" {
		t.Fatal("expired wait ended the process")
	}
	call("stop", thread, "", zero)
	const ended = "Shell ended before command completion"
	until("missing stop receipt", func() bool {
		return call("result", job, command, zero).Detail == ended
	})
	h.Close()
	h = new(Host)
	recovered := call("result", job, command, zero)
	if recovered.Detail != ended || strings.Count(recovered.Report, "entered-once") != 1 || !recovered.TerminalDeadline.Equal(deadline) {
		t.Fatal("reopened host lost original receipt")
	}
	_, err := request("shared-command", job, command, time.Now().Add(time.Minute))
	if err == nil || call("start", thread, "", zero).Detail != "Ended" {
		t.Fatal("replayed request could restart the original shell")
	}
}
