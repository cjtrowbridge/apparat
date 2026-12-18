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
