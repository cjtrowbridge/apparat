// Verifies defines configuration values and their defaults.
// Uses package-local contracts and Go standard-library types.
package config

import (
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRuntimeDirPrecedence(t *testing.T) {
	cfg, err := Load(Options{Args: []string{"--runtime-dir", "/cli/app"}, Env: map[string]string{"APPARAT_RUNTIME_DIR": "/env/app"}, DefaultMode: ModeGUI, BinaryName: "apparat"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.RootDir != filepath.Clean("/cli/app") {
		t.Fatalf("root = %q", cfg.RootDir)
	}
}

func TestRuntimeDirUsesEnvironment(t *testing.T) {
	cfg, err := Load(Options{Env: map[string]string{"APPARAT_RUNTIME_DIR": "/env/app"}, DefaultMode: ModeHeadless, BinaryName: "apparatd"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.RootDir != filepath.Clean("/env/app") {
		t.Fatalf("root = %q", cfg.RootDir)
	}
}

func TestDefaultRootAvoidsSourceDirectoryName(t *testing.T) {
	cfg, err := Load(Options{Env: map[string]string{"XDG_DATA_HOME": "/tmp/data"}, DefaultMode: ModeGUI, BinaryName: "apparat"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(cfg.RootDir, filepath.Join("data", "apparat", "node")) {
		t.Fatalf("root = %q", cfg.RootDir)
	}
}

func TestDefaultRootsAreShared(t *testing.T) {
	gui, err := Load(Options{Env: map[string]string{"XDG_DATA_HOME": "/tmp/data"}, DefaultMode: ModeGUI, BinaryName: "apparat"})
	if err != nil {
		t.Fatal(err)
	}
	headless, err := Load(Options{Env: map[string]string{"XDG_DATA_HOME": "/tmp/data"}, DefaultMode: ModeHeadless, BinaryName: "apparatd"})
	if err != nil {
		t.Fatal(err)
	}
	if gui.RootDir != headless.RootDir {
		t.Fatalf("expected shared roots, got = %q", gui.RootDir)
	}
}

func TestWorkerRoleSeparation(t *testing.T) {
	for _, args := range [][]string{{"--doctor"}, {"--services"}, {"--smoke-test"}, {"--backup", "target"}, {"--restore-backup", "source"}, {"--mode", "gui"}, {"--desktop-service"}} {
		cfg, err := Load(Options{DefaultMode: ModeHeadless, BinaryName: "apparatd", Args: args})
		if err == nil && cfg.WorkerEligible() {
			t.Fatal("unexpected worker authority", args)
		}
	}
	cfg := Config{BinaryName: "apparat", Mode: ModeHeadless}
	if cfg.WorkerEligible() {
		t.Fatal("display cannot self-enroll")
	}
}

func TestLinuxUnavailableHome(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux installation paths")
	}
	for _, env := range []map[string]string{{}, {"HOME": "relative"}, {"XDG_DATA_HOME": "relative", "HOME": "/home/user"}} {
		for _, args := range [][]string{nil, {"--desktop-service"}, {"--runtime-dir="}} {
			_, err := Load(Options{Env: env, Args: args, DefaultMode: ModeHeadless, BinaryName: "apparatd"})
			if err == nil {
				t.Fatal("accepted missing or relative default", args)
			}
		}
	}
	for _, tc := range []struct {
		env  map[string]string
		args []string
		want string
	}{
		{map[string]string{"HOME": "/home/user"}, nil, "/home/user/.local/share/apparat/node"},
		{map[string]string{"XDG_DATA_HOME": "/data"}, nil, "/data/apparat/node"},
		{map[string]string{"APPARAT_RUNTIME_DIR": "/worker"}, []string{"--managed-worker"}, "/worker"},
		{map[string]string{}, []string{"--desktop-service", "--runtime-dir", "/node"}, "/node"},
	} {
		cfg, err := Load(Options{Env: tc.env, Args: tc.args, DefaultMode: ModeHeadless, BinaryName: "apparatd"})
		if err != nil || cfg.RootDir != tc.want {
			t.Fatal("unexpected installation root", cfg.RootDir, err)
		}
	}
}
