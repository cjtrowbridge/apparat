// Stores call-scoped child and parent receipts with immutable source line references.
// Only the private transcript contains model output; excerpt bytes come from the saved result.
package domain

import (
	"strings"
	"time"
)

type SourceRange struct{ First, Last int }

type ForkAttempt struct {
	Stage, Job, PacketDigest, OutputDigest, Rejection string
	At                                                time.Time
	Output                                            ChatOutput
}

type ToolFork struct {
	Found                 bool
	Ranges                []SourceRange
	Answer, Score, Reason string
	Attempts              []ForkAttempt
}

func (r ToolResult) Excerpts() []string {
	if r.Fork == nil {
		return nil
	}
	lines := strings.SplitAfter(r.Content, "\n")
	var texts []string
	for _, v := range r.Fork.Ranges {
		if v.First >= 1 && v.Last >= v.First && v.Last <= len(lines) {
			texts = append(texts, strings.Join(lines[v.First-1:v.Last], ""))
		}
	}
	return texts
}

func (s ChatStep) ResultFor(id string) *ToolResult {
	for i := range s.Results {
		if s.Results[i].CallID == id {
			return &s.Results[i]
		}
	}
	return nil
}

// ForkProgress describes the outstanding model job in global and project chat.
func (s ChatStep) ForkProgress() string {
	switch s.ForkStage {
	case "excerpt":
		return "The child agent is selecting source excerpts."
	case "answer":
		return "The child agent is answering the tool assignment."
	case "score":
		return "The main agent is assessing the child’s answer and evidence."
	default:
		return "Preparing a takeaway for each returned tool result."
	}
}
