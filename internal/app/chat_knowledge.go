// Renders the embedded handbook and bounded owner-scoped observations for read-only chat.
// Pages share ordinary paths; the Markdown section summary labels incoming graph edges.
package app

import (
	"context"
	_ "embed"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

//go:embed knowledge.md
var knowledgeText string

type article struct{ summary, body string }

var articlePath = regexp.MustCompile(`knowledge(/[a-z0-9-]+)+`)
var handbook = func() map[string]article {
	pages := map[string]article{}
	for _, section := range strings.Split(knowledgeText, "\n## ")[1:] {
		id, text, _ := strings.Cut(section, "\n")
		summary, body, _ := strings.Cut(strings.TrimSpace(text), "\n")
		pages[id] = article{summary, body}
	}
	return pages
}()

func readKnowledge(n *Runtime, ctx context.Context, project string, session *domain.ChatSession, args map[string]string) (string, error) {
	path := args["path"]
	if path == "" {
		path = "knowledge"
	}
	page, ok := handbook[path]
	if !ok {
		return "Unknown knowledge path. List knowledge to find available sources.", nil
	}
	var out strings.Builder
	fmt.Fprintf(&out, "%s\n%s\n", path, page.summary)
	fmt.Fprintf(&out, "Handbook revision: Apparat %s\n", domain.ReleaseVersion())
	parent := path
	var parents []string
	for strings.Contains(parent, "/") {
		parent = parent[:strings.LastIndexByte(parent, '/')]
		parents = append(parents, parent)
	}
	slices.Reverse(parents)
	links := func(label string, paths []string) {
		if len(paths) == 0 {
			return
		}
		out.WriteString(label + "\n")
		for _, id := range paths {
			fmt.Fprintf(&out, "- %s — %s\n", id, handbook[id].summary)
		}
	}
	links("Above", parents)
	var children []string
	for id := range handbook {
		suffix, child := strings.CutPrefix(id, path+"/")
		if child && !strings.Contains(suffix, "/") {
			children = append(children, id)
		}
	}
	slices.Sort(children)
	links("Below", children)
	if args["operation"] == "list" && len(children) > 0 {
		return out.String(), nil
	}
	out.WriteString(page.body + "\n")
	related := articlePath.FindAllString(page.body, -1)
	slices.Sort(related)
	links("Related", slices.Compact(related))
	if len(session.Turns) == 0 {
		return out.String(), nil
	}
	t := session.Turns[len(session.Turns)-1]
	k := t.Knowledge
	switch path {
	case "knowledge/actions":
		out.WriteString("Agent can execute only the tools declared in its current provider request. HUD entries below are guideable user actions.\n")
		if k == nil {
			out.WriteString("Sending device action directory unavailable for this turn.\n")
			break
		}
		fmt.Fprintf(&out, "Sending HUD at post time; project chats show action kinds only. Partial: %t\n%s", k.ActionsPartial, strings.Join(k.Actions, "\n"))
	case "knowledge/nodes":
		if session.Scope != domain.GlobalChat || k == nil || !k.NodesKnown {
			out.WriteString("Private sending-device directory unavailable here. Open a fresh global chat turn for its saved registrations.\n")
			break
		}
		fmt.Fprintf(&out, "Signed-in user's saved workers on the sending device at post time: %d shown; partial: %t.\n%s", len(k.Nodes), k.NodesPartial, strings.Join(k.Nodes, "\n"))
	case "knowledge/projects":
		data, err := n.chatProjectList(ctx, project, session.ID, session.Scope, "", args["cursor"])
		if err != nil {
			out.WriteString("The project catalog could not be read on this owner.\n")
			break
		}
		out.WriteString(data)
	case "knowledge/requests":
		fmt.Fprintf(&out, "Session %s, current turn %s, scope %s.", session.ID, t.ID, session.Scope)
		for i := len(t.Steps) - 1; i >= 0; i-- {
			step := t.Steps[i]
			if len(step.Results) > 0 {
				fmt.Fprintf(&out, " Most recent recorded tool: %s (error: %t).", step.Results[len(step.Results)-1].Name, step.Results[len(step.Results)-1].IsError)
				break
			}
		}
	}
	return out.String(), nil
}
