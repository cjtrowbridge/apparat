// Exercise the real GUI composition path with an independent daemon process.
// No installed app, active credentials or network grants are used here.
package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/gui"
	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/app"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func requireOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestDisplayOwner(t *testing.T) {
	root := os.Getenv("APPARAT_DISPLAY_FIXTURE")
	if root == "" {
		t.Skip("child fixture only")
	}
	cfg, err := config.Load(config.Options{Args: []string{"--runtime-dir", root, "--desktop-service"}, DefaultMode: config.ModeHeadless, BinaryName: "apparatd"})
	requireOK(t, err)
	node, err := app.NewRuntimeWithConfig(cfg)
	requireOK(t, err)
	requireOK(t, node.Initialize(t.Context()))
	defer func() {
		_ = node.Close()
	}()
	server, err := localclient.Publish(t.Context(), root, node)
	requireOK(t, err)
	defer server.Close()
	var b [1]byte
	_, err = os.Stdin.Read(b[:])
	requireOK(t, err)
}

func TestAttachIndependentOwner(t *testing.T) {
	root, err := os.MkdirTemp("", "app-ui-")
	requireOK(t, err)
	defer func() {
		_ = os.RemoveAll(root)
	}()
	args := []string{"--runtime-dir", root}
	die := func(context.Context, gui.RuntimeInfo) error {
		t.Fatal("unexpected display")
		return nil
	}
	if desktopOwner(root) || attach(args, die) != 1 || attach([]string{"--restore-backup", "anything"}, die) != 2 {
		t.Fatal("unsafe launch")
	}
	entries, err := os.ReadDir(root)
	requireOK(t, err)
	if len(entries) != 0 {
		t.Fatal("GUI touched node root without an owner")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestDisplayOwner$")
	child.Env = append(os.Environ(), "APPARAT_DISPLAY_FIXTURE="+root)
	child.Stderr = os.Stderr
	input, err := child.StdinPipe()
	requireOK(t, err)
	requireOK(t, child.Start())
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	for {
		_, err = os.Stat(filepath.Join(root, "client-v1.json"))
		if err == nil {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatal("owner not ready")
		case <-time.After(25 * time.Millisecond):
		}
	}
	if !desktopOwner(root) {
		t.Fatal("default launch missed active owner")
	}
	var clients []*localclient.Display
	for range 2 {
		code := attach(args, func(ctx context.Context, info gui.RuntimeInfo) error {
			client := info.Queries.(*localclient.Display)
			clients = append(clients, client)
			if info.RuntimePath != "" || info.ClaimHost != nil {
				t.Fatal("unscoped GUI authority")
			}
			updates := gui.WatchServices(ctx, client)
			select {
			case view := <-updates:
				if view.Desktop == "" || view.State == "query-error" {
					t.Fatal(view.Desktop, view.State)
				}
			case <-time.After(2 * time.Second):
				t.Fatal("missing projection")
			}
			_, e := client.Preferences(ctx)
			requireOK(t, e)
			_, e = client.WindowState(ctx)
			return e
		})
		if code != 0 {
			t.Fatal("attach failed")
		}
	}
	p := domain.DefaultPreferences()
	p.Font = 18
	requireOK(t, clients[0].SavePreferences(ctx, p))
	p.Font = 16
	err = clients[1].SavePreferences(ctx, p)
	if !errors.Is(err, domain.ErrWindowConflict) {
		t.Fatal("stale preference write", err)
	}
	p, err = clients[1].Preferences(ctx)
	requireOK(t, err)
	if p.Font != 18 {
		t.Fatal("lost edit")
	}
	p.DownloadTitleModel = true
	err = clients[1].SavePreferences(ctx, p)
	if !errors.Is(err, domain.ErrWindowInvalid) {
		t.Fatal("display grant enabled downloads", err)
	}
	w := domain.WindowState{Width: 810, Height: 610}
	requireOK(t, clients[1].SaveWindowState(ctx, w))
	err = clients[0].SaveWindowState(ctx, w)
	if !errors.Is(err, domain.ErrWindowConflict) {
		t.Fatal("stale placement write", err)
	}
	_, err = input.Write([]byte{1})
	requireOK(t, err)
	requireOK(t, child.Wait())
	_, err = clients[0].List(ctx)
	if err == nil || attach(args, die) != 1 {
		t.Fatal("lost owner was replaced")
	}
}
