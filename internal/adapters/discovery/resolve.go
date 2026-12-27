// Resolves a selected DNS-SD instance on its browse interface for one user action.
// A worker's SRV target is its advertising host. Its TLS identity is verified separately.
package discovery

import (
	"context"
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"
)

func ResolveWorker(ctx context.Context, device, host string) (string, error) {
	iface, err := net.InterfaceByName(device)
	if err != nil {
		return "", err
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return "", err
	}
	for _, a := range addrs {
		ip, network, err := net.ParseCIDR(a.String())
		if err == nil && ip.To4() != nil {
			network.IP = ip
			return resolveWorker(ctx, iface, network, host)
		}
	}
	return "", errors.New("selected network has no IPv4 address")
}

func resolveWorker(ctx context.Context, iface *net.Interface, network *net.IPNet, host string) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	if !ValidLabel(host) {
		return "", errors.New("invalid worker name")
	}
	local := network.IP
	name, err := dnsmessage.NewName(host + "._apparat._tcp.local.")
	if err != nil {
		return "", err
	}
	q := dnsmessage.Message{Header: dnsmessage.Header{ID: 1}, Questions: []dnsmessage.Question{{Name: name, Type: dnsmessage.TypeSRV, Class: dnsmessage.ClassINET}}}
	packet, err := q.Pack()
	if err != nil {
		return "", err
	}
	c, err := net.ListenUDP("udp4", &net.UDPAddr{IP: local})
	if err != nil {
		return "", err
	}
	defer func() {
		_ = c.Close()
	}()
	stop := context.AfterFunc(ctx, func() {
		_ = c.Close()
	})
	defer stop()
	read, err := replyReader(c)
	if err != nil {
		return "", err
	}
	conn := ipv4.NewPacketConn(c)
	err = conn.SetMulticastInterface(iface)
	if err != nil {
		return "", err
	}
	err = conn.SetMulticastTTL(255)
	if err != nil {
		return "", err
	}
	dest := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
	buf := make([]byte, 9000)
	for attempt := 0; attempt < 3 && ctx.Err() == nil; attempt++ {
		if iface.Flags&net.FlagMulticast == 0 || !interfaceActive(iface, local, network.Mask) {
			return "", errors.New("selected network changed")
		}
		_, err = c.WriteToUDP(packet, dest)
		if err != nil {
			return "", err
		}
		err = c.SetReadDeadline(time.Now().Add(time.Second))
		if err != nil {
			return "", err
		}
		for {
			n, from, received, err := read(buf)
			if ctx.Err() != nil {
				return "", ctx.Err()
			}
			if err != nil {
				var timeout net.Error
				if !errors.As(err, &timeout) || !timeout.Timeout() {
					return "", err
				}
				break
			}
			if !selectedReply(iface.Index, received, from, network) {
				continue
			}
			address := workerAnswer(buf[:n], from, network, name, host)
			if address != "" {
				if !interfaceActive(iface, local, network.Mask) {
					return "", errors.New("selected network changed")
				}
				return address, nil
			}
		}
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	return "", errors.New("the worker is no longer visible on the selected network")
}

func localReply(from *net.UDPAddr, network *net.IPNet) bool {
	return from.Port == 5353 && network.Contains(from.IP) && (from.IP.IsGlobalUnicast() || from.IP.IsLinkLocalUnicast())
}

func workerAnswer(packet []byte, from *net.UDPAddr, network *net.IPNet, name dnsmessage.Name, host string) string {
	var msg dnsmessage.Message
	if !localReply(from, network) || msg.Unpack(packet) != nil || !msg.Response || msg.Truncated || msg.RCode != dnsmessage.RCodeSuccess || msg.OpCode != 0 {
		return ""
	}
	for _, r := range msg.Answers {
		srv, ok := r.Body.(*dnsmessage.SRVResource)
		if ok && r.Header.Class&0x7fff == dnsmessage.ClassINET && r.Header.TTL > 0 && srv.Port != 0 && strings.EqualFold(r.Header.Name.String(), name.String()) && strings.EqualFold(srv.Target.String(), host+".local.") {
			return net.JoinHostPort(from.IP.String(), strconv.Itoa(int(srv.Port)))
		}
	}
	return ""
}
