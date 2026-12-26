//go:build gui

// Check the actual task widgets for clipped identifiers and verified text.
// Line breaks belong to the display only, including after a width change.
package gui

import (
	"strings"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
)

func TestProjectTaskDigestBounds(t *testing.T) {
	const run = "01M00000000000000000000000"
	digest := strings.Repeat("abcdef09", 8)
	for _, width := range []int{360, 390, 1280} {
		g := inventoryGame(t, width, 844)
		for _, mode := range []string{"task", "result", "output", "output-options"} {
			w := &workspacePanel{id: "worker-fixture/test", mode: mode, runID: run}
			value := "text/plain; charset=utf-8 · 39 bytes\nSHA-256 " + digest
			switch mode {
			case "task":
				value = strings.Repeat("界", 43) + "  .txt"
				w.selected.Detail = value
			case "result":
				value = "Completed snapshot · 20 bytes\nRun " + run + "\nSHA-256 " + digest
				w.report = value
			case "output":
				value = "Verified sample.txt\n" + strings.Repeat("W", 120) + "  end\n"
				w.report = value
			case "output-options":
				w.outputDetails = value
			}
			pane := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
			g.taskChatScreen(pane, w)
			found := false
			for _, item := range pane.Children() {
				label, ok := item.(*widget.Text)
				if !ok || strings.ReplaceAll(label.Label, "\n", "") != strings.ReplaceAll(value, "\n", "") {
					continue
				}
				if mode == "result" && !strings.Contains(label.Label, "20 bytes") {
					t.Error("split size in completion report", width)
				}
				if mode == "output-options" && !strings.Contains(label.Label, "charset=utf-8") {
					t.Error("split encoding in metadata", width)
				}
				found = true
				label.Validate()
				size, _ := label.PreferredSize()
				if size > int(g.detailTextMaxWidth())+1 {
					t.Error("clipped task text", mode, width, size, g.detailTextMaxWidth())
				}
			}
			if !found || w.runID != run || w.selected.Detail+w.report+w.outputDetails != value {
				t.Fatal("task text or selected run changed", mode, width)
			}
		}
		g.Close()
	}
}

func TestProjectTaskHeading(t *testing.T) {
	for _, width := range []int{360, 390, 1280} {
		g := inventoryGame(t, width, 780)
		g.projects.store = layoutRegistry{}
		selectTabThroughStrip(t, g, hud.TabProjects)
		project := domain.Project{ID: "fixture", RemoteHost: "steam-machine", Name: "Apparat-trial-D5FMJF", Branch: "main", Available: true}
		g.projects.rows = []domain.Project{project}
		g.projects.workspace = workspacePanel{id: project.ID, mode: "result"}
		g.detailOpen[hud.TabProjects] = true
		g.selectSection(hud.TabProjects, len(projectEntrySections))
		snapshot := g.shell.Snapshot()
		title, _ := g.chatLayoutInsets(snapshot, "Projects")
		if strings.ReplaceAll(title, "\n", "") != g.projectTitle(project)+" · main" {
			t.Fatal("lost project address", width, title)
		}
		pane := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewRowLayout()))
		g.addHeading(pane, title, hud.TabProjects)
		label := pane.Children()[0].(*widget.Text)
		label.Validate()
		w, _ := label.PreferredSize()
		if w > g.hudPreferredWidth()+1 {
			t.Error("clipped checkout", width, w)
		}
		g.projects.rows[0].Name = strings.Repeat("long", 64)
		for _, mode := range []string{"result", "conversation"} {
			g.projects.workspace.mode = mode
			compact, _ := g.chatLayoutInsets(snapshot, "Projects")
			if strings.Contains(compact, "\n") || !strings.HasPrefix(compact, "steam") || !strings.HasSuffix(compact, "main") || !strings.Contains(compact, "…") {
				t.Fatal("unbounded heading or missing address context", mode, width)
			}
		}
		g.Close()
	}
}
