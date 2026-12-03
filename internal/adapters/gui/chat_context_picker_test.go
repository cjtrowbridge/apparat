//go:build gui

// Exercises context selection in the rendered chooser at phone and desktop widths.
// Optional PNG evidence captures the same modal used for keyboard and touch.
package gui

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestRenderedContextSelection(t *testing.T) {
	for _, width := range []int{390, 1440} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			g := horizontalGame()
			defer g.Close()
			g.Layout(width, 844)
			selectTabThroughStrip(t, g, hud.TabGlobalSession)
			a, pane := g.currentChatTerminal()
			if width == 390 {
				pane.view = ""
			}
			model := domain.ModelRef{Provider: "ollama", Name: "fixture"}
			g.planning.picker = modelPicker{address: a, loaded: true, settings: domain.ModelSettings{Session: model, CanDefault: true, Default: domain.ModelDefault{ContextSize: 16384}}, options: []domain.ModelOption{{Model: model, ContextTokens: 65536}}}
			g.rebuildUI(g.shell.Snapshot())
			renderNavigation(g)
			open := hud.ActionAddress{Operation: "open", Kind: "context-size-picker", Target: a.session}
			g.invokeAction(open)
			renderNavigation(g)
			if g.actions.panelTitle != "Context size" || !g.actions.pane.GetWidget().Rect.In(g.choiceBounds()) {
				t.Fatal("context chooser outside chat")
			}
			sizeFound := false
			for _, choice := range g.actions.choices {
				if choice.Address.Target == "32768" {
					g.invokeAction(choice.Address)
					sizeFound = true
					break
				}
			}
			if !sizeFound || len(g.actions.choices) != 2 {
				t.Fatal("missing scope choices")
			}
			g.invokeAction(g.actions.choices[0].Address)
			g.rebuildUI(g.shell.Snapshot())
			if g.chatContextSize(a) != 32768 || g.planning.meter.limit() != 32768 {
				t.Fatal("chat context override did not reach meter")
			}
			renderNavigation(g)
			g.invokeAction(open)
			renderNavigation(g)
			if g.choiceBounds().Empty() {
				t.Fatal("empty context chooser")
			}
			capture := os.Getenv("APPARAT_CONTEXT_PICKER_PNG")
			if capture != "" {
				ebiten.SetWindowSize(width, 844)
				frame := &inventoryCapture{g: g, path: capture}
				err := ebiten.RunGame(frame)
				if err != nil || frame.err != nil {
					t.Fatal(err, frame.err)
				}
			}
			g.invokeAction(g.actions.choices[0].Address)
			g.planning.picker.settings.Default.ContextSize = 65536
			if g.chatContextSize(a) != 65536 {
				t.Fatal("restored inheritance missed scope default change")
			}
		})
	}
}

func (s *planningTestStore) DecideChatTerminal(_ context.Context, a domain.ChatAddress, call string, d domain.TerminalDecision) error {
	s.saved = domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Input: call, Decision: &d}
	return nil
}
