//go:build gui

// Exercises context selection in the rendered chooser at phone and desktop widths.
// Optional PNG evidence captures the same modal used for keyboard and touch.
package gui

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestRenderedContextSelection(t *testing.T) {
	for _, width := range []int{390, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			g := horizontalGame()
			defer g.Close()
			g.Layout(width, 844)
			selectTabThroughStrip(t, g, hud.TabGlobalSession)
			a, pane := g.currentChatTerminal()
			if width == 390 {
				pane.view = ""
			}
			model := domain.ModelRef{Provider: "ollama", Name: "fixture"}
			g.planning.picker = modelPicker{address: a, loaded: true, settings: domain.ModelSettings{Session: model, CanDefault: true, Default: domain.ModelDefault{ContextSize: 16384}}, options: []domain.ModelOption{{Model: model, ContextTokens: 65536}}}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			open := hud.ActionAddress{Operation: "open", Kind: "context-size-picker", Target: a.session}
			g.invokeAction(open)
			renderNavigation(g)
			if g.actions.panelTitle != "Context size" || !g.actions.pane.GetWidget().Rect.In(g.choiceBounds()) {
				t.Fatal("context chooser outside chat")
			}
			sizeFound := false
			for _, choice := range g.actions.choices {
				if choice.Address.Target == "32768" {
					g.invokeAction(choice.Address)
					sizeFound = true
					break
				}
			}
			if !sizeFound || len(g.actions.choices) != 2 {
				t.Fatal("missing scope choices")
			}
			g.invokeAction(g.actions.choices[0].Address)
			g.rebuildUI(g.shell.Snapshot())
			if g.chatContextSize(a) != 32768 || g.planning.meter.limit() != 32768 {
				t.Fatal("chat context override did not reach meter")
			}
			renderNavigation(g)
			g.invokeAction(open)
			renderNavigation(g)
			if g.choiceBounds().Empty() {
				t.Fatal("empty context chooser")
			}
			capture := os.Getenv("APPARAT_CONTEXT_PICKER_PNG")
			if capture != "" {
				ebiten.SetWindowSize(width, 844)
				frame := &inventoryCapture{g: g, path: capture}
				err := ebiten.RunGame(frame)
				if err != nil || frame.err != nil {
					t.Fatal(err, frame.err)
				}
			}
			g.invokeAction(g.actions.choices[0].Address)
			g.planning.picker.settings.Default.ContextSize = 65536
			if g.chatContextSize(a) != 65536 {
				t.Fatal("restored inheritance missed scope default change")
			}
		})
	}
}

func (s *planningTestStore) DecideChatTerminal(_ context.Context, a domain.ChatAddress, call string, d domain.TerminalDecision) error {
	s.saved = domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Input: call, Decision: &d}
	return nil
}

