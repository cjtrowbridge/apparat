//go:build gui

// A lost transport must not replay input or move a display to another shell.
package gui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestTerminalRouteRecovery(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			g := renderedChatFixture(t, width, project)
			store := &terminalControlRecorder{planningTestStore: attachPlanningTestStore(g)}
			g.runtimeInfo.Queries = store
			a, p := g.currentChatTerminal()
			reset := func() {
				*p = chatTerminalPane{selected: "session", host: "origin", environment: "isolated", state: "Running", view: "terminal", permission: "always-ask", initialized: true, screen: "previous", queue: "unsent"}
				p.queueTarget = p.liveTarget(a)
			}
			drop := func(action, arg string, err error) {
				p.pending = make(chan workspaceReply, 1)
				p.pending <- workspaceReply{request: domain.WorkspaceRequest{Action: "chat-terminal-" + action, ID: p.selected, Argument: arg}, err: err}
				g.pollChatTerminal()
				if p.queue != "" || p.surface != nil || p.screen != "" {
					t.Fatal("failed request left live content", action)
				}
			}
			poll := func(want bool) {
				p.next = time.Time{}
				g.pollChatTerminal()
				if (p.pending != nil) != want {
					t.Fatal("unexpected recovery", width, project, p.state, want)
				}
				if want {
					r := <-p.pending
					if r.request.Action != "chat-terminal-screen" || r.request.ID != "session" || r.request.Argument != "" {
						t.Fatal("replayed mutation")
					}
					r.view = domain.WorkspaceView{Report: "fresh", Detail: "Running", Base: "origin", ComparedBase: "isolated"}
					p.pending <- r
				}
			}
			for _, op := range []string{"screen", "input", "resize"} {
				reset()
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				old := p.surface
				if old == nil {
					t.Fatal("no live screen")
				}
				drop(op, "", fmt.Errorf("worker: %w", domain.ErrUnavailable))
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				g.pollChatTerminal()
				if p.pending != nil || p.surface != nil {
					t.Fatal("input or retry before backoff")
				}
				poll(true)
				g.pollChatTerminal()
				if p.screen != "fresh" || p.state != "Running" || p.notice != "" {
					t.Fatal("did not resume")
				}
				old.enqueue("late")
				if p.queue != "" {
					t.Fatal("stale callback queued input")
				}
			}
			reset()
			drop("screen", "select", domain.ErrUnavailable)
			poll(false)
			for _, err := range []error{errors.New("permission denied"), errors.Join(domain.ErrWorkerDenied, io.EOF), errors.Join(context.Canceled, domain.ErrUnavailable)} {
				reset()
				drop("screen", "", err)
				poll(false)
			}
			for _, err := range []error{context.DeadlineExceeded, io.EOF, io.ErrUnexpectedEOF} {
				reset()
				drop("screen", "", err)
				poll(true)
				r := <-p.pending
				r.view.Base = "replacement"
				p.pending <- r
				g.pollChatTerminal()
				if p.screen != "" || p.host != "origin" || p.state == "Running" {
					t.Fatal("recovery accepted replacement host")
				}
				poll(false)
			}
			reset()
			drop("input", "never repeat", domain.ErrUnavailable)
			poll(true)
			drop("screen", "", fmt.Errorf("access withdrawn"))
			poll(false)
			reset()
			drop("screen", "", domain.ErrUnavailable)
			p.host = "changed"
			poll(false)
			reset()
			drop("screen", "", domain.ErrUnavailable)
			poll(true)
			p.selected = "another"
			g.pollChatTerminal()
			if p.screen != "" || p.selected != "another" {
				t.Fatal("late response crossed targets")
			}
			reset()
			for i := 0; i < 5; i++ {
				drop("screen", "", domain.ErrUnavailable)
				poll(i < 4)
			}
		}
	}
}

