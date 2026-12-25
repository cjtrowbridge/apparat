//go:build gui

// Verifies global model labels and voice paths on narrow and wide layouts.
// Exercises version disambiguation and shared inventory across workers.
package gui

import (
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/hajimehoshi/ebiten/v2"
	"os"
	"strings"
	"testing"
	"time"
)

func TestPlanningModelPickerReturnsToDraft(t *testing.T) {
	for _, width := range []int{390, 1200} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		s := g.planning.current
		g.globalDraft = "Draft to keep"
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		p := &g.planning.picker
		m := domain.ModelRef{Provider: "ollama", Name: "qwen:4b", Digest: "test"}
		p.address = modelAddress{"", s.ID}
		p.loaded = true
		p.settings.Session = m
		p.settings.Default.Model = m
		p.options = []domain.ModelOption{{Model: m, Nodes: []string{"worker"}}}
		g.openModels()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		labels := map[string]bool{}
		for _, target := range g.bodyTargets() {
			labels[focusLabel(target.w)] = true
		}
		g.modelActions(func(kind, owner, id, name, path string, open func()) {
			if kind == "choose-model" && (name != m.Name || path != "Chat / Model / "+m.Name) {
				t.Fatal("unexpected model discovery label", name, path)
			}
		})
		if !labels[m.Name+" · global default · Selected"] {
			t.Fatal("model row includes extra details", labels)
		}
		if !labels["Cancel"] || !labels["Save for this chat"] || labels["Set as global default"] {
			t.Fatal("incorrect member controls", labels)
		}
		g.planningBack()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if g.planning.current != s || g.globalDraft != "Draft to keep" || g.modelLabel() != m.Name {
			t.Fatal("lost originating chat or model")
		}
		g.Close()
	}
}

func TestPickerCatalogUsesStableTextModelIdentities(t *testing.T) {
	now := time.Now()
	v := domain.WorkerInventory{Observed: now.Unix(), Version: "test", Models: []domain.InventoryModel{{Name: "Z", Digest: "same", Text: true}, {Name: "b", Digest: "one", Text: true}, {Name: "image", Digest: "x"}}}
	other := v
	other.Models = []domain.InventoryModel{{Name: "Z", Digest: "same", Text: true, Loaded: true}, {Name: "b", Digest: "two", Text: true}}
	old := v
	old.Observed = now.Add(-time.Hour).Unix()
	catalog := domain.ChatModelCatalog(v, domain.PoolDevice{ID: "a", Host: "first"}, []domain.ClusterDevice{{Host: "second", Inventory: &other}, {Host: "offline", Inventory: &old}}, now)
	if len(catalog) != 3 || catalog[0].Model.Digest != "one" || catalog[1].Model.Digest != "two" || strings.Join(catalog[2].Nodes, ",") != "first,second" {
		t.Fatal(catalog)
	}
}

func TestSameNameModelLabels(t *testing.T) {
	p := modelPicker{}
	a := domain.ModelRef{Provider: "ollama", Name: "shared", Digest: "sha256:123456789ab1"}
	b := a
	b.Digest = "sha256:123456789af2"
	choices := []domain.ModelOption{{Model: a}, {Model: b}}
	if p.optionLabel(a, choices, true) != "shared · 123456789ab" || p.optionLabel(b, choices, false) != "shared · 123456789af" {
		t.Fatal("model versions must have distinct readable labels")
	}
}

func TestGlobalSavedModelAvailability(t *testing.T) {
	saved := domain.ModelRef{Provider: "ollama", Name: "requested", Digest: "original"}
	p := modelPicker{settings: domain.ModelSettings{Session: saved}}
	for _, local := range []domain.ModelRef{
		{Provider: "ollama", Name: "requested", Digest: "other"},
		{Provider: "ollama", Name: "alias", Digest: "original"},
	} {
		p.options = []domain.ModelOption{{Model: local, Nodes: []string{"worker"}}}
		if !p.available(saved) || len(p.choices()) != 2 {
			t.Fatal("missing compatible saved selection", local)
		}
	}
	p.options[0].Model.Digest = "other"
	if p.available(saved) {
		t.Fatal("unrelated model marked available")
	}
}

