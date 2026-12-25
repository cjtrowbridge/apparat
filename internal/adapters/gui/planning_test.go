//go:build gui

// Checks rendered session navigation, measured header spacing and local turn state.
// Optional screenshot fixtures exercise both sides of a conversation without contacting inference.
package gui

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestPlanningSessionNavigation(t *testing.T) {
	for _, size := range [][2]int{{390, 844}, {390, 424}, {1100, 844}} {
		width := size[0]
		g := horizontalGame()
		g.Layout(width, size[1])
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		store := attachPlanningTestStore(g)
		original := g.planning.current
		if len(g.planning.sessions) != 0 {
			t.Fatal("empty composer appeared in history")
		}
		original.Description = strings.Repeat("planning ", 24)
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		targets := g.bodyTargets()
		var back, newButton, edit widget.Focuser
		for _, target := range targets {
			switch focusLabel(target.w) {
			case "Back to sessions":
				back = target.w
			case "New session":
				newButton = target.w
			case "Edit session title":
				edit = target.w
			}
		}
		if !g.desktopPlanning() && back == nil || newButton == nil || edit == nil {
			t.Fatal("missing header controls")
		}
		if back != nil && newButton.GetWidget().Rect.Min.X-back.GetWidget().Rect.Max.X != 8 || edit.GetWidget().Rect.Max.X > width {
			t.Fatal("header control layout", newButton.GetWidget().Rect, edit.GetWidget().Rect)
		}
		if g.globalField.GetWidget().Rect.Min.Y <= edit.GetWidget().Rect.Max.Y || g.planning.pane.ViewRect().Dy() < 20 {
			t.Fatal("composer overlaps session toolbar or transcript", size, g.globalField.GetWidget().Rect, edit.GetWidget().Rect, g.planning.pane.ViewRect())
		}
		pane := g.planning.pane
		composer := g.globalField.GetWidget().Rect
		cx, cy := g.pttCenter()
		if composer.Max.Y > cy-pttRadius || cx < composer.Max.X {
			t.Fatal("PTT must sit below and to the right of the draft", size, composer, cx, cy)
		}
		modelWidth, _ := g.planning.modelButton.PreferredSize()
		if g.planning.modelButton.GetWidget().Rect.Dx() != modelWidth {
			t.Fatal("model selector stretched past its label", size)
		}
		body := g.nav.body.GetWidget().Rect
		if len(original.Turns) != 0 {
			t.Fatal("expected empty conversation", size, pane.ContentRect(), pane.ViewRect())
		}
		gap := body.Max.Y - (cy + pttRadius)
		if gap > bodyGap {
			t.Fatal("composer above bottom of chat", size, gap)
		}
		pane.ScrollTop = 0
		renderNavigation(g)
		if g.globalField.GetWidget().Rect != composer {
			t.Fatal("scroll moved composer", size)
		}
		editor := g.globalField.GetWidget().CustomData.(*documentSurface)
		editor.insert("first")
		editor.enter(true)
		editor.insert("message")
		if g.globalDraft != "first\nmessage" || store.saved.Turn != "" {
			t.Fatal("Shift+Enter should only insert a newline")
		}
		editor.enter(false)
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if store.saved.Input != "first\nmessage" || store.saved.Session != original.ID || original.Pending() != store.saved.Turn || len(original.Turns) != 1 {
			t.Fatal("first prompt did not reach the planning outbox")
		}
		if len(g.planning.sessions) != 1 || g.planning.sessions[0] != original {
			t.Fatal("missing submitted session")
		}
		g.globalDraft = "next draft"
		g.submitPlanning()
		if len(original.Turns) != 1 || g.globalDraft != "next draft" {
			t.Fatal("pending turn lost next draft")
		}
		g.enterPlanningVoice()
		if g.planning.current != original {
			t.Fatal("PTT replaced open conversation")
		}
		if g.desktopPlanning() {
			g.newPlanning()
		} else {
			g.planningBack()
		}
		g.enterPlanningVoice()
		if g.planning.current == original || g.globalDraft != "" {
			t.Fatal("history PTT did not open a new session")
		}
		g.openPlanning(original)
		if g.globalDraft != "next draft" {
			t.Fatal("draft lost on return")
		}
		g.planningPage("rename")
		g.rebuildUI(g.shell.Snapshot())
		g.planning.title = "Build plan"
		g.updatePlanningControls()
		g.planning.saveTitle.Click()
		event.ExecuteDeferred()
		if original.Description != "Build plan" {
			t.Fatal("rename failed")
		}
		g.Close()
	}
}

