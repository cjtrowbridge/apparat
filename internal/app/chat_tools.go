// Constructs stable callable declarations and executes the owner-local read-only catalog query.
// Tool results carry call IDs and project scope is enforced independently of model arguments.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type chatTool struct {
	name, description string
	fields            []string
	query             func(*Runtime, context.Context, string, *domain.ChatSession, map[string]string) (string, error)
}

// Read-only tools may be rerun if the owner crashes before the result is committed.
var chatTools = []chatTool{
	{"knowledge", "Read the Apparat handbook or list available sources. Use this first for procedures and troubleshooting. For mesh routes, bridge reachability or retirement read knowledge/apparat/nodes/troubleshooting. For worker setup read knowledge/apparat/nodes/how-to-add-a-node. For direct-hash-text leases or pool assignments read knowledge/apparat/queues. For offline owners or missing replies read knowledge/apparat/queues/recovery. Use cursor for project pages.", []string{"operation", "path", "cursor"}, readKnowledge},
	decisionTool,
	{"terminal_open", "When the selected terminal has ended, call this tool alone to open and select a fresh shell on the same host (host-account shell in global chat). After it succeeds, continue with terminal_command.", nil, nil},
	{"terminal_screen", "Request the current chat terminal screen from its host. Call this tool alone.", nil, nil},
	{"terminal_command", "Request user approval for one command in this chat’s selected terminal. Call alone. Supply command and timeout_seconds as strings (1–1800 seconds).", []string{"command", "timeout_seconds"}, nil},
	{"projects", "List registered projects visible in this session on this owner. Filter by project ID or name; use cursor to continue.", []string{"project", "cursor"}, func(n *Runtime, ctx context.Context, project string, session *domain.ChatSession, args map[string]string) (string, error) {
		return n.chatProjectList(ctx, project, session.ID, session.Scope, args["project"], args["cursor"])
	}},
	{"list_chats", "List up to 32 transcript descriptions in this session's owning repository. Continue with the last session ID as cursor.", []string{"cursor"}, func(n *Runtime, ctx context.Context, project string, _ *domain.ChatSession, args map[string]string) (string, error) {
		headers, err := n.Chats(ctx, project, args["cursor"])
		if err != nil {
			return "", err
		}
		data, err := json.Marshal(headers)
		return string(data), err
	}},
}

func (t chatTool) declaration() domain.ChatTool {
	properties := map[string]map[string]any{"explanation": {"type": "string", "description": "Give the child its question, purpose, and the specific evidence to excerpt from the result."}}
	for _, field := range t.fields {
		properties[field] = map[string]any{"type": "string"}
	}
	required := []string{"explanation"}
	if t.name == "decision" {
		required = append(required, t.fields...)
		properties["questions"]["description"] = "Encode a JSON object as a string. Each named question needs type and instructions. Omit criteria for noul. For choice use a criteria object mapping option keys to descriptions. For score use a criteria array of ordered level descriptions."
	}
	if t.name == "knowledge" {
		required = append(required, "operation")
		properties["operation"]["description"] = "Use read for a known article. Use list to find a path."
		properties["operation"]["enum"] = []string{"list", "read"}
		properties["path"]["description"] = "Exact handbook or live directory path; defaults to knowledge."
	}
	schema, _ := json.Marshal(map[string]any{"type": "object", "required": required, "properties": properties, "additionalProperties": false})
	return domain.ChatTool{Name: t.name, Description: t.description, Parameters: schema}
}

const maxChatPacketBytes = 128 * 1024

func chatPacket(a domain.ChatAddress, route, job string, s domain.ChatSession, policy string, legacy bool) (domain.ChatRequest, error) {
	p := domain.ChatRequest{ChatAddress: a, Job: job, Route: route, MaxOutputTokens: domain.ChatReplyReserve}
	if len(s.Turns) > 0 {
		p.Model = s.Turns[len(s.Turns)-1].Model
		p.ContextSize = s.Turns[len(s.Turns)-1].ContextSize
		p.Thinking = s.Turns[len(s.Turns)-1].Thinking
	}
	if !legacy {
		policy = sessionFacts(a, s) + policy
	}
	p.System = chatSystem(&p, policy, legacy)
	if !legacy {
		p.Messages = []domain.ChatMessage{{Role: "assistant", Text: domain.ChatReadyReply}}
	}

	// Reserve space for the shared envelope and keep a suffix of complete user turns.
	base, err := json.Marshal(p)
	if err != nil {
		return p, err
	}
	remaining := maxChatPacketBytes - len(base) - 43 // Reserve the executor fingerprint supplied at dispatch.
	var groups [][]domain.ChatMessage
	for i := len(s.Turns) - 1; i >= 0; i-- {
		group := chatMessages(s.Turns[i], true)
		encoded, err := json.Marshal(group)
		if err != nil {
			return p, err
		}
		if len(encoded) > remaining {
			group = chatMessages(s.Turns[i], false)
			encoded, err = json.Marshal(group)
			if err != nil {
				return p, err
			}
		}
		if len(encoded) > remaining {
			if len(groups) == 0 {
				return p, errors.New("active turn exceeds provider packet budget")
			}
			break
		}
		groups = append(groups, group)
		remaining -= len(encoded)
	}
	for i := len(groups) - 1; i >= 0; i-- {
		p.Messages = append(p.Messages, groups[i]...)
	}
	return p, nil
}

