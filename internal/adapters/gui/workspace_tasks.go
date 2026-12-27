//go:build gui

// Presents project tasks, artifacts and local chat in the workspace detail pane.
// Each selected item retains its owning project when navigating back.
package gui

import (
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Keep ordinary numbers and words together. Only split identifiers wider than the pane.
func (g *Game) taskMetadata(value string) *widget.Text {
	return g.detailText(fitPolicyWords(value, *g.theme.ButtonTheme.TextFace, int(g.detailTextMaxWidth())))
}

func (g *Game) taskChatScreen(c *widget.Container, w *workspacePanel) {
	goTo := func(label, mode, action string) {
		g.projectButton(c, label, func() {
			g.workspaceGo(mode, action)
		})
	}
	switch w.mode {
	case "tasks", "runs", "attachments":
		project, mode, thread := w.id, w.mode, w.thread
		revision, cursor, rows := w.taskBase, w.cursor, w.choices
		current := func() bool {
			return g.projects.pending == nil && g.projects.withdrawnProject != project && g.inWorkspace() &&
				w.id == project && mode == w.mode && thread == w.thread && revision == w.taskBase && cursor == w.cursor &&
				len(rows) == len(w.choices) && (len(rows) == 0 || &rows[0] == &w.choices[0])
		}
		for index, item := range rows {
			g.workspaceRow(c, item.Label, func() {
				if !current() || item != w.choices[index] {
					return
				}
				switch w.mode {
				case "attachments":
					w.attachment = item.ID
					w.attachmentLabel = item.Label
					g.workspaceGo("conversation", "chat")
				case "tasks":
					g.openTaskReview(item)
				case "runs":
					w.selected = item
					w.runID = item.ID
					g.workspaceGo("result", "")
				}
			})
		}
		if w.mode != "tasks" && w.cursor != "" {
			g.projectButton(c, "Older runs", func() {
				if !current() {
					return
				}
				w.argument = cursor
				g.workspaceRequest("runs")
			})
		}
		if w.mode == "tasks" {
			if w.cursor != "" {
				g.projectButton(c, "Next task page", func() {
					if !current() {
						return
					}
					w.argument = cursor
					g.workspaceRequest("tasks")
				})
			}
			goTo("Run history", "runs", "runs")
		}
	case "task":
		c.AddChild(g.taskMetadata(w.selected.Label))
		c.AddChild(g.taskMetadata(w.selected.Detail))
		if w.selected.State == "definition" {
			return
		}
		project, run, task := w.id, w.runID, w.selected.ID
		button := g.projectButton(c, "Run", func() {
			if g.canRunTask(project, run, task) {
				w.argument = task
				g.workspaceRequest("run")
			}
		})
		button.GetWidget().CustomData = "Run"
	case "result":
		c.AddChild(g.taskMetadata(w.selected.Label))
		if w.selected.Detail != "" {
			c.AddChild(g.taskMetadata(w.selected.Detail))
		}
		if w.selected.State == "completed" || w.selected.State == "" {
			g.projectButton(c, "Open output", func() {
				w.argument = w.runID
				g.workspaceRequest("artifact")
			})
		}
	case "output":
		c.AddChild(g.recordText(w.report))
		goTo("Output details", "output-options", "")
		return
	case "output-options":
		c.AddChild(g.taskMetadata(w.outputDetails))
		g.taskOutputDelete(c, w)
	case "chat":
		message, busy := g.projectChatStatus()
		g.historyMessage(c, message, busy, g.detailPanePreferredWidth()-48)
		project := w.id
		for _, key := range g.unpostedThreads(project) {
			at, _ := domain.ChatTime(key.id)
			g.sessionRow(c, key.title(), "", at, g.detailPanePreferredWidth()-42, func() {
				g.resumeProjectDraft(project, key)
			})
		}
		for _, item := range w.choices {
			status := ""
			if item.State == "session" {
				status = item.Detail
			}
			g.sessionRow(c, item.Label, status, item.Updated, g.detailPanePreferredWidth()-42, func() {
				if g.currentWorkspacePage(project, "chat") && w.historyReady() && slices.Contains(w.choices, item) {
					g.openProjectConversation(item)
				}
			})
		}
		if len(w.choices) == 0 && w.readIssue == "" && !busy {
			g.projectButton(c, "General", func() {
				if g.currentWorkspacePage(project, "chat") && w.historyReady() && len(w.choices) == 0 {
					g.openConversation("General")
				}
			})
		}
		cursor := w.cursor
		if cursor != "" && w.historyReady() {
			g.projectButton(c, "Older sessions", func() {
				if g.currentWorkspacePage(project, "chat") && w.historyReady() && w.cursor == cursor {
					g.workspaceRequest("older-sessions")
				}
			})
		}
		g.projectButton(c, "New conversation", func() {
			if g.currentWorkspacePage(project, "chat") {
				g.newProjectChat()
			}
		})
	case "rename-thread":
		project, thread := w.id, w.thread
		changed := func(text string) {
			if g.currentProjectSession(project, thread, "rename-thread") {
				w.argument = text
			}
		}
		if g.runtimeInfo.PromptValue == nil {
			g.projectInput(c, "Session title", w.argument, changed)
		} else {
			g.nativeProjectField(c, "Session title", w.argument, true, changed)
		}
		g.projectButton(c, "Save title", func() {
			if g.currentProjectSession(project, thread, "rename-thread") && strings.TrimSpace(w.argument) != "" {
				g.workspaceRequest("agent-rename")
			}
		})
	case "conversation":
		project, thread, title := w.id, w.thread, w.threadTitle
		bar := controlRow(c)
		bar.AddChild(g.planningIcon("2795", "New conversation", func() {
			if g.currentWorkspacePage(project, "conversation") && w.thread == thread {
				g.newProjectChat()
			}
		}), g.detailText(g.planningTitle(title, max(50, g.detailPanePreferredWidth()-170))))
		if w.agentThread && !w.chatDraft {
			bar.AddChild(g.planningIcon("270f", "Edit session title", func() {
				if g.currentProjectSession(project, thread, "conversation") {
					g.renameProjectChat()
				}
			}))
		}
		bubbles := planningColumn()
		forkStatus := g.chatForkStatus(w.id, w.thread)
		if forkStatus != "" {
			bubbles.AddChild(g.detailText(forkStatus))
		}
		message, busy := g.projectChatStatus()
		g.chatReadStatus(bubbles, message, busy)
		g.planning.bubbles = w.info.resume(g.planning.bubbles)
		_, t := g.currentChatTerminal()
		var statusBox *widget.Container
		for i, message := range w.choices {
			if message.State == "recovery" || message.State == "pending" || message.State == "stopped" {
				if statusBox == nil {
					statusBox = g.statusBox(bubbles, "Current Request Status")
				}
				if message.State == "recovery" {
					list := planningColumn()
					g.sendChecklist(list, []sendRow{{"done", message.Label}})
					statusBox.AddChild(list)
					continue
				}
			} else {
				statusBox = nil
			}
			if message.State == "tool" {
				reason, label, body := toolCallText(message.Label, message.Detail)
				block := g.toolBlock(reason, label, body, g.chatBubbleWidth())
				g.toolForkCard(block, message.Job, message.ToolResult, message.Takeaway)
				bubbles.AddChild(block)
				job := message.Job
				if job == "" && w.terminalWait != nil && i+1 < len(w.choices) && w.choices[i+1].State == "pending" {
					job = w.terminalWait.Job
				}
				g.decisionCard(bubbles, t, job, message.Label, message.Decision, false)
				continue
			}
			id := message.ID
			if id == "" {
				id = strconv.Itoa(i)
			}
			info := bubbleDetail{job: message.Job, id: w.id + "/" + w.thread + "/" + id}
			if w.agentThread && message.State == "assistant" {
				a := domain.ChatAddress{Project: w.id, Session: w.thread, Turn: message.ID}
				info.fork = func() {
					g.forkReply(a)
				}
			}
			_ = json.Unmarshal([]byte(message.Detail), &info.steps)
			parent := bubbles
			if statusBox != nil {
				parent = statusBox
			}
			g.chatBubble(parent, message.Label, !w.agentThread || message.State == "user", message.State == "pending", info)
		}
		if !w.agentThread && len(w.choices) > 0 {
			g.chatBubble(bubbles, "Saved to project · awaiting queue integration", false, false)
		}
		if t != nil {
			w.layout.chatBubbles = bubbles
		} else {
			c.AddChild(bubbles)
		}
		if w.agentThread && !w.chatDraft {
			g.chatPaneButton(bubbles, g.chatPaneWidth()-scrollbarGutter, "Refresh conversation", func() {
				g.workspaceRequest("chat")
			})
		}
		if w.readIssue == "" && w.report != "" && (len(w.choices) == 0 || w.chatError) {
			bubbles.AddChild(g.detailText(w.report))
		}

		return
	}
	if w.report != "" && w.readIssue == "" {
		c.AddChild(g.taskMetadata(w.report))
	}
}

func (f *projectForm) documentProject(id string) bool {
	for _, p := range f.rows {
		if p.ID == id {
			return strings.HasPrefix(p.Location, "content://")
		}
	}
	return false
}

// The worker API permits reading a run but does not offer deletion.
// Only a local project with a selected run exposes this control.
func (g *Game) canDeleteOutput(project, run string) bool {
	w := &g.projects.workspace
	return domain.ValidID(project) && domain.ValidID(run) && w.id == project && w.runID == run && w.mode == "output-options" && g.projects.pending == nil && g.inWorkspace()
}

func (g *Game) taskOutputDelete(c *widget.Container, w *workspacePanel) {
	project, run := w.id, w.runID
	if !g.canDeleteOutput(project, run) {
		return
	}
	key := "delete-artifact/" + project + "/" + run
	confirm := w.confirmation == key
	label := "Delete output"
	if confirm {
		label = "Confirm Delete output"
	}
	button := g.projectButton(c, label, func() {
		if !g.canDeleteOutput(project, run) || confirm != (w.confirmation == key) {
			return
		}
		if !confirm {
			w.confirmation = key
			g.layoutDirty = true
			return
		}
		g.workspaceRequest("delete-artifact")
	})
	button.GetWidget().CustomData = label
}

func (g *Game) openTaskReview(item domain.WorkspaceChoice) {
	w := &g.projects.workspace
	run, err := domain.NewID(time.Now(), nil)
	if err != nil {
		w.report = "Could not prepare a task run. Reopen Tasks."
		g.layoutDirty = true
		return
	}
	w.selected, w.runID = item, run
	g.workspaceGo("task", "")
}

func (g *Game) canRunTask(project, run, task string) bool {
	w := &g.projects.workspace
	return g.inWorkspace() && g.projects.pending == nil && g.projects.withdrawnProject != project &&
		w.mode == "task" && w.id == project && w.selected.ID == task && task != "" &&
		w.selected.State != "definition" && w.runID == run && domain.ValidID(run)
}

func (g *Game) taskOutputActions(add registerAction) {
	w := &g.projects.workspace
	project, run := w.id, w.runID
	thread := w.thread
	if g.canAttachRun(project, thread) {
		add("project-run-attachment", project, thread, "Attach a run", "Projects / Chat / Attach a run", func() {
			g.openRunPicker(project, thread)
		})
	}
	task := w.selected.ID
	if g.canRunTask(project, run, task) {
		add("task-run-review", project, run, "Review task run", "Projects / Tasks / "+w.selected.Label+" / Review task run", func() {
			if !g.canRunTask(project, run, task) {
				return
			}
			if g.layoutDirty {
				g.rebuildUI(g.shell.Snapshot())
			}
			targets := g.bodyTargets()
			for i, target := range targets {
				if focusLabel(target.w) == "Run" {
					g.focusBody(targets, i)
					return
				}
			}
		})
	}
	if !g.canDeleteOutput(project, run) {
		return
	}
	add("task-output-review", project, run, "Review output deletion", "Projects / Tasks / Run history / Output details / Review output deletion", func() {
		if !g.canDeleteOutput(project, run) {
			return
		}
		if g.layoutDirty {
			g.rebuildUI(g.shell.Snapshot())
		}
		targets := g.bodyTargets()
		for i, target := range targets {
			switch focusLabel(target.w) {
			case "Delete output", "Confirm Delete output":
				g.focusBody(targets, i)
				return
			}
		}
	})
}

// The composer stays editable while the owner records a post. Only consume
// fields that still match the submitted request.
func (w *workspacePanel) acknowledgePost(q domain.WorkspaceRequest) {
	w.chatDraft = false
	if w.argument == q.Argument {
		w.argument = ""
	}
	if w.message == q.Argument {
		w.message = ""
	}
	if w.attachment == q.RelatedRun {
		w.attachment, w.attachmentLabel = "", ""
	}
}