func TestGlobalTerminalViewport(t *testing.T) {
	g := renderedChatFixture(t, 390, "")
	a, pane := g.currentChatTerminal()
	pane.selected, pane.state, pane.screen = "trial", "Running", "fixture output"
	pane.host = "worker-0123456789012345678901234567890123456789012/01M7QZQGAVAVCRGVB7ET1A5QGV"
	draft := g.composerDraft(a)
	*draft = "keep draft"
	for _, view := range []string{"terminal", "split"} {
		pane.view = view
		for _, size := range [][2]int{{736, 336}, {390, 462}, {360, 520}, {390, 844}} {
			g.Layout(size[0], size[1])
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			rect := pane.surface.GetWidget().Rect
			if rect.Dy() < 44 || rect.Dx() < 44 || rect.Min.Y < 0 || rect.Max.Y > g.globalField.GetWidget().Rect.Min.Y {
				t.Errorf("%s %v terminal %v input %v", view, size, rect, g.globalField.GetWidget().Rect)
			}
			path := os.Getenv("APPARAT_GLOBAL_TERMINAL_PNG")
			if path != "" && os.Getenv("APPARAT_GLOBAL_TERMINAL_VIEW") == view && size[1] == 336 {
				capture := &inventoryCapture{g: g, path: path}
				err := ebiten.RunGame(capture)
				if err != nil || capture.err != nil {
					t.Fatal(err, capture.err)
				}
				return
			}
			if size[1] < 590 {
				for _, label := range []string{"Terminal sessions", "Terminal controls", "Paste", "Split chat and terminal"} {
					checkProjectBarFocus(t, g, label)
				}
			}
			if *draft != "keep draft" || pane.selected != "trial" {
				t.Fatal("resize changed draft or terminal")
			}
		}
	}
}

func TestCompactCommandReview(t *testing.T) {
	g := renderedChatFixture(t, 390, "")
	a, pane := g.currentChatTerminal()
	pane.selected, pane.state, pane.screen, pane.permission = a.session, "Running", "ready", "always-ask"
	w := &domain.ChatTerminalWait{Job: "first", CallID: "call", Command: "echo trial", TimeoutSeconds: 10}
	g.planning.current.Turns = []domain.ChatTurn{{ID: "turn", Input: "test", Steps: []domain.ChatStep{{Job: w.Job, Wait: w}}}}
	for _, view := range []string{"", "terminal", "split"} {
		pane.view = view
		for _, size := range [][2]int{{736, 336}, {390, 462}} {
			g.Layout(size[0], size[1])
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			approval := g.planning.reviewScroll.pane
			if approval == nil || approval.ViewRect().Dy() < 72 || approval.ViewRect().Max.Y > g.globalField.GetWidget().Rect.Min.Y || pane.approveButton == nil {
				t.Fatal("missing or overlapping command review", size, view)
			}
			checkProjectBarFocus(t, g, "Approve once")
			path := os.Getenv("APPARAT_GLOBAL_REVIEW_PNG")
			if path != "" && view == "terminal" && size[1] == 336 {
				capture := &inventoryCapture{g: g, path: path}
				err := ebiten.RunGame(capture)
				if err != nil || capture.err != nil {
					t.Fatal(err, capture.err)
				}
				return
			}
			if pane.decisionPending != nil {
				t.Fatal("focus approved a command")
			}
		}
	}
}

func (g *Game) composerPTTAligned(draft image.Rectangle, cx, cy int) bool {
	if g.height < 590 && !g.desktopPlanning() {
		send := g.planning.send.GetWidget().Rect
		return draft.Max.X <= send.Min.X && send.Max.X <= cx-pttRadius &&
			send.Min.Y == cy-pttRadius && send.Max.Y == cy+pttRadius
	}
	return draft.Max.Y <= cy-pttRadius && draft.Max.X <= cx
}

