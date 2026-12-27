//go:build linux && !android

// Exercise identical IPv4 worker addresses on two disconnected Ethernet links.
// Namespace setup is opt-in. Only a new, empty network namespace can create links.
package discovery

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestOverlapLinks(t *testing.T) {
	if os.Getenv("APPARAT_TEST_PRIVATE_LINKS") != "1" {
		t.Skip("requires unprivileged Linux user and network namespaces")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	if os.Getenv("APPARAT_LINK_CHILD") == "" {
		cmd := exec.CommandContext(ctx, "unshare", "--user", "--map-root-user", "--net", "--", os.Args[0], "-test.run=^TestOverlapLinks$", "-test.v")
		cmd.Env = append(os.Environ(), "APPARAT_LINK_CHILD=1")
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("isolated link check: %v: %s", err, out)
		}
		t.Log(string(out))
		return
	}
	devices, err := net.Interfaces()
	if err != nil || len(devices) != 1 || devices[0].Name != "lo" {
		t.Fatal("expected an empty private network")
	}
	ip := func(args ...string) {
		t.Helper()
		out, e := exec.CommandContext(ctx, "ip", args...).CombinedOutput()
		if e != nil {
			t.Fatalf("private link: %v: %s", e, out)
		}
	}
	for i, name := range []string{"blue", "green"} {
		cmd := exec.CommandContext(ctx, "unshare", "--net", "--", "python3", "-u", "-c", overlapResponder, fmt.Sprint(44571+i), name)
		cmd.Stderr = os.Stderr
		pipe, e := cmd.StdoutPipe()
		if e != nil {
			t.Fatal(e)
		}
		e = cmd.Start()
		if e != nil {
			t.Fatal(e)
		}
		defer func() {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}()
		ready := bufio.NewScanner(pipe)
		if !ready.Scan() || ready.Text() != "waiting" {
			t.Fatal("missing private peer")
		}
		ip("link", "add", name, "type", "veth", "peer", "name", "server", "netns", fmt.Sprint(cmd.Process.Pid))
		ip("addr", "add", fmt.Sprintf("192.0.2.%d/24", 2+i), "dev", name)
		ip("link", "set", name, "up")
		if !ready.Scan() || ready.Text() != "ready" {
			t.Fatal("private responder failed")
		}
	}
	const previous = "192.0.2.6:40000"
	ambiguous := func() {
		address, e := ResolveSaved(ctx, "alpha", previous)
		if address != "" || e == nil || !strings.Contains(e.Error(), "ambiguous") {
			t.Fatal("selected an overlapping subnet", address, e)
		}
	}
	ambiguous()
	for i, name := range []string{"blue", "green"} {
		watch, stop := context.WithTimeout(ctx, 4*time.Second)
		observed := false
		err = Browse(watch, name, func(names []string) {
			if len(names) > 0 {
				if len(names) != 1 || names[0] != name {
					t.Fatal("browse returned another link")
				}
				observed = true
			} else if observed {
				stop()
			}
		})
		stop()
		if err != context.Canceled || !observed {
			t.Fatal("missing browse update or expiry", name, err)
		}
		address, e := ResolveWorker(ctx, name, "alpha")
		if e != nil || address != fmt.Sprintf("192.0.2.6:%d", 44571+i) {
			t.Fatal("incorrect selected link", name, address, e)
		}
	}
	for i, name := range []string{"blue", "green"} {
		ip("link", "set", name, "down")
		address, e := ResolveSaved(ctx, "alpha", previous)
		if e != nil || address != fmt.Sprintf("192.0.2.6:%d", 44572-i) {
			t.Fatal("incorrect remaining link", name, address, e)
		}
		ip("link", "set", name, "up")
		ambiguous()
	}
	checkMulticastWithdrawal(t, ctx, ip)
	// Keep the device, address and route to the worker. A narrower prefix is
	// still a different network, even when the endpoint remains reachable.
	watch, stop := context.WithTimeout(ctx, 8*time.Second)
	defer stop()
	changed := false
	err = Browse(watch, "blue", func(names []string) {
		if len(names) == 0 || changed {
			return
		}
		ip("addr", "del", "192.0.2.2/24", "dev", "blue")
		ip("addr", "add", "192.0.2.2/28", "dev", "blue")
		changed = true
	})
	if !changed || err == nil || err.Error() != "selected network changed" {
		t.Fatal("browse did not invalidate the old prefix", changed, err)
	}
	blue, err := net.InterfaceByName("blue")
	if err != nil {
		t.Fatal(err)
	}
	old := &net.IPNet{IP: net.IPv4(192, 0, 2, 2), Mask: net.CIDRMask(24, 32)}
	address, e := resolveWorker(ctx, blue, old, "alpha")
	if address != "" || e == nil || e.Error() != "selected network changed" {
		t.Fatal("resolved on obsolete prefix", address, e)
	}
	address, e = ResolveWorker(ctx, "blue", "alpha")
	if e != nil || address != "192.0.2.6:44571" {
		t.Fatal("fresh selection failed", address, e)
	}
	// A final unicast answer confirms that the responder has left the
	// multicast group. The other network still has a matching worker.
	address, e = ResolveWorker(ctx, "blue", "pause")
	if e != nil || address != "192.0.2.6:44571" {
		t.Fatal("multicast withdrawal failed", address, e)
	}
	silent, cancelBrowse := context.WithTimeout(ctx, 1500*time.Millisecond)
	defer cancelBrowse()
	err = Browse(silent, "blue", func(names []string) {
		if len(names) != 0 {
			t.Fatal("candidate after multicast withdrawal")
		}
	})
	if err != context.DeadlineExceeded {
		t.Fatal("silent browse did not cancel", err)
	}
	address, e = ResolveWorker(ctx, "blue", "alpha")
	if address != "" || e == nil || !strings.Contains(e.Error(), "no longer visible") {
		t.Fatal("silent link fell back to stale or unrelated endpoint", address, e)
	}
	address, e = ResolveWorker(ctx, "green", "alpha")
	if address != "192.0.2.6:44572" || e != nil {
		t.Fatal("second link lost multicast", address, e)
	}
	ip("link", "set", "blue", "down")
	ip("link", "set", "green", "down")
	address, err = ResolveSaved(ctx, "alpha", previous)
	if address != "" || err == nil || !strings.Contains(err.Error(), "unavailable") {
		t.Fatal("stale address after both links went down", err)
	}
}

