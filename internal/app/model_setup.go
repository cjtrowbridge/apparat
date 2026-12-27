// Serializes explicit model setup with the worker dispatch loop.
// Disconnected consoles can query the same operation through authenticated status.
package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/chatprovider"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/modelstore"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

type setupQueue struct {
	store   *modelstore.Store
	paused  bool
	mu      sync.Mutex
	results map[string]domain.ModelSetup
	pending *domain.InferenceCommand
	access  persistence.Access
	cancel  context.CancelFunc
	grant   context.Context
	release func()
}

func (s *setupQueue) snapshot() map[string]domain.ModelSetup {
	s.mu.Lock()
	defer s.mu.Unlock()
	return maps.Clone(s.results)
}
func (n *Runtime) ModelOperation(ctx context.Context, worker string, q domain.InferenceCommand) error {
	// A worker restart invalidates the credentials used for cached reads.
	// Authenticate this explicit operation once before sending it.
	c, err := n.projectHost(ctx, "worker-"+worker)
	if err != nil {
		return err
	}
	if !c.Access.Admin || q.Model.Worker != worker {
		return domain.ErrSetupDenied
	}
	if q.Operation != "cancel-model" && q.ID == "" {
		q.ID = commandID()
	}
	_, err = c.Inference(ctx, q)
	if errors.Is(err, httpapi.ErrDenied) {
		err = domain.ErrSetupDenied
	}
	n.RequestSync()
	return err
}
func (p *inferencePool) setupAllowed(ctx context.Context, a persistence.Access) bool {
	paused, err := p.db.IsPaused(ctx, a.Cluster, p.self)
	return err == nil && !paused && a.Admin && p.db.ModelAdmin(ctx, a.Cluster, a.User, a.Device)
}
func (p *inferencePool) orderModel(ctx context.Context, a persistence.Access, q domain.InferenceCommand) error {
	if !p.setupAllowed(ctx, a) || q.Model.Worker != p.self || q.Model.Provider != "ollama" || !q.Model.Valid() || q.ID == "" || len(q.ID) > 128 {
		return httpapi.ErrDenied
	}
	s := &p.setup
	s.mu.Lock()
	defer s.mu.Unlock()
	name := q.Model.Name
	old := s.results[name]
	if q.Operation == "cancel-model" {
		if s.pending == nil || s.pending.ID != q.ID || old.ID != q.ID || s.pending.Model.Name != name {
			return domain.ErrSetupChanged
		}
		if s.cancel != nil {
			s.cancel()
		} else {
			return p.cancelQueuedSetup(ctx, name, old)
		}
		return nil
	}
	request := domain.InferenceCommand{ID: q.ID, Source: q.Source, Variant: q.Variant, Registry: q.Registry, Model: q.Model, Operation: q.Operation, Pool: q.Pool}
	digest := domain.InferenceDigest([]any{a.Cluster, a.User, a.Device, request})
	if old.ID == q.ID {
		return p.db.CheckModelAdmission(ctx, q.ID, digest)
	}
	if !q.MatchesSetupOrder(a.Cluster, old.ID) {
		return domain.ErrSetupChanged
	}
	for _, prior := range s.results {
		if prior.ID == q.ID {
			return domain.ErrSetupChanged
		}
	}
	if s.paused || s.pending != nil {
		return domain.ErrSetupBusy
	}
	if q.Operation == "install-model" && domain.ApprovedModel(name, q.Pool) == 0 || q.Operation == "check-model" && q.Model.Digest == "" || strings.Contains(strings.ToLower(name), "cloud") {
		return httpapi.ErrDenied
	}
	if s.results == nil {
		s.results = map[string]domain.ModelSetup{}
	}
	state := initialSetup(q)
	if q.Operation == "install-model" && q.Model.Digest != "" {
		if !old.RetryTextCopy(q.Model, q.Pool) || q.Source != old.Source || state.Manifest != old.Manifest {
			return domain.ErrSetupChanged
		}
		state.Digest = q.Model.Digest
	}
	if (q.Registry || q.Variant != "") && q.Source == "" || q.Source != "" && (q.Operation != "install-model" || s.store == nil || state.Total <= 0 || len(q.Source) != 43 || q.Source == p.self) {
		return httpapi.ErrDenied
	}
	state.Revision = max(old.Revision+1, time.Now().UnixMilli())
	results := maps.Clone(s.results)
	results[name] = state
	grant, release, err := p.db.WatchModelSetup(ctx, a, p.self)
	if err != nil {
		return err
	}
	err = p.db.AdmitModelSetup(ctx, old.ID, q.ID, digest, results)
	if err != nil {
		release()
		return err
	}
	s.grant, s.release = grant, release
	s.results = results
	p.observer.pulse()
	s.pending = &request
	s.access = a
	p.signal()
	return nil
}

