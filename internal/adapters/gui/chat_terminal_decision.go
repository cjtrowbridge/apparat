//go:build gui

// Renders the operator's choice beside the corresponding transcript tool step.
// Decision delivery has its own request slot so screen polling cannot delay a click.
package gui

import (
	"context"
	"errors"
	"image/color"
	"runtime"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
)

type terminalDecisionState struct {
	job, status string
	value       domain.TerminalDecision
	retry       func()
}

func (t *chatTerminalPane) decisionFor(job string) *domain.TerminalDecision {
	if job != "" && t.decision.job == job {
		return &t.decision.value
	}
	return nil
}

func (g *Game) sendDecisionResult(a modelAddress, t *chatTerminalPane, job, body string, failed bool) {
	if t.decisionPending != nil || t.decision.job != job {
		return
	}
	d := *t.decisionFor(job)
	q := domain.WorkspaceRequest{ProjectID: a.project, Thread: a.session, Path: ".", ID: job, Argument: body, Approved: !failed, Decision: &d, Action: "agent-terminal-result"}
	q.Bindings.Mode = domain.ChatShellMode(t.environment)
	result := make(chan workspaceReply, 1)
	t.decisionPending = result
	t.decision.retry = nil
	t.decision.status = "Saving…"
	g.layoutDirty = true
	store := g.runtimeInfo.Queries
	user := g.planning.sync.user
	g.projects.workers.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		err := errors.New("chat storage unavailable")
		if a.project != "" {
			w, ok := store.(workspaceStore)
			if ok {
				_, err = w.Workspace(ctx, q)
			}
		} else {
			p, ok := store.(planningStore)
			if ok {
				base := "ok"
				if failed {
					base = "failed"
				}
				err = p.SavePlanning(ctx, user, "global-terminal-result", domain.GlobalRequest{Bindings: q.Bindings, Session: a.session, Turn: job, Base: base, Input: body, Decision: &d})
			}
		}
		q.Action = "decision-result"
		result <- workspaceReply{request: q, err: err}
	})
}

func decisionIcons(kind string) []string {
	switch kind {
	case "approve":
		return []string{"2705"}
	case "deny":
		return []string{"274c"}
	case "reply":
		return []string{"274c", "2753"}
	case "always", "automatic":
		return []string{"1f4af"}
	}
	return nil
}

func (g *Game) decisionButton(parent *widget.Container, kind, label string, click func()) *widget.Button {
	layer := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()))
	parent.AddChild(layer)
	icons := decisionIcons(kind)
	b := g.projectButton(layer, label, click, widget.ButtonOpts.TextPadding(&widget.Insets{Left: 12 + tabIconSize*len(icons), Right: 10}),
		widget.ButtonOpts.WidgetOpts(widget.WidgetOpts.MinSize(0, 44), widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{StretchHorizontal: true, StretchVertical: true})))
	for i, name := range icons {
		icon := leadingIcon(name)
		icon.GetWidget().LayoutData = widget.AnchorLayoutData{VerticalPosition: widget.AnchorLayoutPositionCenter, Padding: &widget.Insets{Left: 6 + i*tabIconSize}}
		layer.AddChild(icon)
	}
	return b
}

