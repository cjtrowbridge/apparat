//go:build linux && !android

// Exercise bounded history and a full-screen program inside the owner PTY.
// Use only synthetic data and an isolated read-only checkout.
package terminal

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestTerminalHistoryBoundaries(t *testing.T) {
	for _, size := range []int{4095, chunkSize - 1, chunkSize*2 - 2} {
		dir := t.TempDir()
		b := scrollback{dir: dir}
		prefix := strings.Repeat("x", size)
		suffix := "界🔔é\t\n" + strings.Repeat("z", 4093)
		raw := prefix + suffix
		for _, part := range []string{raw[:size+1], raw[size+1:]} {
			_, err := b.Write([]byte(part))
			if err != nil {
				t.Fatal(err)
			}
		}
		cursor, all := "", ""
		previous := int64(len(raw))
		for {
			view, err := history(dir, cursor)
			if err != nil || len(view.Report) > 4096 {
				t.Fatal("page error or size", size, len(view.Report), err)
			}
			all = view.Report + all
			cursor = view.Cursor
			if cursor == "" {
				break
			}
			n, err := strconv.ParseInt(cursor, 10, 64)
			if err != nil || n <= 0 || n >= previous {
				t.Fatal("cursor failed to advance")
			}
			previous = n
		}
		if all != raw {
			t.Fatal("history changed Unicode text", size)
		}
	}
}

func TestTerminalHistoryLimits(t *testing.T) {
	b := scrollback{dir: t.TempDir()}
	_, err := b.Write([]byte("start\x00\x03\rend\n" + strings.Repeat("\x80", 5000)))
	if err != nil {
		t.Fatal(err)
	}
	_, next, err := readOutput(b.dir, "")
	if err != nil || next == "" {
		t.Fatal("malformed bytes blocked history")
	}
	first, cursor, err := readOutput(b.dir, next)
	if err != nil || cursor != "" || !strings.HasPrefix(first, "startend\n") {
		t.Fatal("control filtering or cursor failure")
	}
	for _, bad := range []string{"-1", "invalid", strconv.FormatInt(b.offset+1, 10)} {
		_, _, err = readOutput(b.dir, bad)
		if err == nil {
			t.Fatal("accepted invalid history position")
		}
	}
}

func TestTerminalFullScreen(t *testing.T) {
	if prerequisite() != "" {
		t.Skip(prerequisite())
	}
	if exec.Command("/usr/bin/bwrap", "--unshare-all", "--unshare-user", "--disable-userns", "--ro-bind", "/", "/", "/bin/true").Run() != nil {
		t.Skip("host disallows isolated user namespaces")
	}
	editor, err := filepath.EvalSymlinks("/usr/bin/vi")
	if err != nil || !strings.HasPrefix(editor, "/usr/bin/vim") || strings.ContainsAny(editor, "'\r\n") {
		t.Skip("requires Vim under /usr/bin")
	}
	root, checkout := t.TempDir(), t.TempDir()
	file := filepath.Join(checkout, "lines.txt")
	data := "first-marker\n" + strings.Repeat("middle\n", 60) + "final-marker\n"
	err = os.WriteFile(file, []byte(data), 0600)
	if err != nil {
		t.Fatal(err)
	}
	id, err := domain.NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	host := new(Host)
	defer func() {
		host.Close()
	}()
	call := func(device, action, arg string) domain.WorkspaceView {
		t.Helper()
		q := domain.WorkspaceRequest{ProjectID: id, ID: id, Action: "terminal-" + action, Argument: arg}
		view, e := host.Do(t.Context(), root, checkout, "owner", device, q, func() bool {
			return true
		})
		if e != nil {
			t.Fatal(action, e)
		}
		return view
	}
	wait := func(marker string) {
		t.Helper()
		until := time.Now().Add(6 * time.Second)
		for time.Now().Before(until) {
			if strings.Contains(call("viewer", "screen", "").Report, marker) {
				return
			}
			time.Sleep(30 * time.Millisecond)
		}
		t.Fatal("missing full-screen marker", marker)
	}
	call("desktop", "start", "")
	call("desktop", "input", "'"+editor+"' -u NONE -i NONE -n -R lines.txt && printf 'restored-%d\\n' 87\r")
	wait("first-marker")
	call("viewer", "take", "")
	call("viewer", "resize", "90x20")
	call("viewer", "input", "G")
	wait("final-marker")
	call("viewer", "input", ":q!\r")
	wait("restored-87")
	call("viewer", "stop", "")
	host.Close()
	host = new(Host)
	saved := call("other", "screen", "")
	if saved.Detail != "Ended" || !strings.Contains(saved.Report, "restored-87") {
		t.Fatal("missing final checkpoint")
	}
	if !strings.Contains(call("other", "history", "").Report, "restored-87") {
		t.Fatal("lost retained shell output")
	}
	kept, err := os.ReadFile(file)
	if err != nil || string(kept) != data {
		t.Fatal("checkout changed")
	}
}

func TestTerminalPasteHistory(t *testing.T) {
	for split := 1; split < len(pasteOn); split++ {
		b := scrollback{dir: t.TempDir()}
		prefix := strings.Repeat("a", chunkSize-split)
		suffix := strings.Repeat("b", 4096-len(pasteOff)+split)
		data := "literal [?2004h" + pasteOn
		_, err := b.Write([]byte(prefix + pasteOff + suffix + data))
		if err != nil {
			t.Fatal(err)
		}
		cursor := strconv.Itoa(len(prefix) + len(pasteOff) + len(suffix))
		page, next, err := readOutput(b.dir, cursor)
		if err != nil || page != suffix || next != strconv.Itoa(len(prefix)+len(pasteOff)) {
			t.Fatal("split prompt", split, err)
		}
		older, _, err := readOutput(b.dir, next)
		if err != nil || older != strings.Repeat("a", 4096-len(pasteOff)) {
			t.Fatal("older page", split, err)
		}
		last, _, err := readOutput(b.dir, "")
		if err != nil || !strings.HasSuffix(last, "literal [?2004h") {
			t.Fatal("literal changed", split, err)
		}
	}
}
