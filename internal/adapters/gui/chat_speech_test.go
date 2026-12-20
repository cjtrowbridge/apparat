//go:build gui

// Exercises the message row and action catalog against a controllable player.
// A device check separately verifies synthesis and AudioTrack delivery.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"strings"
	"testing"
)

func TestChatSpeech(t *testing.T) {
	for _, width := range []int{390, 1200} {
		g := horizontalGame()
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabGlobalSession)
		var playing string
		g.runtimeInfo.PlayMessage = func(text string) {
			playing = text
		}
		g.runtimeInfo.MessagePlaying = func() bool {
			return playing != ""
		}
		g.planning.current.Turns = []domain.ChatTurn{{ID: "one", Input: "Question", Reply: "**Answer**"}}
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		var q, r *bubbleTools
		for _, v := range g.bubbleText.views {
			if v.tools == nil {
				continue
			}
			if v.tools.info.user {
				q = v.tools
			} else {
				r = v.tools
			}
		}
		if q == nil || r == nil {
			t.Fatal("missing rows")
		}
		click := func(b *bubbleTools) {
			g.planning.bubbles.show(b, true)
			renderNavigation(g)
			if b.play.GetWidget().Rect.Empty() || b.play.GetWidget().Rect.Max.X > width {
				t.Fatal("unreachable", b.play.GetWidget().Rect)
			}
			b.play.Click()
			event.ExecuteDeferred()
		}
		click(q)
		if strings.TrimSpace(playing) != "Question" || focusLabel(q.play) != "Stop" {
			t.Fatal("prompt did not start")
		}
		if len(g.queryActions("Stop reading message", false).Choices) != 1 {
			t.Fatal("stop missing")
		}
		click(r)
		if strings.TrimSpace(playing) != "Answer" || focusLabel(q.play) != "Play" {
			t.Fatal("replacement", playing)
		}
		click(r)
		if playing != "" || focusLabel(r.play) != "Play" {
			t.Fatal("stop failed")
		}
		click(q)
		playing = ""
		g.pollMessageSpeech()
		if focusLabel(q.play) != "Play" {
			t.Fatal("completion failed")
		}
		click(r)
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		if playing == "" || focusLabel(g.planning.speech.button) != "Stop" {
			t.Fatal("lost playback across rebuild")
		}
		g.planning.current.Turns = nil
		g.rebuildUI(g.shell.Snapshot())
		if playing != "" {
			t.Fatal("orphaned playback")
		}
	}
}
