// Request a receiver-bound transfer through the administrator’s Cluster inbox.
// The Linux sender is reachable solely through its existing network-specific transit grant.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"net"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func (n *Runtime) PairDialog(ctx context.Context, network, host string, dialog identity.Dialog) {
	if n.Personal == nil || !n.claimMu.TryLock() {
		return
	}
	defer n.claimMu.Unlock()
	err := n.personalPair(ctx, network, host, dialog)
	if err != nil {
		nativeQuestion(dialog, "notice", "Pair personal devices", err.Error())
	}
}

func (n *Runtime) personalPair(ctx context.Context, network, host string, dialog identity.Dialog) error {
	if len(n.Keys.Public()) == 0 {
		n.Keys.Setup(dialog)
		if len(n.Keys.Public()) == 0 {
			return nil
		}
	}
	if !n.Keys.SetupHostname(dialog) {
		return nil
	}

	if host == "" {
		if !n.config.DesktopService || n.Personal.Fingerprint() == "" {
			return errors.New("unlock your personal identity before pairing another device")
		}
		out, err := discovery.Command(ctx, "list", n.config.DatabasePath).Output()
		var rules struct{ Enabled []string }
		if err != nil || json.Unmarshal(out, &rules) != nil {
			return errors.New("could not read enabled network grants")
		}
		var rule string
		for _, item := range rules.Enabled {
			if strings.HasPrefix(item, network+"/") {
				if rule != "" {
					return errors.New("select one network for this interface")
				}
				rule = item
			}
		}
		if rule == "" {
			return errors.New("select this network in Settings first")
		}
		grants, err := n.database.TransitGrants(ctx)
		if err != nil || !grants[rule] {
			return errors.New("enable transit on this network in Settings first")
		}
		advertise, stop := context.WithTimeout(ctx, requestLifetime)
		defer stop()
		cmd := discovery.Command(advertise, "serve", n.config.DatabasePath, rule)
		hostName, _ := n.Keys.Hostname()
		cmd.Env = append(cmd.Environ(), "APPARAT_DISCOVERY_NAME="+hostName)
		err = cmd.Run()
		if advertise.Err() == nil && err != nil {
			return errors.New("could not advertise on the selected network")
		}
		return nil
	}
	localCtx := ctx
	address, err := n.resolvePeer(ctx, network, host)
	if err != nil {
		return err
	}
	address = stableAddress(address, "44572")
	peer, err := n.inspectSender(ctx, address)
	if err != nil {
		return err
	}
	const proceed = "Request my identity"
	message := "Compare the sender key with Cluster on " + peer.Host + ".\n" + peer.ID + "\nYour device key for the owner to verify\n" + n.DeviceFingerprint()
	answer, ok := nativeQuestion(dialog, "choose", "Verify identity sender", message, "Cancel", proceed)
	if !ok || answer != proceed {
		return nil
	}
	conn, err := (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "tcp", address)
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()
	reply, err := requestDevice(ctx, conn, n.Keys, peer.ID, "identity")
	if err != nil {
		return err
	}
	raw := reply.Identity
	defer clear(raw)
	password, ok := nativeQuestion(dialog, "password", "Unlock paired identity", "Enter your personal identity recovery password on this device.")
	if !ok {
		return nil
	}
	devices, err := n.Personal.AcceptPair(raw, []byte(password), n.Keys.Public())
	if err != nil {
		return err
	}
	profile, binding, err := n.Personal.Credentials(n.Keys.Public())
	if err != nil {
		return err
	}
	n.mu.Lock()
	if n.database == nil {
		n.mu.Unlock()
		return errors.New("local database unavailable")
	}
	defer n.RequestSync()
	err = n.database.RememberPairedDevice(localCtx, profile, binding, devices)
	if err == nil && n.serviceManager != nil {
		n.serviceManager.notify()
	}
	n.mu.Unlock()
	if err == nil {
		err = n.rememberGUIPeer(localCtx, peer)
	}
	if err == nil {
		n.Personal.OfferPairedUnlock(dialog, password, n.Keys)
	}
	return err
}

func (n *Runtime) rememberGUIPeer(ctx context.Context, d domain.PoolDevice) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.database == nil {
		return domain.ErrUnavailable
	}
	return n.database.RememberGUIPeer(ctx, n.Personal.Fingerprint(), d)
}
func (n *Runtime) GUIPeers(ctx context.Context) ([]domain.PoolDevice, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.database == nil {
		return nil, domain.ErrUnavailable
	}
	if n.Personal == nil {
		return nil, nil
	}
	return n.database.GUIPeers(ctx, n.Personal.Fingerprint())
}

func (n *Runtime) DeviceFingerprint() string {
	return identity.Fingerprint(n.Keys.Public())
}

// Discovery provides only an address. Pin the device selected by the user
// again on the second connection, before submitting any request.
func (n *Runtime) inspectSender(ctx context.Context, address string) (domain.PoolDevice, error) {
	call, cancel := context.WithTimeout(ctx, 6*time.Second)
	defer cancel()
	conn, err := (&net.Dialer{}).DialContext(call, "tcp", address)
	if err != nil {
		return domain.PoolDevice{}, errRequest
	}
	defer func() {
		_ = conn.Close()
	}()
	wire, err := httpapi.MeshTLS(conn, n.Keys, false, true)
	if err != nil || wire.HandshakeContext(call) != nil || wire.ConnectionState().NegotiatedProtocol != httpapi.RelayJoin {
		return domain.PoolDevice{}, errRequest
	}
	peer := httpapi.PairedPeer(wire)
	if !domain.ValidDeviceName(peer.Host) || peer.ID == n.DeviceFingerprint() {
		return domain.PoolDevice{}, errRequest
	}
	return peer, nil
}
