// Verifies direct query projection and cancellation without a display or HTTP.
// A bounded fake supplies commit hints and immutable service values.
package gui

import (
	"context"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"sync"
	"testing"
	"time"
)

type projectionSource struct {
	mu       sync.Mutex
	services []domain.Service
	err      error
	changed  chan struct{}
	called   chan struct{}
}

func (source *projectionSource) Changed() <-chan struct{} {
	return source.changed
}
func (source *projectionSource) List(context.Context) ([]domain.Service, error) {
	source.mu.Lock()
	defer source.mu.Unlock()
	if source.called != nil {
		source.called <- struct{}{}
	}
	return append([]domain.Service{}, source.services...), source.err
}
func receiveProjection(t *testing.T, ch <-chan ServiceProjection) ServiceProjection {
	t.Helper()
	select {
	case p := <-ch:
		return p
	case <-time.After(time.Second):
		t.Fatal("query did not converge")
		return ServiceProjection{}
	}
}
func TestDirectProjectionStatesAndShutdown(t *testing.T) {
	source := &projectionSource{changed: make(chan struct{}, 1)}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	updates := WatchServices(ctx, source)
	if receiveProjection(t, updates).State != "empty" {
		t.Fatal("missing empty state")
	}
	source.mu.Lock()
	source.services = []domain.Service{{ID: "00000000000000000000000000", Name: "one", Health: "stale", Enabled: true, ObservedAt: 1}}
	source.mu.Unlock()
	source.changed <- struct{}{}
	projection := receiveProjection(t, updates)
	if projection.Services[0].Health != "stale" {
		t.Fatal(projection)
	}
	source.mu.Lock()
	source.err = errors.New("private query failure")
	source.mu.Unlock()
	source.changed <- struct{}{}
	projection = receiveProjection(t, updates)
	if projection.State != "query-error" || len(projection.Services) != 1 {
		t.Fatal(projection)
	}
	cancel()
	select {
	case _, open := <-updates:
		if open {
			t.Fatal("worker did not close")
		}
	case <-time.After(time.Second):
		t.Fatal("worker leaked")
	}
}

func TestTimestampHintsDoNotRequestWidgetRebuilds(t *testing.T) {
	source := &projectionSource{changed: make(chan struct{}, 1), called: make(chan struct{}, 1), services: []domain.Service{{ID: "00000000000000000000000000", Health: "healthy", ObservedAt: 1}}}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	updates := WatchServices(ctx, source)
	_ = receiveProjection(t, updates)
	<-source.called
	for index := int64(2); index <= 102; index++ {
		source.mu.Lock()
		source.services[0].ObservedAt = index
		source.mu.Unlock()
		source.changed <- struct{}{}
		select {
		case <-source.called:
		case <-ctx.Done():
			t.Fatal("query worker did not progress")
		}
	}
	select {
	case update := <-updates:
		t.Fatal("timestamp-only widget rebuild request", update)
	default:
	}
}

type directorySource struct {
	*projectionSource
	reader, next string
	fail         bool
}

func (s *directorySource) DirectoryOwner() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.reader
}

func (s *directorySource) WorkerDirectory(context.Context) ([]domain.ClusterDevice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reader = s.next
	if s.fail {
		return nil, domain.ErrUnavailable
	}
	return []domain.ClusterDevice{{Fingerprint: "worker"}}, nil
}

func (*directorySource) GUIPeers(context.Context) ([]domain.PoolDevice, error) {
	return []domain.PoolDevice{{ID: "peer"}}, nil
}

func (*directorySource) LocalClusterDevice() domain.PoolDevice {
	return domain.PoolDevice{ID: "local"}
}

func (*directorySource) ScreenName() string {
	return "fixture"
}

