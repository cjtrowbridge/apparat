// Exercise the production DNS-SD record set with synthetic wire replies.
// No multicast traffic or live network changes are needed.
package discovery

import (
	"context"
	"fmt"
	"net"
	"slices"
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
	if len(records) != 128 {
		t.Fatal("wrong capacity")
	}
	check(30, pack("fresh", 10), "fresh")
	check(3600, nil)
}

func TestBrowseCancellation(t *testing.T) {
	interfaces, err := net.Interfaces()
	if err != nil {
		t.Fatal(err)
	}
	for _, iface := range interfaces {
		if iface.Flags&net.FlagLoopback == 0 || !interfaceActive(&iface, net.IPv4(127, 0, 0, 1)) {
			continue
		}
		renamed := iface
		renamed.Name += "-gone"
		if interfaceActive(&renamed, net.IPv4(127, 0, 0, 1)) || interfaceActive(&iface, net.IPv4(192, 0, 2, 200)) {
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
