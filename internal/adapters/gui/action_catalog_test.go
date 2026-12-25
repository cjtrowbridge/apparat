//go:build gui

// Exercises the live catalog through the command, search and workspace selection paths.
// The rendered browser and chooser share the same navigation targets as other inputs.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"image"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

func TestGameAndTabSpokenNames(t *testing.T) {
	g := NewGame()
	defer g.Close()
	for _, item := range g.actionCatalog() {
		if item.Address.Kind != "game" && item.Address.Kind != "tab" {
			continue
		}
		match := g.queryActions("open "+item.Name, true)
		if !match.Exact || len(match.Choices) != 1 || match.Choices[0].Address != item.Address {
			t.Fatalf("open %s must resolve uniquely to %v, got %+v", item.Name, item.Address, match)
		}
	}
	for phrase, want := range map[string]hud.ActionAddress{
		"open cluster":       {Operation: "open", Kind: "tab", Target: "cluster"},
		"open bubble volley": {Operation: "open", Kind: "game", Owner: "stmpck", Target: "14"},
	} {
		match := g.queryActions(phrase, true)
		if !match.Exact || len(match.Choices) != 1 || match.Choices[0].Address != want {
			t.Fatalf("%q resolved to %+v, want %v", phrase, match, want)
		}
	}
}

func TestCatalogFollowsRegistrations(t *testing.T) {
	g := NewGame()
	defer g.Close()
	seen := map[hud.ActionAddress]bool{}
	for _, item := range g.actionCatalog() {
		if item.Address.Target == "" || seen[item.Address] {
			t.Fatalf("missing or duplicate address for %s", item.Path)
		}
		seen[item.Address] = true
	}
	g.projects.store = layoutRegistry{}
	for _, tab := range g.shell.Snapshot().Tabs {
		m := g.queryActions("switch to tab "+tab.Title(), true)
		if !m.Exact || len(m.Choices) != 1 || m.Choices[0].Address.Target != string(tab.ID()) {
			t.Fatal(tab.Title(), m)
		}
	}
	g.projects.rows = []domain.Project{{ID: "abc", Name: "Apparat", Available: true, Threads: []domain.WorkspaceChoice{{ID: "Apparat", Label: "Apparat"}}}}
	g.voiceCommand("open apparat")
	if g.actions.mode != "choose" || len(g.actions.choices) != 2 {
		t.Fatal(g.actions)
	}
	g.voiceCommand("the chat")
	w := &g.projects.workspace
	if w.thread != "Apparat" || w.mode != "conversation" || w.id != "abc" {
		t.Fatal("wrong conversation")
	}
	for _, q := range []string{"open project apparat", "launch project Apparat.", "open apparat project"} {
		m := g.queryActions(q, true)
		if !m.Exact || len(m.Choices) != 1 || m.Choices[0].Address.Target != "abc" {
			t.Fatal(q, m)
		}
	}
	g.voiceCommand("open apparat")
	renderNavigation(g)
	g.voiceCommand("the second one")
	if g.actions.mode != "" {
		t.Fatal("ordinal choice did not dismiss chooser")
	}
	g.voiceCommand("show tasks for apparat")
	if w.mode != "tasks" {
		t.Fatal("workspace action failed")
	}
	key := g.queryActions("open project apparat", true).Choices[0].Address
	g.projects.rows[0].Name = "Other"
	renamed := g.queryActions("open project Other", true)
	if len(renamed.Choices) != 1 || renamed.Choices[0].Address != key || g.queryActions("open project Apparat", true).Exact {
		t.Fatal("rename changed identity or left stale target")
	}
	g.projects.rows = nil
	g.invokeAction(key)
	if !strings.Contains(g.actions.prompt, "no longer available") {
		t.Fatal("stale address accepted")
	}
}

