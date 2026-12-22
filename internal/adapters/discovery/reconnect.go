// Resolves a saved hostname only on the single local interface of its previous subnet.
// Ambiguous, moved or unavailable networks require selecting the peer in discovery again.
package discovery

import (
	"context"
	"errors"
	"net"
	"net/netip"
)

func ResolveSaved(ctx context.Context, host, previous string) (string, error) {
	addr, err := netip.ParseAddrPort(previous)
	if err != nil {
		return "", err
	}
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}
	iface, network, err := savedNetwork(addr.Addr().Unmap(), interfaces, (*net.Interface).Addrs)
	if err != nil {
		return "", err
	}
	return resolveWorker(ctx, iface, network, host)
}

func savedNetwork(previous netip.Addr, interfaces []net.Interface, addresses func(*net.Interface) ([]net.Addr, error)) (*net.Interface, *net.IPNet, error) {
	var selected *net.Interface
	var network *net.IPNet
	for _, i := range interfaces {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagMulticast == 0 {
			continue
		}
		prefixes, err := addresses(&i)
		if err != nil {
			continue
		}
		var candidate *net.IPNet
		matched := false
		for _, p := range prefixes {
			ip, subnet, err := net.ParseCIDR(p.String())
			if err != nil {
				continue
			}
			contains := subnet.Contains(previous.AsSlice())
			matched = matched || contains
			if ip.To4() != nil && (candidate == nil || contains) {
				subnet.IP = ip
				candidate = subnet
			}
		}
		if !matched {
			continue
		}
		if selected != nil {
			return nil, nil, errors.New("ambiguous saved network")
		}
		selected, network = &i, candidate
	}
	if network == nil {
		return nil, nil, errors.New("previous network is unavailable")
	}
	return selected, network, nil
}