// Caller holds setup.mu. A failed write must leave the queued attempt
// available for an explicit retry with the original ID.
func (p *inferencePool) cancelQueuedSetup(ctx context.Context, name string, old domain.ModelSetup) error {
	old.Phase = "Cancelled"
	err := p.saveProgress(ctx, name, &old)
	if err == nil {
		p.setup.clearPending()
	}
	return err
}

// Caller holds setup.mu. A failed queued cancellation retains its watch.
func (s *setupQueue) clearPending() {
	s.release()
	s.grant, s.release = nil, nil
	s.pending, s.cancel = nil, nil
	s.access = persistence.Access{}
}

// A registry or peer can stop sending bytes. Check authority without waiting
// for the next progress callback, only while a setup holds the worker slot.
func (p *inferencePool) watchSetupAccess(ctx context.Context, a persistence.Access, stop context.CancelCauseFunc) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if !p.setupAllowed(ctx, a) && ctx.Err() == nil {
				stop(domain.ErrSetupDenied)
				return
			}
		}
	}
}

func (p *inferencePool) nextSetup(parent context.Context) bool {
	s := &p.setup
	s.mu.Lock()
	q, a, grant := s.pending, s.access, s.grant
	if q == nil || s.cancel != nil {
		s.mu.Unlock()
		return false
	}
	ctx, cancel := context.WithTimeout(parent, 3*time.Hour)
	s.cancel = cancel
	name := q.Model.Name
	result := s.results[name]
	s.mu.Unlock()
	progress := func(phase string) {
		s.mu.Lock()
		result.Phase = phase
		err := p.saveProgress(parent, name, &result)
		if err != nil {
			cancel()
		}
		s.mu.Unlock()
	}
	run, stop := context.WithCancelCause(ctx)
	stopWatch := context.AfterFunc(grant, func() {
		stop(domain.ErrSetupDenied)
	})
	defer stopWatch()
	done := make(chan struct{})
	go func() {
		defer close(done)
		p.watchSetupAccess(run, a, stop)
	}()
	phase := "Access withdrawn"
	if grant.Err() == nil {
		phase = p.executeSetup(run, a, *q, &result, progress)
	}
	stop(nil)
	<-done
	if grant.Err() != nil || errors.Is(context.Cause(run), domain.ErrSetupDenied) || ctx.Err() == nil && !p.setupAllowed(ctx, a) {
		phase = "Access withdrawn"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	result.Phase = phase
	if ctx.Err() != nil && phase != "Ready" {
		result.Phase = "Interrupted"
		if parent.Err() == nil && errors.Is(ctx.Err(), context.Canceled) {
			result.Phase = "Cancelled"
		}
	}
	cancel()
	err := p.saveProgress(parent, name, &result)
	if err != nil {
		result.Phase = "Cannot save setup"
		s.results[name] = result
	}
	s.clearPending()
	return true
}
func installed(v domain.WorkerInventory, name string) domain.InventoryModel {
	for _, m := range v.Models {
		if domain.CatalogTag(m.Name) == domain.CatalogTag(name) {
			return m
		}
	}
	return domain.InventoryModel{}
}
func matchesCopyTarget(m domain.InventoryModel, ref domain.ModelRef) bool {
	if ref.Digest == "" {
		return m.Name == ""
	}
	return m.Digest == ref.Digest && domain.CatalogTag(m.Name) == ref.Name
}

func (p *inferencePool) executeSetup(ctx context.Context, a persistence.Access, q domain.InferenceCommand, result *domain.ModelSetup, progress func(string)) string {
	v, err := p.inventory.RefreshForSetup(ctx)
	if err != nil || v.Version == "" || !p.setupAllowed(ctx, a) {
		return "Check access and service"
	}
	name := q.Model.Name
	m := installed(v, name)
	port := v.Port
	if q.Operation == "install-model" {
		required := domain.ApprovedModel(name, q.Pool)
		if required == 0 || !matchesCopyTarget(m, q.Model) {
			return "Inventory changed"
		}
		if q.Source != "" {
			required += uint64(result.Total>>30) + 1
		}
		if !modelSpace(v.Resources.Disks, required) {
			return "Insufficient disk"
		}
		if q.Source != "" {
			reason := p.copyModel(ctx, a, q, port, result, progress)
			if reason != "" {
				return reason
			}
		} else {
			progress("Downloading")
			err = pullOllama(ctx, port, name, func(done, total int64) {
				result.Completed = done
				result.Total = total
				progress("Downloading")
			})
			if err != nil {
				return "Download failed"
			}
		}
		v, err = p.inventory.RefreshForSetup(ctx)
		m = installed(v, name)
		if err != nil || v.Port != port || m.Digest == "" {
			return "Check installation"
		}
	} else if m.Digest != q.Model.Digest {
		return "Inventory changed"
	}
	if !p.setupAllowed(ctx, a) || m.Decision != (q.Pool == "decision-generation") || !m.Decision && !m.Text {
		return "Incompatible or denied"
	}
	progress("Verifying")
	result.Digest = m.Digest
	if (!m.Decision || q.Operation == "install-model") && (m.MaxContextTokens <= 0 || m.ConfiguredContext != m.MaxContextTokens) {
		if q.Operation != "install-model" || !configureNative(ctx, port, m) {
			return "Native context unverified"
		}
		v, err = p.inventory.RefreshForSetup(ctx)
		m = installed(v, name)
		result.Digest = m.Digest
		if err != nil || v.Port != port || m.ConfiguredContext <= 0 || m.ConfiguredContext != m.MaxContextTokens {
			return "Check native context"
		}
	}
	result.Digest = m.Digest
	result.Port = port
	result.Version = v.Version
	if !smokeModel(ctx, port, m) {
		return "Runner check failed"
	}
	return "Ready"
}
func smokeModel(ctx context.Context, port int, m domain.InventoryModel) bool {
	p, err := chatprovider.NewCompletions(fmt.Sprintf("http://127.0.0.1:%d/api/chat", port), m.Name, "")
	if err != nil {
		return false
	}
	request := domain.ChatRequest{Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}, MaxOutputTokens: 64}
	p.ModelContextTokens = m.MaxContextTokens
	if m.Thinking.Supports("false") {
		request.Thinking = "false"
	}
	if m.Decision {
		request = domain.ChatRequest{Decision: &domain.DecisionRequest{Model: m.Name, State: []byte(`"The test passed."`), Questions: map[string]domain.DecisionQuestion{"passed": {Type: "noul", Instructions: "Did the test pass?"}}}}
	}
	out, err := p.Dispatch(ctx, request)
	return err == nil && out != nil && out.Finish != "error" && (m.Decision && out.Decision != nil || !m.Decision && strings.TrimSpace(out.Text) != "")
}

