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

func TestProjectSandboxAvailability(t *testing.T) {
	help, err := exec.Command("/usr/bin/bwrap", "--help").Output()
	if err != nil {
		t.Skip("Bubblewrap help unavailable")
	}
	if strings.Contains(string(help), "--disable-userns") && strings.Contains(string(help), "--size ") && strings.Contains(string(help), "--clearenv") {
		for _, dep := range []string{"/usr/bin/bash", "/usr/bin/systemd-run", "/usr/bin/prlimit"} {
			_, err = exec.LookPath(dep)
			if err != nil {
				t.Skip("missing terminal dependencies")
			}
		}
		reason := prerequisite()
		if reason != "" {
			t.Fatal(reason)
		}
		return
	}
	h := Host{}
	defer h.Close()
	root, checkout := t.TempDir(), t.TempDir()
	id, _ := domain.NewID(time.Now(), nil)
	for _, prefix := range []string{"", "chat-"} {
		q := domain.WorkspaceRequest{ProjectID: id, ID: id, Thread: id, Action: prefix + "terminal-list"}
		alive := func() bool {
			return true
		}
		list, err := h.Do(t.Context(), root, checkout, "owner", "device", q, alive)
		if err != nil || !strings.Contains(list.Report, "Bubblewrap") {
			t.Fatal("isolated terminal offered without required Bubblewrap support")
		}
		q.Action = prefix + "terminal-start"
		_, err = h.Do(t.Context(), root, checkout, "owner", "device", q, alive)
		if err == nil || err.Error() != list.Report {
			t.Fatal("start and list disagree about missing isolation")
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatal("unavailable sandbox left a terminal behind")
	}
}

func TestSandboxProbeReplacement(t *testing.T) {
	var probe sandboxProbe
	dir := t.TempDir()
	path := filepath.Join(dir, "bwrap")
	if probe.check(path) == "" {
		t.Fatal("missing tool accepted")
	}
	replace := func(flags string) {
		t.Helper()
		next := filepath.Join(dir, "next")
		err := os.WriteFile(next, []byte("#!/bin/sh\n[ \"$1\" = --help ] || exit 1\necho '"+flags+"'\n"), 0700)
		if err != nil {
			t.Fatal(err)
		}
		err = os.Rename(next, path)
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, missing := range []string{"--disable-userns", "--size", "--clearenv"} {
		all := "--disable-userns --size BYTES --clearenv"
		replace(strings.Replace(all, missing, missing+"-other", 1))
		if !strings.Contains(probe.check(path), missing) {
			t.Fatal("missing feature not reported", missing)
		}
		replace(all)
		for attempt := range 2 {
			if probe.check(path) != "" {
				t.Fatal("installed replacement not recognized", attempt)
			}
		}
	}
}