func TestCapturePlanning(t *testing.T) {
	path := os.Getenv("APPARAT_PLANNING_PNG")
	if path == "" {
		t.Skip("optional rendering")
	}
	w, h := 1280, 800
	if strings.Contains(path, "portrait-desktop") {
		w, h = 1916, 2124
	}
	if strings.Contains(path, "phone") {
		w, h = 390, 844
	}
	g := horizontalGame()
	g.Layout(w, h)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	if strings.Contains(path, "checklist") {
		attachPlanningTestStore(g)
		g.planning.sync.checked = true
		s := g.planning.current
		s.Turns = []domain.ChatTurn{{ID: "demo", Input: "What should I check before adding a worker?", Model: domain.ModelRef{Name: "qwen3.5:4b"}, Steps: []domain.ChatStep{{Job: "demo-job"}}}}
		s.acknowledged = true
		s.progress = domain.PlanningProgress{Job: "demo-job", Phase: domain.PlanningQueued}
		if strings.Contains(path, "offline") {
			s.checks = []domain.PlanningCheck{{Turn: "demo", Task: "connect", Label: "Read session updates from big-ai", State: "failed"}}
		}
		if strings.Contains(path, "recovered") {
			s.Turns[0].Steps[0].LastInterruption = domain.ModelStream
			s.Turns[0].Steps[0].Retries = 1
		}
		if strings.Contains(path, "failure") {
			s.Turns[0].Stopped = "Provider finished: error"
			s.Turns[0].Steps[0].Output = &domain.ChatOutput{Finish: "error"}
		}
	} else if strings.Contains(path, "markdown") {
		s := g.planning.current
		s.Turns = []domain.ChatTurn{{ID: "demo", Input: "How did the workers perform?", Reply: "## Worker results\n\n1. **Prefill** improved on both nodes.\n2. *Evaluation* stayed steady.\n   - No retries needed.\n\n| Worker | Prefill | Eval |\n|:---|---:|---:|\n| trashcan0 | 46 | 12 |\n| big-ai | 110 | 38 |"}}
	} else if strings.Contains(path, "project-chat") {
		g.projects.store = layoutRegistry{}
		g.projects.rows = []domain.Project{{ID: "project", Name: "Apparat", Available: true}}
		selectTabThroughStrip(t, g, hud.TabProjects)
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		g.projects.workspace = workspacePanel{id: "project", mode: "conversation", agentThread: true, thread: g.planning.current.ID, threadTitle: "Release planning", choices: []domain.WorkspaceChoice{{State: "user", Label: "What needs my attention?"}, {State: "assistant", Label: "The build is waiting for your review."}, {State: "user", Label: "Show the latest result."}, {State: "pending", Label: "Saved to project · awaiting dispatch"}}}
		if strings.Contains(path, "draft") {
			g.openWorkspaceTab("chat", "threads")
		}
	} else if strings.Contains(path, "picker") {
		m := domain.ModelRef{Provider: "ollama", Name: "qwen3.5:4b", Digest: "build-a"}
		g.planning.picker = modelPicker{address: modelAddress{"", g.planning.current.ID}, loaded: true, settings: domain.ModelSettings{CanDefault: true, Session: m, Default: domain.ModelDefault{Model: m}}, options: []domain.ModelOption{{Model: m, Nodes: []string{"trashcan0"}}, {Model: domain.ModelRef{Provider: "ollama", Name: "qwen3.8-flash-next:125b-a6b-q4_K_M", Digest: "build-b"}, Nodes: []string{"trashcan0"}}}}
		g.openModels()
	} else if !strings.Contains(path, "empty") {
		attachPlanningTestStore(g)
		s := g.planning.current
		s.Description = "Review the cluster inference inventory and next steps"
		g.globalDraft = "What should I check before adding another model?"
		g.submitPlanning()
		_, err := s.Apply(s.Pending(), "Check the available memory on the worker and the size of the model you want to load.", true)
		if err != nil {
			t.Fatal(err)
		}
		g.globalDraft = "Show me the available workers."
		g.submitPlanning()
		s.acknowledged = true
	}
	if strings.Contains(path, "session-status") {
		s := g.planning.current
		g.planning.sessions = nil
		for _, state := range []string{"working", "question", "error", "done"} {
			session := &planningSession{ChatSession: domain.ChatSession{ChatHeader: domain.ChatHeader{ID: state, Description: map[string]string{"working": "Preparing the project report", "question": "Review terminal command", "error": "Interrupted worker request", "done": "Release notes"}[state], Started: s.Started, Updated: s.Started.Add(-time.Hour), Status: state}}}
			g.planning.sessions = append(g.planning.sessions, session)
		}
		g.planningPage("history")
		if strings.Contains(path, "notice") {
			g.planning.sync.checked = true
			g.planning.sync.readNotice = "Could not reach one worker to read session updates."
		}
	}
	if strings.Contains(path, "name-settings") {
		selectTabThroughStrip(t, g, hud.TabSettings)
		g.prefs.reveal = "session-names"
	}
	if strings.Contains(path, "decision-card") {
		captureDecisionFixture(g)
	}
	if strings.Contains(path, "terminal-") {
		attachPlanningTestStore(g)
		g.planning.current.TerminalHost = "test-device"
		_, pane := g.currentChatTerminal()
		pane.permission = "yolo"
		if strings.Contains(path, "approval") {
			pane.permission = "always-ask"
			pane.selected = g.planning.current.ID
			wait := &domain.ChatTerminalWait{Job: "command-job", CallID: "request", Command: "pwd", TimeoutSeconds: 1}
			if g.inWorkspace() {
				g.projects.workspace.terminalWait = wait
			} else {
				g.planning.current.Turns = []domain.ChatTurn{{ID: "turn", Input: "Show the working directory.", Steps: []domain.ChatStep{{Job: wait.Job, Wait: wait, Output: &domain.ChatOutput{Finish: "tool_calls"}}}}}
			}
		}
		pane.permissionPage = strings.Contains(path, "permissions")
		g.planning.current.scroll = 0
		g.planning.pane = nil
		pane.view = "split"
		pane.screen = "$ pwd\n/project"
		pane.state = "Running"
	}

	g.rebuildUI(g.shell.Snapshot())
	ebiten.SetWindowSize(w, h)
	c := &inventoryCapture{g: g, path: path}
	err := ebiten.RunGame(c)
	if err != nil || c.err != nil {
		t.Fatal(err, c.err)
	}
}

