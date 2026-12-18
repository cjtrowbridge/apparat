// Resolves an explicit alternate independently of multicast and the saved LAN address.
// Only authentication is retried. Application operations keep their existing receipts.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/cjtrowbridge/apparat/internal/adapters/discovery"
	"net"
	"net/netip"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func endpointAddresses(ctx context.Context, input string) ([]string, error) {
	host, port, err := net.SplitHostPort(input)
	bad := errors.New("enter hostname:port or [IPv6]:port")
	if err != nil || host == "" || len(host) > 253 || strings.ContainsAny(host, "/@?# \t\n") {
		return nil, bad
	}
	number, err := strconv.ParseUint(port, 10, 16)
	if err != nil || number == 0 {
		return nil, bad
	}
	literal, parseErr := netip.ParseAddr(host)
	if parseErr == nil && (literal.IsUnspecified() || literal.IsMulticast()) {
		return nil, bad
	}
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
	if err != nil {
		return nil, &net.OpError{Op: "resolve", Net: "tcp", Err: err}
	}
	var out []string
	for _, ip := range ips {
		if ip.IsUnspecified() || ip.IsMulticast() {
			continue
		}
		out = append(out, netip.AddrPortFrom(ip.Unmap(), uint16(number)).String())
		if len(out) == 4 {
			break
		}
	}
	if len(out) == 0 {
		return nil, bad
	}
	return out, nil
}

func (n *Runtime) openWorkerPaths(ctx context.Context, w domain.ClusterDevice) (*httpapi.WorkerClient, error) {
	paths := []string{w.Address}
	if w.Alternate != "" && w.Alternate != w.Address {
		paths = append(paths, w.Alternate)
		if w.Path == "alternate" {
			paths[0], paths[1] = paths[1], paths[0]
		}
	}
	stable := stableAddress(w.Address, "44571")
	if stable != "" && stable != w.Address && stable != w.Alternate {
		paths = append(paths, stable)
	}
	var last error
	for _, path := range paths {
		call, cancel := context.WithTimeout(ctx, 4*time.Second)
		client, err := n.openEndpoint(call, w, path)
		cancel()
		if err == nil {
			label := "saved address"
			if path == w.Alternate {
				label = "alternate"
			}
			if path == stable && path != w.Address && path != w.Alternate && w.Host != "" && n.database != nil {
				_ = n.database.UpdateWorkerAddress(ctx, w.Fingerprint, client.Access.User, path)
			}
			n.workerPaths.Store(client.Access.User+"/"+w.Fingerprint, label)
			return client, nil
		}
		if ctx.Err() != nil || !domain.ContactInterrupted(err) {
			return nil, err
		}
		last = err
	}
	if n.database != nil && ctx.Err() == nil {
		dial := func(call context.Context, _, _ string) (net.Conn, error) {
			return n.meshDial(call, w.Cluster, w.Fingerprint)
		}
		client, err := httpapi.OpenRoutedWorker(ctx, w.Address, w.Fingerprint, n.Personal, n.Keys, dial, &n.observations)
		if err == nil {
			if client.Access.Cluster != w.Cluster || client.Access.User != n.Personal.Fingerprint() {
				return nil, httpapi.ErrDenied
			}
			n.workerPaths.Store(client.Access.User+"/"+w.Fingerprint, "Apparat mesh")
			return client, nil
		}
		if !errors.Is(err, domain.ErrUnavailable) {
			return nil, err
		}
	}
	return nil, last
}

func (n *Runtime) openEndpoint(ctx context.Context, w domain.ClusterDevice, endpoint string) (*httpapi.WorkerClient, error) {
	addresses, err := endpointAddresses(ctx, endpoint)
	if err != nil {
		return nil, err
	}
	for _, address := range addresses {
		var client *httpapi.WorkerClient
		dialer := net.Dialer{Timeout: 1200 * time.Millisecond}
		client, err = httpapi.OpenRoutedWorker(ctx, address, w.Fingerprint, n.Personal, n.Keys, dialer.DialContext, &n.observations)
		if err == nil {
			if client.Access.Cluster != w.Cluster || client.Access.User != n.Personal.Fingerprint() {
				return nil, httpapi.ErrDenied
			}
			return client, nil
		}
		if !domain.ContactInterrupted(err) {
			return nil, err
		}
	}
	return nil, err
}

func (n *Runtime) endpointPage(ctx context.Context, r domain.ClusterRoute) (domain.ClusterPage, error) {
	var page domain.ClusterPage
	rows, err := n.KnownWorkers(ctx)
	if err != nil {
		return page, err
	}
	for _, w := range rows {
		if w.Fingerprint != r.Worker || w.Cluster != r.Target || !w.Admin {
			continue
		}
		page.Title = "Alternate endpoint"
		page.Detail = w.DisplayName() + " · This console only. Enter a trusted host and port. An approved Linux Tailscale worker listens on 44571. Clear the field to forget the alternate."
		page.InitialValue = w.Alternate
		page.Options = []domain.ClusterOption{{Label: "Verify and save", Input: "Host and port", Run: func(ctx context.Context, input string) error {
			endpoint := strings.TrimSpace(input)
			if endpoint != "" {
				client, err := n.openEndpoint(ctx, w, endpoint)
				if err != nil {
					return err
				}
				if !client.Access.Admin || client.Access.Admission != "approved" {
					return httpapi.ErrDenied
				}
			}
			err := n.database.SaveAlternate(ctx, n.Personal.Fingerprint(), w, endpoint)
			if err == nil {
				n.workspaceConnection.mu.Lock()
				clear(n.workspaceConnection.entries)
				n.workspaceConnection.mu.Unlock()
				n.RequestSync()
				n.notifyInventory()
			}
			return err
		}}}
		return page, nil
	}
	return page, httpapi.ErrDenied
}

// The worker receives only selections against its own current profile snapshot.
func (n *Runtime) NetworkInterfaces(ctx context.Context, worker string, selection *domain.NetworkInterfaces) (domain.NetworkInterfaces, error) {
	var state domain.NetworkInterfaces
	if worker != "" {
		c, err := n.workspaceClient(ctx, "worker-"+worker)
		if err != nil {
			return state, err
		}
		reply, err := c.Inference(ctx, domain.InferenceCommand{Operation: "network-interfaces", Interfaces: selection})
		if err != nil || reply.Interfaces == nil {
			return state, errors.New("worker interface selection unavailable")
		}
		return *reply.Interfaces, nil
	}
	if runtime.GOOS != "linux" || n.config.DatabasePath == "" {
		return state, errors.New("interface selection requires Linux")
	}
	if n.config.DesktopService || n.config.ManagedWorker {
		return n.desktopNetworks(ctx, selection)
	}
	args := []string{"interfaces", n.config.DatabasePath}
	if selection != nil {
		args = append(args, "save")
	}
	cmd := discovery.Command(ctx, args...)
	if selection != nil {
		raw, err := json.Marshal(selection)
		if err != nil {
			return state, err
		}
		cmd.Stdin = bytes.NewReader(raw)
	}
	raw, err := cmd.Output()
	if err != nil {
		return state, errors.New("interface settings changed or are unavailable")
	}
	if selection == nil {
		err = json.Unmarshal(raw, &state)
	}
	return state, err
}