func (g *Game) decisionCard(parent *widget.Container, t *chatTerminalPane, job, tool string, d *domain.TerminalDecision, queued bool) {
	if job == "" {
		return
	}
	status := ""
	var retry func()
	if t != nil && t.decision.job == job {
		if d == nil {
			d = t.decisionFor(job)
			status = t.decision.status
		}
		if t.decision.retry != nil {
			status = t.decision.status
			retry = t.decision.retry
		}
	}
	if d == nil {
		return
	}
	if queued {
		status = "Waiting for session host"
	}
	target := "this command"
	if tool == "terminal_open" {
		target = "opening a new terminal"
	}
	label := ""
	ink := color.NRGBA{R: 72, G: 255, B: 116, A: 255}
	switch d.Kind {
	case "approve":
		label = "You approved " + target + " once."
	case "deny", "reply":
		label = "You denied " + target + "."
		ink = color.NRGBA{R: 255, G: 118, B: 118, A: 255}
	case "always":
		label = "You allowed this exact command for this terminal."
	case "automatic":
		label = "Automatically approved by your saved rule."
	default:
		return
	}
	row := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewAnchorLayout()), widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.RowLayoutData{Stretch: true})))
	box := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout(widget.RowLayoutOpts.Direction(widget.DirectionVertical), widget.RowLayoutOpts.Padding(widget.NewInsetsSimple(8)), widget.RowLayoutOpts.Spacing(4))), widget.ContainerOpts.BackgroundImage(uiimage.NewNineSliceColor(color.Black)), widget.ContainerOpts.WidgetOpts(widget.WidgetOpts.LayoutData(widget.AnchorLayoutData{HorizontalPosition: widget.AnchorLayoutPositionEnd})))
	row.AddChild(box)
	parent.AddChild(row)
	header := controlRow(box)
	icons := decisionIcons(d.Kind)
	for _, name := range icons {
		header.AddChild(widget.NewGraphic(widget.GraphicOpts.Image(emojiIcon(name))))
	}
	face := mdStyle{mono: true, size: float64(max(14, g.prefs.Font))}.face()
	width := g.chatBubbleWidth() - 16
	header.AddChild(widget.NewText(widget.TextOpts.Text(label, &face, ink), widget.TextOpts.MaxWidth(float64(max(48, width-(tabIconSize+8)*len(icons))))))
	if d.Reply != "" {
		box.AddChild(widget.NewText(widget.TextOpts.Text(d.Reply, &face, color.White), widget.TextOpts.MaxWidth(float64(width))))
	}
	if status != "" {
		box.AddChild(g.detailText(status))
	}
	if retry != nil {
		g.projectButton(box, "Retry", retry)
	}
}

func defaultChatView(platform string) string {
	if platform == "android" || platform == "ios" {
		return ""
	}
	return "split"
}

func (g *Game) currentChatTerminal() (modelAddress, *chatTerminalPane) {
	a, ok := g.modelAddress()
	if !ok || !domain.ValidID(a.session) || g.inWorkspace() && !g.projects.workspace.agentThread {
		return a, nil
	}
	if g.planning.terminals == nil {
		g.planning.terminals = make(map[modelAddress]*chatTerminalPane)
	}
	t := g.planning.terminals[a]
	if t == nil {
		t = &chatTerminalPane{view: defaultChatView(runtime.GOOS)}
		g.planning.terminals[a] = t
	}
	return a, t
}

func (g *Game) chatShellMode(a modelAddress) string {
	pane := g.planning.terminals[a]
	if pane == nil || pane.selected == "" {
		return ""
	}
	return domain.ChatShellMode(pane.environment)
}

type sharedDecisionStore interface {
	DecideChatTerminal(context.Context, domain.ChatAddress, string, domain.TerminalDecision) error
}

func (g *Game) submitChatDecision(store sharedDecisionStore, a modelAddress, t *chatTerminalPane, w *domain.ChatTerminalWait) {
	address := domain.ChatAddress{Project: a.project, Session: a.session, Turn: w.Job}
	call, d := w.CallID, t.decision.value
	ch := make(chan workspaceReply, 1)
	t.decisionPending = ch
	g.projects.workers.Go(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := store.DecideChatTerminal(ctx, address, call, d)
		ch <- workspaceReply{request: domain.WorkspaceRequest{Action: "shared-decision", ID: address.Turn}, err: err}
	})
}

// A remembered approval belongs to the controlling device and shell.
// An unbound legacy request uses the current selection.
func (g *Game) controlsTerminalWait(w *domain.ChatTerminalWait) bool {
	device, ok := g.runtimeInfo.Queries.(interface{ ChatTerminalDevice() string })
	return w.Controller == "" || ok && device.ChatTerminalDevice() == w.Controller
}

func (g *Game) allowsExact(t *chatTerminalPane, w *domain.ChatTerminalWait) bool {
	if t.permission != "always-ask" || w.Open || w.Observe || t.selected == "" || !g.controlsTerminalWait(w) {
		return false
	}
	return (w.Terminal == "" || w.Terminal == t.selected) && t.exactCommands[domain.TerminalCommandKey(t.selected, w.Command)]
}
