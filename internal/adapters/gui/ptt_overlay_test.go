//go:build gui

// Verifies identical visible feedback across PTT sources and cancellation on controller loss.
// Uses the renderer's actual fill selection without opening a microphone session.
package gui

import (
	"context"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/speech"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/event"
	"github.com/hajimehoshi/ebiten/v2"
)

func TestTriggerPTTMatchesPointerFeedbackAndRelease(t *testing.T) {
	game := NewGame()
	idle := game.pttButtonFill()
	game.setPTTHeld(true)
	pressed := game.pttButtonFill()
	game.setPTTHeld(false)
	if pressed == idle {
		t.Fatal("pointer PTT has no pressed feedback")
	}
	game.setTriggerPTT(true)
	if !game.pttButtonHeld() || game.pttButtonFill() != pressed {
		t.Fatal("left trigger does not show the same pressed PTT appearance")
	}
	game.setTriggerPTT(false)
	if game.pttButtonHeld() || game.pttButtonFill() != idle {
		t.Fatal("PTT appearance did not reset on trigger release")
	}
	game.rightCtrlHeld = true
	if game.pttButtonFill() != pressed {
		t.Fatal("keyboard PTT does not share pressed feedback")
	}
	game.setTriggerPTT(true)
	game.setTriggerPTT(false)
	if game.pttButtonFill() != pressed {
		t.Fatal("trigger release cleared another held source's appearance")
	}
	if pttTriggerButton != ebiten.StandardGamepadButtonFrontBottomLeft {
		t.Fatal("PTT must use L2, not R2")
	}
	bindings := hud.DefaultBindings().Inputs(hud.ActionPushToTalk)
	if len(bindings) != 2 || bindings[0].Input != "L2" || bindings[1].Input != "RightCtrl" {
		t.Fatalf("PTT contract mismatch: %#v", bindings)
	}
}

func TestControllerLossCancelsPTTWithoutSubmission(t *testing.T) {
	game := NewGame()
	idle := game.pttButtonFill()
	game.setTriggerPTT(true)
	game.shell.StartVoiceCapture("gamepad-l2")
	game.cancelTriggerPTT()
	if game.l2Held || game.pttButtonFill() != idle || game.shell.Snapshot().VoiceState != hud.VoiceIdle {
		t.Fatal("controller loss must clear feedback and cancel rather than submit")
	}
}

func TestPTTLockTransitions(t *testing.T) {
	start := time.Unix(1, 0)
	for _, source := range []string{"floating-ptt", "gamepad-l2"} {
		var lock pttLock
		if lock.press(source, start) != tapBegin || lock.release(source, start.Add(60*time.Millisecond)) != tapWait {
			t.Fatal("first tap submitted early")
		}
		if lock.press(source, start.Add(160*time.Millisecond)) != tapWait || !lock.locked {
			t.Fatal("second press did not lock original session")
		}
		if lock.release(source, start.Add(200*time.Millisecond)) != tapWait || lock.expired(start.Add(time.Hour)) {
			t.Fatal("lock lost after release")
		}
		if lock.press("floating-ptt", start.Add(time.Hour)) != tapSubmit || lock.locked || lock.release("floating-ptt", start.Add(time.Hour)) != tapWait {
			t.Fatal("stop must submit exactly once")
		}
		lock.press(source, start)
		if lock.release(source, start.Add(time.Second)) != tapSubmit {
			t.Fatal("hold did not submit on release")
		}
		lock.press(source, start)
		lock.release(source, start)
		if lock.expired(start.Add(time.Millisecond)) || !lock.expired(start.Add(pttTapWindow)) || lock.expired(start.Add(time.Second)) {
			t.Fatal("single tap timeout must submit once")
		}
	}
}

func TestSlideLockSurvivesReleaseUntilDraggedHome(t *testing.T) {
	g := NewGame()
	defer g.Close()
	cx, cy := g.pttCenter()
	g.pressPTTPointer(cx+pttRadius-2, cy, true, 2)
	g.voice.tap = pttLock{source: "floating-ptt"}
	g.shell.StartVoiceCapture("floating-ptt")
	for range 3 {
		g.dragPTTPointer(cx, cy-pttTravel/2)
		if !g.voice.tap.slideLocked || !g.pttHeld {
			t.Fatal("stationary pointer unlocked at the target boundary")
		}
	}
	g.dragPTTPointer(cx, cy-pttTravel-pttRadius)
	g.setPTTHeld(false)
	g.releaseGesture(gesturePTT)
	if !g.voice.tap.slideLocked || !g.pointInPTT(cx, cy-pttTravel) || g.pointInPTT(cx, cy) {
		t.Fatal("locked circle must stay at the upper target")
	}
	g.setTriggerPTT(true)
	g.setTriggerPTT(false)
	g.pressPTTPointer(cx, cy-pttTravel, false, 0)
	if g.shell.Snapshot().VoiceState != hud.VoiceRecording {
		t.Fatal("grabbing the locked circle finished capture")
	}
	g.dragPTTPointer(cx, cy)
	if g.shell.Snapshot().VoiceState != hud.VoiceQueued || g.voice.tap.locked {
		t.Fatal("returning home did not finish capture")
	}
}

