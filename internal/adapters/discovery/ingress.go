// Require the selected receive interface before accepting DNS-SD names or endpoints.
// An IPv4 source in the chosen prefix can also occur on a different adapter.
package discovery

import (
	"encoding/binary"
	"net"
)

type readReply func([]byte) (int, *net.UDPAddr, int, error)

func selectedReply(selected, received int, peer *net.UDPAddr, network *net.IPNet) bool {
	return selected > 0 && selected == received && peer != nil && localReply(peer, network)
}

// Windows WSACMSGHDR begins with a native-width length and two 32-bit fields.
// IN_PKTINFO contains a four-byte destination address then the interface index.
func packetInfoIndex(data []byte, word int, kind uint32) int {
	size := word + 16
	if (word != 4 && word != 8) || len(data) < size {
		return 0
	}
	le := binary.LittleEndian
	if word == 8 && le.Uint64(data) != uint64(size) {
		return 0
	}
	if le.Uint32(data) != uint32(size) || le.Uint32(data[word:]) != 0 || le.Uint32(data[word+4:]) != kind {
		return 0
	}
	return int(le.Uint32(data[word+12:]))
}
