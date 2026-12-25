//go:build gui

// Exercise per-worker model controls with matching names and cached reports.
// Independent reader and administrator projections must follow current access.
package gui

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func selectMatrix(t *testing.T, g *Game, kind string) {
	t.Helper()
	for i, s := range g.presentedTab(g.shell.Snapshot().ActiveTab()).Sections {
		if s.ActionID == kind {
			g.selectSection(hud.TabCluster, i)
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			return
		}
	}
	t.Fatalf("missing %s", kind)
}

func TestMatrixIdentity(t *testing.T) {
	for _, width := range []int{390, 1500} {
		g := inventoryGame(t, width, 844)
		g.runtimeInfo.Queries = &matrixSetupFixture{projectionSource: &projectionSource{}}
		d := g.serviceProjection.Devices[0]
		d.Fingerprint = "01234567a"
		d.Host = "shared"
		d.Inference = &domain.InferenceStatus{Installer: true, InstallerTags: []string{"qwen3.5:4b", "laya:latest"}}
		other := d
		other.Fingerprint = "01234567b"
		g.serviceProjection.Devices = []domain.ClusterDevice{d, other}
		for _, kind := range inferenceKinds {
			selectMatrix(t, g, kind.id)
			pane := widget.NewContainer()
			g.modelMatrix(pane, domain.ClusterRoute{Pool: kind.id})
			labels := collectTextLabels(pane)
			paths := map[string]string{}
			for _, a := range g.actionCatalog() {
				if a.Address.Kind == "model-confirm" {
					paths[a.Address.Owner] = a.Path
				}
			}
			if kind.id != "text-generation" && kind.id != "decision-generation" {
				if len(paths) != 0 || !slices.Contains(labels, "No supported models reported.") {
					t.Errorf("unexpected setup or missing empty state for %s", kind.id)
				}
				continue
			}
			for _, worker := range g.serviceProjection.Devices {
				if !strings.Contains(paths[worker.Fingerprint], worker.Fingerprint) {
					t.Errorf("%s %d ambiguous action %q", kind.id, width, paths[worker.Fingerprint])
				}
				if width == 1500 && strings.Count(strings.Join(labels, "|"), worker.Fingerprint) != 3 {
					t.Errorf("%s missing distinct header in host and rate tables", kind.id)
				}
			}
			if width == 390 && len(g.cluster.tables.panes) < 3 {
				t.Fatal("missing scrollable tables")
			}
		}
		g.Close()
	}
}

