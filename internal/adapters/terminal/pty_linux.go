//go:build linux && !android

// Starts the interactive shell inside a private Linux namespace with a read-only checkout.
// Host home directories, service credentials and network interfaces are outside the namespace.
package terminal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/creack/pty"
)

type sandboxProbe struct {
	sync.Mutex
	file   os.FileInfo
	reason string
}

var installedSandbox sandboxProbe

func prerequisite() string {
	for _, path := range []string{"/usr/bin/prlimit", "/usr/bin/systemd-run", "/usr/bin/bash"} {
		_, err := exec.LookPath(path)
		if err != nil {
			return "Linux Project terminals require Bash, prlimit and a user systemd session."
		}
	}
	return installedSandbox.check("/usr/bin/bwrap")
}

// Share one help check across terminal listings. A package replacement must
// invalidate the result even if the owner service hasn't restarted.
func (p *sandboxProbe) check(path string) string {
	p.Lock()
	defer p.Unlock()
	file, err := os.Stat(path)
	if err != nil || !file.Mode().IsRegular() || file.Mode().Perm()&0111 == 0 {
		return "Install Bubblewrap on the Linux Project host to start an isolated terminal."
	}
	if p.file != nil && os.SameFile(file, p.file) && file.ModTime().Equal(p.file.ModTime()) && file.Mode() == p.file.Mode() && file.Size() == p.file.Size() {
		return p.reason
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, path, "--help")
	cmd.Env = []string{"LC_ALL=C"}
	help, err := cmd.Output()
	if err != nil {
		return "Could not check Bubblewrap on the Linux Project host. Check its installation and retry."
	}
	p.file = file
	p.reason = ""
	flags := strings.Fields(string(help))
	for _, flag := range []string{"--disable-userns", "--size", "--clearenv"} {
		if !slices.Contains(flags, flag) {
			p.reason = "Update Bubblewrap on the Linux Project host. Isolated terminals require " + flag + "."
			break
		}
	}
	return p.reason
}

func start(location, dir string, personal bool) (*os.File, *exec.Cmd, error) {
	control := filepath.Join(dir, "integration")
	if personal {
		cmd := exec.Command("/bin/bash", "--noprofile", "--rcfile", filepath.Join(control, "bashrc"), "-i")
		cmd.Dir = location
		f, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 24, Cols: 80})
		return f, cmd, err
	}
	args := []string{"--user", "--scope", "--quiet", "--property=TasksMax=64", "--property=MemoryMax=512M", "--", "/usr/bin/prlimit", "--as=536870912", "--nofile=128", "--fsize=16777216", "--", "/usr/bin/bwrap", "--die-with-parent", "--unshare-all", "--unshare-user", "--disable-userns", "--ro-bind", "/usr", "/usr", "--symlink", "usr/bin", "/bin", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib64", "/lib64", "--proc", "/proc", "--dev", "/dev", "--size", "16777216", "--tmpfs", "/tmp", "--ro-bind", location, "/project", "--chdir", "/project", "--clearenv", "--setenv", "HOME", "/tmp", "--setenv", "TERM", "xterm", "--setenv", "PATH", "/usr/bin:/bin", "--ro-bind", control, "/run/apparat", "--bind", filepath.Join(control, "ready"), "/run/apparat/ready", "--bind", filepath.Join(control, "status"), "/run/apparat/status", "--", "/bin/bash", "--noprofile", "--rcfile", "/run/apparat/bashrc", "-i"}
	cmd := exec.Command("/usr/bin/systemd-run", args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "XDG_RUNTIME_DIR=" + os.Getenv("XDG_RUNTIME_DIR"), "DBUS_SESSION_BUS_ADDRESS=" + os.Getenv("DBUS_SESSION_BUS_ADDRESS")}
	f, err := pty.StartWithSize(cmd, &pty.Winsize{Rows: 24, Cols: 80})
	return f, cmd, err
}
func setSize(f *os.File, cols, rows int) error {
	return pty.Setsize(f, &pty.Winsize{Rows: uint16(rows), Cols: uint16(cols)})
}
