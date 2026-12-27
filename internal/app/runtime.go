// Owns node initialization, ordered shutdown and the shared application service.
// Presentation is composed by cmd; one OS lock protects one durable node root.
package app

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/adapters/projectgit"
	"github.com/cjtrowbridge/apparat/internal/adapters/telemetry"
	"github.com/cjtrowbridge/apparat/internal/adapters/terminal"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"github.com/cjtrowbridge/apparat/internal/logging"
	"github.com/cjtrowbridge/apparat/internal/platform"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

type Runtime struct {
	requests            deviceInbox
	desktopState        atomic.Value
	desktopReady        chan struct{}
	desktopClients      desktopClients
	windowEvents        windowEvents
	inference           *inferencePool
	inventory           *inventory.Monitor
	workerAccess        map[string]workerAccessState
	accessRevision      uint64
	peerInventory       sync.Map
	peerInference       sync.Map
	workspaceConnection ownerConnection
	workspaceCache      workspaceCache
	terminals           terminal.Host
	// WorkerEvents carries update notifications and grants no worker authority.
	WorkerEvents                io.Writer
	workerPaths                 sync.Map
	mesh                        meshState
	workerNameLookup            func(context.Context, string) []string
	ResolveSaved                func(context.Context, string, string) (string, error)
	ResolvePeer                 func(context.Context, string, string) (string, error)
	syncHint                    chan struct{}
	inventoryHint               chan struct{}
	discoveryWorkers            sync.WaitGroup
	display                     displayActivity
	Keys                        *identity.Session
	Personal                    *identity.Personal
	openDiscovery, openNetworks atomic.Bool
	trustMu                     sync.Mutex
	trustDialog                 identity.Dialog
	reviewedPins                map[string]string
	claimMu                     sync.Mutex
	workspaceMu                 sync.Mutex
	artifactMu                  sync.Mutex
	pages                       projectgit.DirectoryPages
	observations                telemetry.Ring
	recording                   captureSession
	documents                   ProjectDocuments
	mu                          sync.Mutex
	lifecycle                   sync.Mutex
	mode                        Mode
	config                      config.Config
	database                    *persistence.DB
	lock                        *platform.Lock
	lastRun                     logging.LastRun
	logger                      logging.Logger
	serviceManager              *Services
	drivers                     map[string]Probe
	claimServer                 *httpapi.Server
	server                      *httpapi.Server
	localAccess                 *httpapi.LocalAccess
	diagnosticID                string
	state                       string
	cancel                      context.CancelFunc
	stopped                     chan struct{}
	hook                        func(string) error
}

