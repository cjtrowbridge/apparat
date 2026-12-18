// Defines the local System One workload and verifies answers against supplied options.
// Result probabilities are observations and never grant authority to perform actions.
package domain

import (
	"encoding/json"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const DecisionGeneration = "decision_generation"

type DecisionQuestion struct {
	Type         string          `json:"type"`
	Instructions string          `json:"instructions"`
	Criteria     json.RawMessage `json:"criteria,omitempty"`
}

type DecisionRequest struct {
	Model     string                      `json:"model"`
	State     json.RawMessage             `json:"state"`
	Questions map[string]DecisionQuestion `json:"questions"`
}

type DecisionAnswer struct {
	Type          string             `json:"type"`
	Noul          *float64           `json:"noul,omitempty"`
	Choice        string             `json:"choice,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Legend        map[string]string  `json:"legend,omitempty"`
	Confidence    *float64           `json:"confidence,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
}

type DecisionResult struct {
	Model   string                    `json:"model"`
	Answers map[string]DecisionAnswer `json:"answers"`
	Usage   struct {
		Input  int `json:"input_tokens"`
		Output int `json:"output_tokens"`
	} `json:"usage"`
}

var questionID = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}$`)

func (q DecisionQuestion) labels() map[string]string {
	labels := map[string]string{}
	switch q.Type {
	case "score":
		var levels []string
		if json.Unmarshal(q.Criteria, &levels) != nil || len(levels) > 10 {
			return nil
		}
		for i, level := range levels {
			if strings.TrimSpace(level) == "" {
				return nil
			}
			labels[strconv.Itoa(i)] = level
		}
	case "choice", "noul":
		if q.Type == "noul" && len(q.Criteria) == 0 {
			return map[string]string{"true": "", "false": ""}
		}
		if json.Unmarshal(q.Criteria, &labels) != nil {
			return nil
		}
		for key := range labels {
			if strings.TrimSpace(key) == "" || q.Type == "noul" && key != "true" && key != "false" {
				return nil
			}
		}
	}
	return labels
}

func (d DecisionRequest) Valid() bool {
	var state any
	raw, err := json.Marshal(d)
	if err != nil || len(raw) > 64<<10 || json.Unmarshal(d.State, &state) != nil || len(d.Questions) < 1 || len(d.Questions) > 64 {
		return false
	}
	switch v := state.(type) {
	case string:
		if strings.TrimSpace(v) == "" {
			return false
		}
	case []any, map[string]any:
	default:
		return false
	}
	if d.Model == "" || strings.Contains(strings.ToLower(d.Model), "cloud") {
		return false
	}
	for key, q := range d.Questions {
		count := len(q.labels())
		if !questionID.MatchString(key) || strings.TrimSpace(q.Instructions) == "" || count < 2 || count > 26 {
			return false
		}
	}
	return true
}

func probability(p *float64) bool {
	return p != nil && *p >= 0 && *p <= 1
}

func (d DecisionRequest) Accepts(r DecisionResult) bool {
	if !d.Valid() || r.Model != d.Model || len(r.Answers) != len(d.Questions) || r.Usage.Input < 0 || r.Usage.Output < 0 {
		return false
	}
	for key, q := range d.Questions {
		a := r.Answers[key]
		if a.Type != q.Type {
			return false
		}
		if q.Type == "noul" {
			if !probability(a.Noul) || a.Score != nil || a.Choice != "" || len(a.Probabilities) != 0 || len(a.Legend) != 0 || a.Confidence != nil {
				return false
			}
			continue
		}
		labels := q.labels()
		if a.Noul != nil || len(a.Probabilities) != len(labels) || !probability(a.Confidence) {
			return false
		}
		var sum, expected float64
		for name, label := range labels {
			p, ok := a.Probabilities[name]
			if !ok || !probability(&p) {
				return false
			}
			sum += p
			if q.Type == "score" {
				if a.Legend[name] != label {
					return false
				}
				i, _ := strconv.Atoi(name)
				expected += p * float64(i)
			}
		}
		if math.Abs(sum-1) > .001 {
			return false
		}
		if q.Type == "choice" {
			_, ok := labels[a.Choice]
			if !ok || a.Score != nil || len(a.Legend) > 0 {
				return false
			}
		} else if a.Choice != "" || len(a.Legend) != len(labels) || a.Score == nil || *a.Score < 0 || *a.Score > float64(len(labels)-1) || math.Abs(expected-*a.Score) > .001 {
			return false
		}
	}
	return true
}

func (v WorkerInventory) HasDecision(now time.Time) bool {
	if v.Retrying || !v.Fresh(now) || v.Problem != "" || v.Version == "" {
		return false
	}
	for _, m := range v.Models {
		if m.Decision {
			return true
		}
	}
	return false
}

func (v WorkerInventory) ServeModel(r ChatRequest, now time.Time) ModelRef {
	if r.Decision == nil && v.HasText(now) {
		return v.OllamaModelForThinking(r.Model, r.Thinking)
	}
	if r.Decision != nil && v.HasDecision(now) && r.Decision.Valid() && r.Model.Name == r.Decision.Model && r.Model.Provider == "ollama" {
		for _, m := range v.Models {
			if m.Decision && m.Name == r.Model.Name && (r.Model.Digest == "" || r.Model.Digest == m.Digest) {
				return ModelRef{Provider: "ollama", Name: m.Name, Digest: m.Digest}
			}
		}
	}
	return ModelRef{}
}
