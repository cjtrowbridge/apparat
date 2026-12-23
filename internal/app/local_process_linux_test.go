// Launch a real second process to prove exclusive ownership and recovery.
// The child exits between committing a display edit and sending its reply.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/platform"
)

type exitAfterCommit struct{ *Runtime }

func (s exitAfterCommit) ChangeWindow(ctx context.Context, edit domain.WindowEdit) (domain.WindowSnapshot, error) {
	snapshot, err := s.Runtime.ChangeWindow(ctx, edit)
	if err == nil {
		os.Exit(47)
	}
	return snapshot, err
}

func childRuntime(t *testing.T, root string) *Runtime {
	t.Helper()
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd", Args: []string{"--runtime-dir", root, "--smoke-test"}})
	mustInference(t, err)
	node, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	mustInference(t, node.Initialize(t.Context()))
	t.Cleanup(func() {
		_ = node.Close()
	})
	return node
}

func TestLocalProcessChild(t *testing.T) {
	if os.Getenv("APPARAT_FIXTURE_CHILD") != "display-owner" {
		t.Skip("subprocess only")
	}
	var e localclient.Endpoint
	mustInference(t, json.NewDecoder(os.Stdin).Decode(&e))
	node := childRuntime(t, filepath.Dir(e.Path))
	server, err := localclient.Listen(t.Context(), e, exitAfterCommit{node})
	mustInference(t, err)
	defer server.Close()
	ready := os.NewFile(3, "ready")
	_, err = ready.Write([]byte{1})
	mustInference(t, err)
	_ = ready.Close()
	select {
	case <-time.After(20 * time.Second):
		t.Fatal("missing edit")
	case <-t.Context().Done():
	}
}

