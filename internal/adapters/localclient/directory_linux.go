// Preserve local-only worker details that the public JSON API omits.
// Replace an entire immutable directory after a successful authorized read.
package localclient

import (
	"context"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

type directoryService interface {
	WorkerDirectory(context.Context) ([]domain.ClusterDevice, error)
	GUIPeers(context.Context) ([]domain.PoolDevice, error)
	LocalClusterDevice() domain.PoolDevice
	LocalInventory() domain.WorkerInventory
	ScreenName() string
	ProjectHostname() string
}

const directoryStatus = "worker-status-v1"
const directoryLogin = "login-metrics-v1"

const directoryContact = "inventory-contact-v1"
const directoryPeers = "peer-status-v1"

// Contact belongs to the observing console, never to a worker's public report.
type inventoryContact struct {
	LastContact int64
	Retrying    bool
}

type workerView struct {
	Contact                                           *inventoryContact `json:",omitempty"`
	LoginMicros                                       int64             `json:",omitempty"`
	LoginRelays                                       int               `json:",omitempty"`
	AccessDenied                                      bool              `json:",omitempty"`
	Incompatible                                      bool              `json:",omitempty"`
	Device                                            domain.ClusterDevice
	Alternate, Path                                   string
	RosterUsage                                       map[string]domain.DeviceUsage
	Usage                                             *domain.DeviceUsage
	RosterHardware                                    map[string]domain.HardwareCapacity
	Hardware                                          map[string]domain.HardwareCapacity
	Inference                                         *domain.InferenceStatus
	Inventory                                         *domain.WorkerInventory
	PoolNames                                         []string
	Roster                                            []domain.PoolDevice
	ReplicaRevision, PolicyRevision, ThinkingRevision uint64
	Admin                                             bool
	PoolCount, PollSeconds                            int
	SystemThinking                                    domain.ThinkingLevel
}

type directoryView struct {
	PeersUnavailable bool `json:",omitempty"`
	Local            domain.PoolDevice
	Inventory        domain.WorkerInventory
	Name, Host       string
	Workers          []workerView
	Peers            []domain.PoolDevice
}

func loadDirectory(ctx context.Context, n directoryService, q personalRequest) (*directoryView, error) {
	workers, err := n.WorkerDirectory(ctx)
	if err != nil {
		return nil, err
	}
	peers, err := n.GUIPeers(ctx)
	if err != nil {
		// Never discard an observed worker denial or publish a partial peer list.
		peers = nil
	}
	v := &directoryView{Local: n.LocalClusterDevice(), Inventory: n.LocalInventory(), Name: n.ScreenName(), Host: n.ProjectHostname(), Peers: peers}
	v.PeersUnavailable = err != nil && q.ID == directoryPeers
	for _, w := range workers {
		if w.AccessDenied {
			w = w.DeniedRegistration()
		}
		v.Workers = append(v.Workers, workerView{Device: w, Alternate: w.Alternate, Path: w.Path, RosterUsage: w.RosterUsage, Usage: w.Usage, RosterHardware: w.RosterHardware, Hardware: w.Hardware, Inference: w.Inference, Inventory: w.Inventory, PoolNames: w.PoolNames, Roster: w.Roster, ReplicaRevision: w.ReplicaRevision, PolicyRevision: w.PolicyRevision, ThinkingRevision: w.ThinkingRevision, Admin: w.Admin, PoolCount: w.PoolCount, PollSeconds: w.PollSeconds, SystemThinking: w.SystemThinking})
		if q.Variant == directoryStatus {
			view := &v.Workers[len(v.Workers)-1]
			view.AccessDenied, view.Incompatible = w.AccessDenied, w.Incompatible
			if q.Source == directoryContact && w.Inventory != nil && !w.AccessDenied {
				view.Contact = &inventoryContact{LastContact: w.Inventory.LastContact, Retrying: w.Inventory.Retrying}
			}
			if q.Name == directoryLogin && !w.AccessDenied && !w.Paused {
				view.LoginMicros, view.LoginRelays = w.LoginMicros, w.LoginRelays
			}
		}
	}
	return v, nil
}

func (p *Personal) DirectoryOwner() string {
	if p.session.Err() != nil {
		return ""
	}
	return p.grant.User
}

func (p *Personal) WorkerDirectory(ctx context.Context) ([]domain.ClusterDevice, error) {
	r, err := p.call(ctx, personalRequest{Action: "directory", Variant: directoryStatus, Name: directoryLogin, Source: directoryContact, ID: directoryPeers})
	if err != nil || r.Directory == nil {
		return nil, ErrUnavailable
	}
	r.Directory.scopeHardware()
	p.view.Store(r.Directory)
	return r.Directory.devices(), nil
}

// Older daemons can return hardware from a previous role alongside a newer
// roster. Filter the decoded response before sharing it with the display.
func (v *directoryView) scopeHardware() {
	for i := range v.Workers {
		w := &v.Workers[i]
		if w.AccessDenied {
			w.Hardware = nil
		} else if w.ReplicaRevision != 0 {
			domain.RestrictHardware(w.Hardware, w.Device.Fingerprint, v.Local.ID, w.Roster)
		}
	}
}

func (v *directoryView) devices() []domain.ClusterDevice {
	var rows []domain.ClusterDevice
	for _, row := range v.Workers {
		w := row.Device
		w.LoginMicros, w.LoginRelays = row.LoginMicros, row.LoginRelays
		w.AccessDenied, w.Incompatible = row.AccessDenied, row.Incompatible
		w.Alternate, w.Path = row.Alternate, row.Path
		w.RosterUsage, w.Usage = row.RosterUsage, row.Usage
		w.RosterHardware, w.Hardware = row.RosterHardware, row.Hardware
		w.Inference = row.Inference
		if row.Inventory != nil {
			inventory := *row.Inventory
			inventory.LastContact, inventory.Retrying = 0, true
			if row.Contact != nil {
				inventory.LastContact, inventory.Retrying = row.Contact.LastContact, row.Contact.Retrying
			}
			w.Inventory = &inventory
		}
		w.PoolNames, w.Roster = row.PoolNames, row.Roster
		w.ReplicaRevision, w.PolicyRevision = row.ReplicaRevision, row.PolicyRevision
		w.ThinkingRevision, w.SystemThinking = row.ThinkingRevision, row.SystemThinking
		w.Admin, w.PoolCount, w.PollSeconds = row.Admin, row.PoolCount, row.PollSeconds
		if w.AccessDenied {
			w = w.DeniedRegistration()
		}
		rows = append(rows, w)
	}
	return rows
}

func (p *Personal) cached() *directoryView {
	v := p.view.Load()
	if v == nil || p.session.Err() != nil {
		return &directoryView{}
	}
	return v
}

func (p *Personal) GUIPeers(ctx context.Context) ([]domain.PoolDevice, error) {
	if p.session.Err() != nil || ctx.Err() != nil {
		return nil, ErrPeer
	}
	v := p.cached()
	if v.PeersUnavailable {
		return nil, ErrUnavailable
	}
	return v.Peers, nil
}

func (p *Personal) LocalClusterDevice() domain.PoolDevice {
	return p.cached().Local
}
func (p *Personal) ScreenName() string {
	return p.cached().Name
}
func (p *Personal) LocalInventory() domain.WorkerInventory {
	return p.cached().Inventory
}
func (p *Personal) ProjectHostname() string {
	return p.cached().Host
}
func (p *Personal) ChatTerminalDevice() string {
	return p.cached().Local.ID
}

func (p *Personal) RequestSync() {
	if !p.syncing.CompareAndSwap(false, true) {
		return
	}
	go func() {
		defer p.syncing.Store(false)
		ctx, cancel := context.WithTimeout(p.session, 3*time.Second)
		defer cancel()
		_, _ = p.call(ctx, personalRequest{Action: "refresh"})
	}()
}

// Decisions are accepted only through the owner-bound personal RPC session.
type deviceInbox interface {
	DeviceRequests(context.Context) ([]domain.DeviceRequest, error)
	DecideDevice(context.Context, string, string) error
}

func (p *Personal) DeviceRequests(ctx context.Context) ([]domain.DeviceRequest, error) {
	r, err := p.call(ctx, personalRequest{Action: "device-requests"})
	return r.Requests, err
}
func (p *Personal) DecideDevice(ctx context.Context, id, decision string) error {
	_, err := p.call(ctx, personalRequest{Action: "device-decision", ID: id, Name: decision})
	return err
}
