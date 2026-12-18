// Defines provider-neutral chat packets, completed model messages and durable step receipts.
// Provider transports and trusted UI callers share these types without GUI dependencies.
package domain

import (
	"context"
	"encoding/json"
	"fmt"
)

// ChatReadyReply is the fixed assistant prefix replayed before actual chat history.
const ChatReadyReply = "Ready for prompt."

type ChatAddress struct {
	Project, Session, Turn string
}

type ToolCall struct {
	Takeaway  string `json:"takeaway,omitempty"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

func (call ToolCall) DisplayTakeaway(reviewed bool) string {
	if reviewed && call.Takeaway == "" {
		return "The model did not return a usable takeaway for this result."
	}
	return call.Takeaway
}

type ToolResult struct {
	Fork    *ToolFork `json:"fork,omitempty"`
	CallID  string    `json:"toolCallId"`
	Name    string    `json:"toolName"`
	Content string    `json:"content"`
	IsError bool      `json:"isError"`
}

// Model interruptions carry a bounded explanation suitable for replicated transcripts.
type ModelInterruption string

const (
	ModelEmptyReply ModelInterruption = "empty-reply"
	ModelConnection ModelInterruption = "connection"
	ModelStream     ModelInterruption = "incomplete-stream"
	ModelResponse   ModelInterruption = "invalid-response"
	ModelService    ModelInterruption = "service-error"
	ModelRestart    ModelInterruption = "worker-restart"
)

func (cause ModelInterruption) Error() string {
	switch cause {
	case ModelEmptyReply:
		return "The model finished without returning an answer."
	case ModelConnection:
		return "The worker lost its connection to the model service."
	case ModelStream:
		return "The model response stream ended before the worker received a complete reply."
	case ModelResponse:
		return "The model service returned an unreadable response."
	case ModelService:
		return "The model service reported a failure before completing the request."
	case ModelRestart:
		return "The worker restarted before it could save the model result."
	default:
		return "The worker could not confirm the outcome of the model call."
	}
}

type ChatOutput struct {
	Decision     *DecisionResult    `json:"decision,omitempty"`
	Interruption ModelInterruption  `json:"interruption,omitempty"`
	Finish       string             `json:"finish"`
	Metrics      map[string]float64 `json:"metrics,omitempty"`
	Text         string             `json:"text,omitempty"`
	Calls        []ToolCall         `json:"calls,omitempty"`
}

const InterruptedChatStop = "Provider outcome unknown after interruption. This attempt will not be repeated."

// A review receipt fences repeated deliveries independently of the tool request.
type ToolReviewReceipt struct {
	Job, Digest string
}

type ChatStep struct {
	ForkCall         string             `json:"forkCall,omitempty"`
	ForkStage        string             `json:"forkStage,omitempty"`
	ReviewFor        string             `json:"reviewFor,omitempty"`
	Review           *ToolReviewReceipt `json:"review,omitempty"`
	LastInterruption ModelInterruption  `json:"lastInterruption,omitempty"`
	Retries          int                `json:"retries,omitempty"`
	RetryAfter       int64              `json:"retryAfter,omitempty"`
	Decision         *TerminalDecision  `json:"decision,omitempty"`
	Wait             *ChatTerminalWait  `json:"terminalWait,omitempty"`
	Primed           bool               `json:"primed,omitempty"`
	Job              string             `json:"job"`
	Route            string             `json:"route"`
	Digest           string             `json:"packet"`
	Output           *ChatOutput        `json:"output,omitempty"`
	Results          []ToolResult       `json:"results,omitempty"`
}

func (s ChatStep) RecoveryNote() string {
	if s.Retries == 0 {
		return ""
	}
	return fmt.Sprintf("%s Apparat resumed this step from the saved request (retry %d).", s.LastInterruption.Error(), s.Retries)
}

type ChatMessage struct {
	Role, Text, CallID string
	Calls              []ToolCall
}

type ChatTool struct {
	Name, Description string
	Parameters        json.RawMessage
}

type ChatRequest struct {
	Decision       *DecisionRequest `json:"decision,omitempty"`
	ContextSize    int              `json:",omitempty" yaml:",omitempty"`
	Thinking       ThinkingLevel    `json:",omitempty" yaml:",omitempty"`
	ForkStage      string           `json:"forkStage,omitempty"`
	ResponseSchema json.RawMessage  `json:"responseSchema,omitempty"`
	ChatAddress
	Model              ModelRef `json:"model,omitzero"`
	Job, Route, System string
	Messages           []ChatMessage
	Tools              []ChatTool
	MaxOutputTokens    int
}

// Dispatch accepts one newly claimed job. A nil output means asynchronous delivery.
// The caller can deliver the final output by job ID even after a runtime restart.
type ChatProvider interface {
	Dispatch(context.Context, ChatRequest) (*ChatOutput, error)
}

type ChatProject struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner"`
}

// ChatMeasurement carries only display metadata across the workspace boundary.
type ChatMeasurement struct {
	Step    int
	Finish  string
	Metrics map[string]float64
}

func (t ChatTurn) Measurements() []ChatMeasurement {
	var rows []ChatMeasurement
	for i, s := range t.Steps {
		if s.Output != nil {
			rows = append(rows, ChatMeasurement{i + 1, s.Output.Finish, s.Output.Metrics})
		}
	}
	return rows
}

// PreviewFrame is a per-connection delta. Reconnecting starts from byte zero.
type PreviewFrame struct {
	Stage, Text string
	Done        bool
}

func (t ChatTurn) PendingJob() string {
	if len(t.Steps) == 0 || t.Reply != "" || t.Stopped != "" {
		return ""
	}
	s := t.Steps[len(t.Steps)-1]
	if s.Output != nil {
		return ""
	}
	return s.Job
}

const ChatReplyReserve = 4096

// EstimatedChatTokens estimates token cost from UTF-8 bytes before provider tokenization.
func EstimatedChatTokens(bytes int) int {
	return (bytes + 3) / 4
}

// ContextUsage holds token counts from the most recent main-chat response.
type ContextUsage struct {
	Tokens   int
	Reported bool
}

func (s ChatSession) LastContextUsage() ContextUsage {
	for i := len(s.Turns) - 1; i >= 0; i-- {
		steps := s.Turns[i].Steps
		for j := len(steps) - 1; j >= 0; j-- {
			step := steps[j]
			if step.Output == nil || step.ReviewFor != "" || step.ForkStage != "" {
				continue
			}
			metrics := step.Output.Metrics
			prompt, ok := metrics["prompt_eval_count"]
			if !ok || prompt < 0 {
				return ContextUsage{}
			}
			return ContextUsage{Tokens: int(prompt) + int(metrics["eval_count"]), Reported: true}
		}
	}
	return ContextUsage{}
}
