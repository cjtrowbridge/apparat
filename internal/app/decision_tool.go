// Binds a decision child job to the original tool call before dispatch.
// Reconciliation reuses its immutable packet without holding the chat writer lock.
package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

var decisionTool = chatTool{"decision", "Call alone for bounded classification. Supply model (exact installed local tag), state (text) and questions (JSON string of named noul, choice or score questions). Read knowledge/apparat/inference/decision-generation first. Never use an answer as authorization.", []string{"model", "state", "questions"}, nil}

type decisionReceiptKey struct{}

func decisionChildID(parent string) string {
	at, err := domain.ChatTime(parent)
	if err != nil {
		return ""
	}
	hash := sha256.Sum256([]byte("decision/" + parent))
	id, _ := domain.NewID(at, bytes.NewReader(hash[:]))
	return id
}

func (n *Runtime) decisionReceipt(ctx context.Context, w persistence.ChatWork, parent string, call domain.ToolCall) *domain.ToolResult {
	r := &domain.ToolResult{CallID: call.ID, Name: call.Name, IsError: true, Content: "Invalid decision request. Check local model tag and typed questions."}
	args, valid := decisionTool.arguments(call.Arguments)
	state, _ := json.Marshal(args["state"])
	tag := args["model"]
	if !strings.Contains(tag, ":") && tag != "" {
		tag += ":latest"
	}
	d := &domain.DecisionRequest{Model: tag, State: state}
	if !valid || json.Unmarshal([]byte(args["questions"]), &d.Questions) != nil || !d.Valid() {
		return r
	}
	job := decisionChildID(parent)
	m := domain.ModelRef{Provider: "ollama", Name: d.Model}
	if !domain.ValidID(job) || !m.Valid() {
		return r
	}
	packet := domain.ChatRequest{Job: job, ChatAddress: w.ChatAddress, Route: domain.DecisionGeneration, Model: m, Decision: d}
	raw, err := json.Marshal(packet)
	if err != nil {
		return r
	}
	old, err := n.database.FrozenChatPacket(ctx, job)
	if errors.Is(err, sql.ErrNoRows) {
		if !n.canDecide(ctx, w, m) {
			r.Content = "Decision unavailable. Check worker versions, exact local tag, decision grants and pool availability."
			return r
		}
		err = n.database.FreezeChatPacket(ctx, job, raw)
	} else if !bytes.Equal(old, raw) {
		return r
	}
	if err != nil {
		return nil
	}
	out := n.clusterChatOutput(ctx, w, job)
	if out == nil {
		return nil
	}
	r.Content = "Decision unavailable or unverified. Do not infer an answer."
	if out.Finish == "decision" && out.Decision != nil && d.Accepts(*out.Decision) {
		result, _ := json.Marshal(out.Decision)
		r.Content = string(result)
		r.IsError = false
	}
	return r
}

// Check capabilities before replicating any private state. Every validator must
// understand the decision packet, but only one eligible worker needs the model.
func (p *inferencePool) checkDecision(ctx context.Context, cluster, user string, q domain.InferenceCommand) (domain.InferenceReply, error) {
	var v domain.InferenceReply
	allowed, err := p.db.InferenceAccess(ctx, cluster, user, q.Pool, "", false, true)
	if err != nil || !allowed {
		return v, errors.New("decision access unavailable")
	}
	v.State = "compatible"
	allowed, err = p.db.InferenceAccess(ctx, cluster, user, q.Pool, p.self, false, true)
	inventory := p.inventory.Snapshot()
	if err == nil && allowed && inventory.HasDecision(time.Now()) {
		m := installed(inventory, q.Model.Name)
		if m.Decision && m.Digest != "" && !p.setup.blocked(m.Name, m.Digest) {
			v.State = "available"
		}
	}
	return v, err
}
func (n *Runtime) canDecide(ctx context.Context, w persistence.ChatWork, model domain.ModelRef) bool {
	q := domain.InferenceCommand{Operation: "decision-check", Pool: w.Pool, Model: model, Job: domain.InferenceJob{User: w.User}}
	var results []domain.InferenceReply
	if n.inference != nil {
		roster := n.inference.votingRoster()
		replies := n.inference.fanout(ctx, roster, q)
		if len(replies) != len(roster.Peers) {
			return false
		}
		for _, reply := range replies {
			results = append(results, reply)
		}
	} else {
		roster, clients, _ := n.planningClients(ctx, w.User)
		if len(roster.Peers) == 0 {
			return false
		}
		for _, peer := range roster.Peers {
			client := clients[peer.ID]
			if client == nil {
				return false
			}
			reply, err := client.Inference(ctx, q)
			if err != nil {
				return false
			}
			results = append(results, reply)
		}
	}
	available := false
	for _, reply := range results {
		if reply.State != "available" && reply.State != "compatible" {
			return false
		}
		available = available || reply.State == "available"
	}
	return available
}
