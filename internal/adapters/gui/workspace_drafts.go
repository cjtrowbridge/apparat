//go:build gui

// Hold unsent project input only for the lifetime of this workspace display.
// No transcript, terminal permission, clipboard or editor widget is transferred.
package gui

import (
	"slices"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type draftKey struct {
	id    string
	agent bool
}

type projectDraft struct {
	message, run, label string
	unposted            bool
	retry               domain.WorkspaceRequest
}

func (w *workspacePanel) currentDraft() projectDraft {
	q := w.lastChatRequest
	// Only retain fields used to recognize a retry. Workspace requests can
	// also contain an unrelated file buffer and terminal bindings.
	retry := domain.WorkspaceRequest{}
	if q.Action == "agent-post" || q.Action == "post" {
		retry = domain.WorkspaceRequest{Action: q.Action, Thread: q.Thread, ID: q.ID, Argument: q.Argument, RelatedRun: q.RelatedRun, Model: q.Model}
	}
	return projectDraft{w.message, w.attachment, w.attachmentLabel, w.chatDraft, retry}
}

func (w *workspacePanel) setThread(name string, agent bool) {
	if w.thread == name && w.agentThread == agent {
		return
	}
	if w.thread != "" && (w.message != "" || w.attachment != "") {
		if w.drafts == nil {
			w.drafts = make(map[draftKey]projectDraft)
		}
		w.drafts[draftKey{w.thread, w.agentThread}] = w.currentDraft()
	}
	key := draftKey{name, agent}
	next := w.drafts[key]
	delete(w.drafts, key)
	w.detachComposer()
	w.thread, w.agentThread = name, agent
	w.contextOverride = 0
	w.thinkingOverride = ""
	w.contextUsage = domain.ContextUsage{}
	w.terminalWait = nil
	w.choices = nil
	w.message, w.attachment, w.attachmentLabel = next.message, next.run, next.label
	w.lastChatRequest = next.retry
}

func (w *workspacePanel) withdrawDraftRuns() {
	w.lastChatRequest = domain.WorkspaceRequest{}
	for key, d := range w.drafts {
		d.run, d.label = "", ""
		d.retry = domain.WorkspaceRequest{}
		if d.message == "" {
			delete(w.drafts, key)
		} else {
			w.drafts[key] = d
		}
	}
}

// Unposted sessions have no owner row yet. Never expose their text as a title.
// Suppress a local entry when the owner's page already confirms its ID.
func (g *Game) unpostedThreads(project string) []draftKey {
	w := &g.projects.workspace
	if w.id != project || w.mode != "chat" || !g.inWorkspace() || g.projects.pending != nil || g.projects.withdrawnProject == project || w.readingChat != "" || w.readIssue != "" {
		return nil
	}
	var keys []draftKey
	add := func(k draftKey) {
		if !domain.ValidID(k.id) {
			return
		}
		for _, row := range w.choices {
			if row.ID == k.id || !k.agent && strings.HasPrefix(row.ID, k.id+" ") {
				return
			}
		}
		keys = append(keys, k)
	}
	if w.chatDraft && (w.message != "" || w.attachment != "") {
		add(draftKey{w.thread, w.agentThread})
	}
	for k, d := range w.drafts {
		if d.unposted {
			add(k)
		}
	}
	slices.SortFunc(keys, func(a, b draftKey) int {
		return strings.Compare(b.id, a.id)
	})
	return keys
}

func (k draftKey) title() string {
	when, _ := domain.ChatTime(k.id)
	return "Unsent draft · " + when.Local().Format("Jan 2 15:04:05") + " · " + k.id[len(k.id)-5:]
}

func (g *Game) resumeProjectDraft(project string, key draftKey) {
	if !slices.Contains(g.unpostedThreads(project), key) {
		return
	}
	w := &g.projects.workspace
	w.setThread(key.id, key.agent)
	w.threadTitle = "New conversation"
	w.chatDraft = true
	w.chatError = false
	g.workspaceGo("conversation", "")
}

func (g *Game) registerProjectDrafts(add registerAction, project, path string) {
	for _, key := range g.unpostedThreads(project) {
		add("chat-draft", project, key.id, key.title(), path+" / Chat / "+key.title(), func() {
			g.resumeProjectDraft(project, key)
		})
	}
}

// The address of workspace.message is reused when the user switches sessions.
// Never let an IME commit from a detached surface mutate its replacement.
func (e *documentSurface) currentDraftEditor() bool {
	if e.game == nil {
		return true
	}
	w := &e.game.projects.workspace
	return e.draft != &w.message || e == w.composer
}

func (w *workspacePanel) detachComposer() {
	editor := w.composer
	w.composer = nil
	if editor != nil {
		editor.ime.Cancel()
	}
}

func (w *workspacePanel) clearConversationDrafts() {
	w.detachComposer()
	w.drafts = nil
	w.message, w.attachment, w.attachmentLabel = "", "", ""
	w.lastChatRequest = domain.WorkspaceRequest{}
}
