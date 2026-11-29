//go:build gui

// Presents source-derived excerpts and the parent's assessment beside the private tool receipt.
// The operator can inspect the raw result even while the child is waiting or being retried.
package gui

import (
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"strings"
)

func (g *Game) toolForkCard(block *widget.Container, job string, r *domain.ToolResult, legacy string) {
	if r == nil {
		g.toolTakeaway(block, legacy)
		return
	}
	section := func(label, text string) {
		block.AddChild(g.formLabel(label), widget.NewText(widget.TextOpts.Text(text, g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(float64(max(48, g.chatBubbleWidth()-16)))))
	}
	if r.Fork == nil {
		g.toolTakeaway(block, legacy)
	} else {
		f := r.Fork
		g.toolTakeaway(block, f.Answer)
		for _, text := range r.Excerpts() {
			section("Source excerpt", text)
		}
		if f.Score == "" && len(f.Attempts) > 0 {
			last := f.Attempts[len(f.Attempts)-1]
			if last.Rejection != "" {
				section("Fork status", last.Stage+" · "+last.Rejection+" Retrying or awaiting assessment.")
			}
		}
		if f.Score != "" {
			section("Parent assessment", strings.ReplaceAll(f.Score, "_", " ")+" · "+f.Reason)
		}
	}
	key := job + "/" + r.CallID
	open := g.planning.expandedTool == key
	label := "View result"
	if open {
		label = "Hide result"
	}
	toggle := func() {
		if open {
			g.planning.expandedTool = ""
		} else {
			g.planning.expandedTool = key
		}
		g.layoutDirty = true
	}
	g.projectButton(block, label, toggle)
	address := hud.ActionAddress{Operation: "open", Kind: "tool-result", Owner: job, Target: r.CallID}
	g.planning.resultActions = append(g.planning.resultActions, catalogAction{hud.Destination{Address: address, Name: label, Path: "Chat / " + r.Name + " / " + r.CallID + " / " + label}, toggle})
	if open {
		section("Tool result", r.Content)
		if r.Fork != nil {
			for _, a := range r.Fork.Attempts {
				outcome := a.Output.Finish
				if a.Output.Interruption != "" {
					outcome += " · " + a.Output.Interruption.Error()
				}
				section("Fork transcript", fmt.Sprintf("%s · %s · %s · %s\n%s\n%s", a.At.Local().Format("15:04:05"), a.Stage, a.Job, outcome, a.Rejection, a.Output.Text))
				for _, c := range a.Output.Calls {
					section(c.Name, c.Arguments)
				}
			}
		}
	}
}