func TestChatComposerPendingControlsAndContext(t *testing.T) {
	for _, width := range []int{390, 1440} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		s := g.planning.current
		model := domain.ModelRef{Provider: "ollama", Name: "test", Digest: "test"}
		address, _ := g.modelAddress()
		g.planning.picker.address = address
		g.planning.picker.settings.Session = model
		g.planning.picker.options = []domain.ModelOption{{Model: model, ContextTokens: 8192, Offerings: []domain.ModelOffering{{Fresh: true, MaxContextTokens: 65536}}}}
		s.Turns = []domain.ChatTurn{{ID: "pending", Input: "First question", Model: model}}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		button := g.planning.composerButton
		m := g.planning.meter
		if button.Text().Label != "Stop" || button.GetWidget().Disabled || m.capacity != 8192 || m.GetWidget().Rect.Empty() {
			t.Fatal("pending chat lost controls", width)
		}
		if m.Text().Label != "Context · 65.5k" || m.overflow() || m.Reported {
			t.Fatal("unmeasured chat showed usage")
		}
		if !strings.Contains(m.details(), "Worker runtime window: 8192 tokens") || !strings.Contains(m.details(), "Model maximum: 65536 tokens") {
			t.Fatal("missing advertised limits before first response", m.details())
		}
		s.Turns[0].Steps = []domain.ChatStep{{Output: &domain.ChatOutput{Metrics: map[string]float64{"prompt_eval_count": 4000, "eval_count": 95}}}}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		button, m = g.planning.composerButton, g.planning.meter
		if !m.Reported || m.Tokens != 4095 {
			t.Fatal("missing worker-reported usage")
		}
		renderNavigation(g)
		textWidth, _ := m.Text().PreferredSize()
		if m.GetWidget().Rect.Dx() < textWidth+16 || m.GetWidget().Rect.Max.X > g.planning.pttSlot.Rect.Min.X {
			t.Fatal("context formula does not fit beside PTT", width, m.GetWidget().Rect, g.planning.pttSlot.Rect)
		}
		g.globalDraft = "1234"
		g.updatePlanningControls()
		if button.Text().Label != "Steer" || m.overflow() || m.total() != 8192 {
			t.Fatal("draft or reserve counted incorrectly")
		}
		g.planning.picker.options[0].Offerings[0].MaxContextTokens = 0
		m.readCapacity(&g.planning.picker, address)
		g.globalDraft += "5"
		g.updatePlanningControls()
		if m.Text().Label != "(4.1k + 4.1k) / 8.2k" || !m.overflow() || !strings.Contains(m.details(), "Compaction required") {
			t.Fatal("overflow hidden")
		}
		s.Turns[0].Stopped = domain.UserStopped
		g.updatePlanningControls()
		if button.Text().Label != "Send" || g.globalDraft != "12345" {
			t.Fatal("completion lost composer draft")
		}
		g.showContext(m)
		renderNavigation(g)
		g.planning.picker.options[0].ContextTokens = 0
		g.planning.picker.options[0].Offerings[0].MaxContextTokens = 65536
		g.rebuildUI(g.shell.Snapshot())
		if !strings.Contains(g.actions.prompt, "Model context limit: 65536 tokens") || strings.Contains(g.actions.prompt, "8192 tokens") || m.overflow() {
			t.Fatal("open details did not distinguish model maximum from runtime capacity", g.actions.prompt)
		}
		bounds := g.choiceBounds()
		if !g.actions.pane.GetWidget().Rect.In(bounds) {
			t.Fatal("rendered context details exceed dialog", g.actions.pane.GetWidget().Rect, bounds)
		}
		if bounds.Empty() || bounds.Dx() > m.column.Rect.Dx() || width > 1000 && bounds.Dx() > width/2 {
			t.Fatal("context dialog escaped conversation", bounds)
		}
	}
}

