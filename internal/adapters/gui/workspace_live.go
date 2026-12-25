//go:build gui

// Releases directory watches when the Projects view loses focus or changes owner.
// Burst invalidations share one pending refresh and never replace an active editor.
package gui

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/hajimehoshi/ebiten/v2"
	"reflect"
	"slices"
	"strings"
	"time"
)

type liveDirectory struct {
	project, dir, session string
	cancel                context.CancelFunc
	dirty                 chan *domain.WorkspaceView
	listing               chan workspaceReply
	withdrawn             chan struct{}
}
type directoryWatcher interface {
	WatchDirectory(context.Context, string, string, string, func(*domain.WorkspaceView)) error
}

func (g *Game) pollWorkspaceLive() {
	f := &g.projects
	w := &f.workspace
	l := &f.live
	watcher, ok := g.runtimeInfo.Queries.(directoryWatcher)
	session := ""
	if w.mode == "terminal-session" {
		session = w.runID
	}
	active := ok && f.active && ebiten.IsFocused() && g.inWorkspace() && (w.mode == "files" || session != "") && strings.HasPrefix(w.id, "worker-")
	if l.cancel != nil && (!active || l.project != w.id || l.dir != w.dir || l.session != session) {
		l.cancel()
		*l = liveDirectory{}
	}
	if !active {
		return
	}
	if l.cancel == nil {
		ctx, cancel := context.WithCancel(f.ctx)
		ch := make(chan *domain.WorkspaceView, 1)
		withdrawn := make(chan struct{}, 1)
		*l = liveDirectory{project: w.id, dir: w.dir, session: session, cancel: cancel, dirty: ch, withdrawn: withdrawn}
		id, dir := w.id, w.dir
		f.workers.Add(1)
		go func() {
			defer f.workers.Done()
			_ = watcher.WatchDirectory(ctx, id, dir, session, func(view *domain.WorkspaceView) {
				if view != nil && view.AccessRevoked {
					select {
					case withdrawn <- struct{}{}:
					default:
					}
					return
				}
				select {
				case ch <- view:
				default:
					select {
					case <-ch:
					default:
					}
					ch <- view
				}
			})
		}()
	}
	g.applyLiveDirectory()
}

func (g *Game) applyLiveDirectory() {
	f := &g.projects
	w, l := &f.workspace, &f.live
	select {
	case <-l.withdrawn:
		// A late list or terminal response must not repopulate a withdrawn view.
		l.cancel()
		l.dirty, l.listing, l.withdrawn = nil, nil, nil
		f.discardWorkspaceReply = f.pending != nil
		g.stopFolderCheck()
		if l.session != "" {
			w.mode = "terminal"
			w.runID, w.message, w.argument, w.cursor = "", "", "", ""
			w.selected = domain.WorkspaceChoice{}
			w.choices = nil
			g.terminalOutput = nil
			w.report = "Terminal access was withdrawn."
		} else {
			// Recheck registrations once after any older read drains. A
			// terminal-only withdrawal leaves the project grant unchanged.
			f.withdrawnProject = w.id
			f.catalogInitialized = false
			f.catalogLoaded = false
			if w.surface != nil {
				w.surface.ime.Cancel()
			}
			*w = workspacePanel{id: w.id, dir: ".", mode: "files", readOnly: true, report: "Project access was withdrawn."}
		}
		g.layoutDirty = true
		return
	default:
	}
	if f.pending != nil {
		l.listing = nil
		return
	}
	if l.listing != nil {
		select {
		case r := <-l.listing:
			l.listing = nil
			if r.err != nil || !slices.Equal(w.entries, r.view.Entries) {
				g.applyWorkspace(&r)
				g.layoutDirty = true
			} else {
				g.startDirectoryStatus(r.request)
			}
		default:
		}
		return
	}
	select {
	case view := <-l.dirty:
		if view != nil {
			w.report = view.Report
			w.selected.State = view.Detail
			g.layoutDirty = true
		} else {
			store, ok := g.runtimeInfo.Queries.(workspaceStore)
			if !ok {
				return
			}
			q := domain.WorkspaceRequest{ProjectID: w.id, Path: w.dir, Action: "list"}
			reply := make(chan workspaceReply, 1)
			l.listing = reply
			f.workers.Add(1)
			go func() {
				defer f.workers.Done()
				v, err := store.Workspace(f.ctx, q)
				reply <- workspaceReply{q, v, err}
			}()
		}
	default:
	}
}

// Discard owner data and any older read that might restore it. Keep the user's unsent draft.
func (g *Game) clearDeniedWorkspaceRows() {
	w := &g.projects.workspace
	w.choices = nil
	w.attachment, w.attachmentLabel = "", ""
	g.projects.chatRead = nil
	if w.mode == "conversation" || w.mode == "attachments" || w.mode == "chat" {
		w.terminalWait = nil
		w.threadTitle = ""
		w.cursor = ""
		w.contextUsage = domain.ContextUsage{}
	}
	g.layoutDirty = true
}

// Refreshes active agent turns without stealing focus or touching the compose buffer.
func (g *Game) pollProjectConversation() {
	f := &g.projects
	w := &f.workspace
	history := w.mode == "chat"
	if !g.inWorkspace() || !history && (w.mode != "conversation" || !w.agentThread || w.chatDraft) || f.ctx == nil || f.pending != nil {
		return
	}
	if f.chatRead != nil {
		select {
		case r := <-f.chatRead:
			f.chatRead = nil
			if r.request.ProjectID != w.id || r.request.Thread != w.thread || history != (r.request.Action == "threads") || history && r.request.Known != w.historyCursor {
				return
			}
			if errors.Is(r.err, domain.ErrWorkerDenied) {
				g.clearDeniedWorkspaceRows()
			}
			issue := g.workspaceReadIssue(r.err)
			if issue != w.readIssue {
				w.readIssue = issue
				g.layoutDirty = true
			}
			if r.err == nil && w.chatError && w.lastChatRequest.Action == "" {
				w.report = ""
				w.chatError = false
			}
			if history {
				if r.err == nil && (!slices.Equal(w.choices, r.view.Choices) || w.cursor != r.view.Cursor) {
					w.choices = r.view.Choices
					w.cursor = r.view.Cursor
					g.layoutDirty = true
				}
				return
			}
			if r.err == nil && (r.view.ContextOverride != w.contextOverride || r.view.ThinkingOverride != w.thinkingOverride || r.view.ContextUsage != w.contextUsage || !reflect.DeepEqual(r.view.Choices, w.choices) || r.view.Detail != w.threadTitle || !reflect.DeepEqual(r.view.TerminalWait, w.terminalWait)) {
				w.contextOverride = r.view.ContextOverride
				w.thinkingOverride = r.view.ThinkingOverride
				w.contextUsage = r.view.ContextUsage
				w.terminalWait = r.view.TerminalWait
				w.choices = r.view.Choices
				w.threadTitle = r.view.Detail
				g.layoutDirty = true
			}
		default:
		}
		return
	}
	if time.Now().Before(f.nextChatRead) {
		return
	}
	store, ok := g.runtimeInfo.Queries.(workspaceStore)
	if !ok {
		return
	}
	f.nextChatRead = time.Now().Add(2 * time.Second)
	q := domain.WorkspaceRequest{Path: ".", ProjectID: w.id, Thread: w.thread, Action: "agent-chat"}
	if history {
		q.Action = "threads"
		q.Known = w.historyCursor
	}
	read := make(chan workspaceReply, 1)
	f.chatRead = read
	f.workers.Go(func() {
		v, e := store.Workspace(f.ctx, q)
		read <- workspaceReply{q, v, e}
	})
}