func TestRunAttachmentComposer(t *testing.T) {
	for _, size := range [][2]int{{390, 462}, {390, 844}, {1280, 900}} {
		g := horizontalGame()
		t.Cleanup(g.Close)
		g.Layout(size[0], size[1])
		f := &g.projects
		f.store = layoutRegistry{}
		const project = "worker-fixture/project"
		f.rows = []domain.Project{{ID: project, Name: "fixture", Available: true}}
		selectTabThroughStrip(t, g, hud.TabProjects)
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		g.runtimeInfo.Queries = &outputRecorder{}
		w := &f.workspace
		const thread = "01M00000000000000000000002"
		*w = workspacePanel{id: project, mode: "conversation", dir: ".", thread: thread, chatDraft: true, agentThread: true, message: "draft"}
		find := func(label string) *widget.Button {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			for _, target := range g.bodyTargets() {
				if focusLabel(target.w) == label {
					return target.w.(*widget.Button)
				}
			}
			t.Fatal("missing button", size, label)
			return nil
		}
		receive := func(action string) *workspaceReply {
			f.workers.Wait()
			if f.pending == nil {
				t.Fatal("missing request", size, action)
			}
			r := (<-f.pending).workspace
			f.pending = nil
			if r == nil || r.request.Action != action || r.request.ProjectID != project || r.request.Thread != thread {
				t.Fatal("wrong conversation or operation", size, action)
			}
			return r
		}
		button := find("Attach a run")
		query := g.queryActions("attach a run", false)
		if !query.Exact || len(query.Choices) != 1 {
			t.Fatal("missing picker action", size)
		}
		w.thread = "01M00000000000000000000003"
		button.Click()
		event.ExecuteDeferred()
		g.invokeAction(query.Choices[0].Address)
		if f.pending != nil || g.actions.prompt == "" {
			t.Fatal("stale conversation entered picker")
		}
		g.closeActionScreen()
		w.thread = thread
		g.voiceCommand("open attach a run")
		row := domain.WorkspaceChoice{ID: "01M00000000000000000000001", Label: "Snapshot"}
		r := receive("runs")
		r.view.Choices = []domain.WorkspaceChoice{row}
		g.applyWorkspace(r)
		snapshot := find("Snapshot")
		center, _ := g.pttCenter()
		if snapshot.GetWidget().Rect.Max.X > center-pttRadius {
			t.Error("run row enters microphone column", size, snapshot.GetWidget().Rect, center)
		}
		snapshot.Click()
		event.ExecuteDeferred()
		if w.attachment != row.ID || w.message != "draft" || f.pending != nil {
			t.Fatal("selection changed draft or posted", size)
		}
		find("Send").Click()
		event.ExecuteDeferred()
		r = receive("agent-post")
		if r.request.RelatedRun != row.ID || r.request.Argument != "draft" || r.request.ID != thread {
			t.Fatal("wrong run or turn", size)
		}
		r.err = context.DeadlineExceeded
		g.applyWorkspace(r)
		if w.attachment != row.ID || w.message != "draft" {
			t.Fatal("temporary outage lost selection", size)
		}
		f.chatRead = make(chan workspaceReply, 1)
		f.chatRead <- workspaceReply{request: r.request, view: domain.WorkspaceView{Choices: []domain.WorkspaceChoice{row}}}
		r.err = httpapi.ErrDenied
		g.applyWorkspace(r)
		if w.attachment != "" || w.attachmentLabel != "" || w.message != "draft" || f.chatRead != nil {
			t.Error("denied submission retained a protected run or lost draft", size)
		}
		w.chatDraft = false
		w.attachment, w.attachmentLabel = row.ID, row.Label
		w.choices = []domain.WorkspaceChoice{row}
		w.threadTitle = "private"
		f.chatRead = make(chan workspaceReply, 1)
		f.chatRead <- workspaceReply{request: domain.WorkspaceRequest{Action: "agent-chat", ProjectID: project, Thread: thread}, err: httpapi.ErrDenied}
		g.pollProjectConversation()
		if w.threadTitle != "" || len(w.choices) != 0 || w.attachmentLabel != "" || w.message != "draft" || w.readIssue == "" {
			t.Error("background denial did not remove owner data or retain the draft", size)
		}
	}
}

// A slow owner can acknowledge a previous post while the user edits the next draft.
func TestProjectDraftDuringPost(t *testing.T) {
	for _, action := range []string{"post", "agent-post"} {
		t.Run(action, func(t *testing.T) {
			g := horizontalGame()
			defer g.Close()
			w := &g.projects.workspace
			q := domain.WorkspaceRequest{ProjectID: "p", Thread: "saved", ID: "turn", Action: action, Argument: "first", RelatedRun: "before"}
			for _, changed := range []bool{false, true} {
				*w = workspacePanel{id: q.ProjectID, mode: "conversation", thread: q.Thread, message: q.Argument, argument: q.Argument, attachment: q.RelatedRun, attachmentLabel: "previous", lastChatRequest: q}
				if changed {
					w.message = "next\nline"
					w.attachment, w.attachmentLabel = "after", "new"
				}
				g.applyWorkspace(&workspaceReply{request: q, err: context.DeadlineExceeded})
				if w.message == "" || w.lastChatRequest.ID != q.ID || w.attachment == "" {
					t.Fatal("lost pending draft or retry identity")
				}
				g.applyWorkspace(&workspaceReply{request: q})
				if changed && (w.message != "next\nline" || w.attachment != "after" || w.attachmentLabel != "new") {
					t.Fatal("acknowledgement cleared later edits")
				}
				if !changed && (w.message != "" || w.attachment != "" || w.attachmentLabel != "") {
					t.Fatal("submitted text or attachment stayed selected")
				}
				if w.lastChatRequest.ID != "" || w.argument != "" {
					t.Fatal("completed request retained staged text")
				}
			}
		})
	}
}