func chatMessages(t domain.ChatTurn, includeTakeaways bool) []domain.ChatMessage {
	var messages []domain.ChatMessage
	messages = append(messages, domain.ChatMessage{Role: "user", Text: t.Input})
	for _, step := range t.Steps {
		out := step.Output
		if out == nil || out.Finish != "tool_calls" {
			continue
		}
		calls := slices.Clone(out.Calls)
		for i := range calls {
			calls[i].Takeaway = ""
		}
		messages = append(messages, domain.ChatMessage{Role: "assistant", Text: out.Text, Calls: calls})
		for _, r := range step.Results {
			body := r.Content
			if r.IsError {
				body = "Tool error: " + body
			}
			if r.Fork != nil {
				envelope := map[string]any{"result": r.Content, "failed": r.IsError, "child_answer": r.Fork.Answer, "child_found_requested_item": r.Fork.Found, "parent_score": r.Fork.Score, "parent_reason": r.Fork.Reason, "excerpt_lines": r.Fork.Ranges}
				if includeTakeaways {
					envelope["verbatim_excerpts"] = r.Excerpts()
				}
				data, _ := json.Marshal(envelope)
				body = string(data)
			}
			messages = append(messages, domain.ChatMessage{Role: "tool", CallID: r.CallID, Text: body})
		}
		if !includeTakeaways {
			continue
		}
		var notes []string
		for _, call := range out.Calls {
			if call.Takeaway != "" {
				notes = append(notes, call.Name+" ("+call.ID+"): "+call.Takeaway)
			}
		}
		if len(notes) > 0 {
			messages = append(messages, domain.ChatMessage{Role: "assistant", Text: "Tool takeaways:\n" + strings.Join(notes, "\n")})
		}
	}
	if t.Reply != "" {
		messages = append(messages, domain.ChatMessage{Role: "assistant", Text: t.Reply})
	}
	if t.Stopped != "" {
		messages = append(messages, domain.ChatMessage{Role: "assistant", Text: "[Turn stopped: " + t.Stopped + "]"})
	}
	return messages
}

func (n *Runtime) chatToolBatch(ctx context.Context, project string, session *domain.ChatSession, calls []domain.ToolCall) ([]domain.ToolResult, error) {
	if len(calls) == 0 || len(calls) > 16 {
		return nil, errors.New("expected one to sixteen tool calls")
	}
	seen := map[string]bool{}
	for _, c := range calls {
		if c.ID == "" || len(c.ID) > 256 || seen[c.ID] {
			return nil, errors.New("invalid or repeated tool call ID")
		}
		seen[c.ID] = true
	}
	var results []domain.ToolResult
	for _, c := range calls {
		r := domain.ToolResult{CallID: c.ID, Name: c.Name, IsError: true, Content: "Unknown tool. Use a declared tool."}
		for _, t := range chatTools {
			if t.name != c.Name {
				continue
			}
			args, valid := t.arguments(c.Arguments)
			if !valid {
				r.Content = "Invalid arguments. Include a specific explanation of why this call is necessary (up to 4096 bytes), use the declared string fields, and supply a valid cursor when continuing."
				break
			}
			if t.name == "decision" {
				r.Content = "Request one decision at a time from a cluster session."
				receipt, ok := ctx.Value(decisionReceiptKey{}).(*domain.ToolResult)
				if ok && receipt.CallID == c.ID && len(calls) == 1 {
					r = *receipt
				}
				break
			}
			if t.query == nil {
				r.Content = "Use one terminal operation per tool batch, with the declared arguments."
				break
			}
			content, err := t.query(n, ctx, project, session, args)
			if err != nil {
				return nil, err
			}
			r.Content = content
			r.IsError = false
			break
		}
		results = append(results, r)
	}
	return results, nil
}

func (n *Runtime) chatProjectList(ctx context.Context, project, session string, scope domain.ChatScope, selector, cursor string) (string, error) {
	if scope != domain.GlobalChat && (scope != domain.ProjectChat || project == "") {
		return "", domain.ErrUnavailable
	}
	user, global := globalUser(project)
	if global && scope == domain.GlobalChat && n.inference != nil {
		return n.inference.globalProjects(ctx, user, session, selector, cursor)
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.state != "ready" {
		return "", domain.ErrUnavailable
	}
	if scope == domain.GlobalChat {
		project = ""
	}
	list, next, err := n.database.ChatCatalog(ctx, project, selector, cursor)
	if err != nil {
		return "", err
	}
	result := struct {
		Projects []domain.ChatProject `json:"projects"`
		Cursor   string               `json:"next_cursor,omitempty"`
	}{list, next}
	data, err := json.Marshal(result)
	return string(data), err
}

func (t chatTool) arguments(raw string) (map[string]string, bool) {
	d := json.NewDecoder(strings.NewReader(raw))
	open, err := d.Token()
	if err != nil || open != json.Delim('{') {
		return nil, false
	}
	args := map[string]string{}
	for d.More() {
		key, err := d.Token()
		field, ok := key.(string)
		_, duplicate := args[field]
		if err != nil || !ok || duplicate || field != "explanation" && !slices.Contains(t.fields, field) {
			return nil, false
		}
		value, err := d.Token()
		text, ok := value.(string)
		if err != nil || !ok {
			return nil, false
		}
		args[field] = text
	}
	closeToken, err := d.Token()
	if err != nil || closeToken != json.Delim('}') || d.Decode(new(any)) != io.EOF {
		return nil, false
	}
	why := strings.TrimSpace(args["explanation"])
	if t.name == "knowledge" && (args["operation"] != "list" && args["operation"] != "read" || args["cursor"] != "" && args["path"] != "knowledge/projects") {
		return nil, false
	}
	return args, why != "" && len(why) <= 4096 && (args["cursor"] == "" || domain.ValidID(args["cursor"]))
}
