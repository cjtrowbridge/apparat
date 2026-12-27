//go:build gui

// Presents the local workspace through the Projects detail pane.
// Requests and results carry the selected project ID across the async boundary.
package gui

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
)

type workspaceStore interface {
	Workspace(context.Context, domain.WorkspaceRequest) (domain.WorkspaceView, error)
}
type workspaceReply struct {
	request domain.WorkspaceRequest
	view    domain.WorkspaceView
	err     error
}
type workspacePanel struct {
	composer                                     *documentSurface
	drafts                                       map[draftKey]projectDraft
	info                                         bubbleInspector
	contextOverride                              int
	thinkingOverride                             domain.ThinkingLevel
	contextUsage                                 domain.ContextUsage
	historyCursor, taskBase                      string
	readingChat                                  string
	readIssue                                    string
	terminalWait                                 *domain.ChatTerminalWait
	lastChatRequest                              domain.WorkspaceRequest
	unconfirmed                                  documentSave
	agentThread, chatDraft                       bool
	threadTitle, terminalDraft                   string
	cursor                                       string
	virtualDirs                                  map[string]bool
	outputDetails                                string
	layout                                       workspaceLayout
	thread                                       string
	choices                                      []domain.WorkspaceChoice
	choiceAction                                 string
	selected                                     domain.WorkspaceChoice
	attachment, attachmentLabel, message         string
	readOnly, editing, chatError                 bool
	change                                       domain.WorkspaceChange
	changes                                      []domain.WorkspaceChange
	id, dir, path, base, report, argument, runID string
	mode, confirmation                           string
	entries                                      []domain.WorkspaceEntry
	lines                                        []string
	page                                         int
	originalBase, original, compared             string
	surface                                      *documentSurface
}

func (w *workspacePanel) baseRequest(action string, level domain.ThinkingLevel) domain.WorkspaceRequest {
	if strings.HasPrefix(action, "terminal-") {
		return w.terminalRequest(action)
	}
	file := w.path
	if file == "" {
		file = w.dir
	}
	return domain.WorkspaceRequest{Approved: action == "run", ProjectID: w.id, Action: action, ContextOverride: w.contextOverride, ThinkingOverride: level, Path: file, Base: w.base, Thread: w.thread, Text: strings.Join(w.lines, "\n"), Argument: w.argument}
}

