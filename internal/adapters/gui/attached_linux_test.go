//go:build gui && !android

// Compile the full desktop HUD against the personal session adapter.
// Keep privileged method sets out of the display-only connection.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"image"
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
	var client ServiceQueries = new(localclient.Display)
	switch client.(type) {
	case diagnosticSource, networkSource, clusterSource, requestSource, projectStore, workspaceStore, modelStore, setupSource, previewReader, planningStore, chatTerminalStore, sharedDecisionStore, speech.Selection:
		t.Fatal("display grant exposes personal operations")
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
