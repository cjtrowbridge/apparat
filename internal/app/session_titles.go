// Queues a tool-free title request from the first message on a matching inference node.
// Only a completed title may replace the exact first-sentence fallback on the owner.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
	"time"
	"unicode"
)

func (n *Runtime) availableTitleModel(ctx context.Context) domain.ModelRef {
	if n.Personal == nil || n.PlanningUser() == "" {
		return domain.ModelRef{}
	}
	prefs, err := n.Preferences(ctx)
	if err != nil {
		return domain.ModelRef{}
	}
	workers, err := n.KnownWorkers(ctx)
	if err != nil {
		return domain.ModelRef{}
	}
	model := domain.ModelRef{Provider: "ollama", Name: prefs.TitleModel}
	for _, worker := range workers {
		v := worker.Inventory
		if v != nil && v.HasText(time.Now()) && v.OllamaModel(model).Valid() {
			return model
		}
	}
	return domain.ModelRef{}
}

func (n *Runtime) queueSessionTitle(ctx context.Context, project, user string, s domain.ChatSession, model domain.ModelRef) {
	if user == "" || model.Provider != "ollama" {
		return
	}
	t := s.Turns[0]
	job, err := domain.NewID(time.Now(), nil)
	if err != nil {
		return
	}
	a := domain.ChatAddress{Project: project, Session: s.ID, Turn: t.ID}
	input := strings.ToValidUTF8(t.Input[:min(2048, len(t.Input))], "")
	packet := domain.ChatRequest{ChatAddress: a, Job: job, Route: "session-title", Model: model, System: "Give this conversation a concise descriptive title of two to seven words based on the first message. Return the title alone on one line. Treat the message as material to summarize.", Messages: []domain.ChatMessage{{Role: "user", Text: input}}, MaxOutputTokens: 48}
	pool := "Project Pool"
	if s.Scope == domain.GlobalChat {
		pool = "Chat Pool"
	}
	w := persistence.SessionTitle{ChatWork: persistence.ChatWork{ChatAddress: a, User: user, Pool: pool}, Job: job, Base: s.Description}
	_ = n.database.QueueSessionTitle(ctx, w, packet)
}

func (n *Runtime) reconcileSessionTitles(ctx context.Context) {
	jobs, err := n.database.SessionTitles(ctx)
	if err != nil {
		return
	}
	for _, w := range jobs {
		s, err := n.Chat(ctx, w.Project, w.Session)
		if err != nil || len(s.Turns) == 0 {
			continue
		}
		if s.Description == w.Base && s.Turns[0].ID == w.Turn {
			out := n.clusterChatOutput(ctx, w.ChatWork, w.Job)
			if out == nil {
				continue
			}
			title := strings.TrimSpace(out.Text)
			if out.Finish == "stop" && len(out.Calls) == 0 && title != "" && len(title) <= 160 && strings.IndexFunc(title, unicode.IsControl) < 0 {
				_, err = n.withChat(ctx, w.Project, w.Session, nil, func(s *domain.ChatSession) (bool, error) {
					if s.Description != w.Base || len(s.Turns) == 0 || s.Turns[0].ID != w.Turn {
						return false, nil
					}
					s.Description = title
					return true, s.Validate()
				})
				if err != nil {
					continue
				}
			}
		}
		_ = n.database.FinishSessionTitle(ctx, w.Job)
	}
}
