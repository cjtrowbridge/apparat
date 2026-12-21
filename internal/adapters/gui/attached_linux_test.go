//go:build gui && !android

// Compile the full desktop HUD against the personal session adapter.
// Keep privileged method sets out of the display-only connection.
package gui

import (
	"context"
	"testing"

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
	case networkSource, clusterSource, requestSource, projectStore, workspaceStore, modelStore, setupSource, previewReader, planningStore, chatTerminalStore, sharedDecisionStore, speech.Selection:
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