func TestMatrixAccessLoss(t *testing.T) {
	const kind = "text-generation"
	const tag = "qwen3.5:4b"
	g := inventoryGame(t, 390, 844)
	defer g.Close()
	g.runtimeInfo.Queries = &matrixSetupFixture{projectionSource: &projectionSource{}}
	d := g.serviceProjection.Devices[0]
	d.Cluster = "cluster"
	setup := domain.ModelSetup{ID: "attempt", Phase: "Copying", Completed: 3, Total: 4}
	rate := 27.0
	d.Inventory.Models = []domain.InventoryModel{{Name: "private", Text: true, Digest: "digest"}}
	d.Inference = &domain.InferenceStatus{Setups: map[string]domain.ModelSetup{tag: setup}, Offers: map[string]int64{tag: 12}, Benchmarks: []domain.WorkerBenchmark{{Model: "private", ModelSpeed: domain.ModelSpeed{Prefill: &rate, Eval: &rate}}}}
	reader := d
	reader.Admin = false
	label, opt := g.matrixChoice(reader, tag, kind)
	if label != "Copying 75%" || opt.Run != nil || matrixRate(reader, "private", kind, 1) != "27.0" {
		t.Fatal("authorized reader lost progress or gained controls")
	}
	target := d
	target.Fingerprint = "target"
	target.Inference = &domain.InferenceStatus{Installer: true, PeerInstall: true, InstallerTags: []string{tag}}
	g.serviceProjection.Devices = []domain.ClusterDevice{d, target}
	_, copyOpt := g.matrixChoice(target, tag, kind)
	_, cancel := g.matrixChoice(d, tag, kind)
	if copyOpt.Label != "Copy" || cancel.Label != "Cancel setup" {
		t.Fatal("missing positive control")
	}
	key := modelActionKey{d.Cluster, d.Fingerprint, tag}
	for _, state := range []string{"denied", "incompatible", "paused"} {
		stale := d
		stale.AccessDenied = state == "denied"
		stale.Incompatible = state == "incompatible"
		stale.Paused = state == "paused"
		g.serviceProjection.Devices = []domain.ClusterDevice{stale, target}
		label, action, ref := modelCell(stale, tag, kind)
		if action != "" || strings.Contains(label, "75%") || ref.Digest != "" || slices.Contains(matrixTags([]domain.ClusterDevice{stale}, kind), "private") || matrixRate(stale, "private", kind, 1) != "—" || matrixRate(stale, "private", kind, 2) != "—" {
			t.Errorf("%s retained report or action", state)
		}
		src, _ := g.modelSource(target, tag)
		if src.Fingerprint != "" {
			t.Errorf("%s offered as a source", state)
		}
		done := make(chan error, 1)
		g.cluster.orders = map[modelActionKey]*modelAction{key: {previous: setup, done: done}}
		g.pollModelActions()
		done <- domain.ErrSetupBusy
		if len(g.cluster.orders) != 0 {
			t.Errorf("%s retained pending order", state)
		}
		g.serviceProjection.Devices[0] = d
		g.pollModelActions()
		_, opt := g.matrixChoice(d, tag, kind)
		if opt.Label != "Cancel setup" {
			t.Fatal("readmission failed")
		}
	}
}

// The latest projection may still contain data from a previous observation.
// Never turn those values into active performance or installation evidence.
func TestCachedModelReports(t *testing.T) {
	const kind = "text-generation"
	const model = "fixture-125b-q4_K_M"
	const retired = "fixture-256k-old"
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		g.runtimeInfo.Queries = &matrixSetupFixture{projectionSource: &projectionSource{}}
		d := g.serviceProjection.Devices[0]
		d.Inventory.Models = []domain.InventoryModel{{Name: model, Text: true, Digest: "current"}}
		prefill := 27.0
		d.Inference = &domain.InferenceStatus{Installer: true, Benchmarks: []domain.WorkerBenchmark{
			{Model: retired, ModelSpeed: domain.ModelSpeed{Prefill: &prefill}},
			{Model: model, ModelSpeed: domain.ModelSpeed{Prefill: &prefill}},
		}}
		check := func(state string, row domain.ClusterDevice, active bool) {
			t.Helper()
			g.serviceProjection.Devices = []domain.ClusterDevice{row}
			p := g.serviceProjection
			names := p.deviceNames()
			perf := workerPerformanceCard(p, time.Now(), names)
			cards := textBenchmarkCards(p, names)
			have := strings.Contains(fmt.Sprint(perf.Cells), model)
			tags := matrixTags(p.Devices, kind)
			if slices.Contains(tags, retired) || strings.Contains(fmt.Sprint(perf.Cells, cards), retired) {
				t.Errorf("%s promoted retired history", state)
			}
			if have != active || (len(cards) != 0) != active || (matrixRate(row, model, kind, 1) == "27.0") != active || slices.Contains(tags, model) != active || matrixRate(row, model, kind, 2) != "—" {
				t.Errorf("%s inconsistent performance, worker=%t cards=%d prefill=%s tags=%t", state, have, len(cards), matrixRate(row, model, kind, 1), slices.Contains(tags, model))
			}
			selectMatrix(t, g, kind)
			renderNavigation(g)
		}
		check("fresh", d, true)
		old := d
		cached := *d.Inventory
		cached.Observed -= 121
		cached.Models = []domain.InventoryModel{{Name: retired, Text: true}}
		old.Inventory = &cached
		check("expired alias", old, false)
		for _, state := range []string{"denied", "incompatible", "paused", "retrying", "expired", "problem", "no-version"} {
			stale := d
			v := *d.Inventory
			stale.Inventory = &v
			stale.AccessDenied = state == "denied"
			stale.Incompatible = state == "incompatible"
			stale.Paused = state == "paused"
			v.Retrying = state == "retrying"
			if state == "expired" {
				v.Observed -= 121
			}
			if state == "no-version" {
				v.Version = ""
			}
			if state == "problem" {
				v.Problem = "changed"
			}
			check(state, stale, false)
		}
		check("restored", d, true)
		g.Close()
	}
}

