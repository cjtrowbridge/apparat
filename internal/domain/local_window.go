// Local window messages carry only replaceable OS-account display state.
// A revision identifies the snapshot on which an edit was based.
package domain

import (
	"context"
	"errors"
)

var ErrWindowConflict = errors.New("window revision or operation conflict")
var ErrWindowInvalid = errors.New("invalid window edit")

type WindowSnapshot struct {
	Revision uint64
	State    WindowState
}

type WindowEdit struct {
	ID    string
	Base  uint64
	State WindowState
}

type WindowService interface {
	ReadWindow(context.Context) (WindowSnapshot, error)
	ChangeWindow(context.Context, WindowEdit) (WindowSnapshot, error)
	WatchWindow(context.Context, uint64) (WindowSnapshot, error)
}

// DesktopStatus is safe for the local display capability while a person is locked.
type DesktopStatus struct {
	PID              int
	Role             string
	Version          string
	DeviceKey        string
	Transit          string
	PersonalUnlocked bool
}

// DisplayEdit carries a complete base so two attached windows cannot silently
// replace each other's preferences. A new edit always has a fresh operation ID.
type DisplayEdit struct {
	ID    string
	Base  Preferences
	State Preferences
}

// ErrDisplayUnknown means no matching acceptance record is available.
// A missing record does not authorize automatic resubmission.
var ErrDisplayUnknown = errors.New("display edit acceptance unknown")

type DisplayService interface {
	CheckDisplayEdit(context.Context, DisplayEdit) error
	Preferences(context.Context) (Preferences, error)
	ChangeDisplay(context.Context, DisplayEdit) error
}
