// Enable Windows IP_PKTINFO because x/net/ipv4 lacks Windows receive controls.
// This socket requests only IPv4 packet information and never publishes a listener.
package discovery

import (
	"net"
	"strconv"

	"golang.org/x/sys/windows"
)

func replyReader(socket *net.UDPConn) (readReply, error) {
	raw, err := socket.SyscallConn()
	if err != nil {
		return nil, err
	}
	var optionErr error
	err = raw.Control(func(handle uintptr) {
		optionErr = windows.SetsockoptInt(windows.Handle(handle), windows.IPPROTO_IP, windows.IP_PKTINFO, 1)
	})
	if err != nil {
		return nil, err
	}
	if optionErr != nil {
		return nil, optionErr
	}
	var control [64]byte
	return func(buf []byte) (int, *net.UDPAddr, int, error) {
		n, size, flags, peer, err := socket.ReadMsgUDP(buf, control[:])
		if err != nil || flags != 0 {
			return 0, nil, 0, err
		}
		return n, peer, packetInfoIndex(control[:size], strconv.IntSize/8, windows.IP_PKTINFO), nil
	}, nil
}