func TestThinkingButtonInRenderedChat(t *testing.T) {
	for _, width := range []int{390, 1440} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		address, _ := g.modelAddress()
		model := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "test"}
		levels := &domain.ThinkingOptions{Values: []json.RawMessage{json.RawMessage("false"), json.RawMessage(`"high"`)}}
		inventory := domain.WorkerInventory{Models: []domain.InventoryModel{{Name: model.Name, Digest: model.Digest, Text: true}}}
		if inventory.OllamaModelForThinking(model, `"high"`).Valid() {
			t.Fatal("worker accepted an unadvertised thinking level")
		}
		inventory.Models[0].Thinking = levels
		if !inventory.OllamaModelForThinking(model, "false").Valid() || inventory.OllamaModelForThinking(model, `"false"`).Valid() {
			t.Fatal("lost distinction between boolean and named controls")
		}
		g.planning.picker = modelPicker{address: address, loaded: true, settings: domain.ModelSettings{Session: model}, options: []domain.ModelOption{{Model: model, Fresh: true, Offerings: []domain.ModelOffering{{Fresh: true, Thinking: levels}}}}}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		found := false
		for _, target := range g.bodyTargets() {
			if focusLabel(target.w) == "Thinking" {
				found = true
				bounds := target.w.GetWidget().Rect
				meter := g.planning.meter.GetWidget().Rect
				if bounds.Empty() || bounds.Max.X > meter.Min.X || bounds.Min.Y != meter.Min.Y {
					t.Fatal("thinking button misplaced", bounds, meter)
				}
			}
		}
		if !found {
			t.Fatal("missing Thinking button", width)
		}
		for _, action := range g.actionCatalog() {
			if action.Address.Kind == "thinking-picker" {
				g.invokeAction(action.Address)
				break
			}
		}
		if len(g.actions.choices) != 3 || g.actions.choices[1].Name != "Off" {
			t.Fatal("picker lost advertised choices")
		}
		if g.actions.choices[0].Name != "Use global default (medium) ✓" || !strings.Contains(g.actions.panelDescription, "Settings → Default thinking level") {
			t.Fatal("missing configured default or settings path", g.actions.choices[0].Name)
		}
		g.prefs.Thinking = "false"
		g.actions.contextDetails()
		if g.actions.choices[0].Name != "Use global default (Off) ✓" {
			t.Fatal("open menu retained the old default")
		}
		g.invokeAction(g.actions.choices[2].Address)
		if g.chatThinking(address, model) != `"high"` {
			t.Fatal("selection lost")
		}
		g.prefs.Thinking = "false"
		if g.chatThinking(address, model) != `"high"` {
			t.Fatal("system preference replaced explicit session override")
		}
		g.selectChatThinking(address, "")
		if g.chatThinking(address, model) != "false" {
			t.Fatal("session failed to resume following the system")
		}
		g.prefs.Thinking = domain.MediumThinking
		if g.chatThinking(address, model) != `"high"` {
			t.Fatal("inherited level failed to follow the latest default")
		}
		capture := os.Getenv("APPARAT_THINKING_PNG")
		if capture != "" && width == 1440 {
			g.rebuildUI(g.shell.Snapshot())
			ebiten.SetWindowSize(width, 844)
			frame := &inventoryCapture{g: g, path: capture}
			err := ebiten.RunGame(frame)
			if err != nil || frame.err != nil {
				t.Fatal(err, frame.err)
			}
		}
		g.Close()
	}
}

func TestContextButtonWithUnknownCapacity(t *testing.T) {
	draft := "12345"
	m := contextMeter{ContextUsage: domain.ContextUsage{Tokens: 123, Reported: true}, draft: &draft}
	if m.label() != "(125 + 4.1k) / ?" {
		t.Fatal("expected measured usage plus draft, reply reserve, and unknown capacity", m.label())
	}
	m.Reported = false
	if m.label() != "Context" {
		t.Fatal("unmeasured context should omit usage", m.label())
	}
}

func TestReopenedChatAdvertisedContextLimit(t *testing.T) {
	g := horizontalGame()
	g.Layout(1440, 844)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	a, _ := g.modelAddress()
	selected := domain.ModelRef{Provider: "ollama", Name: "qwen3.8:27b", Digest: "fixture"}
	report := domain.WorkerInventory{Version: "fixture", LastContact: 1, Observed: 1, Models: []domain.InventoryModel{{Name: "qwen3.8:27b-mtp-q4_K_M", Digest: selected.Digest, Text: true, MaxContextTokens: 262144}}}
	g.planning.picker = modelPicker{address: a, settings: domain.ModelSettings{Session: selected}, options: domain.ChatModelCatalog(report, domain.PoolDevice{}, nil, time.Now())}
	g.planning.current.Turns = []domain.ChatTurn{{Model: selected, Input: "Saved question", Reply: "Saved answer"}}
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	m := g.planning.meter
	if m.capacity != 0 || m.Reported || m.Text().Label != "Context · 262.1k" || !strings.Contains(m.details(), "262144 tokens") {
		t.Fatal("missing advertised limit on reopened conversation", m.details(), m.Text().Label)
	}
	g.planning.picker.options[0].ContextTokens = 32768
	m.readCapacity(&g.planning.picker, a)
	m.Reported = true
	m.Tokens = 6604
	g.updatePlanningControls()
	renderNavigation(g)
	textWidth, _ := m.Text().PreferredSize()
	if m.GetWidget().Rect.Dx() < textWidth+16 {
		t.Fatal("context ratio exceeds its padded button", textWidth, m.GetWidget().Rect)
	}
	if m.Text().Label != "(6.6k + 4.1k) / 262.1k" {
		t.Fatal("missing advertised denominator", m.Text().Label)
	}
}