func (g *Game) workspaceRequest(action string) {
	g.workspaceRequestWithThinking(action, g.projects.workspace.thinkingOverride)
}
func (g *Game) workspaceRequestWithThinking(action string, level domain.ThinkingLevel) {
	w := &g.projects.workspace
	store, ok := g.runtimeInfo.Queries.(workspaceStore)
	if !ok {
		w.readIssue = "Workspace storage is unavailable."
		g.layoutDirty = true
		return
	}
	if g.projects.pending != nil {
		return
	}
	q := w.baseRequest(action, level)
	if action == "post" || action == "post-with-run" {
		pane := g.planning.terminals[modelAddress{w.id, w.thread}]
		if pane != nil {
			q.Bindings.Terminal, q.Bindings.Permission = pane.selected, pane.permission
		}
		q.Bindings.Mode = g.chatShellMode(modelAddress{project: w.id, session: w.thread})
		q.Model = g.planning.picker.settings.Session
	}
	if action == "post-with-run" {
		q.Action = "post"
		q.RelatedRun = w.attachment
	}
	if w.chatDraft && !w.agentThread && q.Action == "post" {
		q.Thread += " " + domain.PromptTitle(q.Argument, 100-len(q.Thread)-1)
	}
	if w.agentThread {
		switch q.Action {
		case "chat":
			q.Action = "agent-chat"
		case "post":
			q.Action = "agent-post"
			q.ContextSize = g.chatContextSize(modelAddress{w.id, w.thread})
			q.Thinking = g.chatThinking(modelAddress{project: w.id, session: w.thread}, q.Model)
			q.Knowledge = g.chatKnowledge(false)
		}
	}
	switch action {
	case "older-sessions":
		q.Action = "threads"
		q.Known = w.cursor
	case "list":
		q.Argument = ""
		q.Path = w.dir
	case "rebase":
		q.Argument = w.compared
	case "create", "mkdir":
		q.Path = path.Join(w.dir, w.argument)
	case "agent-rename":
		q.Base = w.threadTitle
	case "run":
		q.ID, q.Known = w.runID, w.taskBase
	case "agent-create", "save", "post", "post-with-run":
		if action == "save" && w.unconfirmed.matches(q) {
			q.ID = w.unconfirmed.id
		} else {
			q.ID, _ = domain.NewID(time.Now(), nil)
		}
	case "artifact", "delete-artifact":
		q.ID = strings.TrimSpace(w.argument)
		if action == "delete-artifact" {
			q.ID = w.runID
		}
		if q.ID == "" {
			q.ID = w.runID
		}
	}
	if action == "next-directory" {
		q.Action = "list"
		q.Argument = w.cursor
		q.Path = w.dir
	}
	if w.chatDraft && q.Action == "agent-post" {
		q.ID = w.thread
	}
	if q.Action == "agent-create" || q.Action == "agent-post" || q.Action == "post" {
		previous := w.lastChatRequest
		if previous.Action == q.Action && previous.Thread == q.Thread && previous.Argument == q.Argument && previous.RelatedRun == q.RelatedRun && previous.Model == q.Model {
			q.ID = previous.ID
		}
		w.lastChatRequest = q
	}
	switch q.Action {
	case "threads", "agent-chat", "chat":
		w.readingChat = q.Action
		w.readIssue = ""
	}
	virtual := action == "list" && w.virtualDirs[q.Path]
	w.confirmation = ""
	g.projectWork(func(ctx context.Context) projectResult {
		var view domain.WorkspaceView
		var err error
		if !virtual {
			view, err = store.Workspace(ctx, q)
		}
		result := projectResult{workspace: &workspaceReply{q, view, err}}
		switch q.Action {
		case "commit", "switch", "save", "create", "delete", "move":
			if err == nil && g.projects.store != nil && (q.Action == "switch" || q.Action == "commit") {
				result.rows, err = g.projects.store.Projects(ctx)
				result.reload = err == nil
				result.defaultAccount, _ = g.projects.store.ProjectDefault(ctx)
			}
		}
		return result
	})
}
func (g *Game) applyWorkspace(r *workspaceReply) {
	w := &g.projects.workspace
	if w.id != r.request.ProjectID || (r.request.Action == "agent-thinking" || r.request.Action == "agent-context") && w.thread != r.request.Thread {
		return
	}
	review := r.request.Action == "compare" || r.request.Action == "rebase"
	if review && (!w.editing || w.path != r.request.Path || w.base != r.request.Base) {
		return
	}
	if r.request.Action == w.readingChat {
		w.readingChat = ""
		w.readIssue = g.workspaceReadIssue(r.err)
	}
	w.chatError = r.err != nil
	if r.request.Action == "save" {
		w.unconfirmed = documentSave{}
		if w.editing && errors.Is(r.err, domain.ErrSaveUnconfirmed) {
			w.rememberSave(r.request)
		}
	}
	if r.err != nil {
		if r.request.Action == "list" || r.request.Action == "read" && errors.Is(r.err, httpapi.ErrDenied) {
			g.stopFolderCheck()
			w.entries = nil
			w.changes = nil
			w.cursor = ""
			if errors.Is(r.err, httpapi.ErrDenied) {
				w.lines = nil
				w.base = ""
				w.path = ""
				w.mode = "files"
				w.readOnly = true
			}
		}
		if errors.Is(r.err, httpapi.ErrDenied) {
			g.clearDeniedWorkspaceRows()
			switch r.request.Action {
			case "terminal-list", "terminal-history", "terminal-screen":
				g.withdrawWorkspaceTerminal()
			}
		}
		w.report = r.err.Error()
		if strings.HasPrefix(r.request.Action, "terminal-") {
			g.terminalOutput = nil
			w.report = workspaceTerminalFailure(r.request.Action, r.err)
		}
		if r.request.Action == "save" {
			w.report = documentSaveFailure(r.request.ProjectID, r.err)
		}
		if review || r.request.Action == "save" {
			w.compared = ""
			if r.request.Action == "rebase" {
				w.report = "Could not update the draft revision. Compare with the saved file again. " + w.report
			}
		}
		return
	}
	q, v := r.request, r.view
	if q.Action == "agent-create" || q.Action == "agent-post" || q.Action == "post" {
		w.lastChatRequest = domain.WorkspaceRequest{}
	}
	w.report = v.Report
	if review && v.ReadOnly {
		w.freezeDocument()
		return
	}
	// Review may return an older persisted draft while the editor is still accepting input.
	if v.Editing {
		w.readOnly = v.ReadOnly
	}
	if v.Editing && !review {
		w.lines = strings.Split(v.Text, "\n")
		w.path = q.Path
		w.base = v.Base
		w.mode = "file"
	}
	switch q.Action {
	case "terminal-list", "terminal-history", "terminal-start", "terminal-stop", "terminal-take", "terminal-input", "terminal-screen", "terminal-resize":
		w.applyTerminal(q, v)
	case "changes":
		w.changes = v.Changes
	case "review":
		w.base = v.Base
	case "read", "create", "discard":
		w.unconfirmed = documentSave{}
		if w.surface != nil {
			w.surface.ime.Cancel()
		}
		w.editing = false
		w.compared = ""
		w.surface = nil
	case "compare":
		w.compared = v.ComparedBase
	case "rebase":
		w.unconfirmed = documentSave{}
		w.compared = ""
		w.base = v.Base
	case "stage", "stage-deletion", "unstage", "commit", "switch", "resolve", "delete":
		g.workspaceGo("changes", "changes")
	case "threads", "tasks", "runs":
		w.historyCursor, w.taskBase = q.Known, v.Base
		w.cursor = v.Cursor
		w.choices = v.Choices
	case "agent-create":
		w.setThread(v.Base, true)
		w.chatDraft = false
		w.threadTitle = v.Detail
		w.mode = "conversation"
		w.choices = v.Choices
	case "agent-chat", "agent-context", "agent-thinking", "agent-rename", "agent-post":
		w.contextOverride = v.ContextOverride
		w.thinkingOverride = v.ThinkingOverride
		w.contextUsage = v.ContextUsage
		w.terminalWait = v.TerminalWait
		w.mode = "conversation"
		w.choices = v.Choices
		w.threadTitle = v.Detail
		if q.Action == "agent-post" {
			w.acknowledgePost(q)
		}
	case "chat":
		w.choices = v.Choices
	case "post":
		w.acknowledgePost(q)
		w.thread = q.Thread
		w.threadTitle = domain.LocalThreadChoice(q.Thread).Label
		w.choices = v.Choices
		for i, p := range g.projects.rows {
			if p.ID == q.ProjectID {
				thread := q.Thread
				if thread == "" {
					thread = "General"
				}
				item := domain.LocalThreadChoice(thread)
				if !slices.Contains(p.Threads, item) {
					g.projects.rows[i].Threads = append(p.Threads, item)
				}
				break
			}
		}
	case "artifact":
		w.outputDetails = v.Detail
		w.mode = "output"
		w.runID = q.ID
	case "delete-artifact":
		g.workspaceGo("runs", "runs")
	case "save":
		w.editing = false
		if w.surface != nil {
			w.surface.ime.Cancel()
		}
		w.surface = nil
		w.dir = path.Dir(q.Path)
		g.workspaceGo("files", "list")
	case "list":
		// A successful explicit reload after re-grant may watch this path again.
		if g.projects.live.cancel != nil && g.projects.live.dirty == nil {
			g.projects.live = liveDirectory{}
		}
		if q.Argument == "" {
			w.changes = nil
			w.entries = v.Entries
			w.page = 0
			g.startDirectoryStatus(q)
		} else {
			w.entries = v.Entries
			w.page = 0
		}
		w.cursor = v.Cursor
		w.mode = "files"
		w.path = ""
		w.lines = nil
	case "move", "mkdir":
		w.dir = path.Dir(q.Path)
		g.workspaceRequest("list")
	case "run":
		w.runID = q.ID
		w.argument = q.ID
		w.selected.State = "completed"
		w.selected.Detail = ""
		w.mode = "result"
	}
}
func (g *Game) workspaceControlsFor(c *widget.Container, id string) bool {
	w := &g.projects.workspace
	if w.id != id || w.mode == "registration" {
		return false
	}
	g.workspaceScreen(c, w)
	if workspaceRead(w) != "" {
		g.projectButton(c, "Refresh", g.refreshWorkspace)
	}
	return true
}
func (g *Game) workspaceBrowser(c *widget.Container, w *workspacePanel) {
	g.directoryListing(c, w)
}
func (g *Game) keepEditingDraft(w *workspacePanel) bool {
	store, ok := g.runtimeInfo.Queries.(workspaceStore)
	if !ok {
		return false
	}
	q := domain.WorkspaceRequest{ProjectID: w.id, Action: "draft", Path: w.path, Base: w.base, Thread: w.thread, Text: strings.Join(w.lines, "\n")}
	_, err := store.Workspace(g.projects.ctx, q)
	if err != nil {
		w.report = "Draft could not be saved: " + err.Error()
		g.layoutDirty = true
	}
	return err == nil
}
