//go:build gui

// A lost transport must not replay input or move a display to another shell.
package gui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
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