func TestLandscapeChatKeyboard(t *testing.T) {
	for _, project := range []string{"", "p"} {
		for _, view := range []string{"split", "terminal"} {
			g := renderedChatFixture(t, 736, project)
			g.runtimeInfo.CanvasFitsKeyboard = true
			a, pane := g.currentChatTerminal()
			pane.selected, pane.state, pane.screen, pane.view = "trial", "Running", "one\ntwo\nthree\nfour\n$ echo", view
			pane.caret = "6,4"
			draft := g.composerDraft(a)
			*draft = "separate draft"
			resize := func(height int) {
				g.Layout(736, height)
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
			}
			resize(336)
			for _, shell := range []bool{true, false} {
				field := g.globalField
				if project != "" {
					field = g.projects.workspace.composer.TextInput
				}
				if shell {
					field = pane.surface.TextInput
					y := pane.surface.ime.OnNewSession().CaretBounds.Min.Y
					if y != 0 {
						t.Errorf("terminal IME below top at %d", y)
					}
				}
				g.ui.SetFocusedWidget(field)
				for _, height := range []int{102, 111, 102} {
					resize(height)
					r := field.GetWidget().Rect
					x, _ := g.pttCenter()
					if g.ui.GetFocusedWidget() != field || !r.In(image.Rect(0, 0, x-pttRadius, height)) || r.Dy() < 72 || r.Dx() < 320 {
						t.Errorf("project=%q %s shell=%t editor=%v ptt=%d height=%d", project, view, shell, r, x, height)
					}
					if shell {
						e := pane.surface
						p := &e.output.passage
						y := r.Min.Y + 4 + 4*e.line - p.offsetY
						if !e.currentInput() || y+e.line > r.Max.Y || p.position(r.Min.X+4, y+1) != len("one\ntwo\nthree\nfour\n") {
							t.Fatal("last terminal row is not visible and selectable", y, r)
						}
						check := p.copy.GetWidget().Rect
						if check.Dy() < 44 || check.Min.X < r.Max.X || check.Max.X > x-pttRadius {
							t.Fatal("copy bounds", check)
						}
					}
					path := os.Getenv("APPARAT_IME_PNG")
					if path != "" && os.Getenv("APPARAT_IME_SCOPE") == project && os.Getenv("APPARAT_IME_SHELL") == fmt.Sprint(shell) {
						capture := &inventoryCapture{g: g, path: path}
						err := ebiten.RunGame(capture)
						if err != nil || capture.err != nil {
							t.Fatal(err, capture.err)
						}
						return
					}
				}
				if shell {
					g.runtimeInfo.PasteText = func() (string, error) {
						return "marker", nil
					}
					pane.surface.paste()
					if pane.queue != "marker" || pane.queueTarget != pane.liveTarget(a) || *draft != "separate draft" {
						t.Fatal("paste crossed editor boundary")
					}
					pane.queue = ""
				}
				g.focusStrip()
				resize(336)
				if g.tabButtonCount == 0 || *draft != "separate draft" || pane.queue != "" || pane.selected != "trial" {
					t.Fatal("dismissal changed chat or terminal")
				}
			}
		}
	}
}

func TestWorkspaceTerminalFailure(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := renderedChatFixture(t, width, "p")
		w := &g.projects.workspace
		for _, op := range []string{"screen", "history", "input"} {
			*w = workspacePanel{id: "p", mode: "terminal-session", runID: "first", terminalDraft: "draft", report: "prior"}
			if op == "history" {
				w.mode = "terminal-history"
			}
			q := domain.WorkspaceRequest{Action: "terminal-" + op, ProjectID: "p", ID: "first"}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			old := g.terminalOutput
			if old == nil {
				t.Fatal("missing initial output")
			}
			g.applyWorkspace(&workspaceReply{request: q, err: errors.New("local operation unavailable")})
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			if old.current() || g.terminalOutput != nil || w.report == "" || w.report == "local operation unavailable" || w.terminalDraft != "draft" || g.projects.pending != nil {
				t.Fatal("failed operation exposed stale output or replayed input", width, op)
			}
			q.Action = "terminal-screen"
			g.applyWorkspace(&workspaceReply{request: q, view: domain.WorkspaceView{Detail: "Running", Report: "fresh"}})
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			if g.terminalOutput == nil || old.current() || w.report != "fresh" || w.terminalDraft != "draft" {
				t.Fatal("refresh lost draft or reused selection", width, op)
			}
		}
	}
}

