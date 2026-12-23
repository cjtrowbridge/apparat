//go:build gui

// Checks pull cancellation, modal state and model matrix eligibility.
// Render with the normal HUD test harness on narrow and wide viewports.
package gui

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
)

func TestRefreshGesture(t *testing.T) {
	for _, mode := range []string{"conversation", "terminal-session", "file", "editor", "output", "commit", "result"} {
		if workspaceRead(&workspacePanel{mode: mode}) != "" {
			t.Fatal(mode)
		}
	}
	p := pullGesture{scope: "projects"}
	p.move(0, 80, true)
	if p.distance < pullThreshold {
		t.Fatal("not armed")
	}
	for _, m := range []struct {
		x, y   int
		single bool
	}{{0, 42, true}, {88, 100, true}, {0, 100, false}} {
		a := p
		a.move(m.x, m.y, m.single)
		if a.scope != "" {
			t.Fatal("did not cancel")
		}
	}
}
func TestClusterModelMatrix(t *testing.T) {
	for _, width := range []int{400, 1500} {
		g := inventoryGame(t, width, 800)
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == "decision-generation" {
				g.selectSection(hud.TabCluster, i)
			}
		}
		renderNavigation(g)
		if g.clusterTop() != nil || width == 400 && len(g.cluster.tables.panes) != 3 {
			t.Fatalf("expected three tables on parent, got %d scrolling tables", len(g.cluster.tables.panes))
		}
		g.selectNetworks("")
		g.rebuildUI(g.shell.Snapshot())
		if g.actions.networks == nil || g.actions.mode != "networks" || g.actions.panelTitle != networkTitle {
			t.Fatal("missing network page")
		}
		g.backActionScreen()
	}
	tag := "laya:latest"
	d := domain.ClusterDevice{Admin: true, Inventory: &domain.WorkerInventory{Observed: time.Now().Unix(), Version: "1", Port: 1}, Inference: &domain.InferenceStatus{Installer: true}}
	_, action, _ := modelCell(d, tag, "decision-generation")
	if action != "Download" {
		t.Fatal(action)
	}
	d.Inventory.Models = []domain.InventoryModel{{Name: tag, Decision: true, Digest: "abc"}}
	label, action, _ := modelCell(d, tag, "decision-generation")
	if label != "Installed" || action != "" {
		t.Fatal("decision metadata alone cannot prove runner support", label, action)
	}
	d.Inference.Setups = map[string]domain.ModelSetup{tag: {Phase: "Ready", Digest: "abc", Version: "1", Port: 1}}
	label, _, _ = modelCell(d, tag, "decision-generation")
	if !strings.Contains(label, "Ready") {
		t.Fatal(label)
	}
	d.Inventory.Models[0].Digest = "changed"
	label, _, _ = modelCell(d, tag, "decision-generation")
	if strings.Contains(label, "Ready") {
		t.Fatal("stale digest")
	}
}

func TestMatrixClearance(t *testing.T) {
	for _, place := range []string{"top", "bottom"} {
		g := inventoryGame(t, 400, 800)
		g.prefs.Placement = place
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == "decision-generation" {
				g.selectSection(hud.TabCluster, i)
			}
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		pane := g.detailScroll.pane
		if pane == nil || len(g.cluster.tables.panes) != 3 {
			t.Fatal("missing matrix")
		}
		pane.ScrollTop = 1
		renderNavigation(g)
		_, y := g.pttCenter()
		bottom := 0
		for _, table := range g.cluster.tables.panes {
			bottom = max(bottom, table.ViewRect().Max.Y)
		}
		if bottom <= pane.ViewRect().Min.Y || bottom > y-pttRadius {
			t.Fatalf("%s last table edge %d, PTT starts %d, viewport %v", place, bottom, y-pttRadius, pane.ViewRect())
		}
	}
}

type matrixSetupFixture struct {
	failure error
	calls   int
	*projectionSource
	host    string
	command domain.InferenceCommand
}

func (s *matrixSetupFixture) ModelOperation(_ context.Context, host string, q domain.InferenceCommand) error {
	s.host = host
	s.command = q
	s.calls++
	return s.failure
}

