// Compare direct and routed refreshes with the same private worker.
// The measured connection excludes outer relay framing and route discovery.
package app

import (
	"context"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

type measuredMeshConn struct {
	net.Conn
	total *atomic.Int64
}

func (c measuredMeshConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	c.total.Add(int64(n))
	return n, err
}

func (c measuredMeshConn) Write(p []byte) (int, error) {
	n, err := c.Conn.Write(p)
	c.total.Add(int64(n))
	return n, err
}

func TestMeshRefreshCost(t *testing.T) {
	actor := fixtureActor(t, "Owner")
	port := stalledModelRegistry(t)
	target := workerFixture(t, actor.person, actor.device, port)
	n, _ := routeFixtureClients(t, actor.person, actor.device, port, &target)
	for _, route := range []string{"direct", "mesh"} {
		t.Run(route, func(t *testing.T) {
			ctx := t.Context()
			var attempts, total atomic.Int64
			dial := func(call context.Context, network, address string) (net.Conn, error) {
				attempts.Add(1)
				var c net.Conn
				var err error
				if route == "mesh" {
					c, err = n.meshDial(call, target.c.Access.Cluster, target.peer.ID)
				} else {
					c, err = new(net.Dialer).DialContext(call, network, address)
				}
				if err != nil {
					return nil, err
				}
				return measuredMeshConn{Conn: c, total: &total}, nil
			}
			start := time.Now()
			c, err := httpapi.OpenRoutedWorker(ctx, target.peer.Address, target.peer.ID, actor.person, actor.device, dial)
			mustInference(t, err)
			_, err = c.Inventory(ctx)
			mustInference(t, err)
			t.Log("login and first inventory", time.Since(start), "attempts", attempts.Load(), "inner bytes", total.Load())
			if attempts.Swap(0) != 3 {
				t.Fatal("unexpected login cost")
			}
			total.Store(0)
			_, err = c.Inventory(ctx)
			mustInference(t, err)
			reply, err := c.Inference(ctx, domain.InferenceCommand{Operation: "status"})
			mustInference(t, err)
			t.Log("warm inventory and status", attempts.Load(), "inner bytes", total.Load())
			if attempts.Swap(0) != 2 || reply.Protocol != 2 {
				t.Fatal("unexpected refresh cost or incompatible worker")
			}
			watch, cancel := context.WithTimeout(ctx, 12*time.Second)
			defer cancel()
			ready, done := make(chan struct{}), make(chan error, 1)
			go func() {
				done <- c.WatchInference(watch, sync.OnceFunc(func() {
					close(ready)
				}))
			}()
			select {
			case <-ready:
			case err = <-done:
				t.Fatal("early subscription close", err)
			case <-watch.Done():
				t.Fatal("no initial signal")
			}
			total.Store(0)
			time.Sleep(2500 * time.Millisecond)
			t.Log("idle 2.5s", attempts.Load(), "subscription dials and", total.Load(), "inner bytes after first signal")
			if attempts.Load() != 1 || total.Load() != 0 {
				t.Error("unexpected quiet watch activity")
			}
			cancel()
			<-done
		})
	}
}
