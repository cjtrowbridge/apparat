// Defines local service intent and safe immutable query values.
// Validation is deterministic and independent of persistence and transports.
package domain

import "errors"

var ErrNotFound = errors.New("service not found")
var ErrConflict = errors.New("service revision changed")
var ErrUnavailable = errors.New("node not ready")

// Only these two worker review failures are suitable for the attached UI.
var ErrWorkerDeclined = errors.New("worker kept disconnected")
var ErrWorkerReviewChanged = errors.New("worker details or access changed. Check the worker again")

type Service struct {
	ID           string       `json:"id"`
	Name         string       `json:"name"`
	Driver       string       `json:"driver"`
	Enabled      bool         `json:"enabled"`
	Fail         bool         `json:"-"`
	Revision     int64        `json:"revision"`
	Health       string       `json:"health"`
	ObservedAt   int64        `json:"observed_at_ms"`
	Error        string       `json:"error,omitempty"`
	Capabilities []Capability `json:"capabilities"`
}
type Capability struct {
	ID        string `json:"id"`
	ServiceID string `json:"service_id"`
	Workload  string `json:"workload_class"`
}
type Observation struct {
	ServiceID    string
	Revision     int64
	At           int64
	Healthy      bool
	Error        string
	Capabilities []Capability
}
type NodeHealth struct {
	Version string `json:"version"`
	State   string `json:"state"`
	Ready   bool   `json:"ready"`
}
type NetworkInterfaces struct {
	Revision                     string
	Available, Selected, Transit []string
}

type Device struct {
	OS             string `json:"os"`
	Architecture   string `json:"architecture"`
	IdentityStatus string `json:"identity_status"`
}

func ValidateService(service Service) error {
	if !ValidID(service.ID) {
		return errors.New("invalid service ID")
	}
	if len(service.Name) == 0 || len(service.Name) > 80 {
		return errors.New("service name must contain 1 to 80 bytes")
	}
	if service.Driver != "mock-text" && service.Driver != "mock-image" {
		return errors.New("unsupported driver")
	}
	if service.Revision < 1 {
		return errors.New("invalid service revision")
	}
	return nil
}

// RestrictHardware removes hidden entries from a private map before publication.
// The reporting worker and the reader are known independently of the optional
// device directory. Other GUI reports require a visible directory entry.
func RestrictHardware(reports map[string]HardwareCapacity, worker, reader string, devices []PoolDevice) {
	if len(reports) == 0 {
		return
	}
	visible := map[string]bool{worker: true, reader: true}
	for _, d := range devices {
		visible[d.ID] = true
	}
	for id := range reports {
		if !visible[id] {
			delete(reports, id)
		}
	}
}

// RosterInventory contains indirect observations of other workers.
type RosterInventory struct {
	Hardware map[string]HardwareCapacity
	Usage    map[string]DeviceUsage
}

// ClusterDevice is the last authenticated worker record saved by this user.
type ClusterDevice struct {
	LoginMicros          int64                       `json:"-"`
	LoginRelays          int                         `json:"-"`
	AccessDenied         bool                        `json:"-"`
	Incompatible         bool                        `json:"-"`
	Alternate            string                      `json:"-"`
	Path                 string                      `json:"-"`
	Joining              bool                        `json:",omitempty"`
	ParticipationPending bool                        `json:",omitempty"`
	Paused               bool                        `json:",omitempty"`
	RosterUsage          map[string]DeviceUsage      `json:"-"`
	Usage                *DeviceUsage                `json:"-"`
	RosterHardware       map[string]HardwareCapacity `json:"-"`
	Hardware             map[string]HardwareCapacity `json:"-"`
	Inference            *InferenceStatus            `json:"-"`
	Inventory            *WorkerInventory            `json:"-"`
	Fingerprint          string
	Host                 string
	Address              string
	Cluster              string
	PoolNames            []string      `json:"-"`
	Roster               []PoolDevice  `json:"-"`
	ReplicaRevision      uint64        `json:"-"`
	PolicyRevision       uint64        `json:"-"`
	Admin                bool          `json:"-"`
	PoolCount            int           `json:"-"`
	SystemThinking       ThinkingLevel `json:"-"`
	ThinkingRevision     uint64        `json:"-"`
	PollSeconds          int           `json:"-"`
}

// DeniedRegistration retains only the local identifiers needed for a fresh
// sign-in and the user's pending participation choice. Drop all worker data.
func (d ClusterDevice) DeniedRegistration() ClusterDevice {
	return ClusterDevice{
		AccessDenied: true, Fingerprint: d.Fingerprint, Host: d.Host, Address: d.Address,
		Alternate: d.Alternate, Cluster: d.Cluster, Paused: d.Paused, Joining: d.Joining,
		ParticipationPending: d.ParticipationPending,
	}
}

// ActiveWorkers builds the network contact list without mutating the saved directory.
func ActiveWorkers(workers []ClusterDevice) []ClusterDevice {
	var active []ClusterDevice
	for _, w := range workers {
		if !w.Paused {
			active = append(active, w)
		}
	}
	return active
}
