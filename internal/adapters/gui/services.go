// Loads immutable service projections outside the render/update goroutine.
// One worker coalesces committed change hints and owns each cancellable query.
package gui

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"reflect"
	"slices"
	"time"
)

type ServiceQueries interface {
	List(context.Context) ([]domain.Service, error)
	Changed() <-chan struct{}
}
type desktopSource interface {
	LocalStatus(context.Context) (domain.DesktopStatus, error)
}

type ServiceProjection struct {
	Desktop              string
	identity             string
	LocalInventory       domain.WorkerInventory
	Devices              []domain.ClusterDevice
	Peers                []domain.PoolDevice
	LocalDevice          domain.PoolDevice
	ScreenName           string
	ProjectHostname      string
	DeviceError          bool
	directoryLocked      bool
	directoryUnavailable bool
	Services             []domain.Service
	State                string
}

func WatchServices(ctx context.Context, queries ServiceQueries) <-chan ServiceProjection {
	results := make(chan ServiceProjection, 1)
	go func() {
		defer close(results)
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		var previous ServiceProjection
		var presented time.Time
		changed := queries.Changed()
		for {
			queryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			var desktop string
			source, attached := queries.(desktopSource)
			if attached {
				desktop = "Disconnected. Retrying automatically."
				status, readErr := source.LocalStatus(queryCtx)
				if readErr == nil {
					desktop = desktopSummary(status)
				}
			}
			list, err := queries.List(queryCtx)
			owner, scoped := queries.(interface{ DirectoryOwner() string })
			var reader string
			if scoped {
				reader = owner.DirectoryOwner()
			}
			var devices []domain.ClusterDevice
			var deviceErr error
			q, ok := queries.(interface {
				WorkerDirectory(context.Context) ([]domain.ClusterDevice, error)
			})
			if ok {
				devices, deviceErr = q.WorkerDirectory(queryCtx)
				// Keep snapshots immutable when an older source still includes cached details.
				copied := false
				for i, d := range devices {
					if !d.AccessDenied {
						continue
					}
					if !copied {
						devices = slices.Clone(devices)
						copied = true
					}
					devices[i] = d.DeniedRegistration()
				}
			}
			var peers []domain.PoolDevice
			var peerErr error
			pq, hasPeers := queries.(interface {
				GUIPeers(context.Context) ([]domain.PoolDevice, error)
			})
			if hasPeers {
				peers, peerErr = pq.GUIPeers(queryCtx)
			}
			cancel()
			if ctx.Err() != nil {
				return
			}
			state := "ready"
			if err != nil {
				state = "query-error"
				list = previous.Services
			} else if len(list) == 0 {
				state = "empty"
			}
			// Retain no timestamp-only redraw dependency; shared queries own freshness.
			list = append([]domain.Service{}, list...)
			for index := range list {
				list[index].ObservedAt = 0
			}

			projection := ServiceProjection{directoryUnavailable: attached && !ok, Desktop: desktop, Devices: devices, Peers: peers, DeviceError: deviceErr != nil || peerErr != nil, Services: list, State: state}
			inv, hasInventory := queries.(interface{ LocalInventory() domain.WorkerInventory })
			if hasInventory {
				projection.LocalInventory = inv.LocalInventory()
			}
			names, hasName := queries.(interface{ ProjectHostname() string })
			if hasName {
				projection.ProjectHostname = names.ProjectHostname()
			}
			local, hasLocal := queries.(interface{ LocalClusterDevice() domain.PoolDevice })
			if hasLocal {
				projection.LocalDevice = local.LocalClusterDevice()
			}
			profile, hasProfile := queries.(interface{ ScreenName() string })
			if hasProfile {
				projection.ScreenName = profile.ScreenName()
			}
			if scoped {
				projection.identity = owner.DirectoryOwner()
				projection.directoryLocked = projection.identity == ""
				if projection.directoryLocked || reader != projection.identity {
					projection.Devices = nil
					projection.Peers = nil
					projection.LocalDevice = domain.PoolDevice{}
					projection.ScreenName = ""
					projection.DeviceError = !projection.directoryLocked
				} else if projection.identity == previous.identity && projection.LocalDevice.ID != "" && projection.LocalDevice.ID == previous.LocalDevice.ID {
					if deviceErr != nil {
						projection.Devices = previous.Devices
					}
					if peerErr != nil {
						projection.Peers = previous.Peers
					}
				}
			}
			now := time.Now()
			if projection.changedSince(previous, presented, now) {
				select {
				case <-results:
				default:
				}
				select {
				case results <- projection:
				case <-ctx.Done():
					return
				}
				previous = projection
				presented = now
			}
			select {
			case <-ctx.Done():
				return
			case <-changed:
			case <-ticker.C:
			}
		}
	}()
	return results
}

func recentWorkerContact(v *domain.WorkerInventory, now time.Time) bool {
	age := now.Unix() - v.LastContact
	return v.LastContact > 0 && age >= 0 && age <= 120
}

// Unchanged data can still cross a freshness boundary. Check on the
// existing watch cadence without making elapsed seconds a redraw trigger.
func (p ServiceProjection) changedSince(previous ServiceProjection, then, now time.Time) bool {
	if !reflect.DeepEqual(p, previous) || p.LocalInventory.Fresh(then) != p.LocalInventory.Fresh(now) {
		return true
	}
	for _, d := range p.Devices {
		v := d.Inventory
		if v != nil && (recentWorkerContact(v, then) != recentWorkerContact(v, now) || v.Fresh(then) != v.Fresh(now)) {
			return true
		}
	}
	return false
}

func desktopSummary(s domain.DesktopStatus) string {
	state := map[string]string{
		"transit_listening":          "Listening on approved networks",
		"transit_partial":            "Some approved networks are unavailable",
		"transit_disabled":           "No network is selected for transit",
		"transit_unavailable":        "No approved network is available",
		"transit_bind_failed":        "Cannot bind an approved network",
		"transit_grant_error":        "Cannot read network permissions",
		"initializing":               "Starting",
		"waiting_for_os_key":         "Waiting for the operating system to unlock the device key",
		"setup_required":             "Identity setup required",
		"device_ready":               "Device key available",
		"user_unlock_required":       "Device passphrase required",
		"identity_recovery":          "Device identity needs recovery",
		"checking_transit_grants":    "Checking network permissions",
		"transit_supervisor_stopped": "Network service stopped. Retrying",
	}[s.Transit]
	if state == "" {
		state = "Network status unknown"
	}
	person := "Personal identity locked"
	if s.PersonalUnlocked {
		person = "Personal identity unlocked"
	}
	return "Connected to apparatd " + s.Version + " · " + state + " · " + person
}

func (p ServiceProjection) directoryNotice() string {
	if p.directoryUnavailable {
		return "Open a personal display to see saved devices."
	}
	if p.directoryLocked {
		return "Unlock your personal identity to see saved devices."
	}
	if p.DeviceError {
		if len(p.Devices) > 0 || len(p.Peers) > 0 {
			return "Device refresh incomplete. Some details may be out of date. Try Refresh."
		}
		return "Could not load saved devices. Try Refresh."
	}
	return ""
}