func TestChatTerminalPicker(t *testing.T) {
	for _, project := range []string{"", "p"} {
		for _, width := range []int{360, 390, 720, 1280} {
			g := renderedChatFixture(t, width, project)
			store := &terminalControlRecorder{planningTestStore: attachPlanningTestStore(g)}
			g.runtimeInfo.Queries = store
			a, pane := g.currentChatTerminal()
			pane.view = "split"
			for _, hosts := range []bool{false, true} {
				if hosts && project != "" {
					continue
				}
				pane.hosts, pane.chooser = hosts, !hosts
				const id = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
				first := domain.WorkspaceChoice{ID: "01ARZ3NDEKTSV4RRFFQ69G5FAW", Label: "01ARZ3NDEKTSV4RRFFQ69G5FAW · Ended"}
				last := domain.WorkspaceChoice{ID: id, Label: id + " · Running"}
				action, target, arg := "chat-terminal-screen", id, "select"
				if hosts {
					first.Label = "First worker / Short project"
					last.Label = "Second worker / Long-project-name-without-any-spaces"
					action, target, arg = "chat-terminal-bind", "", id
				}
				pane.choices = []domain.WorkspaceChoice{first, last}
				g.rebuildUI(g.shell.Snapshot())
				renderNavigation(g)
				if project != "" {
					checkProjectBarFocus(t, g, "Refresh conversation")
				}
				if g.planning.meter.GetWidget().Rect.Overlaps(g.planning.pttSlot.Rect) {
					t.Errorf("meter %v overlaps PTT %v", g.planning.meter.GetWidget().Rect, g.planning.pttSlot.Rect)
				}
				checkProjectBarFocus(t, g, first.Label)
				g.moveFocus(image.Pt(0, 1))
				renderNavigation(g)
				focus := g.nav.target
				if focusLabel(focus.w) != last.Label || focus.pane == nil {
					t.Fatalf("missing next choice at %d project=%v hosts=%v", width, project != "", hosts)
				}
				b := focus.w.(*widget.Button)
				if strings.Join(strings.Fields(b.Text().Label), "") != strings.Join(strings.Fields(last.Label), "") {
					t.Fatal("terminal choice lost text")
				}
				w, h := b.PreferredSize()
				r := b.GetWidget().Rect
				if w > g.terminalPaneWidth(a, pane) || r.Dy() < max(44, h) || !r.In(focus.pane.ViewRect().Inset(-1)) {
					t.Errorf("choice %d×%d at %v outside %v", w, h, r, focus.pane.ViewRect())
				}
				if width == 360 && hosts {
					g.tabScroll.ScrollLeft = 0
					g.scrollTabStripBy(-80)
					renderNavigation(g)
					if g.tabScroll.ScrollLeft <= 0 {
						t.Fatal("terminal chooser blocked the overflowing tab strip")
					}
				}
				path := os.Getenv("APPARAT_PICKER_PNG")
				if path != "" && os.Getenv("APPARAT_PICKER_CASE") == fmt.Sprintf("%d-%s-%t", width, project, hosts) {
					capture := &inventoryCapture{g: g, path: path}
					err := ebiten.RunGame(capture)
					if err != nil || capture.err != nil {
						t.Fatal(err, capture.err)
					}
					return
				}
				store.calls = 0
				g.activateFocus()
				event.ExecuteDeferred()
				if pane.pending == nil {
					t.Fatal("no terminal choice request")
				}
				<-pane.pending
				pane.pending = nil
				if store.calls != 1 || store.request.Action != action || store.request.ID != target || store.request.Argument != arg {
					t.Fatal("terminal choice changed during activation")
				}
			}
		}
	}
}