func TestDragIntoGlobalDraft(t *testing.T) {
	g := NewGame()
	defer g.Close()
	for _, width := range []int{320, 1100} {
		g.Layout(width, 740)
		g.rebuildUI(g.shell.Snapshot())
		g.openActionBrowser()
		x, y := g.pttCenter()
		g.pressPTTPointer(x, y, false, 0)
		g.dragPTTPointer(x-pttTravel, y)
		if g.actions.mode != "" || g.shell.Snapshot().ActiveTab().ID() != hud.TabGlobalSession || g.ui.GetFocusedWidget() != g.globalField {
			t.Fatal("drag did not enter the global editor")
		}
		g.setPTTHeld(false)
		g.releaseGesture(gesturePTT)
		renderNavigation(g)
		field := g.globalField.GetWidget().Rect
		cx, cy := g.pttCenter()
		if field.Dy() < 44 || field.Max.X > g.width || field.Min.X < 0 || field.Max.Y > cy-pttRadius-pttTravel && field.Max.X > cx-pttRadius {
			t.Fatalf("prompt outside its reserved space: %v at %d", field, width)
		}
		editor := g.globalField.GetWidget().CustomData.(*documentSurface)
		editor.anchor = 0
		editor.caret = len(editor.body)
		g.finishUtterance(g.globalField, "open Projects")
		g.selectTab(0, nil)
		g.openGlobalPrompt()
		if g.globalField.GetText() != "open Projects" {
			t.Fatal("command-shaped draft lost on return")
		}
	}
}

func TestGlobalLockAndInlineRevisions(t *testing.T) {
	g := NewGame()
	defer g.Close()
	x, y := g.pttCenter()
	g.pressPTTPointer(x, y, true, 1)
	g.voice.tap = pttLock{source: "floating-ptt"}
	g.shell.StartVoiceCapture("floating-ptt")
	g.dragPTTPointer(x-pttTravel, y)
	g.setPTTHeld(false)
	g.releaseGesture(gesturePTT)
	if !g.voice.tap.global || !g.voice.tap.locked || !g.pointInPTT(x-pttTravel, y) || !g.pttButtonHeld() {
		t.Fatal("left capture lost its latched position or active color")
	}
	renderNavigation(g)
	e := g.globalField.GetWidget().CustomData.(*documentSurface)
	e.insert("before 猫 after")
	e.anchor = len("before ")
	e.caret = len("before 猫")
	g.voice.targetField(e.TextInput)
	g.voice.revise("draft")
	g.voice.revise("draft revised")
	if e.body != "before draft revised after" || g.globalDraft != "before 猫 after" {
		t.Fatal("inline speech revision lost its original range")
	}
	g.voice.discardInline()
	if e.body != g.globalDraft || e.anchor != len("before ") || e.caret != len("before 猫") {
		t.Fatal("cancellation lost text or selection")
	}
	g.voice.targetField(e.TextInput)
	g.voice.revise("next")
	g.pressPTTPointer(x-pttTravel, y, false, 0)
	g.dragPTTPointer(x, y)
	if g.voice.tap.locked || g.shell.Snapshot().VoiceState != hud.VoiceQueued {
		t.Fatal("returning right did not finish capture")
	}
	g.completeInline("next\nline")
	if g.globalDraft != "before next\nline after" || len(e.starts) < 2 {
		t.Fatal("final edit duplicated or flattened multiline speech")
	}
	e.history(&e.undo, &e.redo)
	if g.globalDraft != "before 猫 after" {
		t.Fatal("dictation must undo in one operation")
	}
}

func TestSingleLineDictationReplacesPartialAtCaret(t *testing.T) {
	g := NewGame()
	defer g.Close()
	last := "abc"
	field := g.newProjectInput(last, func(s string) {
		last = s
	})
	field.CursorMoveEnd()
	field.CursorMoveLeft()
	g.voice.targetField(field)
	g.voice.revise("first")
	g.voice.revise("final")
	if field.GetText() != "abfinalc" || last != "abc" {
		t.Fatal("provisional input must stay in the editor at the caret")
	}
	g.completeInline("finished")
	event.ExecuteDeferred()
	if field.GetText() != "abfinishedc" || last != field.GetText() {
		t.Fatal("final result must replace the provisional range")
	}
	g.voice.targetField(field)
	g.voice.revise("temporary")
	g.voice.discardInline()
	if field.GetText() != "abfinishedc" {
		t.Fatal("cancelled transcription changed the accepted draft")
	}
}

