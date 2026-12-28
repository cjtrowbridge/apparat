// Defines the owner-local checkout registration and current checkout observation.
// Credentials and working tree contents remain outside the registration.
package domain

import (
	"errors"
	"time"
)

// ErrWorkerDenied allows attached displays to remove protected data without forwarding owner messages.
var ErrWorkerDenied = errors.New("worker denied current access")

// ErrWorkspaceConflict confirms that a reviewed file revision no longer matches.
var ErrWorkspaceConflict = errors.New("checkout changed; compare the saved draft with the current file")

// A lost display response leaves the original save outcome unknown.
var ErrSaveUnconfirmed = errors.New("save unconfirmed")

var ErrTaskChanged = errors.New("task configuration changed. Reopen Tasks and review the task again")

// CatalogStatus separates transient worker failures from user action notices.
type CatalogStatus struct {
	Notice string
	Retry  bool
}

type Project struct {
	ID, Owner, Name, Location, Account string
	RemoteHost, NextCursor             string
	Branch, Revision                   string
	Threads                            []WorkspaceChoice
	Entrypoints                        []string
	Actions                            []string
	Available                          bool
}

// LocalProjectSetup describes one checkout operation on the executing node.
type LocalProjectSetup struct {
	Mode, Parent, Name, Account string
}

// WorkspaceRequest addresses one registration and repository-relative path.

type WorkspaceRequest struct {
	ContextSize                                                           int               `json:",omitempty" yaml:",omitempty"`
	ContextOverride                                                       int               `json:",omitempty" yaml:"context_override,omitempty"`
	ThinkingOverride                                                      ThinkingLevel     `json:",omitempty"`
	Thinking                                                              ThinkingLevel     `json:",omitempty" yaml:",omitempty"`
	Knowledge                                                             *ChatKnowledge    `json:",omitempty" yaml:",omitempty"`
	Bindings                                                              ChatBindings      `json:",omitzero"`
	Decision                                                              *TerminalDecision `json:"decision,omitempty"`
	TitleModel                                                            ModelRef          `json:",omitzero"`
	Deadline                                                              time.Time         `json:",omitzero"`
	Model                                                                 ModelRef          `json:",omitzero"`
	Known                                                                 string
	ProjectID, Action, Path, Base, Text, Argument, ID, Thread, RelatedRun string
	Correlation                                                           string
	Approved                                                              bool
}
type WorkspaceEntry struct {
	Name      string
	Directory bool
}
type WorkspaceChoice struct {
	Thinking                 ThinkingLevel     `json:",omitempty"`
	TurnModel                ModelRef          `json:",omitzero"`
	ToolResult               *ToolResult       `json:",omitempty"`
	Takeaway                 string            `json:",omitempty"`
	Updated                  time.Time         `json:",omitzero"`
	Decision                 *TerminalDecision `json:"decision,omitempty"`
	ID, Label, Detail, State string
	Job                      string `json:",omitempty"`
}
type WorkspaceChange struct {
	Marker                     string
	Path                       string
	Staged, Unstaged, Conflict bool
	Directory                  bool `json:",omitempty"`
}
type WorkspaceView struct {
	AccessRevoked                            bool              `json:",omitempty"`
	TerminalDeadline                         time.Time         `json:",omitzero"`
	ContextOverride                          int               `json:",omitempty" yaml:"context_override,omitempty"`
	ThinkingOverride                         ThinkingLevel     `json:",omitempty"`
	ContextUsage                             ContextUsage      `json:",omitzero"`
	TerminalWait                             *ChatTerminalWait `json:",omitempty"`
	ReadOnly, Unchanged                      bool
	Changes                                  []WorkspaceChange
	Choices                                  []WorkspaceChoice
	Entries                                  []WorkspaceEntry
	Text, Base, Report, ComparedBase, Detail string
	Cursor                                   string
	Editing                                  bool
}

const WorkspaceTextLimit = 64 * 1024