func TestRecommendedMatrix(t *testing.T) {
	const decision = "decision-generation"
	const text = "text-generation"
	const clef = "hf.co/ggml-org/Clef-2-GGUF:Q4_K_M"
	wantText := []string{"qwen4:35b-a3b-q4_K_M", "qwen3.8:27b", "qwen3.5:4b"}
	wantDecision := []string{"laya:latest", "clef:latest", "nemotron-3.5-decision:latest", clef}
	if !slices.Equal(matrixTags(nil, text), wantText) || !slices.Equal(matrixTags(nil, decision), wantDecision) || len(matrixTags(nil, "image-generation")) != 0 {
		t.Fatal("unexpected recommendations for an empty cluster")
	}
	d := domain.ClusterDevice{Admin: true, Fingerprint: "worker", Host: "fixture", Inventory: &domain.WorkerInventory{Version: "1", Observed: time.Now().Unix()}, Inference: &domain.InferenceStatus{Installer: true}}
	label, action, _ := modelCell(d, clef, decision)
	if label != "Update worker" || action != "" {
		t.Fatal("older worker cannot install Clef-2", label, action)
	}
	d.Inference.InstallerTags = append(slices.Clone(wantText), wantDecision...)
	for kind, tags := range map[string][]string{text: wantText, decision: wantDecision} {
		for _, tag := range tags {
			_, action, ref := modelCell(d, tag, kind)
			if action != "Download" || ref.Name != tag || ref.Worker != d.Fingerprint {
				t.Fatal(kind, tag, action, ref)
			}
		}
	}
	for _, width := range []int{400, 1500} {
		g := inventoryGame(t, width, 800)
		src := &matrixSetupFixture{projectionSource: &projectionSource{}}
		g.runtimeInfo.Queries = src
		g.serviceProjection.Devices = []domain.ClusterDevice{d}
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == decision || section.ActionID == text {
				g.selectSection(hud.TabCluster, i)
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
			}
		}
		_, opt := g.matrixChoice(d, clef, decision)
		if opt.Label != "Download" || opt.Run == nil || !strings.Contains(opt.Confirm, "Clef-2-Q4_K_M.gguf") || src.host != "" {
			t.Fatal("expected confirmation before download")
		}
		err := opt.Run(t.Context(), "")
		if err != nil || src.host != d.Fingerprint || src.command.Model.Name != clef || src.command.Pool != decision || src.command.Operation != "install-model" {
			t.Fatal("wrong worker setup", err, src.command)
		}
	}
	d.Inference.PeerInstall = true
	peer := d
	peer.Fingerprint = "source"
	peer.Inference = &domain.InferenceStatus{Offers: map[string]int64{clef: 100}}
	g := inventoryGame(t, 400, 800)
	src := &matrixSetupFixture{projectionSource: &projectionSource{}}
	g.runtimeInfo.Queries = src
	g.serviceProjection.Devices = []domain.ClusterDevice{d, peer}
	peer.Inference.Offers = nil
	peer.Inference.CheckingPackages = []string{clef}
	pending, wait := g.matrixChoice(d, clef, decision)
	if wait.Run != nil || !strings.Contains(pending, "Checking source") {
		t.Fatal("registry offered while indexing", pending)
	}
	peer.Inference.Offers = map[string]int64{clef: 100}
	_, copyOption := g.matrixChoice(d, clef, decision)
	if copyOption.Label != "Copy" || copyOption.Run(t.Context(), "") != nil || src.command.Source != "source" {
		t.Fatal("missing peer request")
	}
	d.Inference.Setups = map[string]domain.ModelSetup{clef: {Source: "source", Phase: "Copying", Completed: 42, Total: 100, ID: "attempt"}}
	label, cancel := g.matrixChoice(d, clef, decision)
	if label != "Copying 42%" || cancel.Label != "Cancel setup" || cancel.Run(t.Context(), "") != nil || src.command.ID != "attempt" || src.command.Operation != "cancel-model" {
		t.Fatal("missing cancellable progress")
	}
	peer.Inference.OfflineSince = 1
	d.Inference.Setups[clef] = domain.ModelSetup{Source: "source", Phase: "Interrupted"}
	_, retry := g.matrixChoice(d, clef, decision)
	if retry.Run != nil {
		t.Fatal("peer loss enabled a registry retry")
	}
	d.Inference.Setups = nil
	d.Inventory.Models = []domain.InventoryModel{{Name: "other", Text: true}, {Name: wantText[1], Text: true}, {Name: strings.ToLower(clef), Text: true}}
	workers := []domain.ClusterDevice{d, d}
	if !slices.Equal(matrixTags(workers, text), append(wantText, "other")) || !slices.Equal(matrixTags(workers, decision), wantDecision) {
		t.Fatal("duplicate rows or wrong kind")
	}
	label, action, _ = modelCell(d, clef, decision)
	if label != "Incompatible" || action != "" {
		t.Fatal("missing decision capability", label, action)
	}
	d.Inventory.Models[2].Decision = true
	d.Inference.Setups = map[string]domain.ModelSetup{clef: {Phase: "Ready", Digest: "abc"}}
	d.Inventory.Models[2].Digest = "abc"
	label, action, _ = modelCell(d, clef, decision)
	if label != "✓ Ready" || action != "" {
		t.Fatal(label, action)
	}
	d.Inventory.Retrying = true
	_, action, _ = modelCell(d, wantText[0], text)
	if action != "" {
		t.Fatal("stale inventory cannot offer a download")
	}
}

