// Exercise the production DNS-SD record set with synthetic wire replies.
// No multicast traffic or live network changes are needed.
package discovery

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"
)

func TestBrowseRecords(t *testing.T) {
	start := time.Unix(10000, 0)
	service := dnsmessage.MustNewName("_apparat._tcp.local.")
	pack := func(label string, ttl uint32) []byte {
		ptr := dnsmessage.MustNewName(label + "." + service.String())
		answer := dnsmessage.Resource{
			Header: dnsmessage.ResourceHeader{Name: service, Class: dnsmessage.ClassINET, TTL: ttl},
			Body:   &dnsmessage.PTRResource{PTR: ptr},
		}
		msg := dnsmessage.Message{Header: dnsmessage.Header{Response: true}, Answers: []dnsmessage.Resource{answer}}
		raw, err := msg.Pack()
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	records := browseRecords{}
	check := func(seconds int, data []byte, want ...string) {
		t.Helper()
		got := records.refresh(start.Add(time.Duration(seconds)*time.Second), service, data)
		if !slices.Equal(got, want) {
			t.Fatalf("at %d got %v, want %v", seconds, got, want)
		}
	}
	check(0, pack("bad name", 30))
	check(0, pack("extra.label", 30))
	check(0, pack("alpha", 10), "alpha")
	check(1, pack("ALPHA", 10), "alpha")
	check(10, []byte{1, 2, 3}, "alpha")
	check(11, nil)
	check(12, pack("Beta", 90), "Beta")
	check(13, pack("beta", 0))
	for i := range 129 {
		records.refresh(start, service, pack(fmt.Sprintf("host%d", i), 999))
	}
	if len(records.entries) != 128 {
		t.Fatal("wrong capacity")
	}
	check(30, pack("fresh", 10), "fresh")
	check(3600, nil)
	// The clock can step back while still later than the original reply.
	// Drop old candidates but process the fresh packet on that same read.
	check(3601, pack("old", 30), "old")
	check(3629, nil, "old")
	check(3602, pack("new", 5), "new")
	check(3606, nil, "new")
	check(3607, nil)
	check(3610, pack("again", 10), "again")
	check(1, nil)
}

func loopbackMask(iface *net.Interface) net.IPMask {
	addrs, _ := iface.Addrs()
	for _, addr := range addrs {
		ip, network, err := net.ParseCIDR(addr.String())
		if err == nil && ip.Equal(net.IPv4(127, 0, 0, 1)) {
			return network.Mask
		}
	}
	return nil
}

func TestBrowseCancellation(t *testing.T) {
	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback == 0 || !interfaceActive(&iface, net.IPv4(127, 0, 0, 1), loopbackMask(&iface)) {
			continue
		}
		renamed := iface
		renamed.Name += "-gone"
		if interfaceActive(&renamed, net.IPv4(127, 0, 0, 1), loopbackMask(&renamed)) || interfaceActive(&iface, net.IPv4(192, 0, 2, 200), loopbackMask(&iface)) {
			t.Fatal("stale network still active")
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		err = Browse(ctx, iface.Name, func(names []string) {
			if len(names) != 0 {
				t.Fatal("nonempty initial search")
			}
			cancel()
		})
		if err != context.Canceled {
			t.Fatal(err)
		}
		return
	}
	t.Skip("no IPv4 loopback interface")
}

func TestSavedNetwork(t *testing.T) {
	up := net.FlagUp | net.FlagMulticast
	devices := []net.Interface{{Name: "lan", Flags: up}, {Name: "other", Flags: net.FlagUp}}
	previous := netip.MustParseAddr("192.0.2.6")
	addresses := func(i *net.Interface) ([]net.Addr, error) {
		if i.Name == "other" {
			return []net.Addr{&net.IPNet{IP: net.ParseIP("192.0.2.7"), Mask: net.CIDRMask(25, 32)}}, nil
		}
		return []net.Addr{
			&net.IPNet{IP: net.ParseIP("198.51.100.2"), Mask: net.CIDRMask(24, 32)},
			&net.IPNet{IP: net.ParseIP("192.0.2.2"), Mask: net.CIDRMask(24, 32)},
		}, nil
	}
	i, n, err := savedNetwork(previous, devices, addresses)
	if err != nil || i.Name != "lan" || !n.IP.Equal(net.ParseIP("192.0.2.2")) {
		t.Fatalf("wrong saved interface %v %v %v", i, n, err)
	}
	devices[1].Flags = up
	_, _, err = savedNetwork(previous, devices, addresses)
	if err == nil {
		t.Fatal("accepted overlapping interfaces")
	}
	devices[1].Flags = net.FlagMulticast
	_, _, err = savedNetwork(previous, devices[1:], addresses)
	if err == nil {
		t.Fatal("accepted down interface")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = resolveWorker(ctx, i, n, "alpha")
	if err != context.Canceled {
		t.Fatal(err)
	}
}

func TestWorkerAnswer(t *testing.T) {
	_, network, _ := net.ParseCIDR("192.0.2.2/24")
	name := dnsmessage.MustNewName("alpha._apparat._tcp.local.")
	for _, kind := range []string{"fresh", "expired", "port", "other", "target", "class", "truncated", "failure", "query", "opcode", "malformed", "moved", "source"} {
		t.Run(kind, func(t *testing.T) {
			from := &net.UDPAddr{IP: net.ParseIP("192.0.2.6"), Port: 5353}
			srv := &dnsmessage.SRVResource{Port: 44571, Target: dnsmessage.MustNewName("ALPHA.local.")}
			header := dnsmessage.ResourceHeader{Name: name, Class: dnsmessage.ClassINET | 0x8000, TTL: 30}
			h := dnsmessage.Header{Response: true}
			want := ""
			switch kind {
			case "fresh":
				want = "192.0.2.6:44571"
			case "expired":
				header.TTL = 0
			case "port":
				srv.Port = 0
			case "other":
				header.Name = dnsmessage.MustNewName("beta._apparat._tcp.local.")
			case "target":
				srv.Target = dnsmessage.MustNewName("beta.local.")
			case "class":
				header.Class = 3
			case "truncated":
				h.Truncated = true
			case "failure":
				h.RCode = dnsmessage.RCodeServerFailure
			case "query":
				h.Response = false
			case "opcode":
				h.OpCode = 1
			case "moved":
				from.IP = net.ParseIP("198.51.100.6")
			case "source":
				from.Port++
			}
			msg := dnsmessage.Message{Header: h, Answers: []dnsmessage.Resource{{Header: header, Body: srv}}}
			raw, err := msg.Pack()
			if err != nil {
				t.Fatal(err)
			}
			if kind == "malformed" {
				raw = raw[:len(raw)-1]
			}
			got := workerAnswer(raw, from, network, name, "alpha")
			if got != want {
				t.Fatalf("got %q want %q", got, want)
			}
		})
	}
}

func TestDocumentedDiscovery(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(data), "### Synthetic discovery and recovery")
	_, section, _ = strings.Cut(section, "```text\n")
	line, _, _ := strings.Cut(section, "\n```")
	var name, target string
	var ttl uint32
	var port uint16
	count, err := fmt.Sscanf(line, "%s %d IN SRV 0 0 %d %s", &name, &ttl, &port, &target)
	if err != nil || count != 4 || ttl != 30 {
		t.Fatal("invalid example SRV")
	}
	record := dnsmessage.Resource{Header: dnsmessage.ResourceHeader{Name: dnsmessage.MustNewName(name), Class: dnsmessage.ClassINET, TTL: ttl}, Body: &dnsmessage.SRVResource{Port: port, Target: dnsmessage.MustNewName(target)}}
	msg := dnsmessage.Message{Header: dnsmessage.Header{Response: true}, Answers: []dnsmessage.Resource{record}}
	packet, err := msg.Pack()
	if err != nil {
		t.Fatal(err)
	}
	_, network, _ := net.ParseCIDR("192.0.2.0/24")
	sender := &net.UDPAddr{IP: net.ParseIP("192.0.2.6"), Port: 5353}
	if workerAnswer(packet, sender, network, dnsmessage.MustNewName("alpha._apparat._tcp.local."), "alpha") != "192.0.2.6:44571" {
		t.Fatal("guide SRV was not accepted")
	}
}

func TestDiscoveryIngress(t *testing.T) {
	_, subnet, _ := net.ParseCIDR("192.0.2.2/24")
	peer := &net.UDPAddr{IP: net.ParseIP("192.0.2.6"), Port: 5353}
	for _, received := range []int{0, 8, 7} {
		if selectedReply(7, received, peer, subnet) != (received == 7) {
			t.Errorf("selected interface 7, received on %d", received)
		}
	}
	if selectedReply(0, 0, peer, subnet) || selectedReply(7, 7, nil, subnet) {
		t.Error("incomplete evidence accepted")
	}
}

func TestDiscoveryPacket(t *testing.T) {
	devices, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, device := range devices {
		if device.Flags&net.FlagLoopback == 0 || !interfaceActive(&device, net.IPv4(127, 0, 0, 1), loopbackMask(&device)) {
			continue
		}
		socket, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			_ = socket.Close()
		}()
		read, err := replyReader(socket)
		if err != nil {
			t.Fatal(err)
		}
		err = socket.SetDeadline(time.Now().Add(2 * time.Second))
		if err != nil {
			t.Fatal(err)
		}
		_, err = socket.WriteToUDP([]byte("local"), socket.LocalAddr().(*net.UDPAddr))
		if err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, 128)
		n, peer, index, err := read(buf)
		if err != nil || index != device.Index || peer == nil || !peer.IP.IsLoopback() || string(buf[:n]) != "local" {
			t.Fatalf("incorrect UDP ingress %d, expected %d, error %v", index, device.Index, err)
		}
		return
	}
	t.Skip("no IPv4 loopback interface")
}

func TestDiscoveryPacketInfo(t *testing.T) {
	for _, word := range []int{4, 8} {
		data := make([]byte, word+16)
		data[0] = byte(len(data))
		data[word+4] = 19
		data[word+12] = 7
		data[word+13] = 1
		if packetInfoIndex(data, word, 19) != 263 || packetInfoIndex(data[:len(data)-1], word, 19) != 0 {
			t.Fatal("bad Windows packet information length or index")
		}
		for _, field := range []int{0, word, word + 4} {
			data[field]++
			if packetInfoIndex(data, word, 19) != 0 {
				t.Fatal("accepted invalid control header")
			}
			data[field]--
		}
	}
}
