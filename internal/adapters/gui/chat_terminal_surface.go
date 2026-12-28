//go:build gui

// Draws the selected PTY screen and sends focused keyboard input to its controller.
package gui

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/exp/textinput"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type chatTerminalSurface struct {
	*widget.TextInput
	g       *Game
	address modelAddress
	t       *chatTerminalPane
	output  *terminalOutput
	cell    float64
	line    int
	ime     textinput.Composer
}

func (g *Game) newChatTerminalSurface(a modelAddress, t *chatTerminalPane) *chatTerminalSurface {
	e := &chatTerminalSurface{TextInput: g.newProjectInput("", ignoreDocumentTextChange), g: g, address: a, t: t}
	e.GetWidget().CustomData = e
	size := float64(max(10, min(16, g.prefs.Font)))
	e.cell = text.Advance("M", mdStyle{mono: true, size: size}.face())
	e.line = terminalLineHeight(size)
	e.ime.OnNewSession = func() *textinput.SessionOptions {
		r := e.GetWidget().Rect.Inset(4)
		// Match the document IME anchor when Android shrinks the canvas.
		y := r.Min.Y
		if g.runtimeInfo.CanvasFitsKeyboard {
			y = 0
		}
		return &textinput.SessionOptions{CaretBounds: image.Rect(r.Min.X, y, r.Min.X+2, y+e.line)}
	}
	e.ime.OnCommit = func(c *textinput.Commit) {
		e.enqueue(c.Text())
	}
	e.ime.OnEndByUser = func() {
		g.ui.ClearFocus()
	}
	return e
}
func (e *chatTerminalSurface) PreferredSize() (int, int) {
	return 44, 44
}
func (t *chatTerminalPane) failedRequest(q domain.WorkspaceRequest) {
	t.queue = ""
	switch q.Action {
	case "chat-terminal-screen", "chat-terminal-input", "chat-terminal-resize":
		if q.ID == t.selected {
			t.state = terminalUnavailable
			t.screen, t.caret = "", ""
			t.surface = nil
			t.size = ""
		}
	}
}

func (t *chatTerminalPane) liveTarget(a modelAddress) terminalOutputID {
	return terminalOutputID{chat: a, session: t.selected, host: t.host, page: "live", environment: t.environment}
}

func (t *chatTerminalPane) discardChangedInput(a modelAddress) {
	if t.state != "Running" || t.queueTarget != t.liveTarget(a) {
		t.queue = ""
	}
}

func (e *chatTerminalSurface) currentInput() bool {
	t := e.t
	if e.output == nil || e.g.terminalOutput != e.output || e.output.live != e || e.output.id != t.liveTarget(e.address) {
		return false
	}
	if t.state != "Running" || t.permissionPage || t.chooser || t.hosts || t.controls || t.readingHistory {
		return false
	}
	a, ok := e.g.modelAddress()
	return ok && a == e.address && (a.project != "" || e.g.ownsPlanningTerminal())
}

func (e *chatTerminalSurface) enqueue(s string) {
	t := e.t
	if s == "" || !e.currentInput() {
		return
	}
	t.discardChangedInput(e.address)
	t.queueTarget = e.output.id
	if len(t.queue)+len(s) > 65536 {
		t.notice = "Terminal input buffer full."
		e.g.layoutDirty = true
		return
	}
	if e.output != nil && e.g.bubbleText.active == &e.output.passage {
		e.g.bubbleText.clear()
	}
	t.queue += s
}
func (e *chatTerminalSurface) Render(screen *ebiten.Image) {
	r := e.GetWidget().Rect
	clip := screen.Bounds().Intersect(r)
	if clip.Empty() {
		return
	}
	dst := screen.SubImage(clip).(*ebiten.Image)
	dst.Fill(panelColor)
	if e.output == nil {
		return
	}
	e.output.update(e.t.screen, r.Dx())
	p := &e.output.passage
	var col, row int
	_, err := fmt.Sscanf(e.t.caret, "%d,%d", &col, &row)
	frozen := e.output.frozen()
	if !frozen {
		// The PTY has at least five rows, even above a landscape keyboard.
		// Keep hit testing and the frozen selection on the same visible rows.
		p.offsetY = 0
		if err == nil && row >= 0 && row < 80 {
			p.offsetY = max(0, row+1-max(1, (r.Dy()-8)/e.line)) * e.line
		}
	}
	r.Min.Y -= p.offsetY
	p.layout.paint(dst, r.Inset(4))
	if !frozen && err == nil {
		vector.FillRect(dst, float32(r.Min.X+4)+float32(float64(col)*e.cell), float32(r.Min.Y+4+(row+1)*e.line-2), float32(e.cell), 2, color.White, false)
	}

}
func (e *chatTerminalSurface) Update(info *widget.UpdateObject) {
	e.GetWidget().Update(info)
	if !e.currentInput() {
		e.ime.Cancel()
		return
	}
	r := e.GetWidget().Rect
	if r.Dx() > 0 && r.Dy() > 0 && e.t.pending == nil && e.t.notice == "" {
		size := fmt.Sprintf("%dx%d", max(20, min(200, int(float64(r.Dx()-8)/e.cell))), max(5, min(80, (r.Dy()-8)/e.line)))
		if size != e.t.size {
			e.g.requestChatTerminal(e.address, e.t, "resize", e.t.selected, size)
			e.t.size = size
		}
	}
	if !e.IsFocused() || e.t.permissionPage {
		e.ime.Cancel()
		return
	}
	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl)
	if ctrl && inpututil.IsKeyJustPressed(ebiten.KeyBracketRight) {
		e.ime.Cancel()
		e.g.ui.ClearFocus()
		e.g.setNavTarget(e)
		return
	}
	if ctrl {
		e.controlKeys(ebiten.IsKeyPressed(ebiten.KeyShift), inpututil.IsKeyJustPressed)
		return
	}
	for _, key := range []struct {
		k     ebiten.Key
		value string
	}{
		{ebiten.KeyBackspace, "\x7f"}, {ebiten.KeyEnter, "\r"}, {ebiten.KeyTab, "\t"}, {ebiten.KeyEscape, "\x1b"},
		{ebiten.KeyArrowUp, "\x1b[A"}, {ebiten.KeyArrowDown, "\x1b[B"}, {ebiten.KeyArrowRight, "\x1b[C"}, {ebiten.KeyArrowLeft, "\x1b[D"},
		{ebiten.KeyHome, "\x1b[H"}, {ebiten.KeyEnd, "\x1b[F"}, {ebiten.KeyDelete, "\x1b[3~"},
	} {
		if navigationRepeat(inpututil.KeyPressDuration(key.k)) {
			e.enqueue(key.value)
			return
		}
	}
	handled, _ := e.ime.Update()
	if !handled {
		e.enqueue(string(ebiten.AppendInputChars(nil)))
	}
}

