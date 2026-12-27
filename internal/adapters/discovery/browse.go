// Browses link-local DNS-SD from a selected IPv4 interface using unicast replies.
// Expires bounded candidate labels and closes the socket when the view exits.
package discovery

import (
	"context"
	"errors"
	"golang.org/x/net/dns/dnsmessage"
	"golang.org/x/net/ipv4"
	"net"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"
)

func Browse(ctx context.Context, device string, update func([]string)) error {
	iface, err := net.InterfaceByName(device)
	if err != nil {
		return err
	}
	addrs, err := iface.Addrs()
	if err != nil {
		return err
	}
	var local net.IP
	var network *net.IPNet
	for _, a := range addrs {
		ip, subnet, _ := net.ParseCIDR(a.String())
		if ip.To4() != nil {
			local = ip.To4()
			network = subnet
			break
		}
	}
	if local == nil {
		return errors.New("interface has no IPv4 address")
	}
	conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: local})
	if err != nil {
		return err
	}
	defer func() {
		_ = conn.Close()
	}()
	read, err := replyReader(conn)
	if err != nil {
		return err
	}
	packet := ipv4.NewPacketConn(conn)
	err = packet.SetMulticastInterface(iface)
	if err != nil {
		return err
	}
	err = packet.SetMulticastTTL(255)
	if err != nil {
		return err
	}
	name := dnsmessage.MustNewName("_apparat._tcp.local.")
	query := dnsmessage.Message{Header: dnsmessage.Header{ID: 1}, Questions: []dnsmessage.Question{{Name: name, Type: dnsmessage.TypePTR, Class: dnsmessage.ClassINET}}}
	data, err := query.Pack()
	if err != nil {
		return err
	}
	endpoint := &net.UDPAddr{IP: net.IPv4(224, 0, 0, 251), Port: 5353}
	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stop()
	expires := browseRecords{}
	var previous []string
	update(nil)
	var next time.Time
	buf := make([]byte, 9000)
	for ctx.Err() == nil {
		now := time.Now().Round(0)
		// Wall time includes suspend on hosts whose monotonic clock stops during sleep.
		if !now.Before(next) || next.Sub(now) > 5*time.Second {
			if iface.Flags&net.FlagMulticast == 0 || !interfaceActive(iface, local, network.Mask) {
				return errors.New("selected network changed")
			}
			_, err = conn.WriteToUDP(data, endpoint)
			if err != nil {
				return err
			}
			next = now.Add(5 * time.Second)
		}
		err = conn.SetReadDeadline(time.Now().Add(time.Second))
		if err != nil {
			return err
		}
		n, from, received, err := read(buf)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var timeout net.Error
		if err != nil && (!errors.As(err, &timeout) || !timeout.Timeout()) {
			return err
		}
		var reply []byte
		if err == nil && selectedReply(iface.Index, received, from, network) {
			reply = buf[:n]
		}
		names := expires.refresh(time.Now(), name, reply)
		if !slices.Equal(previous, names) {
			if len(names) > 0 && !interfaceActive(iface, local, network.Mask) {
				return errors.New("selected network changed")
			}
			update(names)
			previous = names
		}
	}
	return ctx.Err()
}

func interfaceActive(iface *net.Interface, local net.IP, mask net.IPMask) bool {
	current, err := net.InterfaceByIndex(iface.Index)
	if err != nil || current.Name != iface.Name || current.Flags&net.FlagUp == 0 || current.Flags&net.FlagMulticast != iface.Flags&net.FlagMulticast {
		return false
	}
	addrs, err := current.Addrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		ip, subnet, err := net.ParseCIDR(a.String())
		if err == nil && ip.Equal(local) && slices.Equal(subnet.Mask, mask) {
			return true
		}
	}
	return false
}

var labelPattern = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

func ValidLabel(label string) bool {
	return labelPattern.MatchString(label)
}

type browseRecord struct {
	label  string
	expiry time.Time
}

type browseRecords struct {
	lastWall time.Time
	entries  map[string]browseRecord
}

func (b *browseRecords) refresh(now time.Time, service dnsmessage.Name, data []byte) []string {
	// The monotonic clock bounds elapsed time across clock corrections.
	// Wall time also includes sleep. A backward step invalidates old ages.
	wall := now.Round(0)
	if b.entries == nil {
		b.entries = make(map[string]browseRecord)
	} else if wall.Before(b.lastWall) {
		clear(b.entries)
	}
	b.lastWall = wall
	records := b.entries
	for key, entry := range records {
		if !now.Before(entry.expiry) || !wall.Before(entry.expiry.Round(0)) {
			delete(records, key)
		}
	}
	var response dnsmessage.Message
	if len(data) > 0 && response.Unpack(data) == nil && response.Response && response.OpCode == 0 && !response.Truncated && response.RCode == dnsmessage.RCodeSuccess {
		suffix := "." + service.String()
		for _, r := range response.Answers {
			ptr, ok := r.Body.(*dnsmessage.PTRResource)
			if !ok || r.Header.Class&0x7fff != dnsmessage.ClassINET || !strings.EqualFold(r.Header.Name.String(), service.String()) {
				continue
			}
			full := ptr.PTR.String()
			n := len(full) - len(suffix)
			if n <= 0 || !strings.EqualFold(full[n:], suffix) || !ValidLabel(full[:n]) {
				continue
			}
			key := strings.ToLower(full[:n])
			entry, exists := records[key]
			if r.Header.TTL == 0 {
				delete(records, key)
			} else if exists || len(records) < 128 {
				if !exists {
					entry.label = full[:n]
				}
				entry.expiry = now.Add(time.Duration(min(r.Header.TTL, 30)) * time.Second)
				records[key] = entry
			}
		}
	}
	var names []string
	for _, entry := range records {
		names = append(names, entry.label)
	}
	sort.Strings(names)
	return names
}
