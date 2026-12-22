// Read the inbound interface reported by the kernel for each unicast DNS-SD answer.
// Outgoing multicast selection alone does not constrain incoming unicast packets.
//go:build !windows

package discovery

import (
	"net"

	"golang.org/x/net/ipv4"
)

func replyReader(socket *net.UDPConn) (readReply, error) {
	packet := ipv4.NewPacketConn(socket)
	err := packet.SetControlMessage(ipv4.FlagInterface, true)
	if err != nil {
		return nil, err
	}
	return func(buf []byte) (int, *net.UDPAddr, int, error) {
		n, info, source, err := packet.ReadFrom(buf)
		peer, _ := source.(*net.UDPAddr)
		var index int
		if info != nil {
			index = info.IfIndex
		}
		return n, peer, index, err
	}, nil
}
