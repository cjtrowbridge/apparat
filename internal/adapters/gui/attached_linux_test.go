//go:build gui && !android

// Compile the full desktop HUD against the personal session adapter.
// Keep privileged method sets out of the display-only connection.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"image"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/adapters/speech"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

type personalHUD interface {
	ServiceQueries
	desktopSource
	geometryStore
	preferenceStore
	projectStore
	projectPager
	projectProviders
	clusterSource
	requestSource
	networkSource
	diagnosticSource
	setupSource
	modelStore
	planningStore
	workspaceStore
	directoryWatcher
	previewReader
	chatTerminalStore
	sharedDecisionStore
	speech.Selection
	DirectoryOwner() string
	GUIPeers(context.Context) ([]domain.PoolDevice, error)
	LocalClusterDevice() domain.PoolDevice
	LocalInventory() domain.WorkerInventory
	PlanningDesktopView(context.Context, string, string) (domain.PlanningView, error)
	ProjectCatalog(context.Context) ([]domain.Project, domain.CatalogStatus, error)
	ProjectHostname() string
	ScreenName() string
	WorkerDirectory(context.Context) ([]domain.ClusterDevice, error)
	DeviceFingerprint() string
	ChatTerminalDevice() string
	ControlChat(context.Context, domain.ChatAddress, string, string, domain.ThinkingLevel, int) error
	ForkChat(context.Context, domain.ChatAddress, string) (domain.ChatHeader, error)
	RequestSync()
	SaveSystemThinking(context.Context, domain.ThinkingLevel) error
	TakeNetworkSetupRequest() bool
	TakePairingDiscoveryRequest() bool
}

var _ personalHUD = (*localclient.Personal)(nil)

func TestDisplayOnlyCapabilities(t *testing.T) {
	// An individual optional method can expose a capability even if the
	// receiver does not satisfy the entire feature interface.
	display := []string{"List", "Changed", "LocalStatus", "Preferences", "SavePreferences", "WindowState", "SaveWindowState", "Unlock"}
	for _, client := range []ServiceQueries{new(localclient.Display), new(localclient.Enrollment)} {
		allowed := display
		_, enrollment := client.(*localclient.Enrollment)
		if enrollment {
			allowed = slices.Concat(display, []string{"TakePairingDiscoveryRequest", "PairPersonal", "Paired"})
		}
		typ := reflect.TypeOf(client)
		for i := range typ.NumMethod() {
			name := typ.Method(i).Name
			if !slices.Contains(allowed, name) {
				t.Errorf("unexpected %T capability %s", client, name)
			}
		}
	}
}

type attachedPersonal struct {
	*localclient.Personal
}

func TestPersonalSettingsProjection(t *testing.T) {
	g := NewGameWithRuntimeInfo(RuntimeInfo{})
	defer g.Close()
	g.runtimeInfo.Queries = &attachedPersonal{}
	tabs := g.shell.Snapshot().Tabs
	tab := g.presentedTab(tabs[len(tabs)-1])
	for _, id := range []string{"speech-recognition", "api-configuration", "personal-identity", "local-daemon"} {
		seen := false
		for _, section := range tab.Sections {
			seen = seen || section.ActionID == id
		}
		if !seen {
			t.Fatal("missing setting", id)
		}
	}
	g.runtimeInfo.Queries = nil
}

type reviewFixture struct {
	settingsTestRuntime
	calls chan bool
	done  chan error
}

func (s reviewFixture) ReviewLocalDiagnostics(ctx context.Context) error {
	s.calls <- true
	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-s.done:
		return err
	}
}

func TestDiagnosticReviewSettings(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		defer g.Close()
		g.Layout(width, 844)
		source := reviewFixture{calls: make(chan bool, 3), done: make(chan error, 1)}
		g.runtimeInfo.Queries = source
		selectTabThroughStrip(t, g, hud.TabSettings)
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		m := g.queryActions("open "+diagnosticTitle, true)
		if !m.Exact || len(m.Choices) != 1 || m.Choices[0].Address.Target != "review-diagnostics" {
			t.Fatal("missing review action")
		}
		id := m.Choices[0].Address
		targets := g.bodyTargets()
		for i, target := range targets {
			if focusLabel(target.w) != diagnosticTitle {
				continue
			}
			g.focusBody(targets, i)
			g.stepFocus(-1)
			if focusLabel(g.nav.target.w) != networkTitle {
				t.Fatal("previous network control")
			}
			g.stepFocus(1)
			renderNavigation(g)
			if g.nav.target.w != target.w || !target.w.GetWidget().Rect.Overlaps(image.Rect(0, 0, width, 844)) {
				t.Fatal("focus unavailable", width)
			}
			g.routeNavigation(image.Point{}, false, width == 390, width != 390, 0)
			event.ExecuteDeferred()
			break
		}
		select {
		case <-source.calls:
		case <-time.After(time.Second):
			t.Fatal("review not activated", width)
		}
		if g.queryActions("open "+diagnosticTitle, true).Exact {
			t.Fatal("duplicate action during review")
		}
		g.reviewDiagnostics()
		source.done <- domain.ErrUnavailable
		deadline := time.Now().Add(time.Second)
		for g.diagnostics.pending != nil && time.Now().Before(deadline) {
			g.pollDiagnosticReview()
			time.Sleep(time.Millisecond)
		}
		if !g.diagnostics.failed || !g.queryActions("open "+diagnosticTitle, true).Exact || len(source.calls) != 0 {
			t.Fatal("review retry", g.diagnostics.failed, len(source.calls), g.queryActions("open "+diagnosticTitle, true).Exact)
		}
		g.runtimeInfo.Queries = nil
		g.invokeAction(id)
		if g.actions.prompt == "" || g.diagnostics.pending != nil {
			t.Fatal("stale selection")
		}
	}
}