func TestDirectoryReadBoundary(t *testing.T) {
	source := &directorySource{projectionSource: &projectionSource{changed: make(chan struct{}, 1)}, reader: "one", next: "one"}
	updates := WatchServices(t.Context(), source)
	refresh := func(next string, failed bool) ServiceProjection {
		source.mu.Lock()
		source.next, source.fail = next, failed
		source.mu.Unlock()
		source.changed <- struct{}{}
		return receiveProjection(t, updates)
	}
	first := receiveProjection(t, updates)
	if len(first.Devices) != 1 || first.directoryNotice() != "" {
		t.Fatal("missing initial registration")
	}
	stale := refresh("one", true)
	if !stale.DeviceError || len(stale.Devices) != 1 || stale.directoryNotice() == "" {
		t.Fatal("same reader lost the previous directory or failure notice")
	}
	for _, reader := range []string{"two", ""} {
		p := refresh(reader, false)
		if p.directoryLocked != (reader == "") || p.directoryNotice() == "" || len(p.Devices)+len(p.Peers) != 0 || p.LocalDevice.ID != "" || p.ScreenName != "" {
			t.Fatal("directory crossed identity boundary")
		}
	}
	failed := refresh("two", true)
	if failed.directoryLocked || !failed.DeviceError || len(failed.Devices) != 0 {
		t.Fatal("directory reused after unlock")
	}
	recovered := refresh("two", false)
	if len(recovered.Devices) != 1 || recovered.directoryNotice() != "" || recovered.identity != "two" {
		t.Fatal("fresh directory did not recover")
	}
}

func TestInventoryFreshnessTransition(t *testing.T) {
	p := ServiceProjection{LocalInventory: domain.WorkerInventory{Observed: 1000}, Devices: []domain.ClusterDevice{
		{Fingerprint: "missing"},
		{Fingerprint: "known", Inventory: &domain.WorkerInventory{Observed: 1010, LastContact: 1030}},
	}}
	check := func(from, to int64, want bool) {
		t.Helper()
		got := p.changedSince(p, time.Unix(from, 0), time.Unix(to, 0))
		if got != want {
			t.Fatal("unexpected redraw", from, to, got)
		}
	}
	check(1029, 1030, true)
	check(1030, 1120, false)
	check(1120, 1121, true)
	check(1121, 1130, false)
	check(1130, 1131, true)
	check(1131, 1150, false)
	check(1150, 1151, true)
	check(1151, 1200, false)
	check(1200, 1110, true)
}

type withdrawnDirectory struct {
	*directorySource
	worker domain.ClusterDevice
}

func (s *withdrawnDirectory) WorkerDirectory(context.Context) ([]domain.ClusterDevice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return []domain.ClusterDevice{s.worker}, nil
}

func (s *withdrawnDirectory) GUIPeers(ctx context.Context) ([]domain.PoolDevice, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.fail {
		return nil, domain.ErrUnavailable
	}
	return s.directorySource.GUIPeers(ctx)
}

func TestDeniedDirectoryProjection(t *testing.T) {
	d := domain.ClusterDevice{AccessDenied: true, Fingerprint: "fixture", Host: "saved", Cluster: "cluster", Paused: true, ParticipationPending: true, Admin: true, Usage: &domain.DeviceUsage{Prompts: 11}, Inventory: &domain.WorkerInventory{Observed: 1}, Inference: &domain.InferenceStatus{Installer: true}, Roster: []domain.PoolDevice{{ID: "peer"}}, PoolNames: []string{"cached"}, ReplicaRevision: 9}
	source := &withdrawnDirectory{&directorySource{projectionSource: &projectionSource{changed: make(chan struct{}, 1)}, reader: "one", next: "one"}, d}
	source.worker.AccessDenied = false
	updates := WatchServices(t.Context(), source)
	initial := receiveProjection(t, updates)
	if len(initial.Devices) != 1 || !initial.Devices[0].Admin || len(initial.Peers) != 1 {
		t.Fatal("missing initial authorized directory")
	}
	source.mu.Lock()
	source.worker.AccessDenied = true
	source.fail = true
	source.mu.Unlock()
	source.changed <- struct{}{}
	p := receiveProjection(t, updates)
	if p.directoryNotice() == "" || len(p.Peers) != 1 || p.Peers[0].ID != "peer" {
		t.Fatal("peer failure lost the retry notice or the previous peer")
	}
	if len(p.Devices) != 1 {
		t.Fatal("registration lost after denial")
	}
	row := p.Devices[0]
	if row.Admin || row.Inventory != nil || row.Inference != nil || row.Usage != nil || len(row.PoolNames)+len(row.Roster) != 0 || row.ReplicaRevision != 0 {
		t.Fatal("explicit denial retained cached worker details")
	}
	if !row.Paused || !row.ParticipationPending || !row.AccessDenied || row.Fingerprint != d.Fingerprint || row.Cluster != d.Cluster || row.Host != d.Host {
		t.Fatal("missing saved identity or participation state")
	}
}
