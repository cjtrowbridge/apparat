// Exercise versioned private directory replies across the JSON boundary.
// No fixture contacts a worker or uses a real personal identity.
package localclient

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type directoryFixture struct {
	modelSessionFixture
	workers []domain.ClusterDevice
}

func (f *directoryFixture) WorkerDirectory(context.Context) ([]domain.ClusterDevice, error) {
	if f.workers != nil {
		return f.workers, nil
	}
	return []domain.ClusterDevice{{AccessDenied: true, Admin: true, Inventory: &domain.WorkerInventory{Observed: 1}, LoginMicros: 1, LoginRelays: 1}, {Incompatible: true, Path: "Apparat mesh", LoginMicros: 12500, LoginRelays: 2}}, nil
}

func (*directoryFixture) GUIPeers(context.Context) ([]domain.PoolDevice, error) {
	return nil, nil
}

func (*directoryFixture) LocalClusterDevice() domain.PoolDevice {
	return domain.PoolDevice{}
}

func (*directoryFixture) LocalInventory() domain.WorkerInventory {
	return domain.WorkerInventory{}
}

func (*directoryFixture) ScreenName() string {
	return ""
}

func (*directoryFixture) ProjectHostname() string {
	return ""
}

func TestDirectoryStatusNegotiation(t *testing.T) {
	server := Server{service: &directoryFixture{}}
	negotiated := server.handlePersonal(t.Context(), nil, personalRequest{Action: "directory", Variant: directoryStatus, Name: directoryLogin})
	wire, err := json.Marshal(negotiated.Directory)
	if err != nil || negotiated.Failed {
		t.Fatal("login sample unavailable")
	}
	var received directoryView
	err = json.Unmarshal(wire, &received)
	rows := received.devices()
	if err != nil || len(rows) != 2 || rows[0].LoginMicros != 0 || rows[0].LoginRelays != 0 || rows[1].LoginMicros != 12500 || rows[1].LoginRelays != 2 {
		t.Fatal("incorrect login sample")
	}
	if rows[0].Admin || rows[0].Inventory != nil || received.Workers[0].Admin || received.Workers[0].Inventory != nil {
		t.Fatal("denial retained worker report")
	}
	received.Workers[0].Admin = true
	received.Workers[0].Inventory = &domain.WorkerInventory{Observed: 1}
	stale := received.devices()[0]
	if stale.Admin || stale.Inventory != nil {
		t.Fatal("older display data bypassed denial")
	}
	public, err := json.Marshal(rows)
	if err != nil || bytes.Contains(public, []byte("Login")) {
		t.Fatal("local login sample entered public worker JSON")
	}
	for _, variant := range []string{"", "other", directoryStatus} {
		reply := server.handlePersonal(t.Context(), nil, personalRequest{Action: "directory", Variant: variant})
		data, err := json.Marshal(reply.Directory)
		if err != nil || reply.Failed {
			t.Fatal("directory unavailable", err)
		}
		if bytes.Contains(data, []byte("Login")) {
			t.Fatal("old display received login metrics")
		}
		want := variant == directoryStatus
		if bytes.Contains(data, []byte("AccessDenied")) != want || bytes.Contains(data, []byte("Incompatible")) != want {
			t.Fatal("wrong response shape", variant)
		}
		var v directoryView
		err = json.Unmarshal(data, &v)
		rows := v.devices()
		if err != nil || len(rows) != 2 || rows[0].AccessDenied != want || rows[1].Incompatible != want || rows[1].Path != "Apparat mesh" {
			t.Fatal("directory lost status or route", variant, err)
		}
	}
}

