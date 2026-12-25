//go:build gui

// Shares literal terminal rendering, pointer selection and clipboard controls.
// One visible session owns the frozen display until selection ends or its address changes.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/hud"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

type terminalOutputID struct {
	chat                                     modelAddress
	session, host, page, cursor, environment string
}

type terminalOutput struct {
	game    *Game
	id      terminalOutputID
	passage selectablePassage
	source  string
	size    float64
	width   int
	live    *chatTerminalSurface
}

func terminalLineHeight(size float64) int {
	return int(math.Ceil(size * 1.35))
}

func (g *Game) detachMissingOutput() {
	o := g.terminalOutput
	if o != nil && !slices.Contains(g.bubbleText.views, &o.passage) {
		g.terminalOutput = nil
	}
}

func (g *Game) bindOutput(id terminalOutputID, w *widget.Widget, row *widget.Container, size float64, live *chatTerminalSurface) *terminalOutput {
	o := g.terminalOutput
	if o == nil || o.id != id {
		o = &terminalOutput{game: g, id: id}
		g.terminalOutput = o
	}
	p := &o.passage
	o.live = live
	p.view = w
	p.row = row
	p.inset = 4
	if p.layout == nil || size != o.size {
		o.width = -1
		o.size = size
	}
	p.tap = nil
	if live != nil {
		p.tap = func() {
			g.ui.SetFocusedWidget(live.TextInput)
		}
	}
	label := "Copy selection"
	if live != nil {
		label = "Copy"
	}
	p.copy = g.projectButton(row, label, o.copySelection)
	p.copy.GetWidget().Disabled = p.layout == nil || p.selected() == ""
	if !p.copy.GetWidget().Disabled {
		g.bubbleText.active = p
	}
	g.bubbleText.views = append(g.bubbleText.views, p)
	return o
}

func (o *terminalOutput) frozen() bool {
	p := &o.passage
	return o.game.bubbleText.pending == p || p.layout != nil && p.layout.selectionStart != p.layout.selectionEnd
}
func (o *terminalOutput) current() bool {
	g, id := o.game, o.id
	if g.terminalOutput != o {
		return false
	}
	if o.live != nil {
		return o.live.currentInput()
	}
	if id.page == "terminal-session" || id.page == "terminal-history" {
		w := &g.projects.workspace
		return g.inWorkspace() && w.id == id.chat.project && w.mode == id.page && w.runID == id.session && (w.mode != "terminal-history" || w.cursor == id.cursor)
	}
	a, t := g.currentChatTerminal()
	if t == nil || a != id.chat || t.host != id.host || t.selected != id.session || t.environment != id.environment || t.chooser || t.hosts || t.permissionPage || g.modelPageOpen() || (a.project == "" && !g.ownsPlanningTerminal()) {
		return false
	}
	if t.readingHistory {
		return id.page == "history" && t.historyCursor == id.cursor
	}
	return !t.controls && id.page == "ended" && t.state != "Running"
}
func (o *terminalOutput) copySelection() {
	if o.passage.layout != nil && o.current() {
		o.game.copyDocument(o.passage.selected())
	}
}
func (e *chatTerminalSurface) paste() {
	if !e.currentInput() {
		return
	}
	e.g.pasteInto(e.enqueue)
}

func (o *terminalOutput) update(value string, width int) {
	width = max(1, width-8)
	p := &o.passage
	if p.layout != nil && o.frozen() {
		value = o.source
	}
	if p.layout != nil && value == o.source && width == o.width {
		return
	}
	old := p.layout
	o.source, o.width = value, width
	p.layout = literalTerminalLayout(value, width, o.size, o.live == nil)
	if old != nil && o.game.bubbleText.active == p {
		p.layout.selectionStart = old.selectionStart
		p.layout.selectionEnd = old.selectionEnd
	}
}

// Newlines and tabs are exact clipboard bytes. Only the geometry wraps.
func literalTerminalLayout(value string, width int, size float64, wrap bool) *mdLayout {
	style := mdStyle{mono: true, size: size}
	face := style.face()
	cell := text.Advance("M", face)
	lineHeight := float64(terminalLineHeight(size))
	m := &mdLayout{right: float64(width), base: size, terminalRows: []int{0}}
	start := 0
	advance := 0.0
	flush := func(end int) {
		if end > start {
			m.run(value[start:end], style, advance)
		}
		advance = 0
		start = end
	}
	nextLine := func() {
		m.terminalRows = append(m.terminalRows, m.plain.Len())
		m.y += lineHeight
		m.x = 0
		m.height = 0
	}
	for i, r := range value {
		if r == '\n' {
			flush(i)
			m.plain.WriteByte('\n')
			start = i + 1
			nextLine()
			continue
		}
		w := text.Advance(string(r), face)
		if r == '\t' {
			flush(i)
			next := (math.Floor(m.x/(8*cell)) + 1) * 8 * cell
			m.run("\t", style, next-m.x)
			start = i + 1
			continue
		}
		if wrap && m.x+advance > 0 && m.x+advance+w > float64(width) {
			flush(i)
			nextLine()
		}
		advance += w
	}
	flush(len(value))
	m.height = lineHeight
	return m
}

type terminalTranscript struct {
	*widget.Text
	output *terminalOutput
	value  string
}