func TestLocalProcessCrash(t *testing.T) {
	_, e := windowFixture(t)
	root := filepath.Dir(e.Path)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	rd, wr, err := os.Pipe()
	mustInference(t, err)
	defer func() {
		_ = rd.Close()
	}()
	mustInference(t, rd.SetReadDeadline(time.Now().Add(10*time.Second)))
	child := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestLocalProcessChild$")
	child.Env = append(os.Environ(), "APPARAT_FIXTURE_CHILD=display-owner")
	payload, err := json.Marshal(e)
	mustInference(t, err)
	child.Stdin = bytes.NewReader(payload)
	child.ExtraFiles = []*os.File{wr}
	child.Stderr = os.Stderr
	mustInference(t, child.Start())
	_ = wr.Close()
	defer func() {
		if child.ProcessState == nil {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	var ready [1]byte
	_, err = io.ReadFull(rd, ready[:])
	mustInference(t, err)
	lock, err := platform.Acquire(root, "apparat", "gui")
	var busy *platform.ContentionError
	if lock != nil || !errors.As(err, &busy) {
		t.Fatal("second owner admitted", err)
	}
	previous, err := e.ReadWindow(ctx)
	mustInference(t, err)
	edit := domain.WindowEdit{ID: strings.Repeat("1", 32), Base: previous.Revision, State: domain.WindowState{Width: 810, Height: 600}}
	_, err = e.ChangeWindow(ctx, edit)
	if err == nil {
		t.Fatal("received a reply from a crashed process")
	}
	err = child.Wait()
	if err == nil || child.ProcessState.ExitCode() != 47 {
		t.Fatal("unexpected subprocess result", err)
	}
	recovered := childRuntime(t, root)
	// Use a new socket generation. Never unlink an unverified stale endpoint.
	e.Path = filepath.Join(root, "next.sock")
	server, err := localclient.Listen(ctx, e, recovered)
	mustInference(t, err)
	defer server.Close()
	read, err := e.ReadWindow(ctx)
	mustInference(t, err)
	if read.Revision != 1 || read.State != edit.State {
		t.Fatal("commit lost", read)
	}
	replay, err := e.ChangeWindow(ctx, edit)
	mustInference(t, err)
	if replay != read {
		t.Fatal("replay changed the snapshot")
	}
}

func TestDesktopServiceDiscovery(t *testing.T) {
	root, err := os.MkdirTemp("", "app-")
	mustInference(t, err)
	defer func() {
		_ = os.RemoveAll(root)
	}()
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd", Args: []string{"--runtime-dir", root, "--desktop-service"}})
	mustInference(t, err)
	node, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	defer func() {
		_ = node.Close()
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	mustInference(t, node.Initialize(ctx))
	server, err := localclient.Publish(ctx, root, node)
	mustInference(t, err)
	defer server.Close()
	client, err := localclient.Discover(root)
	mustInference(t, err)
	for {
		status, statusErr := client.Status(ctx)
		mustInference(t, statusErr)
		if status.Transit == "initializing" {
			time.Sleep(time.Millisecond)
			continue
		}
		if status.DeviceKey != "missing" || status.Transit != "setup_required" || status.PersonalUnlocked {
			t.Fatal(status)
		}
		break
	}
	mustInference(t, os.Chmod(filepath.Join(root, "client-v1.json"), 0644))
	_, err = localclient.Discover(root)
	if !errors.Is(err, localclient.ErrPeer) {
		t.Fatal("accepted readable capability", err)
	}
	server.Close()
	_, err = localclient.Discover(root)
	if !errors.Is(err, localclient.ErrUnavailable) {
		t.Fatal("failed to withdraw endpoint", err)
	}
	restarted, err := localclient.Publish(ctx, root, node)
	mustInference(t, err)
	defer restarted.Close()
	fresh, err := localclient.Discover(root)
	mustInference(t, err)
	client.Path = fresh.Path
	_, err = client.Status(ctx)
	if !errors.Is(err, localclient.ErrPeer) {
		t.Fatal("accepted old capability", err)
	}
}

type fixtureConsent struct {
	*Runtime
	approved atomic.Bool
}

func (f *fixtureConsent) BeginDesktopSession(ctx context.Context, pid int) (string, func(), error) {
	return f.beginDesktopSession(ctx, pid, func(input string) string {
		var packet struct{ Op string }
		_ = json.Unmarshal([]byte(input), &packet)
		if packet.Op == "choose" && f.approved.Load() {
			return `"Allow this client"`
		}
		return "null"
	})
}

func (f *fixtureConsent) WatchDirectory(ctx context.Context, id, dir, terminal string, update func(*domain.WorkspaceView)) error {
	if id == "worker-test/a" && dir == "dir" && terminal == "term" {
		update(nil)
		update(&domain.WorkspaceView{Report: strings.Repeat("x", 65536)})
		update(&domain.WorkspaceView{AccessRevoked: true})
	}
	<-ctx.Done()
	return ctx.Err()
}

func (f *fixtureConsent) WatchChatPreview(ctx context.Context, user, job string, update func(domain.PreviewFrame)) error {
	if user != f.DirectoryOwner() || job != "01ARZ3NDEKTSV4RRFFQ69G5FAV" {
		return errors.New("invalid preview")
	}
	update(domain.PreviewFrame{Text: "one"})
	update(domain.PreviewFrame{Text: "two", Done: true})
	return nil
}

func (f *fixtureConsent) PlanningDesktopView(_ context.Context, owner, id string) (domain.PlanningView, error) {
	if owner != f.DirectoryOwner() || id != "selected" {
		return domain.PlanningView{}, domain.ErrUnavailable
	}
	return domain.PlanningView{Headers: []domain.ChatHeader{{ID: "another-device"}}}, nil
}

func TestPersonalSessionBoundary(t *testing.T) {
	root, err := os.MkdirTemp("", "app-person-")
	mustInference(t, err)
	defer func() {
		_ = os.RemoveAll(root)
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd", Args: []string{"--runtime-dir", root, "--desktop-service"}})
	mustInference(t, err)
	n, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	mustInference(t, n.Initialize(ctx))
	defer func() {
		_ = n.Close()
	}()
	mustInference(t, n.Keys.Install(nil, "", "plain", "", "", true))
	mustInference(t, n.Personal.Create("Fixture", []byte("test only")))
	f := &fixtureConsent{Runtime: n}
	server, err := localclient.Publish(ctx, root, f)
	mustInference(t, err)
	defer server.Close()
	client, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	_, err = client.Unlock(ctx)
	if err == nil {
		t.Fatal("unapproved personal session")
	}
	n.openNetworks.Store(true)
	f.approved.Store(true)
	first, stop := context.WithCancel(ctx)
	defer stop()
	one, err := client.Unlock(first)
	mustInference(t, err)
	second, closeSecond := context.WithCancel(ctx)
	defer closeSecond()
	endpoint, err := localclient.Discover(root)
	mustInference(t, err)
	if endpoint.PrepareUpgrade(ctx) == nil {
		t.Fatal("accepted update with a live personal lease")
	}
	two, err := client.Unlock(second)
	mustInference(t, err)
	if !one.TakeNetworkSetupRequest() || one.TakeNetworkSetupRequest() || two.TakeNetworkSetupRequest() {
		t.Fatal("setup was not scoped to first approved client")
	}
	var text string
	receive := func(v domain.PreviewFrame) {
		text += v.Text
	}
	err = one.WatchChatPreview(ctx, "another", "01ARZ3NDEKTSV4RRFFQ69G5FAV", receive)
	if err == nil {
		t.Fatal("wrong preview owner")
	}
	mustInference(t, one.WatchChatPreview(ctx, one.DirectoryOwner(), "01ARZ3NDEKTSV4RRFFQ69G5FAV", receive))
	if text != "onetwo" {
		t.Fatal("preview order")
	}
	wide, ok := any(one).(interface {
		PlanningDesktopView(context.Context, string, string) (domain.PlanningView, error)
	})
	if !ok {
		t.Fatal("attached desktop cannot refresh history with a selected chat")
	}
	_, err = wide.PlanningDesktopView(ctx, "another", "selected")
	if !errors.Is(err, localclient.ErrPeer) {
		t.Fatal("wrong history owner")
	}
	view, err := wide.PlanningDesktopView(ctx, one.DirectoryOwner(), "selected")
	mustInference(t, err)
	if len(view.Headers) != 1 || view.Headers[0].ID != "another-device" {
		t.Fatal("attached client dropped remote history")
	}
	_, err = one.SpeechModel(ctx)
	mustInference(t, err)
	watch, done := context.WithTimeout(ctx, 3*time.Second)
	defer done()
	updates := 0
	err = one.WatchDirectory(watch, "worker-test/a", "dir", "term", func(v *domain.WorkspaceView) {
		updates++
		if updates == 1 && v != nil {
			t.Fatal("missing invalidation")
		}
		if updates == 2 && (v == nil || len(v.Report) != 65536) {
			t.Fatal("missing screen")
		}
		if updates == 3 && (v == nil || !v.AccessRevoked) {
			t.Fatal("missing withdrawal")
		}
	})
	if updates != 3 || !errors.Is(err, localclient.ErrUnavailable) || watch.Err() != nil {
		t.Fatal("watch failed", updates, err)
	}
	if one.DirectoryOwner() == "" || one.DirectoryOwner() != n.DirectoryOwner() {
		t.Fatal("wrong personal identity")
	}
	_, err = one.WorkerDirectory(ctx)
	mustInference(t, err)
	if one.ScreenName() != "Fixture" {
		t.Fatal("missing profile")
	}
	rows, _, err := one.ProjectCatalog(ctx)
	mustInference(t, err)
	if len(rows) != 0 {
		t.Fatal("unexpected projects")
	}
	stop()
	_, _, err = one.ProjectCatalog(ctx)
	if err == nil {
		t.Fatal("disconnected lease reused")
	}
	_, _, err = two.ProjectCatalog(ctx)
	mustInference(t, err)
	closeSecond()
	for n.DirectoryOwner() != "" && ctx.Err() == nil {
		time.Sleep(time.Millisecond)
	}
	if n.DirectoryOwner() != "" || n.Keys.State() != "unlocked" {
		t.Fatal("last personal client should lock only personal identity")
	}
}

func TestManagedWorkerAttachment(t *testing.T) {
	root, err := os.MkdirTemp("", "managed-")
	mustInference(t, err)
	defer func() {
		_ = os.RemoveAll(root)
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd", Args: []string{"--runtime-dir", root, "--managed-worker"}})
	mustInference(t, err)
	cfg.WorkerService = cfg.WorkerEligible()
	node, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	err = node.Initialize(ctx)
	if err == nil || node.Keys.State() != "missing" {
		t.Fatal("managed service silently enrolled a worker")
	}
	seed := cfg
	seed.ManagedWorker = false
	seed.WorkerService = false
	seed.SmokeTest = true
	old, err := NewRuntimeWithConfig(seed)
	mustInference(t, err)
	mustInference(t, old.Initialize(ctx))
	mustInference(t, old.Keys.Install(nil, "", "plain", "", "", true))
	public := old.Keys.Public()
	mustInference(t, old.Close())
	mustInference(t, node.Initialize(ctx))
	defer func() {
		mustInference(t, node.Close())
	}()
	if node.inference == nil || node.claimServer == nil || !bytes.Equal(public, node.Keys.Public()) || node.DirectoryOwner() != "" {
		t.Fatal("unexpected worker capability or key")
	}
	server, err := localclient.Publish(ctx, root, node)
	mustInference(t, err)
	defer server.Close()
	client, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	status, err := client.LocalStatus(ctx)
	mustInference(t, err)
	if status.DeviceKey != "unlocked" || status.PersonalUnlocked {
		t.Fatal("worker incorrectly assumed personal authority")
	}
	grants, err := node.database.TransitGrants(ctx)
	mustInference(t, err)
	if len(grants) != 0 {
		t.Fatal("grants widened")
	}
}
