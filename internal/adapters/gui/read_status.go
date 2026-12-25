//go:build gui

// Shows read progress and its outcome in the pane that requested the data.
// Background planning refreshes retain the current transcript and compose draft.
package gui

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func (g *Game) historyMessage(parent *widget.Container, message string, busy bool, width int) {
	if message != "" {
		g.readStatus(g.statusBox(parent, "Message:"), message, busy, width-16)
	}
}

func (g *Game) chatReadStatus(parent *widget.Container, message string, busy bool) {
	g.readStatus(parent, message, busy, g.chatPaneWidth()-scrollbarGutter)
}

func (g *Game) readStatus(parent *widget.Container, message string, busy bool, width int) {
	if message == "" {
		return
	}
	row := controlRow(parent)
	if busy {
		row.AddChild(planningGear())
		width -= 32
	}
	row.AddChild(widget.NewText(widget.TextOpts.Text(message, g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor.Idle), widget.TextOpts.MaxWidth(float64(max(60, width)))))
}

func readProjectCatalog(ctx context.Context, store projectStore) ([]domain.Project, domain.CatalogStatus, error) {
	reporter, ok := store.(interface {
		ProjectCatalog(context.Context) ([]domain.Project, domain.CatalogStatus, error)
	})
	if ok {
		return reporter.ProjectCatalog(ctx)
	}
	rows, err := store.Projects(ctx)
	return rows, domain.CatalogStatus{}, err
}
func (g *Game) projectCatalogStatus() (string, bool) {
	f := &g.projects
	if f.catalogReading || !f.catalogInitialized {
		return "Reading project registrations on this device and checking saved cluster workers…", true
	}
	if f.catalogNotice != "" {
		if len(f.rows) == 0 && f.catalogLoaded {
			return "No projects in the available results.\n" + f.catalogNotice, false
		}
		return f.catalogNotice, false
	}
	if f.catalogLoaded && len(f.rows) == 0 {
		return "No projects found on this device or the workers checked.", false
	}
	return "", false
}

func (g *Game) resetPlanningRead() {
	p := &g.planning.sync
	if p.cancelRead != nil {
		p.cancelRead()
		p.cancelRead = nil
	}
	p.pending = nil
	p.next = time.Time{}
	p.checked = false
	p.readNotice = ""
}
func (g *Game) planningReadStatus(history bool) (string, bool) {
	p := &g.planning
	_, ok := g.runtimeInfo.Queries.(planningStore)
	if !ok {
		return "Planning storage is unavailable on this device.", false
	}
	if p.sync.user == "" {
		return "Unlock your personal identity to load your planning sessions.", false
	}
	if !history && p.current != nil && !p.current.loading && len(p.current.Turns) == 0 {
		return "New session. Send a message to start the conversation.", false
	}
	if !p.sync.checked {
		if (history && len(p.sessions) > 0) || (!history && p.current != nil && !p.current.loading) {
			return "", false
		}
		if history {
			return "Loading session history from this device and checking cluster replicas…", true
		}
		return "Reading the saved conversation and checking workers for its latest revision…", true
	}
	if p.sync.readNotice != "" {
		notice := p.sync.readNotice
		if history && len(p.sessions) == 0 {
			notice = "No sessions available to display yet.\n" + notice
		} else if !history && p.current != nil && p.current.loading {
			notice = "The saved conversation is unavailable.\n" + notice
		}
		return notice + "\nApparat checks again while this view is open.", false
	}
	if history && len(p.sessions) == 0 {
		return "No saved planning sessions found. Send the first message in a new session to add it to history.", false
	}
	if !history && p.current != nil && p.current.loading {
		return "No transcript found for this session on this device or the workers checked. Checking again automatically.", false
	}
	return "", false
}

func (g *Game) projectChatHost() string {
	w := &g.projects.workspace
	for _, p := range g.projects.rows {
		if p.ID == w.id && p.RemoteHost != "" {
			return p.RemoteHost
		}
	}
	if strings.HasPrefix(w.id, "worker-") {
		return "the project’s owner node"
	}
	return "this device"
}
func (g *Game) workspaceReadIssue(err error) string {
	if err == nil {
		return ""
	}
	host := g.projectChatHost()
	switch {
	case errors.Is(err, httpapi.ErrWorkspaceLocked):
		return "Unlock your identity to read this project on " + host + "."
	case errors.Is(err, httpapi.ErrDenied):
		return "Access to this project was denied on " + host + "."
	case domain.ContactInterrupted(err):
		return "Could not finish contacting " + host + " to read this project."
	default:
		return "Could not read the project on " + host + ": " + err.Error()
	}
}
func (g *Game) projectChatStatus() (string, bool) {
	w := &g.projects.workspace
	host := g.projectChatHost()
	if w.readingChat == "threads" {
		return "Reading the project’s saved session list from " + host + "…", true
	}
	if w.readingChat != "" {
		return "Loading the selected conversation from " + host + "…", true
	}
	if w.readIssue != "" {
		if w.mode == "conversation" && w.agentThread && !w.chatDraft {
			return w.readIssue + " Apparat checks again while this conversation is open.", false
		}
		return w.readIssue + " Reopen this view to try again.", false
	}
	if len(w.choices) > 0 {
		return "", false
	}
	if w.mode == "chat" {
		return "No saved sessions found in this project on " + host + ".", false
	}
	if w.chatDraft {
		return "New project conversation. Send a message to start this session.", false
	}
	return "This session contains no saved messages.", false
}

// Retry only the catalog query, never a registration or workspace operation.
func (g *Game) pollCatalog(active bool) {
	f := &g.projects
	if f.pending != nil || f.store == nil {
		return
	}
	due := active && !f.catalogRetry.IsZero() && !time.Now().Before(f.catalogRetry)
	if due && (g.inWorkspace() || g.detailOpen[hud.TabProjects] || f.editID != "" || f.removeID != "" || f.message != "" || len(f.olderPages) != 0 || g.actions.mode != "") {
		due = false
	}
	if !f.catalogInitialized || active && !f.active || due {
		f.catalogInitialized = true
		g.refreshProjects()
	}
}

func (f *projectForm) scheduleCatalog(status domain.CatalogStatus) {
	f.catalogNotice = status.Notice
	if !status.Retry {
		f.catalogRetry = time.Time{}
		f.catalogDelay = 0
		return
	}
	f.catalogDelay = min(time.Minute, max(10*time.Second, 2*f.catalogDelay))
	f.catalogRetry = time.Now().Add(f.catalogDelay)
	f.catalogNotice += "\nThe project list will retry when open. Select Refresh to check now."
}