func TestModelActionInline(t *testing.T) {
	const tag = "qwen3.5:4b"
	const pool = "text-generation"
	for _, width := range []int{400, 1500} {
		g := inventoryGame(t, width, 800)
		src := &matrixSetupFixture{projectionSource: &projectionSource{}, failure: domain.ErrSetupBusy}
		g.runtimeInfo.Queries = src
		inv := domain.WorkerInventory{Version: "1", Observed: time.Now().Unix()}
		d := domain.ClusterDevice{Admin: true, Fingerprint: "target", Inventory: &inv, Inference: &domain.InferenceStatus{Installer: true, PeerInstall: true, VersionedCopies: true}}
		other := inv
		other.Models = []domain.InventoryModel{{Name: tag, Text: true}}
		peer := domain.ClusterDevice{Fingerprint: "source", Inventory: &other, Inference: &domain.InferenceStatus{}}
		g.serviceProjection.Devices = []domain.ClusterDevice{d, peer}
		label, opt := g.matrixChoice(d, tag, pool)
		if opt.Run != nil || !strings.Contains(label, "Source unavailable") {
			t.Fatal("unsafe fallback", label)
		}
		peer.Inference.Offers = map[string]int64{tag: 100}
		peer.Inference.OfferVersions = map[string]string{tag: "version"}
		_, opt = g.matrixChoice(d, tag, pool)
		if opt.Label != "Copy" {
			t.Fatal(opt.Label)
		}
		peer.Inference.OfferVersions[tag] = "changed"
		g.activateModel(d, tag, pool, opt)
		if len(g.cluster.orders) != 0 {
			t.Fatal("stale activation")
		}
		peer.Inference.OfferVersions[tag] = "version"
		key := modelActionKey{d.Cluster, d.Fingerprint, tag}
		run := func(action domain.ClusterOption, want string) {
			t.Helper()
			g.activateModel(d, tag, pool, action)
			g.activateModel(d, tag, pool, action)
			text, pending := g.matrixChoice(d, tag, pool)
			if text != want || pending.Run != nil || g.clusterTop() != nil {
				t.Fatal("unexpected navigation or action", text)
			}
			limit := time.Now().Add(2 * time.Second)
			for g.cluster.orders[key] != nil && g.cluster.orders[key].done != nil {
				if time.Now().After(limit) {
					t.Fatal("request stalled")
				}
				time.Sleep(time.Millisecond)
				g.pollModelActions()
			}
		}
		run(opt, "Starting copy…")
		label, retry := g.matrixChoice(d, tag, pool)
		if label != domain.ErrSetupBusy.Error() || retry.Label != "Copy" || src.calls != 1 || src.command.Variant != "version" {
			t.Fatal(label, src.calls, src.command)
		}
		src.failure = nil
		run(retry, "Starting copy…")
		d.Inference.Setups = map[string]domain.ModelSetup{tag: {ID: "job", Phase: "Copying", Completed: 34, Total: 100}}
		g.pollModelActions()
		label, cancel := g.matrixChoice(d, tag, pool)
		if label != "Copying 34%" || cancel.Label != "Cancel setup" {
			t.Fatal(label)
		}
		_, busy := g.matrixChoice(d, "qwen3.8:27b", pool)
		if busy.Run != nil {
			t.Fatal("busy worker accepts setup")
		}
		run(cancel, "Cancelling…")
		if src.command.ID != "job" || src.command.Operation != "cancel-model" || src.calls != 3 {
			t.Fatal(src.command)
		}
		d.Inference.Setups[tag] = domain.ModelSetup{ID: "job", Phase: "Cancelled"}
		g.pollModelActions()
		if len(g.cluster.orders) != 0 {
			t.Fatal("pending survived cancellation")
		}
	}
}

