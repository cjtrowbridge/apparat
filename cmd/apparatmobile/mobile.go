//go:build android && gui

// Exposes the Android game and updater bridge.
// Dependencies: github.com/cjtrowbridge/apparat/internal/adapters/gui, github.com/cjtrowbridge/apparat/internal/app, github.com/cjtrowbridge/apparat/internal/config.
package apparatmobile

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/cjtrowbridge/apparat/internal/adapters/gui"
	"github.com/cjtrowbridge/apparat/internal/adapters/mockprovider"
	"github.com/cjtrowbridge/apparat/internal/app"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/hajimehoshi/ebiten/v2/mobile"
)

var game *gui.Game
var node *app.Runtime
var bridgeMu sync.Mutex

var owner app.PackagedOwner
var initialization sync.Mutex
var registered atomic.Bool
var systemDeviceName string

// SetSystemDeviceName supplies Android's device label before the HUD is created.
func SetSystemDeviceName(name string) {
	bridgeMu.Lock()
	systemDeviceName = name
	bridgeMu.Unlock()
}

func Initialize(filesDir string, resizesForKeyboard bool) bool {
	initialization.Lock()
	defer initialization.Unlock()
	if !filepath.IsAbs(filesDir) || filepath.Clean(filesDir) != filesDir {
		return false
	}
	cfg, err := config.Load(config.Options{Env: map[string]string{"APPARAT_ANDROID_FILES_DIR": filesDir}, DefaultMode: config.ModeGUI, BinaryName: "apparat"})
	if err != nil {
		slog.Error("parse android config")
		return false
	}
	cfg.Demo = true
	runtime, err := owner.Attach(cfg, func(candidate *app.Runtime) {
		candidate.SetDisplayActive(false)
		candidate.ResolvePeer = resolveWorker
		candidate.ResolveSaved = resolveSaved
		candidate.SetDrivers(mockprovider.Drivers())
		candidate.SetProjectDocuments(projectDocuments{})
		nodeCache = cfg.CacheDir
	})
	if err != nil {
		slog.Error("initialize android runtime")
		return false
	}
	if registered.Load() {
		return Ready()
	}
	node = runtime
	binaryPath, _ := os.Executable()
	workingDir, _ := os.Getwd()
	bridgeMu.Lock()
	localName := systemDeviceName
	bridgeMu.Unlock()
	game = gui.NewGameWithRuntimeInfo(gui.RuntimeInfo{DeviceName: localName,
		CanvasFitsKeyboard: resizesForKeyboard,
		ClaimHost:          claimHost,
		CheckWorker:        checkWorker,
		PairPersonal:       pairPersonal,
		EditName:           editScreenName,
		BrowseLAN: func(open bool) string {
			bridgeMu.Lock()
			current := updater
			bridgeMu.Unlock()
			if current == nil {
				return "Discovery unavailable"
			}
			return current.BrowseLAN(open)
		},
		ProjectPicker: projectDocuments{},
		PlayMessage:   playMessage, MessagePlaying: messagePlaying,
		SpeakChoice: sayChoice, MicrophoneReady: microphoneReady,
		CopyText: copyText, PasteText: pasteText,
		PromptValue: promptValue,
		WorkingDir:  workingDir,
		RuntimePath: cfg.RootDir,
		BinaryPath:  binaryPath,
		Queries:     runtime,
	})
	game.SetOnCheckForUpdate(func() bool {
		bridgeMu.Lock()
		current := updater
		bridgeMu.Unlock()
		if current == nil {
			game.SetUpdateStatus(gui.UpdateStatusUnableBridge)
			slog.Warn("android update check requested before updater registration", "reason", gui.UpdateStatusUnableBridge)
			return false
		}
		slog.Info("android update check requested")
		current.CheckForUpdate()
		return true
	})
	game.SetInstalledRelease(func() string {
		bridgeMu.Lock()
		current := updater
		bridgeMu.Unlock()
		if current == nil {
			return ""
		}
		return current.InstalledRelease()
	})
	mobile.SetGame(game)
	registered.Store(true)
	_ = runtime.RecordLastRun("info", "android", "mobile_game_ready", "Ebitengine mobile game registered", nil)
	return Ready()
}

