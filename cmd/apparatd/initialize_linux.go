// Prepare a fresh unattended worker in a private sibling directory.
// Publish only a complete stopped installation. Never replace an existing root.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"github.com/cjtrowbridge/apparat/internal/platform"
	"golang.org/x/sys/unix"
)

type firstWorker struct {
	OllamaPort                        int
	Format                            int
	Role, Hostname, Owner, Protection string
	Interfaces                        []string
}

func initializeWorker(args []string) int {
	if len(args) != 2 || args[0] != "--runtime-dir" {
		fmt.Fprintln(os.Stderr, "usage: apparatd initialize-worker --runtime-dir NEW_ABSOLUTE_PATH < worker.json")
		return 2
	}
	body, err := io.ReadAll(io.LimitReader(os.Stdin, 16385))
	if err != nil || len(body) > 16384 {
		return 2
	}
	var request firstWorker
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(&request)
	if !json.Valid(body) || err != nil || request.Format != 1 || request.Role != "worker" || request.Protection != "unattended" || request.Interfaces == nil {
		fmt.Fprintln(os.Stderr, "Expected version 1 worker configuration with explicit unattended protection and interface list")
		return 2
	}
	err = prepareWorker(context.Background(), args[1], request)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Worker setup could not finish. Check the destination, hostname, owner and active profiles before retrying.")
		return 1
	}
	return 0
}

func prepareWorker(ctx context.Context, root string, request firstWorker) error {
	parent := filepath.Dir(root)
	actual, err := filepath.EvalSymlinks(parent)
	if err != nil || actual != parent || !filepath.IsAbs(root) || filepath.Clean(root) != root || !domain.ValidDeviceName(request.Hostname) {
		return errors.New("invalid destination or device name")
	}
	_, err = os.Lstat(root)
	if !os.IsNotExist(err) {
		return errors.New("destination is not new")
	}
	pending, err := os.MkdirTemp(parent, ".apparat-new-")
	if err != nil {
		return err
	}
	defer func() {
		_ = os.RemoveAll(pending)
	}()
	cfg, err := config.Load(config.Options{BinaryName: "apparatd", DefaultMode: config.ModeHeadless, Args: []string{"--runtime-dir", pending}})
	if err != nil {
		return err
	}
	err = config.EnsureDirectories(cfg)
	if err != nil {
		return err
	}
	lock, err := platform.Acquire(pending, "apparatd", "first run")
	if err != nil {
		return err
	}
	err = errors.Join(seedWorker(ctx, cfg, request), lock.Close())
	if err != nil {
		return err
	}
	err = unix.Renameat2(unix.AT_FDCWD, pending, unix.AT_FDCWD, root, unix.RENAME_NOREPLACE)
	if err != nil {
		return err
	}
	dir, err := os.Open(parent)
	if err != nil {
		return err
	}
	return errors.Join(dir.Sync(), dir.Close())
}

func seedWorker(ctx context.Context, cfg config.Config, request firstWorker) (result error) {
	keys := identity.NewSession(cfg.IdentityDir)
	defer keys.Lock()
	err := keys.SetHostname(request.Hostname)
	if err != nil {
		return err
	}
	err = keys.Install(nil, "", "plain", "", "", true)
	if err != nil {
		return err
	}
	db, err := persistence.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return err
	}
	defer func() {
		result = errors.Join(result, db.Close())
	}()
	err = db.Migrate(ctx)
	if err != nil {
		return err
	}
	if request.OllamaPort < 0 || request.OllamaPort > 65535 {
		return errors.New("invalid local provider port")
	}
	if request.OllamaPort != 0 {
		err = db.SaveOllamaPort(ctx, request.OllamaPort)
		if err != nil {
			return err
		}
	}
	err = db.ReserveOwner(ctx, identity.Fingerprint(keys.Public()), request.Owner)
	if err != nil {
		return err
	}
	var profiles map[string]bool
	if len(request.Interfaces) > 0 {
		profiles, err = discovery.ActiveProfiles(ctx)
		if err != nil {
			return err
		}
	}
	state, err := db.InterfaceSelection(ctx, profiles, nil)
	if err != nil {
		return err
	}
	state.Selected = slices.Clone(request.Interfaces)
	state.Transit = slices.Clone(request.Interfaces)
	_, err = db.InterfaceSelection(ctx, profiles, &state)
	return err
}