func NewRuntime(mode Mode) (*Runtime, error) {
	return NewRuntimeWithConfig(config.Config{Mode: config.Mode(mode)})
}
func NewRuntimeWithConfig(cfg config.Config) (*Runtime, error) {
	mode := Mode(cfg.Mode)
	if mode == "" || mode == ModeAuto {
		mode = ModeGUI
	}
	if mode != ModeGUI && mode != ModeHeadless {
		return nil, errors.New("unsupported runtime mode")
	}
	if cfg.RootDir == "" {
		loaded, err := config.Load(config.Options{DefaultMode: config.Mode(mode)})
		if err != nil {
			return nil, err
		}
		cfg = loaded
	}
	var personal *identity.Personal
	if mode == ModeGUI || cfg.DesktopService || cfg.ManagedWorker {
		personal = identity.NewPersonal(filepath.Join(cfg.RootDir, "user-identity"))
	}
	return &Runtime{desktopReady: make(chan struct{}, 1), syncHint: make(chan struct{}, 1), inventoryHint: make(chan struct{}, 1), Personal: personal, Keys: identity.NewSession(cfg.IdentityDir), mode: mode, config: cfg, state: "stopped", drivers: map[string]Probe{}}, nil
}
func (node *Runtime) Initialize(ctx context.Context) (result error) {
	node.lifecycle.Lock()
	defer node.lifecycle.Unlock()
	node.mu.Lock()
	defer node.mu.Unlock()
	if node.state == "ready" {
		return nil
	}
	if node.state != "stopped" {
		return domain.ErrUnavailable
	}
	if node.config.DesktopService && node.mode != ModeHeadless || node.config.WorkerService && !node.config.WorkerEligible() {
		return errors.New("incompatible node service roles")
	}
	if node.config.ManagedWorker {
		if !node.config.WorkerService || node.Keys.State() != "plain" {
			return errors.New("managed worker adoption requires an existing unattended worker identity")
		}
		info, err := os.Lstat(node.config.DatabasePath)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return errors.New("managed worker adoption requires an existing database")
		}
	}
	node.state = "starting"
	// The deferred unwind runs under the lifecycle mutex; no observer can use partial resources.
	defer func() {
		if result != nil {
			node.state = "failed"
			cleanup := node.closeLocked()
			_ = node.RecordLastRun("error", "runtime", "startup_failed", "runtime initialization failed", nil)
			result = errors.Join(result, cleanup)
		}
	}()
	result = platform.MigrateRoot(node.config.RootDir, node.config.LegacyRoots)
	if result != nil {
		return result
	}
	result = config.EnsureDirectories(node.config)
	if result != nil {
		return result
	}
	node.lock, result = platform.Acquire(node.config.RootDir, node.config.BinaryName, string(node.mode))
	if result != nil {
		return result
	}
	result = node.stage("lock")
	if result != nil {
		return result
	}
	node.lastRun, result = logging.StartLastRun(node.config.LastRunPath, map[string]any{"binary": node.config.BinaryName, "mode": node.mode, "pid": os.Getpid()})
	if result != nil {
		return result
	}
	node.logger = logging.New(filepath.Join(node.config.LogsDir, "apparat.jsonl"), 1<<20, 3)
	result = node.logger.Write(logging.Event{Component: "runtime", Event: "startup"})
	if result != nil {
		return result
	}
	result = node.stage("directories_ready")
	if result != nil {
		return result
	}
	if node.config.Restore != "" {
		result = persistence.RestoreBackup(ctx, node.config.Restore, node.config.DatabasePath)
		if result != nil {
			return result
		}
	}
	_, priorDB := os.Lstat(node.config.DatabasePath)
	node.database, result = persistence.Open(ctx, node.config.DatabasePath)
	if result != nil {
		return result
	}
	result = node.stage("database")
	if result != nil {
		return result
	}
	result = node.database.Migrate(ctx)
	if result != nil {
		return result
	}
	if node.config.ManagedWorker || node.config.DesktopService {
		node.database.SelectManagedUpdates()
		result = node.database.ResumeManagedUpdate(ctx)
		if result != nil {
			return result
		}
	}
	result = node.database.RecoverWorkspaceRuns(ctx)
	if result != nil {
		return result
	}
	result = node.stage("migrations_ready")
	if result != nil {
		return result
	}
	if node.mode != ModeGUI && identity.Classify(node.config.IdentityDir) == identity.StatusInconsistent {
		return errors.New("identity files inconsistent; use explicit repair/recovery before startup")
	}
	if node.mode == ModeHeadless && node.config.WorkerService {
		switch node.Keys.State() {
		case "missing":
			if !node.config.ManagedWorker && os.IsNotExist(priorDB) {
				result = node.Keys.Install(nil, "", "plain", "", "", true)
			}
		case "plain":
			result = node.Keys.Unlock("")
		}
		if result != nil {
			return result
		}
	}
	if node.config.ManagedWorker && node.Keys.State() != "unlocked" {
		return errors.New("managed worker identity unavailable")
	}
	result = node.stage("identity")
	if result != nil {
		return result
	}
	cfg := node.config
	if !cfg.Doctor && !cfg.Inspect && !cfg.SmokeTest && cfg.Backup == "" && cfg.Restore == "" {
		node.resumeOutputRemoval(ctx)
	}
	node.serviceManager = NewServices(node.database, node.drivers, time.Now, func() (string, error) {
		return domain.NewID(time.Now(), nil)
	})
	if node.config.Demo {
		result = node.serviceManager.EnsureDemo(ctx)
		if result != nil {
			return result
		}
	}
	result = node.stage("repository_ready")
	if result != nil {
		return result
	}
	result = node.stage("listener")
	if result != nil {
		return result
	}
	port, err := node.database.OllamaPort(ctx)
	if err != nil {
		return err
	}
	node.inventory = inventory.New(port, node.database.SaveOllamaPort, node.database.CPUBaseline)
	if runtime.GOOS == "linux" && node.config.WorkerService && node.Keys.State() == "unlocked" {
		if !node.config.ManagedWorker {
			result = node.database.ResumeLegacyUpdate(ctx)
			if result != nil {
				return result
			}
		}
		node.inference, result = newInferencePool(ctx, node.database, node.Keys, node.inventory)
		if result != nil {
			return result
		}
		node.inference.runtime = node
		node.inference.initStore()
		node.claimServer, result = httpapi.ListenWorkerClaims(filepath.Join(filepath.Dir(node.config.DatabasePath), "worker-claims.sock"), filepath.Join(node.config.ArtifactsDir, "pool"), node.database, node.Keys, httpapi.WorkerSurface{Inference: node.inference, Inventory: node.inventory, Workspace: node.serveWorkspace, Metrics: &node.observations})
		if result != nil {
			return result
		}
	}
	workCtx := node.startBackground(ctx)
	node.stopped = make(chan struct{})
	go node.supervise(workCtx, node.serviceManager, node.stopped)
	result = node.stage("supervision")
	if result != nil {
		return result
	}
	node.state = "ready"
	return node.stage("ready")
}
func (node *Runtime) stage(name string) error {
	_ = node.RecordLastRun("info", "runtime", name, "runtime stage", nil)
	if node.hook != nil {
		return node.hook(name)
	}
	return nil
}
func (node *Runtime) supervise(ctx context.Context, services *Services, done chan struct{}) {
	defer close(done)
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if node.config.WorkerService && node.inference != nil && !node.config.Maintenance() {
				call, cancel := context.WithTimeout(ctx, 3*time.Second)
				err := httpapi.ResumeLocalHash(call, node.database, filepath.Join(node.config.ArtifactsDir, "pool"), node.Keys)
				cancel()
				if err != nil && ctx.Err() == nil {
					_ = node.RecordLastRun("error", "queue", "hash_recovery_failed", "hash recovery failed", nil)
				}
			}
			err := services.Refresh(ctx)
			if err != nil && ctx.Err() == nil {
				_ = node.RecordLastRun("error", "services", "refresh_failed", "service refresh failed", nil)
			}
		}
	}
}
func (node *Runtime) Start(ctx context.Context) error {
	err := node.Initialize(ctx)
	if err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}