func Ready() bool {
	return registered.Load() && node.Health().Ready
}

// BackgroundARGB shares the GUI palette with the Android window.
func BackgroundARGB() int64 {
	return gui.BackgroundARGB()
}

func ActiveTab() string {
	if !registered.Load() {
		return ""
	}
	return game.ActiveTabID()
}

func ReportUpdateProgress(received, total int64) {
	if registered.Load() {
		game.SetUpdateProgress(received, total)
	}
}

func ReportUpdateStatus(code string) {
	if !registered.Load() {
		slog.Warn("android update status before game registration", "reason", code)
		return
	}
	game.SetUpdateStatus(gui.UpdateStatusCode(code))
	slog.Info("android update status", "reason", code)
}

type Updater interface {
	ResolveWorker(string, string) string
	ResolveSaved(string) string
	BrowseLAN(bool) string
	InstalledRelease() string
	CheckForUpdate()
}

var updater Updater

func RegisterUpdater(u Updater) {
	bridgeMu.Lock()
	updater = u
	bridgeMu.Unlock()
	slog.Info("android updater registered")
}

// SetDisplayActive follows the current Activity, independently of the node lifetime.
func SetDisplayActive(active bool) {
	if registered.Load() {
		node.SetDisplayActive(active)
	}
}

// SuspendInput cancels captured input on the next game update after Activity pause.
func SuspendInput() {
	if registered.Load() {
		game.NativeVoice("cancel")
		game.RequestInputCancellation()
		game.ArcadeSuspend()
	}
}

func ArcadeBack() {
	if registered.Load() {
		game.ArcadeBack()
	}
}

func WorkspaceBack() {
	if registered.Load() {
		game.RequestWorkspaceBack()
	}
}

func WorkspaceBackAvailable() bool {
	return registered.Load() && game.WorkspaceBackAvailable()
}

// Voice forwards controls from the active Android text editor to the local decoder.
func Voice(action string) string {
	if !registered.Load() {
		return ""
	}
	return game.NativeVoice(action)
}

type ActionSpeech interface {
	PlayMessage(string)
	MessagePlaying() bool
	Say(string)
	Microphone() bool
}

var choiceSpeech ActionSpeech

func RegisterActionSpeech(host ActionSpeech) {
	bridgeMu.Lock()
	defer bridgeMu.Unlock()
	choiceSpeech = host
}
func actionSpeechHost() ActionSpeech {
	bridgeMu.Lock()
	defer bridgeMu.Unlock()
	return choiceSpeech
}
func sayChoice(text string) {
	host := actionSpeechHost()
	if host != nil {
		host.Say(text)
	}
}
func microphoneReady() bool {
	host := actionSpeechHost()
	return host != nil && host.Microphone()
}

func resolveWorker(ctx context.Context, network, host string) (string, error) {
	bridgeMu.Lock()
	current := updater
	bridgeMu.Unlock()
	if current != nil && ctx.Err() == nil {
		addr := current.ResolveWorker(network, host)
		if addr != "" && ctx.Err() == nil {
			return addr, nil
		}
	}
	return "", errors.New("The host is no longer visible on the selected Wi-Fi network.")
}

func resolveSaved(ctx context.Context, host, previous string) (string, error) {
	bridgeMu.Lock()
	current := updater
	bridgeMu.Unlock()
	if current != nil && ctx.Err() == nil {
		addr := current.ResolveSaved(host)
		if addr != "" && ctx.Err() == nil {
			return addr, nil
		}
	}
	return "", errors.New("The saved worker is unavailable on this Wi-Fi network.")
}

func playMessage(text string) {
	host := actionSpeechHost()
	if host != nil {
		host.PlayMessage(text)
	}
}
func messagePlaying() bool {
	host := actionSpeechHost()
	return host != nil && host.MessagePlaying()
}