func TestDesktopTranscriptBoundsWithLongNotice(t *testing.T) {
	g := horizontalGame()
	g.Layout(1856, 900)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	g.planning.sync.notice = strings.Repeat("Long status message ", 30)
	g.planning.current.Turns = []domain.ChatTurn{{Input: "Right aligned message"}}
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	pane := g.planning.pane
	if pane.ContentRect().Dx() > pane.ViewRect().Dx() {
		t.Fatal("outgoing messages align beyond the chat column", pane.ContentRect(), pane.ViewRect())
	}
}

func TestDisabledPoolModelLabel(t *testing.T) {
	now := time.Now()
	v := domain.WorkerInventory{Version: "1", Observed: now.Unix(), Models: []domain.InventoryModel{{Name: "local", Text: true, Digest: "abc"}}}
	w := domain.ClusterDevice{Fingerprint: "worker", Inventory: &v, Roster: []domain.PoolDevice{{ID: "worker", Worker: true, DisabledPools: []string{"Chat Pool"}}}}
	list := domain.ChatModelCatalog(domain.WorkerInventory{}, domain.PoolDevice{}, []domain.ClusterDevice{w}, now)
	var picker modelPicker
	if len(list) != 1 || !strings.Contains(picker.optionLabel(list[0].Model, list, true), "No enabled Chat Pool worker") {
		t.Fatal(list)
	}
}

func TestModelPendingWithdrawal(t *testing.T) {
	const tag = "laya:latest"
	const pool = "decision-generation"
	g := inventoryGame(t, 390, 800)
	defer g.Close()
	g.runtimeInfo.Queries = &matrixSetupFixture{projectionSource: &projectionSource{}}
	d := g.serviceProjection.Devices[0]
	d.Cluster = "original"
	setup := domain.ModelSetup{ID: "first", Phase: "Downloading", Completed: 32, Total: 100}
	d.Inference = &domain.InferenceStatus{Installer: true, Setups: map[string]domain.ModelSetup{tag: setup}}
	key := modelActionKey{d.Cluster, d.Fingerprint, tag}
	other := d
	other.Cluster = "replacement"
	denied := d
	denied.Admin = false
	for _, devices := range [][]domain.ClusterDevice{nil, {other}, {denied}} {
		done := make(chan error, 1)
		g.cluster.orders = map[modelActionKey]*modelAction{key: {previous: setup, done: done}}
		g.serviceProjection.Devices = devices
		for _, device := range devices {
			label, opt := g.matrixChoice(device, tag, pool)
			if label != "Downloading 32%" || (opt.Run != nil) != device.Admin {
				t.Fatal("wrong state before poll", label, opt.Label)
			}
		}
		g.pollModelActions()
		done <- domain.ErrSetupBusy
		g.serviceProjection.Devices = []domain.ClusterDevice{d}
		g.pollModelActions()
		label, opt := g.matrixChoice(d, tag, pool)
		if len(g.cluster.orders) != 0 || label != "Downloading 32%" || opt.Label != "Cancel setup" {
			t.Fatal("old reply survived readmission", label, opt.Label)
		}
	}
}

func TestDistinctDeviceReports(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := inventoryGame(t, width, 844)
		p := &g.serviceProjection
		matchingDeviceNames(p)
		cards := textBenchmarkCards(*p, p.deviceNames())
		if len(cards) != 2 || cards[0].Title == cards[1].Title || !strings.Contains(cards[0].Description, "Completed: 7") || !strings.Contains(cards[1].Description, "Completed: 22") {
			t.Fatal("same-name devices must retain separate reports")
		}
		m := g.queryActions("open section shared", true)
		if !m.Exact || len(m.Choices) != 2 || m.Choices[0].Path == m.Choices[1].Path {
			t.Fatal("expected two distinct paths", m)
		}
		for _, a := range m.Choices {
			found := g.queryActions("open "+a.Path, true)
			if !found.Exact || len(found.Choices) != 1 || found.Choices[0].Address != a.Address {
				t.Fatal("wrong device for path")
			}
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		old := m.Choices[1].Address
		if old.Target != "worker-01234567b" {
			t.Fatal("wrong worker target")
		}
		g.invokeAction(old)
		verifyDeviceSelection(t, g, old.Target)
		g.invokeAction(old)
		if g.actions.mode == "" || len(g.queryActions("open section shared", true).Choices) != 1 {
			t.Fatal("stale command survived removal")
		}
		g.Close()
	}
}
