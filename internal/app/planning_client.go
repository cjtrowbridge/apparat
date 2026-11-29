// Reconciles each GUI's private planning outbox with the pinned session writer.
// Session reads can use any available replica. Retries reuse the original turn ID.
package app

import (
	"context"
	"database/sql"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"slices"
	"strings"
	"time"
)

func (n *Runtime) PlanningUser() string {
	if n.Personal == nil {
		return ""
	}
	return n.Personal.Fingerprint()
}
func (n *Runtime) SavePlanning(ctx context.Context, user, op string, q domain.GlobalRequest) error {
	if user == "" || user != n.PlanningUser() {
		return errors.New("unlock your personal identity")
	}
	if op == "global-post" {
		if !q.Model.Valid() {
			return errors.New("choose a chat model")
		}
		if q.Parent != nil && *q.Parent == "" {
			q.TitleModel = n.availableTitleModel(ctx)
		}
		q.TerminalHost = n.ChatTerminalDevice()
		if q.Knowledge == nil {
			q.Knowledge = &domain.ChatKnowledge{}
		}
		workers, readErr := n.database.KnownWorkers(ctx, user)
		q.Knowledge.NodesKnown = readErr == nil
		total := 0
		for _, worker := range workers {
			if !domain.AddKnowledgeRow(&q.Knowledge.Nodes, &total, worker.Host+" · "+worker.Fingerprint) {
				q.Knowledge.NodesPartial = true
			}
		}
	}
	if op == "global-post" || op == "global-terminal-result" {
		q.Bindings = n.globalBindings(ctx, user, q.Session, q.Bindings.Mode)
	}
	return n.database.SavePlanning(ctx, user, op, q)
}

func (n *Runtime) syncPlanning(ctx context.Context, user string, entries []persistence.PlanningEntry, roster domain.InferenceRoster, clients map[string]*httpapi.WorkerClient) {
	blocked := map[string]bool{}
	for _, e := range entries {
		id := e.Request.Session
		home, _ := n.database.SessionHome(ctx, user, id, "")
		if home == "" {
			home = roster.GlobalWriter(user, id)
		}
		c := clients[home]
		if blocked[id] {
			continue
		}
		if e.Operation == "global-post" {
			g := e.Request
			home := roster.GlobalWriter(user, id)
			artifact, readErr := n.database.GlobalArtifact(ctx, user, id)
			if readErr == nil && artifact.Session.Home == "" {
				for _, worker := range clients {
					probe, probeErr := worker.Inference(ctx, domain.InferenceCommand{Operation: "session-home", Global: domain.GlobalRequest{Session: id}})
					if probeErr == nil && probe.State != "" {
						home = probe.State
						break
					}
				}
			}
			if readErr == nil && artifact.Session.Home != "" {
				home = artifact.Session.Home
			}
			if home == "" || g.Parent != nil && *g.Parent == "" && clients[home] == nil {
				for _, worker := range clients {
					home = worker.Worker
					break
				}
			}
			var err error
			g.Home, err = n.database.SessionHome(ctx, user, id, home)
			if err != nil {
				blocked[id] = true
				continue
			}
			accepted := e.Received
			for _, worker := range clients {
				if accepted {
					break
				}
				v, sendErr := worker.Inference(ctx, domain.InferenceCommand{Operation: "global-intake", Global: g})
				if sendErr == nil && v.State == "received" {
					accepted = true
					break
				}
			}
			// Retain the local projection until the replicated transcript includes this exact turn.
			if accepted {
				err = n.database.MarkPlanningReceived(ctx, user, e.Seq)
				for _, worker := range clients {
					v, readErr := worker.Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: g})
					if readErr != nil || v.Artifact == nil {
						continue
					}
					for _, turn := range v.Artifact.Session.Turns {
						if turn.ID == g.Turn && turn.Input == g.Input {
							err = n.database.PutGlobalArtifact(ctx, *v.Artifact, false)
							if err == nil {
								err = n.database.AcknowledgePlanning(ctx, e.Seq, user)
							}
							break
						}
					}
				}
			}
			blocked[id] = !accepted || err != nil
			continue
		}
		if c == nil {
			continue
		}
		v, err := c.Inference(ctx, domain.InferenceCommand{Operation: e.Operation, Global: e.Request})
		if err == nil && v.Artifact != nil && v.Artifact.User == user {
			err = n.database.PutGlobalArtifact(ctx, *v.Artifact, false)
			if err == nil {
				err = n.database.AcknowledgePlanning(ctx, e.Seq, user)
			}
		}
		blocked[id] = err != nil
	}
}

