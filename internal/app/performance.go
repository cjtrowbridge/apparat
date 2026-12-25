// Runs private workspace captures away from the UI and the SQLite write path.
// The Performance page reads bounded portions of completed captures from the node's data directory.
package app

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"github.com/cjtrowbridge/apparat/internal/adapters/telemetry"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

type captureSession struct {
	mu       sync.Mutex
	cancel   context.CancelFunc
	done     chan struct{}
	message  string
	revision uint64
}

func (n *Runtime) captureDir() string {
	return filepath.Join(n.config.RootDir, "telemetry")
}
func (n *Runtime) capture(ctx context.Context, after uint64) telemetry.Capture {
	c := n.observations.Snapshot(string(n.mode), domain.ReleaseVersion(), after)
	c.Queue = n.queueHealth(ctx)
	if n.inference != nil {
		v := domain.InferenceStatus{Timing: n.inference.timing.Snapshot()}
		n.inference.observer.populate("", &v)
		n.inference.mu.RLock()
		v.Validators = len(n.inference.roster.Peers)
		n.inference.mu.RUnlock()
		c.Inference = &v
	}
	return c
}
func (n *Runtime) queueHealth(ctx context.Context) *domain.QueueHealth {
	n.mu.Lock()
	db := n.database
	n.mu.Unlock()
	if db == nil {
		return nil
	}
	now := time.Now()
	h, err := db.QueueHealth(ctx, now)
	if err != nil {
		return nil
	}
	v := n.LocalInventory()
	h.OllamaConfigured = v.Configured
	h.OllamaFresh = v.Fresh(now)
	h.OllamaTextAvailable = v.HasText(now)
	return &h
}