func TestModelActionRetryReceipt(t *testing.T) {
	const tag = "qwen3.5:4b"
	const pool = "text-generation"
	g := inventoryGame(t, 420, 800)
	g.runtimeInfo.Queries = &matrixSetupFixture{projectionSource: &projectionSource{}}
	failed := domain.ModelSetup{Source: "peer", Manifest: "pinned", Phase: "Runner check failed", Digest: "original"}
	d := domain.ClusterDevice{Admin: true, Fingerprint: "target", Inventory: &domain.WorkerInventory{Version: "1", Observed: time.Now().Unix(), Models: []domain.InventoryModel{{Name: tag, Text: true, Digest: "original"}}}, Inference: &domain.InferenceStatus{Installer: true, PeerInstall: true, VersionedCopies: true, RepairTextCopy: true, Setups: map[string]domain.ModelSetup{tag: failed}}}
	peer := domain.ClusterDevice{Fingerprint: "peer", Inventory: &domain.WorkerInventory{Version: "1", Observed: time.Now().Unix()}, Inference: &domain.InferenceStatus{Offers: map[string]int64{tag: 200}, OfferVersions: map[string]string{tag: "pinned"}, VersionedCopies: true}}
	g.serviceProjection.Devices = []domain.ClusterDevice{d, peer}
	check := func(want string) {
		_, opt := g.matrixChoice(d, tag, pool)
		if opt.Label != want {
			t.Fatal(want, opt.Label)
		}
	}
	check("Copy")
	failed.Phase = "Import failed"
	d.Inference.Setups[tag] = failed
	check("Copy")
	d.Inventory.Models[0].Digest = "changed"
	check("")
	d.Inventory.Models[0].Digest = "original"
	peer.Inference.OfferVersions[tag] = "changed"
	check("")
	peer.Inference.OfferVersions[tag] = "pinned"
	failed.Phase = "Ready"
	d.Inference.Setups[tag] = failed
	check("")
}

// Replay the two independent observers from TestMeshModelRetry in both layouts.
// A stale cancel control must never target the new download after reconnection.
func TestModelProgressRecovery(t *testing.T) {
	const tag = "laya:latest"
	const pool = "decision-generation"
	for _, width := range []int{390, 1500} {
		g := inventoryGame(t, width, 800)
		src := &matrixSetupFixture{projectionSource: &projectionSource{}}
		g.runtimeInfo.Queries = src
		d := g.serviceProjection.Devices[0]
		d.Inference = &domain.InferenceStatus{Installer: true}
		g.serviceProjection.Devices = []domain.ClusterDevice{d}
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == pool {
				g.selectSection(hud.TabCluster, i)
			}
		}
		show := func(id, phase string, offline int64, want, button string) domain.ClusterOption {
			t.Helper()
			d.Inference.OfflineSince = offline
			d.Inference.Setups = map[string]domain.ModelSetup{tag: {ID: id, Phase: phase, Completed: 32, Total: 100}}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			label, action := g.matrixChoice(d, tag, pool)
			if label != want || action.Label != button || (action.Run != nil) != (button != "") {
				t.Fatal(width, phase, label, action.Label)
			}
			return action
		}
		cancelID := func() string {
			var target string
			g.matrixActions(func(kind, owner, id, name, path string, open func()) {
				if kind == "model-cancel" && owner == d.Fingerprint {
					target = id
				}
			})
			return target
		}
		old := show("first", "Downloading", 0, "Downloading 32%", "Cancel setup")
		firstID := cancelID()
		show("first", "Downloading", 1, "Last seen · Downloading 32%", "")
		retry := show("first", "Interrupted", 0, "Interrupted", "Download")
		if !g.currentDownload(retry) {
			t.Fatal("current registry confirmation rejected")
		}
		show("second", "Downloading", 0, "Downloading 32%", "Cancel setup")
		if firstID == "" || cancelID() == "" || firstID == cancelID() || g.currentDownload(retry) {
			t.Fatal("old action address or cost confirmation survived retry")
		}
		g.activateModel(d, tag, pool, old)
		if len(g.cluster.orders) != 0 {
			t.Fatal("stale cancel reached new attempt", width)
		}
		key := modelActionKey{d.Cluster, d.Fingerprint, tag}
		op := &modelAction{previous: d.Inference.Setups[tag], done: make(chan error, 1)}
		g.cluster.orders = map[modelActionKey]*modelAction{key: op}
		show("second", "Downloading", 1, "Last seen · Downloading 32%", "")
		show("second", "Downloading", 0, "Cancelling…", "")
		g.serviceProjection.Devices[0].Admin = false
		g.pollModelActions()
		if len(g.cluster.orders) != 0 || cancelID() != "" {
			t.Fatal("withdrawn pending action", width)
		}
		g.serviceProjection.Devices[0] = d
		show("second", "Cancelled", 0, "Cancelled", "Download")
		g.Close()
	}
}
