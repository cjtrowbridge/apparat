//go:build gui

// Verify that catalog entries for one worker probe cannot start or complete
// a different probe, even if its inline question has exactly the same text.
package gui

import (
	"context"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestClaimAddressLifetime(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := NewGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabCluster)
		tab := g.presentedTab(g.shell.Snapshot().ActiveTab())
		for i, section := range tab.Sections {
			if section.ActionID == "add-new-device" {
				g.selectSection(tab.ID(), i)
			}
		}
		g.runtimeInfo.ClaimHost = func(ctx context.Context, network, host string, review identity.Dialog) (string, error) {
			review(`{"Op":"trust","Message":"Compare the fingerprint","Options":["Keep disconnected","I verified the fingerprint"]}`)
			return "Done", ctx.Err()
		}
		find := func(label string) hud.ActionAddress {
			t.Helper()
			choices := g.queryActions("open "+label, true).Choices
			if len(choices) != 1 {
				t.Fatal("expected one available action", width, label)
			}
			return choices[0].Address
		}
		g.lan.endpoint = "fixture.local:44571"
		previous := find("Check worker identity")
		g.lan.endpoint = "fixture.local:44572"
		g.invokeAction(previous)
		if g.lan.claim != nil {
			t.Error("old action started a probe for a different endpoint", width)
			g.leavePeer()
		}
		start := func() hud.ActionAddress {
			t.Helper()
			g.invokeAction(find("Check worker identity"))
			c := g.lan.claim
			if c == nil {
				t.Fatal("current probe missing")
			}
			select {
			case c.current = <-c.questions:
			case <-time.After(time.Second):
				t.Fatal("missing question")
			}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			return find("I verified the fingerprint")
		}
		old := start()
		g.leavePeer()
		current := start()
		g.invokeAction(old)
		if g.lan.claim.current == nil {
			t.Error("prior review accepted the new question", width)
		} else {
			g.invokeAction(current)
			if g.lan.claim.current != nil {
				t.Fatal("current review ignored")
			}
		}
		g.leavePeer()
		g.Close()
	}
}
