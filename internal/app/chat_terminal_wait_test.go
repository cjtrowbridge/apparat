// Exercises owner-side validation, the deadline and single-delivery tool continuation.
// Callback recovery uses disposable databases and the agreement tests’ pinned workers.
package app

import (
	"database/sql"
	"encoding/json"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestTerminalWaitContract(t *testing.T) {
	call := domain.ToolCall{ID: "request", Name: "terminal_command", Arguments: `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"1800"}`}
	now := time.Now().Add(-48 * time.Hour)
	makeWait := func() *domain.ChatTerminalWait {
		return terminalWait("job", []domain.ToolCall{call}, now)
	}
	wait := makeWait()
	if wait == nil || !wait.Deadline.IsZero() || wait.TimeoutSeconds != 1800 {
		t.Fatal(wait)
	}
	s := domain.ChatSession{Turns: []domain.ChatTurn{{ID: "turn", Steps: []domain.ChatStep{{Job: "job", Wait: wait}}}}}
	if s.FinishTerminalWait("different", "wrong", false) || !s.FinishTerminalWait("job", "done", false) || s.FinishTerminalWait("job", "again", false) {
		t.Fatal("callback fencing failed")
	}
	for _, args := range []string{`{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd"}`, `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"0"}`, `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","timeout_seconds":"1801"}`, `{"explanation":"Identify the working directory before selecting a checkout.","command":"pwd","command":"id","timeout_seconds":"30"}`} {
		call.Arguments = args
		if makeWait() != nil {
			t.Fatal(args)
		}
	}
	wait = terminalWait("job", []domain.ToolCall{{ID: "screen", Name: "terminal_screen", Arguments: `{"explanation":"Check the current state to answer the user."}`}}, now)
	s.Turns[0].Steps[0].Wait = wait
	if !s.FinishTerminalWait("job", "late success", false) || !s.Turns[0].Steps[0].Results[0].IsError {
		t.Fatal("late success escaped deadline")
	}
	call = domain.ToolCall{ID: "open", Name: "terminal_open", Arguments: `{"explanation":"Check the current state to answer the user."}`}
	wait = makeWait()
	if wait == nil || !wait.Open || !wait.Deadline.IsZero() {
		t.Fatal("terminal_open missing approval wait", wait)
	}
	s.Turns[0].Steps[0].Wait = wait
	if !s.FinishTerminalWait("job", "opened", false) || s.Turns[0].Steps[0].Results[0].Name != call.Name {
		t.Fatal("recovery result lost tool identity")
	}
	call.Arguments = `{"host":"other"}`
	if makeWait() != nil {
		t.Fatal("terminal_open accepted a host override")
	}

}

// Simulate a disconnect after observing an exit and before delivering the
// result to a chat. Reopening the local store must not cause another launch.
func TestTerminalCallbackRestart(t *testing.T) {
	ctx := t.Context()
	path := t.TempDir() + "/callback.db"
	actor := fixtureActor(t, "Owner")
	n := &Runtime{Keys: actor.device, Personal: actor.person}
	user := n.PlanningUser()
	open := func() {
		db, e := persistence.Open(ctx, path)
		mustInference(t, e)
		mustInference(t, db.Migrate(ctx))
		n.database = db
	}
	open()
	start := time.Now()
	newID := func() string {
		id, e := domain.NewID(start, nil)
		mustInference(t, e)
		return id
	}
	first := domain.WorkspaceRequest{Action: "chat-terminal-shared-command", ID: newID(), RelatedRun: newID(), Thread: newID(), Argument: "pwd", Deadline: start.Add(time.Second), Approved: true}
	_, err := n.database.RememberTerminalCallback(ctx, user, first)
	mustInference(t, err)
	retry := first
	retry.Deadline = first.Deadline.Add(time.Minute)
	deadline, err := n.database.RememberTerminalCallback(ctx, user, retry)
	mustInference(t, err)
	if !deadline.Equal(first.Deadline) {
		t.Fatal("retry extended original wait")
	}
	retry.Argument = "different"
	_, err = n.database.RememberTerminalCallback(ctx, user, retry)
	if err == nil {
		t.Fatal("different command accepted")
	}
	result := persistence.TerminalCompletion{Message: "Exited 0\nfixture"}
	mustInference(t, n.database.RecordTerminalCompletion(ctx, user, first, result))
	if n.database.RecordTerminalCompletion(ctx, user, first, persistence.TerminalCompletion{Failed: true}) == nil {
		t.Fatal("late timeout replaced completion")
	}
	second := first
	second.ID = newID()
	second.Deadline = start.Add(-time.Minute)
	_, err = n.database.RememberTerminalCallback(ctx, user, second)
	mustInference(t, err)
	mustInference(t, n.database.Close())
	open()
	defer func() {
		mustInference(t, n.database.Close())
	}()
	other, err := n.database.TerminalCallbacks(ctx, "unrelated")
	mustInference(t, err)
	if len(other) != 0 {
		t.Fatal("callback crossed accounts")
	}
	items, err := n.database.TerminalCallbacks(ctx, user)
	mustInference(t, err)
	if len(items) != 2 {
		t.Fatal("restart lost callbacks")
	}
	n.reconcileTerminalCallbacks(ctx)
	for _, item := range items {
		if item.ID == first.ID {
			if item.Completion == nil || *item.Completion != result {
				t.Fatal("restart lost the original observation")
			}
			n.finishTerminalCallback(ctx, user, item)
		}
	}
	entries, err := n.database.PlanningEntries(ctx, user)
	mustInference(t, err)
	if len(entries) != 2 {
		t.Fatal("expected two distinct completions", len(entries))
	}
	for _, item := range entries {
		r := item.Request
		if item.Operation != "global-terminal-result" || r.Session != first.Thread {
			t.Fatal("wrong callback destination")
		}
		switch r.Turn {
		case first.ID:
			if r.Input != result.Message || r.Base != "ok" {
				t.Fatal("recovered result changed")
			}
		case second.ID:
			if r.Base != "failed" || !strings.Contains(r.Input, "Wait expired") {
				t.Fatal("expired command reported success")
			}
		default:
			t.Fatal("callback identity changed")
		}
	}
	items, err = n.database.TerminalCallbacks(ctx, user)
	mustInference(t, err)
	if len(items) != 0 {
		t.Fatal("delivered callbacks still pending")
	}
}

func TestTerminalInputHandoff(t *testing.T) {
	ctx := t.Context()
	db, err := persistence.Open(ctx, t.TempDir()+"/terminal.db")
	mustInference(t, err)
	defer func() {
		_ = db.Close()
	}()
	mustInference(t, db.Migrate(ctx))
	actor := fixtureActor(t, "Owner")
	n := &Runtime{Keys: actor.device, Personal: actor.person, database: db}
	session, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	for _, action := range []string{"chat-terminal-input", "chat-terminal-resize"} {
		q := domain.WorkspaceRequest{Action: action, ID: session, Thread: session, Base: "terminal/"}
		_, err = db.TerminalProject(ctx, n.PlanningUser(), session, "worker-fixture/checkout")
		mustInference(t, err)
		_, err = n.ChatTerminal(ctx, q)
		if err == nil || !strings.Contains(err.Error(), "terminal host changed") {
			t.Fatal("stale local request reached a new binding", action)
		}
	}
}

// A restored reader can have a replicated session without a local send record.
// Its current roster can rank another worker first while the home reconnects.
func checkTerminalOutboxHome(t *testing.T, nodes []inferenceFixture, home inferenceFixture, result domain.GlobalRequest) {
	t.Helper()
	ctx := t.Context()
	user := home.c.Access.User
	other := nodes[0]
	if other.peer.ID == home.peer.ID {
		other = nodes[1]
	}
	roster := domain.InferenceRoster{Cluster: home.c.Access.Cluster, Peers: []domain.InferencePeer{other.peer}}
	clients := map[string]*httpapi.WorkerClient{other.peer.ID: other.c}
	view, err := home.c.Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: result})
	mustInference(t, err)
	if view.Artifact == nil || view.Artifact.Session.Home != home.peer.ID {
		t.Fatal("missing original session home")
	}
	path := t.TempDir() + "/reader.db"
	open := func() *persistence.DB {
		db, e := persistence.Open(ctx, path)
		mustInference(t, e)
		mustInference(t, db.Migrate(ctx))
		return db
	}
	db := open()
	mustInference(t, db.PutGlobalArtifact(ctx, *view.Artifact, false))
	rename := domain.GlobalRequest{Session: result.Session, Base: view.Artifact.Session.Description, Title: "Recovered terminal"}
	mustInference(t, db.SavePlanning(ctx, user, "global-terminal-result", result))
	mustInference(t, db.SavePlanning(ctx, user, "global-rename", rename))
	mustInference(t, db.Close())
	db = open()
	defer func() {
		mustInference(t, db.Close())
	}()
	reader := &Runtime{database: db}
	entries, err := db.PlanningEntries(ctx, user)
	mustInference(t, err)
	reader.syncPlanning(ctx, user, entries, roster, clients)
	waiting, err := db.PlanningEntries(ctx, user)
	mustInference(t, err)
	if len(waiting) != 2 {
		t.Fatal("session mutations acknowledged while home unavailable")
	}
	clients[home.peer.ID] = home.c
	reader.syncPlanning(ctx, user, waiting, roster, clients)
	left, err := db.PlanningEntries(ctx, user)
	mustInference(t, err)
	if len(left) != 0 {
		t.Fatal("reconnected session home missed queued operations", len(left))
	}
	saved, err := db.GlobalArtifact(ctx, user, result.Session)
	mustInference(t, err)
	if saved.Session.Description != rename.Title || saved.Session.TerminalWait() != nil {
		t.Fatal("reader lost rename or completion")
	}
	reader.syncPlanning(ctx, user, entries, roster, clients)
	again, err := db.GlobalArtifact(ctx, user, result.Session)
	mustInference(t, err)
	if again.Version != saved.Version {
		t.Fatal("late delivery created another revision")
	}
}

