//go:build gui

// Review chat permission on one terminal, then switch before the click or
// before a pending read returns. No command or actual permission change runs.
package gui

import (
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
)

func TestPermissionTarget(t *testing.T) {
	for _, width := range []int{390, 1280} {
		for _, project := range []string{"", "p"} {
			g := renderedChatFixture(t, width, project)
			g.runtimeInfo.Queries = &exactApprovalStore{attachPlanningTestStore(g)}
			a, p := g.currentChatTerminal()
			p.selected = a.session
			p.permission = "read-only"
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			show := func() *widget.Button {
				p.permissionPage = true
				box := planningColumn()
				g.chatPermissionPage(box, a, p)
				for _, f := range box.GetFocusers() {
					b, ok := f.(*widget.Button)
					if ok && focusLabel(b) == "Always Ask" {
						return b
					}
				}
				t.Fatal("permission choice missing", project, width)
				return nil
			}
			click := func(b *widget.Button) {
				b.Click()
				event.ExecuteDeferred()
			}
			p.pending = make(chan workspaceReply)
			old := show()
			p.host = "replacement"
			click(old)
			if p.deferred != nil {
				t.Fatal("old choice queued for another host")
			}
			old = show()
			g.closeChatPermissionPage()
			click(old)
			if p.deferred != nil {
				t.Fatal("closed choice queued")
			}
			fresh := show()
			click(old)
			if p.deferred != nil {
				t.Fatal("dismissed choice survived reopen")
			}
			click(fresh)
			if p.deferred == nil {
				t.Fatal("current choice lost")
			}
			p.pending = nil
			p.selected = "another"
			p.deferred()
			if p.pending != nil {
				t.Fatal("queued permission followed terminal handoff")
			}
		}
	}
}