func (s *setupQueue) blocked(name, digest string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	r := s.results[name]
	return r.Phase != "" && r.Phase != "Ready" && r.Digest != "" && r.Digest == digest
}

// Ollama may run in a container with no host-visible model path.
// Use the smallest reported data volume so an unrelated large disk cannot admit a pull.
func modelSpace(disks []domain.Capacity, required uint64) bool {
	for _, disk := range disks {
		if disk.Available>>30 < required {
			return false
		}
	}
	return len(disks) > 0 && required > 0
}

// A normal validated answer also establishes readiness for manually installed models.
// Never run an extra verification prompt or overwrite an in-flight setup.
func (p *inferencePool) recordDecisionReady(ctx context.Context, m domain.ModelRef) {
	s := &p.setup
	s.mu.Lock()
	defer s.mu.Unlock()
	old := s.results[m.Name]
	if m.Digest == "" || s.pending != nil || old.Digest == m.Digest && old.Phase == "Ready" {
		return
	}
	next := maps.Clone(s.results)
	if next == nil {
		next = map[string]domain.ModelSetup{}
	}
	v := p.inventory.Snapshot()
	next[m.Name] = domain.ModelSetup{Phase: "Ready", Digest: m.Digest, Port: v.Port, Version: v.Version}
	err := p.db.SaveModelSetups(ctx, next)
	if err == nil {
		s.results = next
	}
}