func TestStopPreservesVisiblePrompt(t *testing.T) {
	for _, result := range []string{"", "   ", "corrected"} {
		g := NewGame()
		g.openGlobalPrompt()
		e := g.globalField.GetWidget().CustomData.(*documentSurface)
		e.insert("abc def")
		e.anchor, e.caret = 4, 7
		g.voice.targetField(e.TextInput)
		g.voice.revise("spoken")
		g.endPTT()
		if g.globalDraft != "abc spoken" {
			t.Fatal("stop lost the visible draft")
		}
		g.voice.revise("")
		g.completeInline(result)
		want := "abc spoken"
		if result == "corrected" {
			want = "abc corrected"
		}
		if e.body != want || g.globalDraft != want {
			t.Fatal("final result lost or duplicated the stopped draft", result)
		}
		e.history(&e.undo, &e.redo)
		if e.body != "abc def" {
			t.Fatal("stop and final must make one undoable edit")
		}
		g.Close()
	}
}

func TestStopThenFocusLossKeepsPrompt(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.openGlobalPrompt()
	field := g.globalField
	g.voice.targetField(field)
	g.voice.revise("keep this")
	g.endPTT()
	g.cancelPTT()
	g.selectTab(0, nil)
	g.openGlobalPrompt()
	if g.globalField.GetText() != "keep this" {
		t.Fatal("interruption during finalization erased draft")
	}
	g.voice.targetField(g.globalField)
	g.voice.revise(" provisional")
	g.cancelPTT()
	if g.globalField.GetText() != "keep this" {
		t.Fatal("explicit cancellation before stop should discard only the provisional edit")
	}
}

func TestGlobalKeyboardEditsSameVoiceDraft(t *testing.T) {
	g := NewGame()
	defer g.Close()
	g.runtimeInfo.PromptValue = func(string, string, bool) (string, bool) {
		t.Fatal("global prompt opened a native dialog")
		return "", false
	}
	g.openGlobalPrompt()
	field := g.globalField
	g.finishUtterance(field, "spoken")
	if !g.globalVoiceFocus {
		t.Fatal("voice entry did not suppress the software keyboard")
	}
	g.editGlobalPrompt()
	if g.globalVoiceFocus || g.ui.GetFocusedWidget() != field {
		t.Fatal("manual entry did not focus the inline editor")
	}
	field.GetWidget().CustomData.(*documentSurface).insert(" and typed")
	g.selectTab(0, nil)
	g.leaveGlobalPrompt()
	g.openGlobalPrompt()
	if g.globalDraft != "spoken and typed" || g.globalField.GetText() != g.globalDraft {
		t.Fatal("voice and keyboard edits did not survive tab navigation")
	}
}

type stagedSpeech struct{ speech.Result }

func (s stagedSpeech) Poll() speech.Result {
	return s.Result
}
func (stagedSpeech) Release() {
}
func (stagedSpeech) Cancel() {
}

type stagingStore struct {
	*planningTestStore
	controls chan domain.ChatAddress
}

func (s *stagingStore) ControlChat(_ context.Context, a domain.ChatAddress, _, _ string, _ domain.ThinkingLevel, _ int) error {
	s.controls <- a
	return nil
}

func TestPlanningVoiceStagesOnly(t *testing.T) {
	for _, pending := range []bool{false, true} {
		for _, width := range []int{390, 1280} {
			g := horizontalGame()
			t.Cleanup(g.Close)
			g.Layout(width, 844)
			g.enterPlanningVoice()
			renderNavigation(g)
			s := g.planning.current
			store := &stagingStore{attachPlanningTestStore(g), make(chan domain.ChatAddress, 2)}
			g.runtimeInfo.Queries = store
			model := domain.ModelRef{Provider: "ollama", Name: "test", Digest: "fixture"}
			g.planning.picker.settings.Session = model
			if pending {
				s.Turns = []domain.ChatTurn{{ID: "pending", Input: "first", Model: model}}
			}
			const draft = "open Projects"
			g.voice.targetField(g.globalField)
			g.voice.tap = pttLock{source: "floating-ptt", locked: true, slideLocked: true, global: true}
			g.voice.canvas = stagedSpeech{speech.Result{State: "final", Text: draft}}
			g.endPTT()
			g.pollSpeech()
			g.pollSpeech()
			g.projects.workers.Wait()
			if store.saved.Turn != "" || len(store.controls) != 0 || g.globalDraft != draft || g.voice.canvas != nil || g.voice.tap.locked {
				t.Errorf("finish pending=%v width=%d post=%v controls=%d staged=%v", pending, width, store.saved.Turn != "", len(store.controls), g.globalDraft == draft)
				continue
			}
			g.updatePlanningControls()
			button := g.planning.composerButton
			if button == nil || button.GetWidget().Disabled || pending && button.Text().Label != "Steer" || !pending && button.Text().Label != "Send" {
				t.Fatal("wrong staged action")
			}
			button.Click()
			event.ExecuteDeferred()
			g.projects.workers.Wait()
			if pending {
				if len(store.controls) != 1 || (<-store.controls).Turn != "pending" || store.saved.Turn != "" {
					t.Fatal("explicit steer missed the pending turn")
				}
			} else if store.saved.Input != draft || store.saved.Turn == "" || len(s.Turns) != 1 {
				t.Fatal("explicit send did not post the staged draft")
			}
		}
	}
}
