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

// Project and global chats share the bubble controls but address turns differently.
// Use synthetic display callbacks, never the host clipboard or an audio device.
func TestProjectBubbleControls(t *testing.T) {
	for _, width := range []int{390, 1280} {
		g := horizontalGame()
		t.Cleanup(g.Close)
		g.projects.store = layoutRegistry{}
		g.projects.rows = []domain.Project{{ID: "p", Name: "Workspace", RemoteHost: "test-host", Branch: "main", Available: true}}
		g.Layout(width, 844)
		selectTabThroughStrip(t, g, hud.TabProjects)
		g.detailOpen[hud.TabProjects] = true
		w := &g.projects.workspace
		*w = workspacePanel{id: "p", mode: "conversation", agentThread: true, thread: "01M00000000000000000000000", threadTitle: "Recovery", message: "draft"}
		const source = "**Answer**  with spaces"
		w.choices = []domain.WorkspaceChoice{{ID: "first", State: "user", Label: "question"}, {ID: "first", State: "assistant", Label: source, Detail: `[{"Step":1,"Finish":"stop","Metrics":{"eval_count":5}}]`}, {ID: "next", State: "user", Label: "another"}, {ID: "next", State: "pending", Job: "running", Label: "Generating"}}
		var copied, playing string
		g.runtimeInfo.CopyText = func(s string) error {
			copied = s
			return nil
		}
		g.runtimeInfo.PlayMessage = func(s string) {
			playing = s
		}
		g.runtimeInfo.MessagePlaying = func() bool {
			return playing != ""
		}
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		rebuild := func() {
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
		}
		rebuild()
		choose := func() *bubbleTools {
			t.Helper()
			for _, v := range g.bubbleText.views {
				if v.tools != nil && v.tools.info.id == w.id+"/"+w.thread+"/first/reply" {
					g.planning.bubbles.show(v.tools, true)
					renderNavigation(g)
					return v.tools
				}
			}
			t.Fatal("missing project reply")
			return nil
		}
		action := func(label string) hud.ActionAddress {
			t.Helper()
			m := g.queryActions(label, false)
			if len(m.Choices) != 1 {
				t.Fatal("expected unique message action", label, len(m.Choices))
			}
			return m.Choices[0].Address
		}
		r := choose()
		rect := r.play.GetWidget().Rect
		if rect.Empty() || rect.Min.X < 0 || rect.Max.X > width {
			t.Fatal("play outside viewport", rect, width)
		}
		g.invokeAction(action("Copy message"))
		if copied != source {
			t.Fatal("copy lost source formatting")
		}
		play := action("Play message")
		g.invokeAction(play)
		if strings.Contains(playing, "**") || !strings.Contains(playing, "Answer") || focusLabel(r.play) != "Stop" {
			t.Fatal("incorrect speech presentation")
		}
		g.invokeAction(action("Stop reading message"))
		if playing != "" || focusLabel(r.play) != "Play" || w.choices[3].Job != "running" || w.choices[3].State != "pending" || g.projects.pending != nil {
			t.Fatal("speech Stop changed pending generation")
		}
		// Returning by touch must keep the reading position, even when the
		// information page has its own independent scroll region.
		g.nav.active = false
		g.planning.jumpPane.ScrollTop = .25
		g.invokeAction(action("Message information"))
		rebuild()
		if w.mode != "bubble-info" || len(w.info.steps) != 1 {
			t.Fatal("missing project measurements")
		}
		if g.planning.info.id != "" {
			t.Fatal("project measurements escaped to global chat")
		}
		g.workspaceBack()
		g.rebuildUI(g.shell.Snapshot())
		if g.planning.jumpPane.ScrollTop != .25 {
			t.Fatal("Back lost transcript scroll")
		}
		renderNavigation(g)
		checkBubbleReturn(t, g, r.info.id)
		g.invokeAction(action("Message information"))
		rebuild()
		g.nav.active = true
		g.workspaceBack()
		rebuild()
		if w.mode != "conversation" || w.message != "draft" {
			t.Fatal("information return lost the draft")
		}
		checkBubbleReturn(t, g, r.info.id)
		g.invokeAction(play)
		if playing == "" {
			t.Fatal("same project action failed after return")
		}
		w.thread = "01M00000000000000000000001"
		rebuild()
		if playing != "" {
			t.Fatal("reading continued into another thread")
		}
		if g.planning.bubbles.current != nil {
			t.Fatal("restored a different thread")
		}
		choose()
		g.invokeAction(play)
		if playing != "" {
			t.Fatal("stale action read another thread")
		}
	}
}

func checkBubbleReturn(t *testing.T, g *Game, id string) {
	t.Helper()
	row := g.planning.bubbles.current
	if row == nil || row.info.id != id || !g.planning.bubbles.pinned {
		t.Fatal("Back lost selected message")
	}
	g.rebuildUI(g.shell.Snapshot())
	renderNavigation(g)
	next := g.planning.bubbles.current
	if next == nil || row == next || next.info.id != id || !g.planning.bubbles.pinned {
		t.Fatal("redraw lost selected message")
	}
	if g.nav.active && (g.nav.target.w == nil || focusLabel(g.nav.target.w) != "Message information") {
		t.Fatal("Back lost information focus")
	}
}

func TestMessageInformationWidth(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.Layout(1280, 900)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	for _, share := range []float64{0, .51, .4} {
		g.planning.endChatShare = share
		_, width, _ := g.planningWidths()
		for _, info := range []bubbleDetail{
			{user: true}, {},
			{steps: []domain.ChatMeasurement{{Step: 1, Finish: "indeterminate", Metrics: map[string]float64{"prompt_eval_cached_count": 16400, "eval_duration": 9876543210}}}},
		} {
			c := planningColumn()
			g.bubbleTable(c, info)
			w, _ := c.PreferredSize()
			if w > width-scrollbarGutter {
				t.Fatal("information wider than planning column", w, width)
			}
		}
	}
}
