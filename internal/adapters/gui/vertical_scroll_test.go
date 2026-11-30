//go:build gui

// Verifies manages bounded vertical widget scrolling.
// Dependencies: github.com/cjtrowbridge/apparat/internal/hud, github.com/hajimehoshi/ebiten/v2.
package gui

import (
	"fmt"
	"image"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestBodyScrollsRegisterForSettingsAndMasterDetail(t *testing.T) {
	game := horizontalGame()
	{
		got := len(game.verticalScrolls)
		if got != 2 {
			t.Fatalf("master-detail vertical scrolls = %d, want 2", got)
		}
	}
	selectTabThroughStrip(t, game, hud.TabSettings)
	{
		got := len(game.verticalScrolls)
		if got != 1 {
			t.Fatalf("settings vertical scrolls = %d, want 1", got)
		}
	}
}

func TestBodyScrollChangesOnlyTheTargetViewport(t *testing.T) {
	game := horizontalGame()
	first := game.verticalScrolls[0]
	selectTabThroughStrip(t, game, hud.TabSettings)
	game.Layout(640, 400)
	game.rebuildUI(game.shell.Snapshot())
	game.ui.Container.SetLocation(image.Rect(0, 0, 640, 400))
	game.ui.Draw(ebiten.NewImage(640, 400))
	second := game.verticalScrolls[0]
	first.ScrollTop = 0.25
	second.ScrollTop = 0.75
	game.bodyScroll = second
	game.scrollBodyBy(-72)
	{
		got := second.ScrollTop
		if got <= 0.75 {
			t.Fatalf("target ScrollTop = %.2f, want greater than 0.75", got)
		}
	}
	{
		got := first.ScrollTop
		if got != 0.25 {
			t.Fatalf("other ScrollTop = %.2f, want unchanged 0.25", got)
		}
	}
}

func TestBodyScrollDragSuppressesReleaseTarget(t *testing.T) {
	game := horizontalGame()
	game.bodyScroll = game.verticalScrolls[0]
	game.scrollBodyBy(-bodyScrollDragThreshold)
	game.finishBodyScroll()
	if !game.bodySelectionSuppressed() {
		t.Fatal("body selection was not suppressed after drag release")
	}
	for range bodyScrollCancelUpdateFrames - 1 {
		game.advanceBodyScrollCancellation()
		if !game.bodySelectionSuppressed() {
			t.Fatal("body selection suppression ended before deferred events")
		}
	}
	game.advanceBodyScrollCancellation()
	if game.bodySelectionSuppressed() {
		t.Fatal("body selection suppression did not end after deferred event window")
	}
}

func TestBodyScrollDragRetainsTabStripPosition(t *testing.T) {
	game := horizontalGame()
	game.tabScroll.ScrollLeft = 0.4
	game.lockBodyTabScroll()
	game.bodyScroll = game.verticalScrolls[0]
	game.scrollBodyBy(-bodyScrollDragThreshold)
	game.finishBodyScroll()
	game.tabScroll.ScrollLeft = 0.8
	game.enforceBodyTabScrollLock()
	{
		got := game.tabScroll.ScrollLeft
		if got != 0.4 {
			t.Fatalf("tab ScrollLeft = %.2f, want body-gesture snapshot 0.40", got)
		}
	}
}

func TestBodyViewportStaysBetweenTabsAndDiagnostics(t *testing.T) {
	for _, width := range []int{360, 1280} {
		game := horizontalGame()
		game.Layout(width, 800)
		game.rebuildUI(game.shell.Snapshot())
		game.ui.Container.SetLocation(image.Rect(0, 0, width, 800))
		game.ui.Draw(ebiten.NewImage(width, 800))
		assertBodyViewports(t, game, width)

		selectTabThroughStrip(t, game, hud.TabSettings)
		game.ui.Container.SetLocation(image.Rect(0, 0, width, 800))
		game.ui.Draw(ebiten.NewImage(width, 800))
		assertBodyViewports(t, game, width)
	}
}

func assertBodyViewports(t *testing.T, game *Game, width int) {
	t.Helper()
	if len(game.verticalScrolls) == 0 {
		t.Fatal("no vertical body scrolls registered")
	}
	minimumY := tabTop + tabHeight + bodyGap
	maximumY := game.height - diagnosticsHeight
	for _, scroll := range game.verticalScrolls {
		view := scroll.ViewRect()
		if view.Min.Y < minimumY {
			t.Fatalf("viewport top = %d, want >= %d at width %d", view.Min.Y, minimumY, width)
		}
		if view.Max.Y > maximumY {
			t.Fatalf("viewport bottom = %d, want <= %d at width %d", view.Max.Y, maximumY, width)
		}
	}
}

func TestProjectActionsStayPinned(t *testing.T) {
	for _, width := range []int{360, 1280} {
		g := NewGame()
		g.projects.store = layoutRegistry{}
		for i := range 24 {
			name := fmt.Sprintf("repo-%02d", i)
			g.projects.rows = append(g.projects.rows, domain.Project{ID: name, Name: name, Available: true})
		}
		selectTabThroughStrip(t, g, hud.TabProjects)
		g.Layout(width, 800)
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		targets := g.bodyTargets()
		pane := g.verticalScrolls[0]
		var pinned [1]image.Rectangle
		for i := range pinned {
			pinned[i] = targets[i].w.GetWidget().Rect
			if targets[i].pane != nil || pinned[i].Empty() || pinned[i].Max.Y > pane.ViewRect().Min.Y {
				t.Fatalf("width %d: action %d outside pinned area: %v, viewport %v", width, i, pinned[i], pane.ViewRect())
			}
		}
		first := targets[len(pinned)].w.GetWidget().Rect
		pane.ScrollTop = 0.8
		renderNavigation(g)
		if targets[len(pinned)].pane != pane || targets[len(pinned)].w.GetWidget().Rect.Min.Y >= first.Min.Y {
			t.Fatalf("width %d: checkout list did not scroll", width)
		}
		g.focusBody(targets, 0)
		for i, rect := range pinned {
			if g.nav.target != targets[i] || rect != targets[i].w.GetWidget().Rect {
				t.Fatalf("width %d: action %d moved or lost directional focus", width, i)
			}
			g.moveFocus(image.Pt(0, 1))
		}
		if g.nav.target.pane != pane {
			t.Fatalf("width %d: Down did not enter checkout list", width)
		}
		g.Close()
	}
}

func TestScrollbarUsesPanePositionAndCapturesDrag(t *testing.T) {
	for _, width := range []int{360, 1280} {
		g := horizontalGame()
		selectTabThroughStrip(t, g, hud.TabSettings)
		g.Layout(width, 400)
		g.rebuildUI(g.shell.Snapshot())
		renderNavigation(g)
		p := g.verticalScrolls[0]
		p.ScrollTop = 0
		track, thumb := scrollbarRects(p)
		if track.Empty() || thumb.Dy() >= track.Dy() || track.Min.X != p.ViewRect().Max.X {
			t.Fatalf("width %d: bad scrollbar %v %v", width, track, thumb)
		}
		if !g.beginScrollbar(track.Min.X, thumb.Min.Y+1, true, 3) {
			t.Fatal("thumb did not capture touch")
		}
		g.moveVerticalPointer(track.Max.Y + 200)
		if p.ScrollTop != 1 {
			t.Fatal("drag beyond pane must reach bottom")
		}
		g.finishBodyScroll()
		if !g.bodySelectionSuppressed() || !g.beginScrollbar(track.Min.X, track.Min.Y, false, 0) || p.ScrollTop >= 1 {
			t.Fatal("release suppression or mouse page-up failed")
		}
		g.finishBodyScroll()
		p.SetLocation(image.Rect(0, 0, 300, p.ContentRect().Dy()))
		track, _ = scrollbarRects(p)
		if !track.Empty() {
			t.Fatal("scrollbar visible when content fits")
		}
		g.Close()
	}
}

func TestChatRebuildPreservesReadingPosition(t *testing.T) {
	g := horizontalGame()
	defer g.Close()
	g.Layout(1440, 800)
	selectTabThroughStrip(t, g, hud.TabGlobalSession)
	attachPlanningTestStore(g)
	s := g.planning.current
	for i := range 40 {
		s.Turns = append(s.Turns, domain.ChatTurn{ID: fmt.Sprint(i), Input: "Which node?", Reply: "This node is serving requests."})
	}
	g.rebuildUI(g.shell.Snapshot())
	g.planning.jumpPane.ScrollTop = 0.45
	renderNavigation(g)
	s.Turns = append(s.Turns, domain.ChatTurn{ID: "new", Input: "Continue."})
	g.Layout(1200, 700)
	g.rebuildUI(g.shell.Snapshot())
	before := g.reading
	if before.message == "" {
		t.Fatal("missing visible message anchor")
	}
	renderNavigation(g)
	g.restoreChatReadingPosition()
	renderNavigation(g)
	g.prepareScrollRebuild()
	if before.message != g.reading.message || before.offset != g.reading.offset || before.y != g.reading.y {
		t.Fatalf("reading position moved from %+v to %+v", before, g.reading)
	}
}