func checkMulticastWithdrawal(t *testing.T, ctx context.Context, ip func(...string)) {
	t.Helper()
	watch, stop := context.WithTimeout(ctx, 7*time.Second)
	defer stop()
	disabled := false
	err := Browse(watch, "blue", func(names []string) {
		if len(names) == 0 {
			return
		}
		if disabled {
			t.Fatal("candidate after disabling multicast")
		}
		ip("link", "set", "dev", "blue", "multicast", "off")
		disabled = true
	})
	if !disabled || err == nil || err.Error() != "selected network changed" {
		t.Fatal("active browse did not notice multicast withdrawal", disabled, err)
	}
	address, err := ResolveWorker(ctx, "blue", "alpha")
	if address != "" || err == nil || err.Error() != "selected network changed" {
		t.Fatal("resolved without multicast", address, err)
	}
	err = Browse(watch, "blue", func(names []string) {
		if len(names) != 0 {
			t.Fatal("fresh browse published a candidate without multicast")
		}
	})
	if err == nil || err.Error() != "selected network changed" {
		t.Fatal("fresh browse accepted disabled link", err)
	}
	address, err = ResolveWorker(ctx, "green", "alpha")
	if err != nil || address != "192.0.2.6:44572" {
		t.Fatal("lost independent multicast link", address, err)
	}
	ip("link", "set", "dev", "blue", "multicast", "on")
	address, err = ResolveWorker(ctx, "blue", "alpha")
	if err != nil || address != "192.0.2.6:44571" {
		t.Fatal("failed to recover multicast", address, err)
	}
}

const overlapResponder = `
import signal,socket,struct,subprocess,sys,time
signal.alarm(25)
print("waiting")
while "server" not in dict(socket.if_nameindex()).values():
 time.sleep(.01)
subprocess.run(["ip","addr","add","192.0.2.6/24","dev","server"],check=True)
subprocess.run(["ip","link","set","server","up"],check=True)
s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM)
s.bind(("",5353))
membership=socket.inet_aton("224.0.0.251")+socket.inet_aton("192.0.2.6")
s.setsockopt(socket.IPPROTO_IP,socket.IP_ADD_MEMBERSHIP,membership)
name=b"\x05alpha\x08_apparat\x04_tcp\x05local\x00"
body=struct.pack("!HHH",0,0,int(sys.argv[1]))+b"\x05alpha\x05local\x00"
service=name[6:]
label=sys.argv[2].encode()
ptr=bytes([len(label)])+label+service
print("ready")
while True:
 data,src=s.recvfrom(2048)
 if data[12:]==name.replace(b"alpha",b"pause")+struct.pack("!HH",33,1):
  s.setsockopt(socket.IPPROTO_IP,socket.IP_DROP_MEMBERSHIP,membership)
  reply=name+struct.pack("!HHIH",33,1,30,len(body))+body
  s.sendto(data[:2]+struct.pack("!HHHHH",0x8400,0,1,0,0)+reply.replace(b"alpha",b"pause"),src)
 if data[12:]==service+struct.pack("!HH",12,1):
  s.sendto(data[:2]+struct.pack("!HHHHH",0x8400,0,1,0,0)+service+struct.pack("!HHIH",12,1,1,len(ptr))+ptr,src)
 if data[12:]==name+struct.pack("!HH",33,1):
  s.sendto(data[:2]+struct.pack("!HHHHH",0x8400,0,1,0,0)+name+struct.pack("!HHIH",33,1,30,len(body))+body,src)
`