func (v *terminalTranscript) PreferredSize() (int, int) {
	_, h := v.output.passage.layout.size()
	return 44, h + 8
}
func (v *terminalTranscript) SetLocation(r image.Rectangle) {
	v.Text.SetLocation(r)
	v.output.update(v.value, r.Dx())
}
func (v *terminalTranscript) Render(dst *ebiten.Image) {
	r := v.GetWidget().Rect
	clip := r.Intersect(dst.Bounds())
	if !clip.Empty() {
		v.output.passage.layout.paint(dst.SubImage(clip).(*ebiten.Image), r.Inset(4))
	}
}

func (g *Game) terminalTranscript(c *widget.Container, id terminalOutputID, value string) {
	row := controlRow(c)
	v := &terminalTranscript{Text: g.detailText(""), value: value}
	v.GetWidget().LayoutData = widget.RowLayoutData{Stretch: true}
	v.output = g.bindOutput(id, v.GetWidget(), row, float64(max(10, min(16, g.prefs.Font))), nil)
	v.output.update(value, g.detailPanePreferredWidth())
	c.AddChild(v)
}

func (g *Game) terminalClipboardActions() []catalogAction {
	o := g.terminalOutput
	if o == nil || o.passage.layout == nil {
		return nil
	}
	if !o.current() {
		return nil
	}
	owner := o.id.owner()
	action := func(id, name string, run func()) catalogAction {
		address := hud.ActionAddress{Operation: "task", Kind: "terminal-clipboard", Owner: owner, Target: id}
		return catalogAction{hud.Destination{Address: address, Name: name, Path: "Terminal / " + name}, run}
	}
	var actions []catalogAction
	if o.passage.selected() != "" {
		actions = append(actions, action("copy", "Copy selection", o.copySelection))
	}
	if o.live != nil {
		actions = append(actions, action("paste", "Paste", o.live.paste))
	}
	return actions
}

func (id terminalOutputID) owner() string {
	owner := id.chat.project + "/" + id.chat.session + "/" + id.host + "/" + id.session + "/" + id.page + "/" + id.cursor
	if id.environment != "" {
		owner += "/" + id.environment
	}
	return owner
}

func (g *Game) showTerminalKeys(a modelAddress, t *chatTerminalPane) bool {
	return t.controls && !t.permissionPage && !t.chooser && !t.hosts && !t.readingHistory && t.selected != "" && !g.modelPageOpen() && (t.view != "" || g.desktopPlanning()) && (a.project != "" || g.ownsPlanningTerminal())
}

// The same buttons and task addresses target one rendered terminal.
// Resolving a task cannot redirect its input to another host or shell.
func (g *Game) terminalTasks() []catalogAction {
	keys := append(g.terminalClipboardActions(), g.terminalKeyActions()...)
	keys = append(keys, g.terminalHistoryTasks()...)
	return append(keys, g.workspaceTerminalTasks()...)
}
func (g *Game) terminalKeyActions() []catalogAction {
	a, t := g.currentChatTerminal()
	if t == nil || !g.showTerminalKeys(a, t) {
		return nil
	}
	target := t.liveTarget(a)
	owner := target.owner()
	var actions []catalogAction
	addKey := func(label, action, arg string) {
		key := action
		if action == "input" || action == "resize" {
			key += "-" + strings.ToLower(label)
		}
		id := hud.ActionAddress{Operation: "task", Kind: "terminal-key", Owner: owner, Target: key}
		dest := hud.Destination{Address: id, Name: label, Path: "Chat / Terminal controls / " + label}
		actions = append(actions, catalogAction{dest, func() {
			current, pane := g.currentChatTerminal()
			if current != a || pane != t || !g.showTerminalKeys(a, t) || t.liveTarget(a) != target || action != "history" && t.state != "Running" {
				return
			}
			if action == "history" {
				t.controls = false
			}
			g.requestChatTerminal(a, t, action, target.session, arg)
		}})
	}
	addKey("Retained output", "history", "")
	if t.state != "Running" {
		return actions
	}
	for _, key := range []struct{ name, bytes string }{{"Tab", "\t"}, {"Escape", "\x1b"}, {"Interrupt", "\x03"}, {"Up", "\x1b[A"}, {"Down", "\x1b[B"}, {"Left", "\x1b[D"}, {"Right", "\x1b[C"}} {
		addKey(key.name, "input", key.bytes)
	}
	for _, size := range []string{"40x20", "80x24", "120x40"} {
		addKey(size, "resize", size)
	}
	addKey("Take control", "take", "")
	addKey("End terminal", "stop", "")
	return actions
}

func (g *Game) terminalHistoryTasks() []catalogAction {
	o := g.terminalOutput
	if o == nil || o.id.page != "history" || !o.current() {
		return nil
	}
	id := o.id
	task := func(key, name, action, arg string) catalogAction {
		address := hud.ActionAddress{Operation: "task", Kind: "terminal-history", Owner: id.owner(), Target: key}
		dest := hud.Destination{Address: address, Name: name, Path: "Chat / Retained output / " + name}
		return catalogAction{dest, func() {
			if !o.current() {
				return
			}
			a, t := g.currentChatTerminal()
			if action == "screen" {
				t.readingHistory = false
				g.layoutDirty = true
			}
			g.requestChatTerminal(a, t, action, id.session, arg)
		}}
	}
	actions := []catalogAction{task("live", "Return to live screen", "screen", "")}
	if id.cursor != "" {
		actions = append(actions, task("older", "Older output", "history", id.cursor))
	}
	return actions
}
