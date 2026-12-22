// Compare this process's listening TCP descriptors during terminal startup
// and transcript listing, without inspecting any other user's connections.
package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func chatListeners(t *testing.T) map[uint64]bool {
	t.Helper()
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	listeners := map[uint64]bool{}
	for _, entry := range entries {
		fd, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}
		accepts, err := unix.GetsockoptInt(fd, unix.SOL_SOCKET, unix.SO_ACCEPTCONN)
		if err != nil || accepts == 0 {
			continue
		}
		var state unix.Stat_t
		if unix.Fstat(fd, &state) == nil {
			listeners[state.Ino] = true
		}
	}
	return listeners
}

type chatOutputCheck struct {
	t      *testing.T
	before map[uint64]bool
	seen   bool
}

func (c *chatOutputCheck) Write(b []byte) (int, error) {
	c.seen = true
	for id := range chatListeners(c.t) {
		if !c.before[id] {
			c.t.Error("terminal chat opened an inbound socket")
		}
	}
	return len(b), nil
}

func TestTerminalClientOnly(t *testing.T) {
	repo := t.TempDir()
	err := exec.Command("git", "init", repo).Run()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("APPARAT_RUNTIME_DIR", t.TempDir())
	provider := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"OK"}}]}`))
	}))
	defer provider.Close()
	t.Setenv("APPARAT_CHAT_ENDPOINT", provider.URL)
	t.Setenv("APPARAT_CHAT_MODEL", "test-model")
	for _, args := range [][]string{{"--repo", repo}, {"--repo", repo, "--list"}} {
		check := &chatOutputCheck{t: t, before: chatListeners(t)}
		err = terminalChat(args, strings.NewReader("Hello\n/quit\n"), check)
		if err != nil || !check.seen {
			t.Fatal("terminal did not display the session", err)
		}
	}
}