func TestMatrixSetupRetry(t *testing.T) {
	const tag = "laya:latest"
	const pool = "decision-generation"
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		src := &matrixSetupFixture{projectionSource: &projectionSource{}}
		g.runtimeInfo.Queries = src
		d := g.serviceProjection.Devices[0]
		d.Cluster = "fixture"
		d.Inference = &domain.InferenceStatus{Installer: true, PeerInstall: true, InstallerTags: []string{tag}, Setups: map[string]domain.ModelSetup{}}
		g.serviceProjection.Devices = []domain.ClusterDevice{d}
		submit := func(label string) string {
			t.Helper()
			_, choice := g.matrixChoice(d, tag, pool)
			if choice.Run == nil || choice.Label != label || choice.Run(t.Context(), "") != nil {
				t.Fatal("unavailable", label)
			}
			return src.command.ID
		}
		id := submit("Download")
		if id == "" || submit("Download") != id {
			t.Error("download has no stable attempt identity")
		}
		source := d
		source.Fingerprint = "source"
		source.Inference = &domain.InferenceStatus{Offers: map[string]int64{tag: 100}}
		g.serviceProjection.Devices = append(g.serviceProjection.Devices, source)
		copyID := submit("Copy")
		if copyID == "" || copyID == id || submit("Copy") != copyID {
			t.Error("copy did not bind source")
		}
		d.Inference.Setups[tag] = domain.ModelSetup{ID: "previous", Phase: "Cancelled"}
		if submit("Copy") == copyID {
			t.Error("new attempt inherited old identity")
		}
		g.Close()
	}
}

func TestDisconnectedTransferOutcome(t *testing.T) {
	const tag = "laya:latest"
	const pool = "decision-generation"
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		g.runtimeInfo.Queries = &matrixSetupFixture{projectionSource: &projectionSource{}}
		d := g.serviceProjection.Devices[0]
		d.Inference = &domain.InferenceStatus{Installer: true, Setups: map[string]domain.ModelSetup{}}
		g.serviceProjection.Devices = []domain.ClusterDevice{d}
		for _, phase := range []string{"Interrupted", "Cancelled", "Ready"} {
			d.Inference.Setups[tag] = domain.ModelSetup{ID: "attempt", Phase: phase, Revision: 10, Completed: 32, Total: 100}
			for _, offline := range []bool{true, false} {
				d.Inference.OfflineSince = 0
				d.Inventory.Retrying = !offline
				if offline {
					d.Inference.OfflineSince = 1
				}
				want := "Last seen · " + phase + " 32%"
				if phase == "Ready" {
					want = "Unknown"
				}
				label, choice := g.matrixChoice(d, tag, pool)
				if label != want || choice.Run != nil {
					t.Error(width, phase, offline, label)
				}
				selectMatrix(t, g, pool)
				denied := d
				denied.AccessDenied = true
				label, choice = g.matrixChoice(denied, tag, pool)
				if label != "Unavailable" || choice.Run != nil {
					t.Fatal("denied transfer visible")
				}
			}
		}
		g.Close()
	}
}
