// Reconcile desktop transit listeners against durable permission and current
// profile identity. A revoked listener cancels its active authenticated streams.
package app

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"net"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
)

type transitListener struct {
	grant  string
	cancel context.CancelFunc
	done   chan struct{}
}

type transitSupervisor struct {
	node   *Runtime
	live   map[string]transitListener
	listen func(context.Context, string, string) (net.Listener, error)
	port   string
}

func (node *Runtime) superviseTransit(ctx context.Context, note func(string)) {
	s := transitSupervisor{node: node, live: map[string]transitListener{}, listen: discovery.ListenProfile, port: "44572"}
	defer s.stop()
	note("checking_transit_grants")
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for ctx.Err() == nil {
		grants, err := node.database.ListenerGrants(ctx, true)
		if err != nil || node.Keys.State() != "unlocked" {
			s.stop()
			note("transit_grant_error")
		} else if len(grants) == 0 {
			s.stop()
			note("transit_disabled")
		} else {
			poll, cancel := context.WithTimeout(ctx, 4*time.Second)
			profiles, e := discovery.ActiveProfiles(poll)
			cancel()
			if e != nil {
				s.stop()
				note("transit_unavailable")
			} else {
				// Re-read after OS discovery so a change during the probe cannot
				// open a listener using an older permission snapshot.
				grants, err = node.database.ListenerGrants(ctx, true)
				if err != nil {
					s.stop()
					note("transit_grant_error")
				} else {
					note(s.reconcile(ctx, grants, profiles))
				}
			}
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			return
		}
	}
}

func (s *transitSupervisor) stop() {
	for _, l := range s.live {
		l.cancel()
	}
	for key, l := range s.live {
		<-l.done
		delete(s.live, key)
	}
}

func (s *transitSupervisor) reconcile(ctx context.Context, grants map[string]string, active map[string]bool) string {
	for key, l := range s.live {
		if grants[key] != l.grant || !active[key] {
			l.cancel()
			<-l.done
			delete(s.live, key)
			continue
		}
		select {
		case <-l.done:
			l.cancel()
			delete(s.live, key)
		default:
		}
	}
	failed := false
	for key := range grants {
		_, running := s.live[key]
		if grants[key] == "" || !active[key] || running || ctx.Err() != nil {
			continue
		}
		listener, err := s.listen(ctx, key, s.port)
		if err != nil {
			failed = true
			continue
		}
		session, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		s.live[key] = transitListener{grant: grants[key], cancel: cancel, done: done}
		go func() {
			defer close(done)
			defer cancel()
			defer func() {
				_ = listener.Close()
			}()
			s.node.acceptMesh(session, listener)
		}()
	}
	switch {
	case len(grants) == 0:
		return "transit_disabled"
	case len(s.live) == len(grants):
		return "transit_listening"
	case len(s.live) > 0:
		return "transit_partial"
	case failed:
		return "transit_bind_failed"
	default:
		return "transit_unavailable"
	}
}

func (n *Runtime) desktopNetworks(ctx context.Context, edit *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	active, err := discovery.ActiveProfiles(ctx)
	if err != nil {
		return domain.NetworkInterfaces{}, err
	}
	state, err := n.database.InterfaceSelection(ctx, active, edit)
	if edit != nil && err == nil {
		n.checkDiagnostics(ctx)
	}
	return state, err
}