func (n *Runtime) PlanningView(ctx context.Context, user, id string) (domain.PlanningView, error) {
	return n.planningView(ctx, user, id, id == "")
}

func (n *Runtime) PlanningDesktopView(ctx context.Context, user, id string) (domain.PlanningView, error) {
	return n.planningView(ctx, user, id, true)
}

func (n *Runtime) planningView(ctx context.Context, user, id string, history bool) (domain.PlanningView, error) {
	var v domain.PlanningView
	if n.PlanningUser() != user || user == "" {
		return v, errors.New("unlock your personal identity")
	}
	// Reserve time for the local snapshot when a cluster host stops responding.
	remoteCtx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	names, issues := map[string]string{}, map[string]string{}
	roster, clients, reason := n.planningReadClients(remoteCtx, user, names, issues)

	headers := map[string]domain.ChatHeader{}
	known, _ := n.database.GlobalVersion(ctx, user, id)
	for worker, c := range clients {
		cursor := ""
		for history {
			reply, e := c.Inference(remoteCtx, domain.InferenceCommand{Operation: "global-list", Global: domain.GlobalRequest{Cursor: cursor}})
			if e != nil {
				issues[worker] = hostReadProblem(names[worker], e)
				break
			}
			for _, h := range reply.Headers {
				_, seen := headers[h.ID]
				if !seen || worker == h.Home {
					headers[h.ID] = h
				}
			}
			if len(reply.Headers) < 32 {
				break
			}
			cursor = reply.Headers[len(reply.Headers)-1].ID
		}
		if id != "" {
			var e error
			known, e = n.refreshGlobalRevision(remoteCtx, c, user, id, known)
			if e != nil {
				issues[worker] = hostReadProblem(names[worker], e)
			}
		}
	}
	var notes []string
	for _, issue := range issues {
		notes = append(notes, issue)
	}
	slices.Sort(notes)
	if len(notes) == 0 && len(clients) == 0 {
		notes = append(notes, reason)
	}
	v.ReadNotice = strings.Join(notes, "\n")
	a, e := n.database.GlobalArtifact(ctx, user, id)
	if e != nil && !errors.Is(e, sql.ErrNoRows) {
		return v, e
	}
	if e == nil {
		v.Session = &a.Session
		v.Acknowledged = true
		h := a.Session.ChatHeader
		h.Updated = a.Session.LastUpdate()
		headers[id] = h
	}
	cursor := ""
	for history {
		page, e := n.database.GlobalHeaders(ctx, user, cursor)
		if e != nil {
			return v, e
		}
		for _, h := range page {
			_, ok := headers[h.ID]
			if !ok {
				headers[h.ID] = h
			}
		}
		if len(page) < 32 {
			break
		}
		cursor = page[len(page)-1].ID
	}
	entries, err := n.database.PlanningEntries(ctx, user)
	for _, entry := range entries {
		if entry.Operation == "global-terminal-result" || entry.Operation == "global-terminal-started" {
			q := entry.Request
			if q.Decision != nil && q.Session == id && v.Session != nil {
				w := v.Session.TerminalWait()
				if w != nil && w.Job == q.Turn {
					v.Session.RecordTerminalDecision(w.Job, q.Decision)
					v.QueuedDecision = w.Job
				}
			}
			continue
		}
		g := entry.Request
		at, _ := domain.ChatTime(g.Session)
		h, exists := headers[g.Session]
		if !exists {
			h = domain.ChatHeader{Version: 1, ID: g.Session, TerminalHost: g.TerminalHost, Scope: domain.GlobalChat, Started: at, Model: g.Model, Description: g.Title}
		}
		if entry.Operation == "global-post" && (!exists || !entry.Received) {
			h.Status = "working"
			updated, _ := domain.ChatTime(g.Turn)
			if updated.After(h.Updated) {
				h.Updated = updated
			}
		}
		if entry.Operation == "global-rename" {
			h.Description = g.Title
		}
		headers[g.Session] = h
		if g.Session == id {
			if v.Session == nil {
				v.Session = &domain.ChatSession{ChatHeader: h}
			}
			if entry.Operation == "global-post" {
				pendingCopy := v.Session.Pending() == g.Turn
				changed, _ := v.Session.Apply(g.Turn, g.Input, false)
				if changed {
					v.Session.Turns[len(v.Session.Turns)-1].Model = g.Model
					v.Session.Turns[len(v.Session.Turns)-1].Thinking = g.Thinking
				}
				if v.Session.Pending() == g.Turn {
					v.Acknowledged = pendingCopy || entry.Received
					v.SyncReason = reason
				}
			}
			v.Session.Description = h.Description
		}
	}
	waitingFor, executor := "", ""
	if v.Session != nil && v.Session.Pending() != "" {
		t := v.Session.Turns[len(v.Session.Turns)-1]
		if v.Acknowledged {
			v.SyncReason = ""
		}
		job := t.PendingJob()
		v.Progress.Job = job
		if job != "" {
			for _, c := range clients {
				reply, e := c.Inference(remoteCtx, domain.InferenceCommand{Operation: "job-state", ID: job})
				if e != nil {
					continue
				}
				if reply.State == "queued" && len(reply.Status.Awaiting) == 1 {
					waitingFor = reply.Status.Awaiting[0]
				}
				phase := domain.PlanningAwaitQueue
				switch reply.State {
				case "queued":
					phase = domain.PlanningQueued
				case "owned":
					phase = domain.PlanningClaimed
				case "dispatching":
					phase = domain.PlanningDispatching
				case "finished":
					phase = domain.PlanningFinished
				}
				if phase > v.Progress.Phase {
					v.Progress.Phase = phase
					executor = reply.Executor.ID
					v.Progress.Worker = names[executor]
				}
			}
		}
		if v.Progress.Phase == domain.PlanningQueued && len(roster.Peers) > 0 {
			checked, available := 0, false
			for _, peer := range roster.Peers {
				cached, ok := n.peerInventory.Load(user + "/" + peer.ID)
				if !ok {
					continue
				}
				inv := cached.(domain.WorkerInventory)
				if inv.Retrying || !inv.Fresh(time.Now()) {
					continue
				}
				checked++
				if inv.OllamaModelForThinking(t.Model, t.Thinking).Valid() {
					available = true
				}
			}
			if checked == len(roster.Peers) && !available {
				v.Progress.MissingModel = true
			}
		}
	}
	if err == nil {
		err = n.planningChecks(ctx, user, &v, names, issues, waitingFor, executor)
	}
	for _, h := range headers {
		v.Headers = append(v.Headers, h)
	}
	return v, err
}

