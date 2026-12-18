// Enumerate active Linux profile identities without granting the helper access
// to node storage. Bind one explicit unicast address on its exact device.
package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"strings"
	"syscall"

	"golang.org/x/sys/unix"
)

func ActiveProfiles(ctx context.Context) (map[string]bool, error) {
	raw, err := Command(ctx, "profiles", "-").Output()
	if err != nil {
		return nil, err
	}
	var names []string
	err = json.Unmarshal(raw, &names)
	if err != nil {
		return nil, err
	}
	active := map[string]bool{}
	for _, name := range names {
		active[name] = true
	}
	return active, nil
}

func ListenProfile(ctx context.Context, profile, port string) (net.Listener, error) {
	fields := strings.Split(profile, "/")
	if len(fields) != 4 || fields[0] == "" || fields[1] == "" || fields[2] == "" || strings.ContainsRune(fields[0], 0) {
		return nil, errors.New("invalid network profile")
	}
	addr, err := netip.ParseAddr(fields[3])
	if err != nil || !addr.Is4() || (!addr.IsGlobalUnicast() && !addr.IsLoopback()) {
		return nil, errors.New("invalid network address")
	}
	iface, err := net.InterfaceByName(fields[0])
	if err != nil || iface.Flags&net.FlagUp == 0 {
		return nil, errors.New("network interface unavailable")
	}
	addresses, err := iface.Addrs()
	if err != nil {
		return nil, err
	}
	for _, item := range addresses {
		prefix, parseErr := netip.ParsePrefix(item.String())
		if parseErr == nil && prefix.Addr() == addr {
			cfg := net.ListenConfig{Control: func(_, _ string, raw syscall.RawConn) error {
				var bindErr error
				controlErr := raw.Control(func(fd uintptr) {
					bindErr = unix.BindToDevice(int(fd), iface.Name)
				})
				return errors.Join(bindErr, controlErr)
			}}
			return cfg.Listen(ctx, "tcp4", net.JoinHostPort(addr.String(), port))
		}
	}
	return nil, errors.New("profile address no longer assigned")
}