func (e *chatTerminalSurface) controlKeys(shift bool, pressed func(ebiten.Key) bool) {
	if shift {
		if pressed(ebiten.KeyC) {
			if e.output != nil {
				e.output.copySelection()
			}
			return
		}
		if pressed(ebiten.KeyV) {
			e.paste()
			return
		}
	}
	for k := ebiten.KeyA; k <= ebiten.KeyZ; k++ {
		if pressed(k) {
			e.enqueue(string(byte(k - ebiten.KeyA + 1)))
		}
	}
}

func (g *Game) terminalHasFocus() bool {
	f, ok := g.ui.GetFocusedWidget().(*widget.TextInput)
	if !ok {
		return false
	}
	_, ok = f.GetWidget().CustomData.(*chatTerminalSurface)
	return ok
}

// The only retry is a fresh, non-selecting screen read. Input delivery may
// have succeeded even when its acknowledgement was lost.
type terminalRecovery struct {
	target   terminalOutputID
	attempts int
}

const reconnectingTerminal = "Reconnecting to terminal…"
const terminalUnavailable = "Terminal unavailable. Reopen it from Terminal sessions."

// Older owners and attached clients can reduce a failed start to a generic
// error. Ask for the same availability report shown in Terminal sessions.
// Never repeat the start or forward command, approval or session selection.
func requestTerminalView(ctx context.Context, store chatTerminalStore, q domain.WorkspaceRequest) (domain.WorkspaceView, error) {
	view, err := store.ChatTerminal(ctx, q)
	if err == nil || q.Action != "chat-terminal-start" || q.ProjectID == "" || q.Argument != "" ||
		ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, domain.ErrWorkerDenied) || domain.TerminalTransportInterrupted(err) {
		return view, err
	}
	list, readErr := store.ChatTerminal(ctx, domain.WorkspaceRequest{ProjectID: q.ProjectID, Thread: q.Thread, Action: "chat-terminal-list"})
	if readErr == nil && ctx.Err() == nil && list.Report != "" {
		return domain.WorkspaceView{}, errors.New(list.Report)
	}
	return domain.WorkspaceView{}, err
}

func (t *chatTerminalPane) terminalFailure(a modelAddress, r workspaceReply) {
	q := r.request
	previous := t.state
	t.failedRequest(q)
	t.notice = r.err.Error()
	if !domain.TerminalTransportInterrupted(r.err) || q.ID != t.selected || q.ID == "" || t.recovery.attempts >= 4 ||
		(previous != "Running" && previous != reconnectingTerminal) ||
		(q.Action != "chat-terminal-input" && q.Action != "chat-terminal-resize" && (q.Action != "chat-terminal-screen" || q.Argument != "")) {
		t.recovery = terminalRecovery{}
		return
	}
	t.recovery.target = t.liveTarget(a)
	t.next = time.Now().Add(time.Second << t.recovery.attempts)
	t.recovery.attempts++
	t.state = reconnectingTerminal
	t.notice = ""
}

func (t *chatTerminalPane) readyForScreen(a modelAddress) bool {
	if t.chooser || t.readingHistory || t.hosts || t.notice != "" || time.Now().Before(t.next) {
		return false
	}
	return t.state == "Running" || t.state == reconnectingTerminal && t.recovery.attempts > 0 && t.recovery.target == t.liveTarget(a)
}

func (t *chatTerminalPane) acceptRecovery(a modelAddress, r workspaceReply) bool {
	if t.recovery.attempts == 0 {
		return true
	}
	if r.request.Action != "chat-terminal-screen" || r.request.Argument != "" {
		t.recovery = terminalRecovery{}
		if t.state == reconnectingTerminal {
			t.state = terminalUnavailable
		}
		return true
	}
	target := t.recovery.target
	if t.liveTarget(a) != target || r.request.ID != target.session || t.state != reconnectingTerminal ||
		r.err == nil && (r.view.Base != "" && r.view.Base != target.host || r.view.Detail == "Running" && r.view.ComparedBase != target.environment) {
		t.recovery = terminalRecovery{}
		if t.state == reconnectingTerminal {
			t.state = "Terminal changed. Reopen it from Terminal sessions."
		}
		return false
	}
	if r.err == nil {
		t.recovery = terminalRecovery{}
	}
	return true
}