func TestActionBrowserAndExclusiveDictation(t *testing.T) {
	for _, width := range []int{360, 1280} {
		g := NewGame()
		g.Layout(width, 800)
		g.voiceCommand("What can I say?")
		renderNavigation(g)
		ts := g.bodyTargets()
		if len(ts) < 3 || g.shell.Snapshot().ActiveTab().ID() != hud.TabSettings {
			t.Fatal("missing action directory")
		}
		f := ts[1].w.(*widget.TextInput)
		g.ui.SetFocusedWidget(f)
		g.finishUtterance(f, "open Projects")
		if f.GetText() != "open Projects" || g.actions.mode != "browse" {
			t.Fatal("search dictation invoked a command")
		}
		f.ChangedEvent.Fire(&widget.TextInputChangedEventArgs{TextInput: f, InputText: f.GetText()})
		event.ExecuteDeferred()
		g.ui.ClearFocus()
		g.voiceCommand("open project Solving Incompletenes")
		if g.actions.mode != "choose" || len(g.actions.choices) != 1 {
			t.Fatal("near match did not require clarification")
		}
		renderNavigation(g)
		rect := g.bodyTargets()[0].w.GetWidget().Rect
		bounds := image.Rect(width/6, 800/6, width-width/6, 800-800/6)
		if bounds != g.choiceBounds() || rect.Empty() || !rect.In(bounds) {
			t.Fatal("choice outside screen", rect)
		}
		root := g.ui.Container.GetWidget()
		tap := func(x, y int) {
			root.MouseButtonPressedEvent.Fire(&widget.WidgetMouseButtonPressedEventArgs{Widget: root, OffsetX: x, OffsetY: y})
			root.MouseButtonReleasedEvent.Fire(&widget.WidgetMouseButtonReleasedEventArgs{Widget: root, OffsetX: x, OffsetY: y, Inside: true})
			event.ExecuteDeferred()
		}
		tap(width/2, 400)
		if g.actions.mode != "choose" {
			t.Fatal("inside tap dismissed clarification")
		}
		tap(2, 2)
		if g.actions.mode != "browse" || g.actions.query != "open Projects" {
			t.Fatalf("outside tap returned to mode %q, query %q", g.actions.mode, g.actions.query)
		}
		g.voiceCommand("open nonexistentxyz")
		if !strings.Contains(g.actions.prompt, "nonexistentxyz") {
			t.Fatal("missing transcript feedback")
		}
		g.voiceCommand("switch to Research")
		if g.shell.Snapshot().ActiveTab().ID() != hud.TabResearch {
			t.Fatal("could not retry")
		}
		g.Close()
	}
}

func TestVoiceChoiceKeepsProjectContext(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.projects.store = layoutRegistry{}
	for _, name := range []string{"Alpha", "Beta"} {
		g.projects.rows = append(g.projects.rows, domain.Project{ID: name, Name: name, Available: true, Threads: []domain.WorkspaceChoice{{ID: "Release", Label: "Release"}}})
	}
	var spoken string
	g.runtimeInfo.SpeakChoice = func(s string) {
		spoken = s
	}
	g.prefs.SpokenChoices = true
	g.voiceCommand("open chat Release")
	if len(g.actions.choices) != 2 || !strings.Contains(spoken, "Alpha / Chat") || !strings.Contains(spoken, "Beta / Chat") {
		t.Fatal("missing distinct spoken paths")
	}
	original := g.shell.Snapshot().ActiveTab().ID()
	g.voiceCommand("the chat")
	if g.actions.mode != "choose" || g.shell.Snapshot().ActiveTab().ID() != original {
		t.Fatal("ambiguous follow-up navigated")
	}
	g.projects.rows = g.projects.rows[:1]
	g.voiceCommand("second")
	if g.actions.mode != "choose" || !strings.Contains(g.actions.prompt, "no longer available") {
		t.Fatal("removed thread was invoked")
	}
	g.voiceCommand("cancel")
	if g.actions.mode != "" || spoken != "" {
		t.Fatal("cancel did not dismiss and stop feedback")
	}
}

func TestDiscoveredHostNavigationExpires(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.receiveLAN(lanNames([]string{"trashcan0", "bad\nname"}))
	match := g.queryActions("open trashcan0", true)
	if !match.Exact || len(match.Choices) != 1 || len(g.lan.names) != 1 {
		t.Fatal(match, g.lan.names)
	}
	id := match.Choices[0].Address
	g.invokeAction(id)
	if g.lan.selected != "trashcan0" || g.shell.Snapshot().ActiveTab().ID() != hud.TabCluster {
		t.Fatal("host detail did not open")
	}
	g.leavePeer()
	g.openPeer("trashcan0")
	g.receiveLAN(lanNames(nil))
	g.invokeAction(id)
	if g.lan.selected != "" || len(g.queryActions("open trashcan0", true).Choices) != 0 {
		t.Fatal("departed peer remained available")
	}
}

func TestPersonalClusterDialogsFollowAvailability(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.runtimeInfo.EditName = func() {}
	g.serviceProjection.ScreenName = "Example owner"
	g.runtimeInfo.PairPersonal = func(string, string) {}
	g.runtimeInfo.ClaimHost = func(context.Context, string, string, identity.Dialog) (string, error) {
		return "", nil
	}
	g.receiveLAN(lanNames([]string{"fixture"}))
	if len(g.queryActions("open receive my identity from fixture", true).Choices) != 1 {
		t.Fatal("missing peer pairing action")
	}
	if len(g.queryActions("open claim fixture", true).Choices) != 1 || len(g.queryActions("open edit screen name", true).Choices) != 1 {
		t.Fatal("missing identity or claim action")
	}
	g.receiveLAN(lanNames(nil))
	for _, action := range g.actionCatalog() {
		if action.Address.Kind == "claim-dialog" || action.Address.Kind == "personal-pair-receive" {
			t.Fatal("departed host has claim action")
		}
	}
}