// Fetch a transcript only when a worker has a newer revision for this user.
func (n *Runtime) refreshGlobalRevision(ctx context.Context, c *httpapi.WorkerClient, user, id string, known int64) (int64, error) {
	q := domain.InferenceCommand{Operation: "global-version", Global: domain.GlobalRequest{Session: id}}
	head, e := c.Inference(ctx, q)
	if e != nil {
		return known, e
	}
	if head.Chunk == nil {
		return known, errors.New("missing session revision")
	}
	if head.Chunk.Revision <= known {
		return known, nil
	}
	q.Operation = "global-get"
	reply, e := c.Inference(ctx, q)
	if e != nil {
		return known, e
	}
	if reply.Artifact == nil || reply.Artifact.User != user {
		return known, errors.New("could not verify the session transcript")
	}
	e = n.database.PutGlobalArtifact(ctx, *reply.Artifact, false)
	if e != nil {
		return known, e
	}
	return reply.Artifact.Version, nil
}

func (n *Runtime) syncPersonalPlanning(ctx context.Context) {
	user := n.PlanningUser()
	if user == "" {
		return
	}
	entries, e := n.database.PlanningEntries(ctx, user)
	if e != nil {
		return
	}
	pending, e := n.database.PendingPlanningRevisions(ctx, user)
	if e != nil || len(entries) == 0 && len(pending) == 0 {
		return
	}
	membership, clients, _ := n.planningClients(ctx, user)
	if len(entries) > 0 {
		n.syncPlanning(ctx, user, entries, membership, clients)
	}
	for id, known := range pending {
		for _, c := range clients {
			known, _ = n.refreshGlobalRevision(ctx, c, user, id, known)
		}
	}
}