func TestBubbleActionsAndReturn(t *testing.T) {
	for _, size := range [][2]int{{390, 844}, {1920, 1080}} {
		g := horizontalGame()
		g.Layout(size[0], size[1])
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		s := g.planning.current
		source := "**Keep**  both spaces\n    and indentation."
		s.Turns = []domain.ChatTurn{{ID: "turn", Input: "question", Reply: source, Steps: []domain.ChatStep{{Output: &domain.ChatOutput{Finish: "stop", Metrics: map[string]float64{"eval_count": 5, "eval_duration": 1e9}}}}}}
		var copied string
		g.runtimeInfo.CopyText = func(s string) error {
			copied = s
			return nil
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		var button interface{ Click() }
		for _, f := range g.bodyTargets() {
			if strings.HasPrefix(focusLabel(f.w), "**Keep**") {
				button = f.w.(interface{ Click() })
			}
			if focusLabel(f.w) == "Copy message" {
				t.Fatal("actions visible before activation")
			}
		}
		if button == nil {
			t.Fatal("missing message")
		}
		button.Click()
		event.ExecuteDeferred()
		tools := g.planning.bubbles.current
		if tools == nil || tools.row.GetWidget().GetVisibility() != widget.Visibility_Show {
			t.Fatal("missing message actions")
		}
		fork := g.queryActions("Fork here", false)
		if len(fork.Choices) != 1 || fork.Choices[0].Address.Target != "fork" {
			t.Fatal("missing fork action on selected reply")
		}
		tools.copy()
		if copied != source {
			t.Fatal("copy changed original text")
		}
		g.bubbleText.pending = tools.passage
		g.selectPassage(0, 4)
		renderNavigation(g)
		selected := g.queryActions("Copy selection", false)
		if len(selected.Choices) != 1 || tools.passage.copy.GetWidget().Rect.Empty() {
			t.Fatal("selected passage copy unavailable")
		}
		tools.passage.copy.Click()
		event.ExecuteDeferred()
		if copied != "Keep" {
			t.Fatal("copied markup or the whole message")
		}
		g.bubbleText.clear()
		selected = g.queryActions("Copy selection", false)
		for _, match := range selected.Choices {
			if match.Address.Target == "copy-selection" {
				t.Fatal("stale selection action")
			}
		}
		g.globalDraft = "draft"
		tools.open()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if g.planning.page != "bubble-info" || len(g.planning.info.steps) != 1 {
			t.Fatal("missing info page")
		}
		g.planningBack()
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		checkBubbleReturn(t, g, tools.info.id)
		if g.planning.current != s || g.globalDraft != "draft" {
			t.Fatal("back lost conversation")
		}
		g.Close()
	}
}
func TestPreviewAboveGear(t *testing.T) {
	for _, size := range [][2]int{{390, 844}, {1920, 1080}} {
		g := horizontalGame()
		g.Layout(size[0], size[1])
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		s := g.planning.current
		s.Turns = []domain.ChatTurn{{ID: "turn", Input: "test", Steps: []domain.ChatStep{{Job: "job"}}}}
		s.acknowledged = true
		g.globalDraft = "next question"
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		p := &g.preview
		if p.body == nil || p.body.GetWidget().GetVisibility() != widget.Visibility_Hide {
			t.Fatal("queued preview should be hidden")
		}
		p.job, p.stage = "job", "Working on your prompt"
		g.paintChatPreview()
		field := g.globalField
		p.stage, p.text = "Generating reply", "First words of the reply."
		g.paintChatPreview()
		renderNavigation(g)
		if p.body.Label != p.text || p.lastChecklistStage != p.stage || p.updateChecklist == nil {
			t.Fatal("preview did not appear above progress row", size, p.body.GetWidget().Rect)
		}
		if g.globalField != field || g.globalDraft != "next question" {
			t.Fatal("preview reset the composer")
		}
		g.Close()
	}
}

func TestChatTerminalWorkspaceGeometry(t *testing.T) {
	for _, size := range [][2]int{{1916, 2124}, {390, 844}} {
		g := horizontalGame()
		g.Layout(size[0], size[1])
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		attachPlanningTestStore(g)
		g.planning.current.TerminalHost = "test-device"
		a, pane := g.currentChatTerminal()
		if pane.view != "split" || defaultChatView("android") != "" {
			t.Fatal("incorrect initial chat view")
		}
		pane.state = "Running"
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		divider := g.planning.divider.Rect
		surface := pane.surface.GetWidget().Rect
		composer := g.globalField.GetWidget().Rect
		delta := surface.Dx() - g.planning.pane.GetWidget().Rect.Dx()
		if delta < -1 || delta > 1 {
			t.Fatal("unequal default panes", surface, g.planning.pane.GetWidget().Rect)
		}
		if divider.Dy() < g.height/3 || divider.Max.Y != surface.Max.Y || !g.desktopPlanning() && divider.Max.Y > composer.Min.Y || surface.Dx() < 44 {
			t.Fatalf("viewport %v, divider %v, screen %v, composer %v", size, divider, surface, composer)
		}
		if g.desktopPlanning() {
			history := g.planning.historyPane.GetWidget().Rect
			if history.Dx()-surface.Dx() > 1 || surface.Dx()-history.Dx() > 1 || history.Max.X+windowMargin != g.planning.historyDivider.Rect.Min.X || surface.Min.X != divider.Max.X+windowMargin || composer.Min.X < g.planning.historyDivider.Rect.Max.X || composer.Max.X > divider.Min.X {
				t.Fatal("expected three equal panes with centered composer", history, divider, composer, surface)
			}
			g.resizePlanning(false, 30)
		} else {
			pane.split = g.planning.pane.GetWidget().Rect.Dx() + 30
		}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if g.planning.divider.Rect.Min.X != divider.Min.X+30 {
			t.Fatal("divider did not move", divider, g.planning.divider.Rect)
		}
		g.openChatPermissionModal(a, pane)
		if pane.modal == nil || g.planning.divider.Rect.Empty() {
			t.Fatal("lost split under modal")
		}
		g.closeChatPermissionPage()
		if g.ui.GetFocusedWidget() != pane.permissionButton {
			t.Fatal("permission focus was not restored")
		}
	}
}