func TestInlineClaimReview(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, answer := range []string{"Keep disconnected", "I verified the fingerprint", "Back"} {
			g := NewGame()
			g.Layout(width, 844)
			selectTabThroughStrip(t, g, hud.TabCluster)
			tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
			for i, section := range tab.Sections {
				if section.ActionID == "add-new-device" {
					g.selectSection(tab.ID(), i)
				}
			}
			received := make(chan string, 1)
			g.runtimeInfo.ClaimHost = func(ctx context.Context, network, host string, review identity.Dialog) (string, error) {
				received <- review(`{"Op":"trust","Message":"Compare the fingerprint\nabcdef","Options":["Keep disconnected","I verified the fingerprint"]}`)
				return "Finished", nil
			}
			g.receiveLAN(lanNames([]string{"fixture"}))
			g.beginClaim("fixture")
			c := g.lan.claim
			select {
			case c.current = <-c.questions:
			case <-time.After(time.Second):
				t.Fatal("missing trust question")
			}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			if g.lan.selected != "fixture" || len(g.queryActions("open I verified the fingerprint", true).Choices) != 1 {
				t.Fatal("missing inline review", width)
			}
			expected := "null"
			if answer == "Back" {
				g.leavePeer()
			} else {
				expected = strconv.Quote(answer)
				var button *widget.Button
				for _, target := range g.bodyTargets() {
					if focusLabel(target.w) == answer {
						button, _ = target.w.(*widget.Button)
					}
				}
				if button == nil {
					t.Fatal("missing inline decision button", width, answer)
				}
				button.Click()
				event.ExecuteDeferred()
			}
			select {
			case result := <-received:
				if result != expected {
					t.Fatal("unexpected trust decision", result)
				}
			case <-time.After(time.Second):
				t.Fatal("claim did not unblock")
			}
			g.Close()
		}
	}
}

func TestDiscoverySessionReplacement(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.receiveLAN(lanNames([]string{"nearby", "NEARBY", "bad host"}))
	if len(g.lan.names) != 1 {
		t.Fatalf("expected a single candidate, got %d", len(g.lan.names))
	}
	id := g.queryActions("open nearby", true).Choices[0].Address
	g.openPeer("nearby")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	g.lan.claim = &inlineClaim{cancel: cancel, current: &claimQuestion{}}
	g.receiveLAN(lanNames(nil))
	if ctx.Err() == nil || g.lan.selected != "" {
		t.Fatal("disappeared host retained an approval")
	}
	g.receiveLAN(lanNames([]string{"nearby"}))
	g.invokeAction(id)
	if g.lan.selected != "" {
		t.Fatal("stale selection opened a replacement host")
	}
}

func TestMobileDiscovery(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.lan.device = "wlan0"
	names := lanNames([]string{"fixture", "other"})
	g.receiveCandidates(names, map[string]uint64{"fixture": 1, "other": 2})
	g.openPeer("fixture")
	id := g.candidateID("fixture")
	g.receiveCandidates(names, map[string]uint64{"fixture": 1, "other": 3})
	if g.lan.selected != "fixture" || g.candidateID("fixture") != id {
		t.Fatal("unrelated goodbye disturbed selection")
	}
	g.receiveCandidates(names, map[string]uint64{"fixture": 4, "other": 3})
	if g.lan.selected != "" || g.candidateID("fixture") == id {
		t.Fatal("same interface retained stale selection")
	}
	g.lan.direct = true
	g.lan.selected = "fixture"
	g.lan.claim = &inlineClaim{current: &claimQuestion{}, cancel: func() {}}
	g.receiveLAN("Wi-Fi interface unavailable")
	if g.lan.claim == nil || !g.lan.direct {
		t.Fatal("manual endpoint depended on discovery")
	}
}

func TestClusterRecoveryConfirmation(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		worker := g.serviceProjection.Devices[0]
		called := make(chan bool, 4)
		action := domain.ClusterOption{Label: "Recover lost authority", Confirm: "Transfer policy ordering to fixture?", Run: func(context.Context, string) error {
			called <- true
			return nil
		}}
		g.clusterPush(clusterFrame{route: domain.ClusterRoute{Page: "sync", Worker: worker.Fingerprint}, page: domain.ClusterPage{Title: "Synchronization", Options: []domain.ClusterOption{action}}})
		confirm := func() *widget.Button {
			t.Helper()
			g.clusterSelect(action)
			c := widget.NewContainer()
			g.clusterContent(c)
			c.Validate()
			b := findButtonByLabel(c, action.Label)
			if b == nil {
				t.Fatal("missing recovery confirmation")
			}
			return b
		}
		stale := confirm()
		g.clusterBack()
		current := confirm()
		stale.Click()
		event.ExecuteDeferred()
		if g.cluster.pending != nil || len(called) != 0 {
			t.Fatal("cancelled review confirmed a new recovery", width)
		}
		current.Click()
		current.Click()
		event.ExecuteDeferred()
		if g.cluster.pending == nil {
			t.Fatal("active confirmation failed")
		}
		<-g.cluster.pending
		g.cluster.pending = nil
		if len(called) != 1 {
			t.Fatal("expected one confirmed recovery")
		}
		g.dismissWithdrawnPages(ServiceProjection{})
		current.Click()
		event.ExecuteDeferred()
		if g.clusterTop() != nil || g.cluster.pending != nil {
			t.Fatal("withdrawn recovery remained actionable")
		}
	}
}