func (node *Runtime) Close() error {
	node.lifecycle.Lock()
	defer node.lifecycle.Unlock()
	node.mu.Lock()
	defer node.mu.Unlock()
	if node.state == "stopped" {
		return nil
	}
	node.state = "stopping"
	err := node.closeLocked()
	node.state = "stopped"
	return err
}
func (node *Runtime) closeLocked() error {
	var result error
	node.LockIdentities()
	node.terminals.Close()
	node.mu.Unlock()
	node.stopCapture()
	node.mu.Lock()
	node.pages.Close()
	if node.cancel != nil {
		node.cancel()
		<-node.stopped
		node.mu.Unlock()
		node.discoveryWorkers.Wait()
		node.mu.Lock()
		node.cancel = nil
		result = errors.Join(result, node.stage("supervision_stopped"))
	}
	if node.server != nil {
		server := node.server
		node.server = nil
		node.localAccess = nil
		node.mu.Unlock()
		result = errors.Join(result, server.Close())
		node.mu.Lock()
		result = errors.Join(result, node.stage("listener_stopped"))
	}
	if node.claimServer != nil {
		result = errors.Join(result, node.claimServer.Close())
		node.claimServer = nil
	}
	node.serviceManager = nil
	if node.database != nil {
		result = errors.Join(result, node.database.Close())
		node.database = nil
		result = errors.Join(result, node.stage("database_closed"))
	}
	_ = node.RecordLastRun("info", "runtime", "shutdown", "runtime resources released", nil)
	if node.lock != nil {
		result = errors.Join(result, node.stage("lock_releasing"))
		result = errors.Join(result, node.lock.Close())
		node.lock = nil
	}
	return result
}
func (node *Runtime) Mode() Mode {
	return node.mode
}
func (node *Runtime) Config() config.Config {
	return node.config
}
func (node *Runtime) RecordLastRun(level, component, event, message string, fields map[string]any) error {
	return node.lastRun.Write(level, component, event, message, fields)
}
func MillisNow() int64 {
	return time.Now().UTC().UnixMilli()
}