type networkReviewFixture struct {
	settingsTestRuntime
	requests chan *domain.NetworkInterfaces
	replies  chan interfaceResult
}

func (f networkReviewFixture) NetworkInterfaces(ctx context.Context, worker string, save *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	if worker != "" {
		return domain.NetworkInterfaces{}, domain.ErrUnavailable
	}
	f.requests <- save
	select {
	case result := <-f.replies:
		return result.state, result.err
	case <-ctx.Done():
		return domain.NetworkInterfaces{}, ctx.Err()
	}
}

func TestNetworkSelectionRecovery(t *testing.T) {
	const lan = "lan/one/local/192.0.2.1"
	const vpn = "tailscale0/two/local/192.0.2.2"
	for _, width := range []int{390, 1280} {
		g := NewGame()
		g.Layout(width, 844)
		f := networkReviewFixture{requests: make(chan *domain.NetworkInterfaces, 4), replies: make(chan interfaceResult, 1)}
		g.runtimeInfo.Queries = f
		selectTabThroughStrip(t, g, hud.TabSettings)
		draw := func() {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		draw()
		lookup := g.queryActions("open "+networkTitle, true)
		if !lookup.Exact || len(lookup.Choices) != 1 || lookup.Choices[0].Address.Target != "api-hosting" {
			t.Fatal("network page missing from catalog")
		}
		request := func() *domain.NetworkInterfaces {
			select {
			case r := <-f.requests:
				return r
			case <-time.After(time.Second):
				t.Fatal("network request missing")
				return nil
			}
		}
		reply := func(state domain.NetworkInterfaces, err error) {
			f.replies <- interfaceResult{state, err}
			deadline := time.Now().Add(time.Second)
			for g.actions.networks != nil && g.actions.networks.pending != nil {
				if time.Now().After(deadline) {
					t.Fatal("network response missing")
				}
				g.pollNetworkSelection()
				time.Sleep(time.Millisecond)
			}
			draw()
		}
		click := func(label string) {
			targets := g.bodyTargets()
			for i, target := range targets {
				button, ok := target.w.(*widget.Button)
				if ok && strings.Contains(focusLabel(button), label) {
					g.focusBody(targets, i)
					if label == "Back" {
						button.Click()
					} else {
						g.routeNavigation(image.Point{}, false, width == 390, width != 390, 0)
					}
					event.ExecuteDeferred()
					draw()
					return
				}
			}
			t.Fatal("missing network control", label, width)
		}
		load := func(rev string) {
			if request() != nil {
				t.Fatal("load changed a grant")
			}
			reply(domain.NetworkInterfaces{Revision: rev, Available: []string{lan, vpn}, Selected: []string{lan}}, nil)
		}
		g.invokeAction(lookup.Choices[0].Address)
		load("first")
		click("Tailscale")
		click("Back")
		if len(f.requests) != 0 || g.actions.networks != nil {
			t.Fatal("Back committed a draft")
		}
		g.voiceCommand("open " + networkTitle)
		load("second")
		click("Tailscale")
		click("Save selection")
		save := request()
		if save == nil || save.Revision != "second" || !slices.Equal(save.Selected, []string{lan, vpn}) || !slices.Equal(save.Transit, []string{vpn}) {
			t.Fatal("legacy inbound scope changed")
		}
		if len(g.bodyTargets()) != 1 || !strings.Contains(focusLabel(g.bodyTargets()[0].w), "Back") {
			t.Fatal("pending save permits another edit")
		}
		reply(domain.NetworkInterfaces{}, domain.ErrUnavailable)
		if g.actions.networks == nil || !strings.Contains(g.actions.networks.message, "reload") {
			t.Fatal("lost conflict recovery")
		}
		checkRecovery := func() {
			t.Helper()
			targets := g.bodyTargets()
			if len(targets) != 2 || !strings.Contains(focusLabel(targets[0].w), "Back") || !strings.Contains(focusLabel(targets[1].w), "Reload interfaces") {
				t.Fatal("unconfirmed selection still editable", width, len(targets))
			}
		}
		checkRecovery()
		click("Reload interfaces")
		if request() != nil {
			t.Fatal("reload replayed an uncertain save")
		}
		reply(domain.NetworkInterfaces{}, domain.ErrUnavailable)
		checkRecovery()
		click("Reload interfaces")
		load("third")
		click("lan")
		click("Save selection")
		save = request()
		if save == nil || save.Revision != "third" || save.Selected == nil || len(save.Selected) != 0 || len(save.Transit) != 0 {
			t.Fatal("missing explicit client-only selection")
		}
		reply(domain.NetworkInterfaces{}, nil)
		if g.actions.mode != "" || g.shell.Snapshot().ActiveTab().ID() != hud.TabSettings {
			t.Fatal("save did not return to Settings")
		}
		g.Close()
	}
}