// Older outboxes could store one turn twice when the worker list changed.
// Neither copy is evidence of delivery until a worker actually replies.
func TestPlanningLegacyDuplicateStatus(t *testing.T) {
	ctx := t.Context()
	path := t.TempDir() + "/legacy.db"
	db, err := persistence.Open(ctx, path)
	mustInference(t, err)
	mustInference(t, db.Migrate(ctx))
	mustInference(t, db.Close())
	raw, err := sql.Open("sqlite", path)
	mustInference(t, err)
	id, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	for _, name := range []string{"first", "renamed"} {
		q := domain.GlobalRequest{Session: id, Turn: id, Input: "original", Knowledge: &domain.ChatKnowledge{Nodes: []string{name}}}
		body, err := json.Marshal(persistence.PlanningEntry{Operation: "global-post", Request: q})
		mustInference(t, err)
		_, err = raw.ExecContext(ctx, "INSERT INTO planning_outbox(user,body) VALUES ('reader',?)", body)
		mustInference(t, err)
	}
	mustInference(t, raw.Close())
	db, err = persistence.Open(ctx, path)
	mustInference(t, err)
	defer func() {
		mustInference(t, db.Close())
	}()
	n := Runtime{database: db}
	for _, received := range []bool{false, true} {
		if received {
			mustInference(t, db.MarkPlanningReceived(ctx, "reader", 1))
		}
		var v domain.PlanningView
		mustInference(t, n.savedPlanning(ctx, "reader", id, true, "", map[string]domain.ChatHeader{}, &v))
		if v.Session == nil || len(v.Session.Turns) != 1 || v.Session.Pending() != id || v.Acknowledged != received {
			t.Fatal("duplicate local copy changed delivery status", received)
		}
	}
}