func (n *Runtime) stopCapture() {
	r := &n.recording
	r.mu.Lock()
	cancel, done := r.cancel, r.done
	r.mu.Unlock()
	if cancel != nil {
		cancel()
		<-done
	}
}
func (n *Runtime) changeRecording(revision uint64, stop bool) error {
	r := &n.recording
	r.mu.Lock()
	if r.revision != revision || stop != (r.cancel != nil) {
		r.mu.Unlock()
		return errors.New("recording changed · refresh")
	}
	if stop {
		cancel, done := r.cancel, r.done
		r.mu.Unlock()
		cancel()
		<-done
		return nil
	}
	defer r.mu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	r.revision++
	r.cancel = cancel
	r.done = make(chan struct{})
	r.message = "Recording for up to 15 minutes or 4 MiB"
	go n.recordWindow(ctx, cancel, r.done)
	return nil
}
func (n *Runtime) recordWindow(ctx context.Context, cancel context.CancelFunc, done chan struct{}) {
	defer cancel()
	message := "Recording complete"
	defer func() {
		n.recording.mu.Lock()
		n.recording.message = message
		n.recording.cancel = nil
		close(done)
		n.recording.mu.Unlock()
	}()
	dir := n.captureDir()
	err := os.MkdirAll(dir, 0700)
	if err != nil {
		message = "Could not create capture directory"
		return
	}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	var cursor uint64
	var segment bytes.Buffer
	total := 0
	flush := func() error {
		if segment.Len() == 0 {
			return nil
		}
		f, err := os.CreateTemp(dir, "session-*.partial")
		if err != nil {
			return err
		}
		defer func() {
			_ = os.Remove(f.Name())
		}()
		_, err = segment.WriteTo(f)
		err = errors.Join(err, f.Sync(), f.Close())
		if err != nil {
			return err
		}
		return os.Rename(f.Name(), strings.TrimSuffix(f.Name(), ".partial")+".ndjson")
	}
	for {
		c := n.capture(ctx, cursor)
		var batch bytes.Buffer
		err = c.Write(&batch)
		if total+batch.Len() > 4<<20 {
			break
		}
		if segment.Len()+batch.Len() > 1<<20 {
			err = flush()
		}
		if err != nil {
			message = "Recording failed"
			return
		}
		total += batch.Len()
		segment.Write(batch.Bytes())
		if len(c.Events) > 0 {
			cursor = c.Events[len(c.Events)-1].Seq
		}
		if ctx.Err() != nil {
			break
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
	if flush() != nil {
		message = "Recording could not be finalized"
	}
}
func (n *Runtime) performance(ctx context.Context, r domain.ClusterRoute) (domain.ClusterPage, error) {
	p := domain.ClusterPage{Title: "Performance"}
	dir := n.captureDir()
	if r.Target != "" {
		if filepath.Base(r.Target) != r.Target || !strings.HasSuffix(r.Target, ".ndjson") {
			return p, errors.New("unknown capture")
		}
		var offset int64
		if r.Pool != "" {
			cursor, err := strconv.ParseInt(r.Pool, 10, 64)
			if err != nil || cursor < 0 {
				return p, errors.New("invalid capture cursor")
			}
			offset = cursor
		}
		rows, next, err := telemetry.ReadPage(filepath.Join(dir, r.Target), offset)
		if err != nil {
			return p, err
		}
		exporter, ok := n.documents.(interface{ ExportCapture(string) error })
		if ok {
			p.Options = append(p.Options, domain.ClusterOption{Label: "Export capture", Route: domain.ClusterRoute{Page: "capture-export", Target: r.Target}, Run: func(context.Context, string) error {
				return exporter.ExportCapture(filepath.Join(dir, r.Target))
			}})
		}
		p.Title = r.Target
		p.Detail = strings.Join(rows, "\n")
		if next > 0 {
			r.Pool = strconv.FormatInt(next, 10)
			p.Options = append(p.Options, domain.ClusterOption{Label: "Next records", Route: r})
		}
		return p, err
	}
	n.recording.mu.Lock()
	running := n.recording.cancel != nil
	revision := n.recording.revision
	p.Detail = n.recording.message
	n.recording.mu.Unlock()
	health := n.queueHealth(ctx)
	if health != nil {
		p.Detail += fmt.Sprintf("\nLocal hash queue · %d queued · %d eligible · %d running · %d expired leases", health.Queued, health.Eligible, health.Running, health.Expired)
		if health.Draining {
			p.Detail += "\nWorker is draining for update."
		} else if health.Eligible > 0 && health.Running == 0 {
			p.Detail += fmt.Sprintf("\nEligible work waiting with no active lease. Oldest wait %s.", (time.Duration(health.ObservedMS-health.OldestEligibleMS) * time.Millisecond).Round(time.Second))
		}
	}
	p.Options = append(p.Options, domain.ClusterOption{Label: "Save recent telemetry", Route: domain.ClusterRoute{Page: "capture-save"}, Run: func(ctx context.Context, _ string) error {
		_, err := telemetry.Save(ctx, dir, n.capture(ctx, 0))
		return err
	}})
	workers, _ := n.KnownWorkers(ctx)
	for _, worker := range workers {
		if !worker.Admin {
			continue
		}
		p.Options = append(p.Options, domain.ClusterOption{Label: pairedCaptureLabel(worker, workers), Route: domain.ClusterRoute{Page: "capture-pair", Worker: worker.Fingerprint, Target: worker.Cluster}, Run: func(ctx context.Context, _ string) error {
			current, err := n.KnownWorkers(ctx)
			if err != nil {
				return err
			}
			i := slices.IndexFunc(current, func(w domain.ClusterDevice) bool {
				return w.Admin && w.Fingerprint == worker.Fingerprint && w.Cluster == worker.Cluster
			})
			if i < 0 {
				return errors.New("worker access changed · refresh")
			}
			local := n.capture(ctx, 0)
			client, err := n.openSavedWorker(ctx, current[i])
			var peer domain.WorkspaceView
			if err == nil {
				peer, err = client.Workspace(ctx, domain.WorkspaceRequest{Action: "performance-capture", Path: "."})
			}
			if err != nil {
				_, saveErr := telemetry.Save(ctx, dir, local)
				if saveErr != nil {
					return saveErr
				}
				return errors.New("saved the local capture. Worker capture unavailable")
			}
			_, err = telemetry.SavePair(ctx, dir, local, peer.Detail)
			return err
		}})
	}
	label, operation := "Record a diagnostic session", "capture-start"
	if running {
		label, operation = "Stop recording", "capture-stop"
	}
	p.Options = append(p.Options, domain.ClusterOption{Label: label, Route: domain.ClusterRoute{Page: operation, Target: strconv.FormatUint(revision, 10)}, Run: func(context.Context, string) error {
		return n.changeRecording(revision, running)
	}})
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return p, nil
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".ndjson") && e.Type().IsRegular() {
			p.Options = append(p.Options, domain.ClusterOption{Label: e.Name(), Route: domain.ClusterRoute{Page: "performance", Target: e.Name()}})
		}
	}
	p.Detail += fmt.Sprintf("\nCapture directory: %s", dir)
	return p, err
}

// Use just enough of the device ID to distinguish matching display names.
func pairedCaptureLabel(worker domain.ClusterDevice, workers []domain.ClusterDevice) string {
	label := "Save capture with " + worker.DisplayName()
	id := worker.Fingerprint
	length := 0
	for _, other := range workers {
		if !other.Admin || other.Fingerprint == id || !strings.EqualFold(other.DisplayName(), worker.DisplayName()) {
			continue
		}
		length = max(length, min(8, len(id)))
		for length < len(id) && strings.HasPrefix(other.Fingerprint, id[:length]) {
			length++
		}
	}
	if length == 0 {
		return label
	}
	return label + " · " + id[:length]
}
