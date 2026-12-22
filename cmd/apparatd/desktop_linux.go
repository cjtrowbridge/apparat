// A desktop service owns private local IPC until all client requests drain.
// Status queries attach without opening a database or acquiring a node lock.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/app"
	"github.com/cjtrowbridge/apparat/internal/config"
)

func desktopService(ctx context.Context, node *app.Runtime, root string) int {
	server, err := localclient.Publish(ctx, root, node)
	if err != nil {
		fmt.Fprintln(os.Stderr, "could not publish the private desktop endpoint")
		return 1
	}
	defer server.Close()
	fmt.Fprintln(os.Stderr, "apparatd desktop client endpoint ready")
	select {
	case <-ctx.Done():
	case <-server.Drained():
	}
	return 0
}

func desktopStatus(args []string) int {
	diagnostics := len(os.Args) > 1 && (os.Args[1] == "api-address" || os.Args[1] == "api-token")
	if diagnostics {
		const usage = "apparatd api-address | api-token [--runtime-dir ABSOLUTE_PATH]\nUse the local Linux service account with loopback allowed. Both commands open the listener on demand. api-address prints its JSON address. api-token rotates the five-minute read credential and prints secret JSON. Capture it privately after unlocking the device and any required personal session."
		if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
			_, _ = fmt.Fprintln(os.Stdout, usage)
			return 0
		}
		if len(args) > 0 && (len(args) != 2 || args[0] != "--runtime-dir" || !filepath.IsAbs(args[1])) {
			fmt.Fprintln(os.Stderr, usage)
			return 2
		}
	}

	cfg, err := config.Load(config.Options{Args: args, DefaultMode: config.ModeHeadless, BinaryName: "apparatd"})
	if err != nil || !filepath.IsAbs(cfg.RootDir) {
		fmt.Fprintln(os.Stderr, "use desktop-status [--runtime-dir ABSOLUTE_PATH]")
		return 2
	}
	prepare := len(os.Args) > 1 && os.Args[1] == "prepare-upgrade"
	timeout := 3 * time.Second
	if prepare {
		timeout = 60 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	client, err := localclient.Discover(cfg.RootDir)
	if err == nil {
		if diagnostics {
			report, e := client.Diagnostics(ctx, os.Args[1] == "api-token")
			if e == nil && json.NewEncoder(os.Stdout).Encode(report) == nil {
				return 0
			}
			fmt.Fprintln(os.Stderr, "Local diagnostics unavailable. Check loopback permission, device unlock and any required personal session.")
			return 1
		}
		if prepare {
			if client.PrepareUpgrade(ctx) == nil {
				return 0
			}
			fmt.Fprintln(os.Stderr, "Upgrade deferred. Check attached clients, running work and peer availability.")
			return 1
		}
		report, e := client.Status(ctx)
		if e == nil && json.NewEncoder(os.Stdout).Encode(report) == nil {
			return 0
		}
	}
	fmt.Fprintln(os.Stderr, "private desktop service unavailable")
	return 1
}