func TestDirectoryInventoryContact(t *testing.T) {
	live := domain.WorkerInventory{Observed: 123, LastContact: 150}
	cached := live
	cached.Retrying = true
	server := Server{service: &directoryFixture{workers: []domain.ClusterDevice{
		{Inventory: &live}, {Inventory: &cached}, {AccessDenied: true, Inventory: &live}, {},
	}}}
	for _, source := range []string{"", "unknown", directoryContact} {
		query := personalRequest{Action: "directory", Variant: directoryStatus, Name: directoryLogin, Source: source}
		reply := server.handlePersonal(t.Context(), nil, query)
		data, err := json.Marshal(reply.Directory)
		if err != nil || reply.Failed {
			t.Fatal("directory unavailable", err)
		}
		var decoded directoryView
		err = json.Unmarshal(data, &decoded)
		rows := decoded.devices()
		if err != nil || len(rows) != 4 || rows[0].Inventory == nil || rows[1].Inventory == nil {
			t.Fatal("lost reports", err)
		}
		if decoded.Workers[2].Contact != nil || rows[2].Inventory != nil || decoded.Workers[3].Contact != nil || rows[3].Inventory != nil {
			t.Fatal("contact without a visible report")
		}
		if source != directoryContact {
			if bytes.Contains(data, []byte("Contact")) || !rows[0].Inventory.Retrying || rows[0].Inventory.LastContact != 0 {
				t.Fatal("legacy reply exposed or implied current contact")
			}
			continue
		}
		for i, want := range []domain.WorkerInventory{live, cached} {
			v := rows[i].Inventory
			if v.Observed != want.Observed || v.LastContact != want.LastContact || v.Retrying != want.Retrying {
				t.Fatal("observation and contact conflated", i)
			}
			public, err := json.Marshal(v)
			if err != nil || bytes.Contains(public, []byte("LastContact")) || bytes.Contains(public, []byte("Retrying")) {
				t.Fatal("private observation entered public inventory")
			}
		}
	}
}

func TestDirectoryHardwareScope(t *testing.T) {
	v := directoryView{Local: domain.PoolDevice{ID: "self"}, Workers: []workerView{{
		Device: domain.ClusterDevice{Fingerprint: "worker"}, ReplicaRevision: 4,
		Roster: []domain.PoolDevice{{ID: "peer"}},
		Hardware: map[string]domain.HardwareCapacity{
			"worker": {Threads: 8}, "self": {Threads: 2}, "peer": {Threads: 4}, "removed": {Threads: 16},
		},
	}}}
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var received directoryView
	err = json.Unmarshal(data, &received)
	if err != nil {
		t.Fatal(err)
	}
	received.scopeHardware()
	h := received.devices()[0].Hardware
	if len(h) != 3 || h["worker"].Threads != 8 || h["self"].Threads != 2 || h["peer"].Threads != 4 {
		t.Fatal("display retained the wrong hardware reports")
	}
	received.Workers[0].AccessDenied = true
	received.scopeHardware()
	if received.Workers[0].Hardware != nil {
		t.Fatal("denied display cached capacity")
	}
}

type partialPeers struct {
	directoryFixture
}

func (*partialPeers) GUIPeers(context.Context) ([]domain.PoolDevice, error) {
	return []domain.PoolDevice{{ID: "partial"}}, domain.ErrUnavailable
}

func TestDirectoryDenialDuringPeerFailure(t *testing.T) {
	server := Server{service: &partialPeers{}}
	q := personalRequest{Action: "directory", Variant: directoryStatus, ID: "peer-status-v1"}
	r := server.handlePersonal(t.Context(), nil, q)
	if r.Failed || r.Directory == nil {
		t.Fatal("peer failure suppressed a worker denial")
	}
	rows := r.Directory.devices()
	if len(rows) != 2 || !rows[0].AccessDenied || rows[0].Admin || rows[0].Inventory != nil {
		t.Fatal("lost denial or retained worker data")
	}
	p := &Personal{session: t.Context()}
	read := func(reply personalResult) ([]domain.PoolDevice, error) {
		wire, err := json.Marshal(reply.Directory)
		if err != nil || reply.Failed || bytes.Contains(wire, []byte("partial")) {
			t.Fatal("published incomplete peers or lost directory")
		}
		var v directoryView
		if json.Unmarshal(wire, &v) != nil {
			t.Fatal("invalid directory")
		}
		p.view.Store(&v)
		return p.GUIPeers(t.Context())
	}
	peers, err := read(r)
	if err != ErrUnavailable || peers != nil {
		t.Fatal("did not signal a retry")
	}
	legacy := q
	legacy.ID = ""
	old := server.handlePersonal(t.Context(), nil, legacy)
	wire, err := json.Marshal(old.Directory)
	if err != nil || old.Failed || old.Directory == nil || !old.Directory.devices()[0].AccessDenied || bytes.Contains(wire, []byte("PeersUnavailable")) {
		t.Fatal("legacy reply lost denial or added unsupported fields")
	}
	server.service = &directoryFixture{}
	peers, err = read(server.handlePersonal(t.Context(), nil, q))
	if err != nil || len(peers) != 0 {
		t.Fatal("successful empty peer read did not clear the failure")
	}
}
