// Start an attached Linux HUD without initializing a local node.
// A missing or incompatible owner never falls back to embedded startup.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/gui"
	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/config"
)

func attach(args []string, show func(context.Context, gui.RuntimeInfo) error) int {
	personal := len(args) > 0 && args[0] == "--personal"
	if personal {
		args = args[1:]
	}
	if len(args) != 0 && (len(args) != 2 || args[0] != "--runtime-dir" || args[1] == "") {
		fmt.Fprintln(os.Stderr, "usage: apparat attach [--personal] [--runtime-dir PATH]")
		return 2
	}
	cfg, err := config.Load(config.Options{Args: args, DefaultMode: config.ModeGUI, BinaryName: "apparat"})
	if err != nil {
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	attempt, cancel := context.WithTimeout(ctx, 3*time.Second)
	client, err := localclient.Attach(attempt, cfg.RootDir)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Cannot authenticate the local desktop service. Check apparatd desktop-status for this installation and retry.")
		return 1
	}
	wd, _ := os.Getwd()
	executable, _ := os.Executable()
	info := gui.RuntimeInfo{Queries: client, WorkingDir: wd, BinaryPath: executable}
	if personal {
		fmt.Fprintln(os.Stderr, "Connecting to the local Apparat daemon…")
		session, e := client.Unlock(ctx)
		if e != nil {
			fmt.Fprintln(os.Stderr, "Personal session unavailable. Verify the desktop session and local key access.")
			return 1
		}
		ctx = session.Context()
		enroll := session.Enrollment(stop)
		if enroll != nil {
			info.Queries = enroll
			info.PairPersonal = enroll.PairPersonal
			_ = show(ctx, info)
			if enroll.Paired() {
				return 75
			}
			fmt.Fprintln(os.Stderr, "Pairing incomplete. Reopen the personal display to resume setup.")
			return 1
		}
		info.Queries = session
		info.RuntimePath = cfg.RootDir
		info.EditName = session.EditName
		info.CheckWorker = session.CheckWorker
		info.PairPersonal = session.PairPersonal
		info.ClaimHost = session.ClaimHost
	}
	err = show(ctx, info)
	if err != nil && ctx.Err() == nil {
		fmt.Fprintln(os.Stderr, "Desktop display failed. The node remains independent.")
		return 1
	}
	return 0
}

// A stale or inaccessible locator must fail closed instead of opening a second owner.
func desktopOwner(root string) bool {
	_, err := os.Lstat(filepath.Join(root, "client-v1.json"))
	return !os.IsNotExist(err)
}
