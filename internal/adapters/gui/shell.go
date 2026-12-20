// Coordinates tab selection and HUD shell state.
// Dependencies: github.com/cjtrowbridge/apparat/internal/hud.
package gui

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

var ErrRestart = errors.New("restart Apparat after update")

type Adapter struct {
	shell hud.Shell
}

type RuntimeInfo struct {
	CanvasFitsKeyboard bool
	CopyText           func(string) error
	PasteText          func() (string, error)
	DeviceName         string
	BrowseLAN          func(bool) string
	CheckWorker        func(string)
	PairPersonal       func(string, string)
	ClaimHost          func(context.Context, string, string, identity.Dialog) (string, error)
	EditName           func()
	PlayMessage        func(string)
	MessagePlaying     func() bool
	SpeakChoice        func(string)
	MicrophoneReady    func() bool
	PromptValue        func(string, string, bool) (string, bool)
	ProjectPicker      interface{ ChooseFolder() string }
	WorkingDir         string
	RuntimePath        string
	BinaryPath         string
	Queries            ServiceQueries
}

func NewAdapter() Adapter {
	return Adapter{shell: hud.NewShell()}
}

func (adapter Adapter) Snapshot() hud.Snapshot {
	return adapter.shell.Snapshot()
}
