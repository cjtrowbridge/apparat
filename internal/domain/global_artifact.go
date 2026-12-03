// Identifies replicated global conversations and their single ordered transcript writer.
// The session writer is independent of the worker that wins an inference step.
package domain

import (
	"crypto/sha256"
	"encoding/binary"
	"slices"
)

type GlobalArtifact struct {
	User    string
	Version int64
	Session ChatSession
}

type GlobalRequest struct {
	ContextSize                               int               `json:",omitempty" yaml:",omitempty"`
	ContextOverride                           int               `json:",omitempty" yaml:"context_override,omitempty"`
	ThinkingOverride                          ThinkingLevel     `json:",omitempty"`
	Thinking                                  ThinkingLevel     `json:",omitempty" yaml:",omitempty"`
	Knowledge                                 *ChatKnowledge    `json:",omitempty" yaml:",omitempty"`
	Bindings                                  ChatBindings      `json:",omitzero"`
	Destination                               string            `json:",omitempty"`
	Decision                                  *TerminalDecision `json:"decision,omitempty"`
	TitleModel                                ModelRef          `json:",omitzero"`
	TerminalHost                              string            `json:",omitempty"`
	Parent                                    *string           `json:",omitempty"`
	Home                                      string            `json:",omitempty"`
	Session, Turn, Input, Title, Base, Cursor string
	Model                                     ModelRef
}

func (r InferenceRoster) GlobalWriter(user, session string) string {
	ids := r.IDs()
	if len(ids) == 0 {
		return ""
	}
	slices.Sort(ids)
	h := sha256.Sum256([]byte(user + "/" + session))
	return ids[binary.BigEndian.Uint64(h[:8])%uint64(len(ids))]
}

// PlanningProgress reports only observations for the current model job.
type PlanningProgress struct {
	Job, Worker     string
	Phase           PlanningPhase
	NoEnabledWorker bool
	MissingModel    bool
}
type PlanningPhase int

const (
	PlanningAwaitQueue PlanningPhase = iota
	PlanningQueued
	PlanningClaimed
	PlanningDispatching
	PlanningFinished
)

type PlanningCheck struct{ Turn, Job, Host, Task, Label, State string }

type PlanningView struct {
	QueuedDecision string
	Checks         []PlanningCheck
	Progress       PlanningProgress
	ReadNotice     string
	SyncReason     string
	Headers        []ChatHeader
	Session        *ChatSession
	Acknowledged   bool
}

const GlobalChunkBytes = 128 << 10

type GlobalChunk struct {
	User          string
	Revision      int64
	Total, Offset int
	Bytes         []byte
}
