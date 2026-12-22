// Exercises project and global terminal tool handoffs on a disposable authenticated worker.
// The fixture models a completed inference step and drives the same callbacks as the HUD.
package app

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func finishToolReview(t *testing.T, n *Runtime, a domain.ChatAddress, s domain.ChatSession, body string) domain.ChatSession {
	t.Helper()
	ctx := t.Context()
	for {
		last := s.Turns[0].Steps[len(s.Turns[0].Steps)-1]
		if last.ReviewFor == "" {
			break
		}
		answer, _ := json.Marshal(map[string]any{"found": true, "answer": body})
		reply := domain.ChatOutput{Finish: "stop", Text: string(answer)}
		if last.ForkStage == "excerpt" && body != "not json" {
			reply = domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{{ID: "source", Name: "excerpt", Arguments: `{"first":1,"last":1}`}}}
		}
		if last.ForkStage == "score" {
			reply.Text = `{"correct":true,"reason":"Records the observed outcome."}`
			if body == "not json" {
				reply.Text = `{"correct":false,"reason":"No excerpt call."}`
			}
		}
		_, err := n.DeliverChatOutput(ctx, a, last.Job, reply)
		mustInference(t, err)
		s, err = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, err)
	}
	return s
}

func checkClusterTerminalToolContinuation(t *testing.T, nodes []inferenceFixture, roster domain.InferenceRoster, user *identity.Personal, device *identity.Session, checkSlot func(inferenceFixture)) {
	t.Helper()
	ctx := t.Context()
	w := nodes[0]
	id := func() string {
		s, e := domain.NewID(time.Now(), nil)
		mustInference(t, e)
		return s
	}
	project := id()
	mustInference(t, w.p.db.RegisterProject(ctx, domain.Project{ID: project, Name: "Terminal fixture", Location: t.TempDir()}))
	client := nodes[0].p.runtime
	session := id()
	local := client.globalBindings(ctx, user.Fingerprint(), session, "isolated")
	if local.Host != client.ChatTerminalDevice() || local.Checkout != "local clone directory" {
		t.Fatal("unexpected default global terminal route")
	}
	_, bindErr := client.database.TerminalProject(ctx, user.Fingerprint(), session, "worker-"+nodes[1].peer.ID+"/"+project)
	mustInference(t, bindErr)
	remote := client.globalBindings(ctx, user.Fingerprint(), session, "")
	if remote.Host != nodes[1].peer.ID || remote.Checkout != project || remote.Mode != "" || remote.Sender != local.Sender {
		t.Fatal("incorrect remote checkout binding")
	}
	model := domain.ModelRef{Provider: "ollama", Name: "test", Digest: "test"}
	var err error
	for _, global := range []bool{false, true} {
		a := domain.ChatAddress{Project: project, Session: id(), Turn: id()}
		q := domain.WorkspaceRequest{Action: "agent-post", Path: ".", ProjectID: project, Thread: a.Session, ID: a.Session, Argument: "Read the terminal screen", Model: model}
		a.Turn = a.Session
		g := domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Input: q.Argument, Title: "Terminal fixture", Model: model, TerminalHost: identity.Fingerprint(device.Public())}
		q.ContextSize, g.ContextSize = 32768, 32768
		q.Thinking, g.Thinking = `"low"`, `"low"`
		q.Knowledge = &domain.ChatKnowledge{Actions: []string{"terminal"}}
		g.Knowledge = &domain.ChatKnowledge{Actions: []string{"Chat / Terminal"}}
		q.Bindings.Mode = ""
		g.Bindings = domain.ChatBindings{Host: g.TerminalHost, Checkout: "local clone directory", Mode: "host-account"}
		if global {
			a.Project = "global/" + user.Fingerprint()
			for _, candidate := range nodes {
				if candidate.peer.ID == roster.GlobalWriter(user.Fingerprint(), a.Session) {
					w = candidate
					break
				}
			}
			_, err = w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: g})
		} else {
			_, err = w.c.Workspace(ctx, q)
		}
		mustInference(t, err)
		n := w.p.runtime
		s, e := n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)
		initialMode := ""
		if global {
			initialMode = "host-account"
		}
		if s.Bindings.Sender != identity.Fingerprint(device.Public()) || s.Bindings.Mode != initialMode {
			t.Fatal("missing turn binding")
		}
		request, e := n.OutstandingChatRequest(ctx, a)
		mustInference(t, e)
		if request.ContextSize != 32768 || s.Turns[0].ContextSize != 32768 || request.Thinking != `"low"` || s.Turns[0].Thinking != request.Thinking {
			t.Fatal("chat thinking choice lost across owner or packet boundary")
		}
		source := s.Turns[0].Knowledge
		wantAction := q.Knowledge.Actions[0]
		if global {
			wantAction = g.Knowledge.Actions[0]
		}
		if source == nil || len(source.Actions) != 1 || source.Actions[0] != wantAction {
			t.Fatal("sending action directory lost across owner transport and persistence")
		}
		job := s.Turns[0].Steps[0].Job
		output := domain.ChatOutput{Finish: "tool_calls", Calls: []domain.ToolCall{{ID: "command", Name: "terminal_command", Arguments: `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"1"}`}}}
		_, e = n.DeliverChatOutput(ctx, a, job, output)
		mustInference(t, e)
		s, e = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)
		if s.TerminalWait() == nil || !s.TerminalWait().Deadline.IsZero() || len(s.Turns[0].Steps) != 1 {
			t.Fatal("model did not suspend")
		}
		if s.SessionStatus() != "question" {
			t.Fatal("unanswered command should need a decision")
		}
		g.Decision = &domain.TerminalDecision{Kind: "always"}
		q.Decision = g.Decision
		if global {
			g.Turn = job
			_, err = w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-terminal-started", Global: g})
		} else {
			q.Action, q.ID = "agent-terminal-started", job
			_, err = w.c.Workspace(ctx, q)
		}
		mustInference(t, err)
		headers, e := n.Chats(ctx, a.Project, "")
		mustInference(t, e)
		found := false
		for _, h := range headers {
			if h.ID == a.Session && h.Status == "working" {
				found = true
			}
		}
		if !found {
			t.Fatal("dispatched command did not update history", headers)
		}
		checkSlot(w)
		if global {
			g.Turn, g.Input = job, "/project"
			_, err = w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-terminal-result", Global: g})
		} else {
			q.Action, q.ID, q.Argument, q.Approved = "agent-terminal-result", job, "/project", true
			_, err = w.c.Workspace(ctx, q)
		}
		mustInference(t, err)
		s, e = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)
		s = finishToolReview(t, n, a, s, `{"command":"The selected shell is in /project."}`)
		if s.TerminalWait() != nil || len(s.Turns[0].Steps) != 2 || s.Turns[0].Steps[1].Job == job || s.Turns[0].Steps[0].Results[0].Content != "/project" {
			t.Fatal("receipt did not resume the expected turn")
		}
		job = s.Turns[0].Steps[1].Job
		output.Calls = []domain.ToolCall{{ID: "recover", Name: "terminal_open", Arguments: `{"explanation":"Check the current state to answer the user."}`}}
		_, e = n.DeliverChatOutput(ctx, a, job, output)
		mustInference(t, e)
		s, e = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)
		wait := s.TerminalWait()
		if wait == nil || !wait.Open || s.SessionStatus() != "question" {
			t.Fatal("recovery request did not wait for approval")
		}
		g.Bindings.Mode = "isolated"
		q.Bindings.Mode = "isolated"
		g.Decision = &domain.TerminalDecision{Kind: "approve"}
		q.Decision = g.Decision
		if global {
			g.Turn, g.Input = job, "opened"
			_, err = w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-terminal-result", Global: g})
		} else {
			q.ID, q.Argument = job, "opened"
			_, err = w.c.Workspace(ctx, q)
		}
		mustInference(t, err)
		s, e = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)
		s = finishToolReview(t, n, a, s, `not json`)
		if s.Bindings.Mode != "isolated" {
			t.Fatal("terminal open failed to refresh shell mode")
		}
		if s.TerminalWait() != nil || len(s.Turns[0].Steps) != 3 || s.Turns[0].Steps[1].Results[0].Name != "terminal_open" {
			t.Fatal("agent did not resume after opening the replacement terminal")
		}

		job = s.Turns[0].Steps[2].Job
		output.Calls = []domain.ToolCall{{ID: "denied", Name: "terminal_command", Arguments: `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"15"}`}}
		_, e = n.DeliverChatOutput(ctx, a, job, output)
		mustInference(t, e)
		_, e = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)

		g.Decision = &domain.TerminalDecision{Kind: "reply", Reply: "Use the project checkout instead."}
		q.Decision = g.Decision
		phone, err := httpapi.OpenWorker(ctx, w.peer.Address, w.peer.ID, user, fixtureDevice(t))
		mustInference(t, err)
		if phone.Access.Device == w.c.Access.Device {
			t.Fatal("expected a separate phone identity")
		}
		if global {
			g.Turn, g.Input = job, "denied"
			_, err = phone.Inference(ctx, domain.InferenceCommand{Operation: "global-terminal-decide", Global: g})
			mustInference(t, err)
			g.Decision = &domain.TerminalDecision{Kind: "approve"}
			_, err = w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-terminal-decide", Global: g})
		} else {
			q.Action, q.ID, q.Argument = "agent-terminal-decide", job, "denied"
			_, err = phone.Workspace(ctx, q)
			mustInference(t, err)
			q.Decision = &domain.TerminalDecision{Kind: "approve"}
			_, err = w.c.Workspace(ctx, q)
		}
		if err == nil {
			t.Fatal("stale approval accepted")
		}
		s, e = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)
		s = finishToolReview(t, n, a, s, `{"denied":"The user declined the command and asked to use the project checkout."}`)
		for i, kind := range []string{"always", "approve", "reply"} {
			d := s.Turns[0].Steps[i].Decision
			if d == nil || d.Kind != kind || kind == "reply" && d.Reply != "Use the project checkout instead." {
				t.Fatalf("missing durable %s decision", kind)
			}
		}
		messages := chatMessages(s.Turns[0], true)
		last := messages[len(messages)-1]
		if s.TerminalWait() != nil || last.Role != "tool" || last.CallID != "denied" || !strings.Contains(last.Text, "child_answer") {
			t.Fatal("denial reply missing from the continuing conversation")
		}

		interrupted := s.Turns[0].PendingJob()
		cause := domain.ModelStream
		receipt := domain.ChatOutput{Finish: "indeterminate", Interruption: cause}
		if global {
			cause = domain.ModelEmptyReply
			receipt = domain.ChatOutput{Finish: "stop", Metrics: map[string]float64{"eval_count": 1}}
		}
		for range 2 {
			_, e = n.DeliverChatOutput(ctx, a, interrupted, receipt)
			mustInference(t, e)
		}
		s, e = n.DriveChat(ctx, a, "cluster", queuedProvider{})
		mustInference(t, e)
		step := s.Turns[0].Steps[3]
		if s.Pending() != a.Turn || step.Job != interrupted || step.RetryAfter <= 0 {
			t.Fatal("interrupted step did not wait for automatic recovery")
		}
		// Simulate restart at the end of backoff, or an upgrade from the old stop record.
		_, e = n.withChat(ctx, a.Project, a.Session, nil, func(stored *domain.ChatSession) (bool, error) {
			stored.Turns[0].Steps[3].RetryAfter = 0
			if global {
				stored.Turns[0].Stopped = domain.InterruptedChatStop
			}
			return true, nil
		})
		mustInference(t, e)
		work, e := n.database.ChatWork(ctx)
		mustInference(t, e)
		for _, item := range work {
			if item.ChatAddress == a {
				n.reconcileChatWork(ctx, item)
			}
		}
		s, e = n.Chat(ctx, a.Project, a.Session)
		mustInference(t, e)
		resumed := s.Turns[0].PendingJob()
		if resumed == "" || resumed == interrupted || len(s.Turns[0].Steps) != 4 || s.Turns[0].Steps[3].Retries != 1 || s.Turns[0].Steps[3].LastInterruption != cause || !reflect.DeepEqual(chatMessages(s.Turns[0], true), messages) {
			t.Fatal("lost the pending turn or replayed a tool during recovery")
		}
		before, _, e := n.database.BoundPacket(ctx, interrupted, roster.Revision())
		mustInference(t, e)
		after, _, e := n.database.BoundPacket(ctx, resumed, roster.Revision())
		mustInference(t, e)
		before.Job = resumed
		if !reflect.DeepEqual(before, after) {
			t.Fatal("resumed packet changed")
		}
		_, e = n.DeliverChatOutput(ctx, a, interrupted, output)
		if e == nil {
			t.Fatal("accepted a stale tool call after recovery")
		}
		_, e = n.DeliverChatOutput(ctx, a, resumed, domain.ChatOutput{Finish: "stop", Text: "Verified."})
		mustInference(t, e)
		later := id()
		g.Turn, g.Input = later, "A later question"
		q.Action, q.ID, q.Argument = "agent-post", later, g.Input
		if global {
			_, e = w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: g})
		} else {
			_, e = w.c.Workspace(ctx, q)
		}
		mustInference(t, e)
		first := id()
		for i, dest := range []string{first, first, id()} {
			if global {
				_, e = w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-fork", Global: domain.GlobalRequest{Session: a.Session, Turn: a.Turn, Destination: dest}})
			} else {
				_, e = w.c.Workspace(ctx, domain.WorkspaceRequest{ProjectID: a.Project, Path: ".", Action: "agent-fork", Thread: a.Session, ID: dest, Argument: a.Turn})
			}
			mustInference(t, e)
			copy, e := n.Chat(ctx, a.Project, dest)
			mustInference(t, e)
			prefix := "Forked: "
			if i == 2 {
				prefix = "Forked(1): "
			}
			if copy.Description != prefix+s.Description || copy.Pending() != "" || len(copy.Turns) != 1 || copy.Turns[0].Reply != "Verified." || copy.Turns[0].Steps[2].Decision.Kind != "reply" || copy.Turns[0].Steps[2].Results[0].Fork.Answer == "" {
				t.Fatal("incorrect fork", i, copy.Description)
			}
			if i == 2 {
				_, e = n.SubmitChatTurn(ctx, a.Project, dest, id(), "Continue independently")
				mustInference(t, e)
			}
		}

		active := a
		active.Turn = later
		s, e = n.DriveChat(ctx, active, "cluster", queuedProvider{})
		mustInference(t, e)
		job = s.Turns[len(s.Turns)-1].PendingJob()
		replacement := id()
		control := func(target, next, guidance string) error {
			if global {
				_, err := w.c.Inference(ctx, domain.InferenceCommand{Operation: "global-control", Global: domain.GlobalRequest{Session: a.Session, Turn: target, Destination: next, Input: guidance, Thinking: "false"}})
				return err
			}
			_, err := w.c.Workspace(ctx, domain.WorkspaceRequest{ProjectID: a.Project, Path: ".", Action: "agent-control", Thread: a.Session, Base: target, ID: next, Argument: guidance, Thinking: "false"})
			return err
		}
		started := make(chan struct{})
		completed := make(chan bool, 1)
		worker := nodes[0].p
		record := domain.InferenceRecord{Job: domain.InferenceJob{User: user.Fingerprint(), Owner: w.p.self, Packet: domain.ChatRequest{Job: job}}}
		go func() {
			out, err := worker.dispatchCancellable(ctx, record, blockingProvider(started))
			completed <- err == nil && out != nil && out.Finish == "cancelled"
		}()
		<-started

		for range 2 {
			mustInference(t, control(later, replacement, "Focus on inventory"))
		}
		s, e = n.Chat(ctx, a.Project, a.Session)
		mustInference(t, e)
		if len(s.Turns) != 3 || s.Pending() != replacement || s.Turns[1].Stopped != domain.UserSteered || s.Turns[2].Thinking != "false" || s.Turns[2].Input != "Focus on inventory" {
			t.Fatal("steering lost or duplicated a turn")
		}
		_, e = n.DeliverChatOutput(ctx, active, job, output)
		if e == nil {
			t.Fatal("accepted superseded tool calls")
		}
		work, e = n.database.ChatWork(ctx)
		mustInference(t, e)
		for _, item := range work {
			if item.ChatAddress == active {
				n.reconcileChatWork(ctx, item)
			}
		}
		select {
		case cancelled := <-completed:
			if !cancelled {
				t.Fatal("running provider did not report cancellation")
			}
		case <-time.After(3 * time.Second):
			t.Fatal("running provider did not release its slot")
		}
		for _, node := range nodes {
			cancelled, e := node.p.db.GenerationCancelled(ctx, domain.InferenceJob{User: user.Fingerprint(), Owner: w.p.self, Packet: domain.ChatRequest{Job: job}})
			mustInference(t, e)
			if !cancelled {
				t.Fatal("generation cancellation missing on executor")
			}
		}
		for range 2 {
			mustInference(t, control(replacement, "", ""))
		}
		s, e = n.Chat(ctx, a.Project, a.Session)
		mustInference(t, e)
		if s.Pending() != "" || s.Turns[2].Stopped != domain.UserStopped {
			t.Fatal("stop left a pending turn")
		}

	}
}
