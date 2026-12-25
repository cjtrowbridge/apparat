//go:build gui

// Routes terminal lifecycle, controller handoff and bounded input via workspace operations.
// Session output is separate from telemetry and stays on its owning node.
package gui

import (
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func (g *Game) terminalScreen(c *widget.Container, w *workspacePanel) {
	if w.mode == "terminal-session" || w.mode == "terminal-history" {
		id := terminalOutputID{chat: modelAddress{project: w.id}, session: w.runID, page: w.mode}
		if w.mode == "terminal-history" {
			id.cursor = w.cursor
		}
		g.terminalTranscript(c, id, w.report)
	} else if w.report != "" {
		c.AddChild(g.detailText(w.report))
	}
	if w.mode == "terminal" {
		project, cursor := w.id, w.cursor
		current := func() bool {
			return g.inWorkspace() && w.mode == "terminal" && w.id == project && w.cursor == cursor && g.projects.pending == nil
		}
		for _, choice := range w.choices {
			g.workspaceRow(c, choice.Label, func() {
				if !current() {
					return
				}
				if w.runID != choice.ID {
					w.message = ""
				}
				w.runID = choice.ID
				g.workspaceGo("terminal-session", "terminal-screen")
			})
		}
		if w.cursor != "" {
			g.projectButton(c, "More sessions", func() {
				if !current() {
					return
				}
				w.argument = w.cursor
				g.workspaceRequest("terminal-list")
			})
		}
		if w.report == "" {
			g.projectButton(c, "Start isolated terminal", func() {
				if !current() {
					return
				}
				w.message = ""
				w.runID, _ = domain.NewID(time.Now(), nil)
				g.workspaceRequest("terminal-start")
			})
		}
	} else {
		if w.mode == "terminal-session" && w.selected.State != "Ended" {
			g.multilineProjectField(c, "Terminal input", &w.message)
		}
		for _, task := range g.workspaceTerminalTasks() {
			g.projectButton(c, task.Name, task.open)
		}
	}
}

// A second click on the original button cannot act as confirmation.
// Bind confirmation and user input to the session that displayed the controls.
func (g *Game) workspaceTerminalTasks() []catalogAction {
	w := &g.projects.workspace
	if !g.inWorkspace() || w.runID == "" || (w.mode != "terminal-session" && w.mode != "terminal-history") {
		return nil
	}
	project, session, mode, state := w.id, w.runID, w.mode, w.selected.State
	owner := project + "/" + session + "/" + mode
	var actions []catalogAction
	task := func(key, label string, run func()) {
		address := hud.ActionAddress{Operation: "task", Kind: "workspace-terminal", Owner: owner, Target: key}
		dest := hud.Destination{Address: address, Name: label, Path: "Projects / Terminal / " + label}
		actions = append(actions, catalogAction{dest, func() {
			if g.inWorkspace() && g.projects.pending == nil && w.id == project && w.runID == session && w.mode == mode && w.selected.State == state {
				run()
			}
		}})
	}
	if mode == "terminal-history" {
		cursor := w.cursor
		if cursor != "" {
			task("older-"+cursor, "Older output", func() {
				if w.cursor == cursor {
					w.argument = cursor
					g.workspaceRequest("terminal-history")
				}
			})
		}
		return actions
	}
	if state != "Ended" {
		send := func(input string) {
			w.argument = input
			g.workspaceRequest("terminal-input")
		}
		task("line", "Send line", func() {
			send(w.message + "\r")
		})
		for _, key := range []struct{ label, input string }{{"Enter", "\r"}, {"Tab", "\t"}, {"Escape", "\x1b"}, {"Interrupt", "\x03"}, {"Up", "\x1b[A"}, {"Down", "\x1b[B"}, {"Left", "\x1b[D"}, {"Right", "\x1b[C"}} {
			task(strings.ToLower(key.label), key.label, func() {
				send(key.input)
			})
		}
		task("text", "Send text without Enter", func() {
			send(w.message)
		})
		for _, size := range []string{"40x20", "80x24", "120x40"} {
			task("resize-"+size, size, func() {
				w.argument = size
				g.workspaceRequest("terminal-resize")
			})
		}
		for _, choice := range []struct{ label, action string }{{"Take control", "terminal-take"}, {"End session", "terminal-stop"}} {
			token := owner + "/" + choice.action
			if w.confirmation == token {
				task("confirm-"+choice.action, "Confirm "+choice.label, func() {
					if w.confirmation == token {
						g.workspaceRequest(choice.action)
					}
				})
			} else {
				task(choice.action, choice.label, func() {
					w.confirmation = token
					g.layoutDirty = true
				})
			}
		}
	}
	task("history", "Retained output", func() {
		g.workspaceGo("terminal-history", "terminal-history")
	})
	task("screen", "Refresh screen", func() {
		g.workspaceRequest("terminal-screen")
	})
	return actions
}
