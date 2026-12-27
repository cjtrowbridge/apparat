//go:build linux && !android

// Run one member of a disposable five-host queue in a loopback-only namespace.
// The external driver forwards only the private listeners and public setup data.
package app

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type rolePlan struct {
	Owner, Sender, Relay string
	Workers              [3]string
	Grant                relayGrant
	Client               bool
}

func roleAddress(role int) string {
	return net.JoinHostPort("127.0.0.1", strconv.Itoa(47100+role))
}

func TestMeshQueueRole(t *testing.T) {
	raw := os.Getenv("APPARAT_TEST_QUEUE_ROLE")
	if raw == "" {
		t.Skip("requires five private Linux network namespaces")
	}
	role, err := strconv.Atoi(raw)
	mustInference(t, err)
	devices, err := net.Interfaces()
	mustInference(t, err)
	if role < 0 || role > 4 || len(devices) != 1 || devices[0].Name != "lo" {
		t.Fatal("expected one private loopback interface and a role from 0 through 4")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	db, err := persistence.Open(ctx, filepath.Join(t.TempDir(), "queue.db"))
	mustInference(t, err)
	defer func() {
		mustInference(t, db.Close())
	}()
	mustInference(t, db.Migrate(ctx))
	n := &Runtime{database: db, Keys: fixtureDevice(t), Personal: identity.NewPersonal(t.TempDir()), state: "ready"}
	if role == 0 {
		mustInference(t, n.Personal.Create("Fixture", []byte("fixture password")))
	}
	self := identity.Fingerprint(n.Keys.Public())
	fmt.Println("identity", self, n.Personal.Fingerprint())
	scanner := bufio.NewScanner(os.Stdin)
	if !scanner.Scan() {
		t.Fatal("missing role plan")
	}
	var plan rolePlan
	mustInference(t, json.Unmarshal(scanner.Bytes(), &plan))
	roster := domain.InferenceRoster{Cluster: identity.ClaimDigest("apparat/personal-cluster/v1/" + plan.Owner)}
	n.mesh.fixture = map[string]string{}
	for i, pin := range plan.Workers {
		address := roleAddress(i + 2)
		roster.Peers = append(roster.Peers, domain.InferencePeer{ID: pin, Address: address})
		if role == 1 {
			n.mesh.fixture[pin] = address
		}
	}
	if role == 0 {
		serveQueueSender(t, ctx, n, plan, roster, scanner)
		return
	}
	l, err := net.Listen("tcp", roleAddress(role))
	mustInference(t, err)
	if role == 1 {
		if !plan.Grant.valid(self, plan.Sender) || plan.Grant.Scope.Owner != plan.Owner {
			t.Fatal("unverified fixture grant")
		}
		for _, target := range plan.Grant.Scope.Targets {
			if n.mesh.fixture[target.Worker] != target.Address {
				t.Fatal("grant outside fixture")
			}
		}
		data, e := json.Marshal(plan.Grant)
		mustInference(t, e)
		mustInference(t, db.InstallRelay(ctx, "", string(data)))
		n.config.DesktopService = true
		done := make(chan struct{})
		go func() {
			defer close(done)
			n.acceptMesh(ctx, l)
		}()
		defer func() {
			cancel()
			<-done
		}()
		fmt.Println("ready")
		for scanner.Scan() {
			switch scanner.Text() {
			case "lock":
				n.Keys.Lock()
			case "unlock":
				mustInference(t, n.Keys.Unlock(""))
			case "end":
				return
			default:
				t.Fatal("unknown relay action")
			}
			fmt.Println("ok")
		}
		t.Fatal("relay driver lost")
	}
	mustInference(t, roster.Validate(self))
	mustInference(t, db.ConfirmOwner(ctx, self, plan.Owner))
	provider := newPriorityProvider(t, "fixture", "chosen")
	monitor := inventory.New(provider.port, db.SaveOllamaPort, db.CPUBaseline)
	_, err = monitor.Refresh(ctx, provider.port)
	mustInference(t, err)
	pool, err := newInferencePool(ctx, db, n.Keys, monitor)
	mustInference(t, err)
	pool.runtime = n
	n.inference = pool
	n.config.RootDir = t.TempDir()
	n.config.ArtifactsDir = t.TempDir()
	server := httpapi.ServeWorkerListener(l, n.config.ArtifactsDir, db, n.Keys, httpapi.WorkerSurface{Inventory: monitor, Inference: pool, Workspace: n.serveWorkspace})
	defer func() {
		mustInference(t, server.Close())
	}()
	serveQueueWorker(t, ctx, n, provider, scanner)
}

func serveQueueWorker(t *testing.T, ctx context.Context, n *Runtime, p *priorityProvider, scanner *bufio.Scanner) {
	t.Helper()
	pool := n.inference
	done := make(chan bool, 1)
	fmt.Println("ready")
	for scanner.Scan() {
		cmd := scanner.Text()
		switch cmd {
		case "drive":
			work, err := n.database.ChatWork(ctx)
			mustInference(t, err)
			if len(work) != 1 {
				t.Fatal("expected one session")
			}
			n.reconcileChatWork(ctx, work[0])
			session, err := n.Chat(ctx, work[0].Project, work[0].Session)
			mustInference(t, err)
			if len(session.Turns) != 1 || len(session.Turns[0].Steps) != 1 {
				t.Fatal("unexpected generation count")
			}
			fmt.Println("job", session.Turns[0].Steps[0].Job)
			continue
		case "dispatch":
			go func() {
				done <- pool.dispatchNext(ctx)
			}()
			select {
			case <-p.entered:
			case <-done:
				t.Fatal("dispatch ended before provider entry")
			case <-time.After(12 * time.Second):
				t.Fatal("dispatch timed out")
			}
		case "release", "cancelled":
			if cmd == "release" {
				p.release()
			}
			select {
			case success := <-done:
				if !success || p.calls.Load() != 1 {
					t.Fatal("dispatch failed or repeated")
				}
			case <-time.After(12 * time.Second):
				t.Fatal("dispatch did not finish")
			}
		case "blocked":
			if pool.dispatchNext(ctx) || p.calls.Load() != 0 {
				t.Fatal("unexpected provider start")
			}
		case "deliver":
			pool.deliverPendingResults(ctx)
			if pool.deliverPendingResults(ctx) {
				t.Fatal("result delivered twice")
			}
		case "end":
			mustInference(t, n.database.Integrity(ctx))
			fmt.Println("calls", p.calls.Load())
			return
		default:
			t.Fatal("unknown worker action")
		}
		fmt.Println("ok")
	}
	t.Fatal("worker driver lost")
}

func serveQueueSender(t *testing.T, ctx context.Context, n *Runtime, plan rolePlan, r domain.InferenceRoster, scanner *bufio.Scanner) {
	t.Helper()
	var targets []relayTarget
	access := persistence.Access{User: plan.Owner, Device: plan.Sender, Cluster: r.Cluster}
	mustInference(t, n.database.RememberGUIPeer(ctx, plan.Owner, domain.PoolDevice{ID: plan.Relay, Host: "relay", OS: "linux"}))
	n.mesh.fixture[plan.Relay] = roleAddress(1)
	var devices []domain.ClusterDevice
	for i, peer := range r.Peers {
		targets = append(targets, relayTarget{r.Cluster, peer.ID, peer.Address, []string{plan.Sender}})
		addr := net.JoinHostPort("127.0.0.1", strconv.Itoa(i+1))
		mustInference(t, n.database.SaveWorkerAccess(ctx, peer.ID, addr, peer.ID, access))
		devices = append(devices, domain.ClusterDevice{Fingerprint: peer.ID, Cluster: r.Cluster, Address: addr})
	}
	grant, err := n.signRelay(plan.Owner, plan.Relay, targets)
	mustInference(t, err)
	data, err := json.Marshal(grant)
	mustInference(t, err)
	fmt.Println("grant", string(data))
	var clients []*httpapi.WorkerClient
	var id string
	for attempts := 0; attempts < 100; attempts++ {
		id, err = domain.NewID(time.Now(), nil)
		mustInference(t, err)
		if r.GlobalWriter(plan.Owner, id) == plan.Workers[0] {
			break
		}
	}
	if r.GlobalWriter(plan.Owner, id) != plan.Workers[0] {
		t.Fatal("session home selection failed")
	}
	ref := domain.ModelRef{Provider: "ollama", Name: "fixture", Digest: "chosen"}
	packet := domain.ChatRequest{ChatAddress: domain.ChatAddress{Session: id, Turn: id}, Job: id, Model: ref, MaxOutputTokens: 128, Messages: []domain.ChatMessage{{Role: "user", Text: "Reply OK."}}}
	submit := domain.InferenceCommand{Operation: "submit", Job: domain.InferenceJob{Owner: plan.Sender, User: plan.Owner, Revision: r.Revision(), Pool: "Chat Pool", Packet: packet}}
	job := id
	var claim domain.InferenceClaim
	for scanner.Scan() {
		cmd := scanner.Text()
		switch cmd {
		case "open":
			for i, w := range devices {
				c, e := n.openWorkerPaths(ctx, w)
				mustInference(t, e)
				if c.Access.User != plan.Owner || c.Access.Device != plan.Sender || c.Worker != plan.Workers[i] {
					t.Fatal("caller or destination changed")
				}
				_, e = c.Inference(ctx, domain.InferenceCommand{Operation: "status", Roster: r})
				mustInference(t, e)
				clients = append(clients, c)
			}
		case "partial", "admit":
			for i, c := range clients {
				if cmd == "partial" && i == 2 {
					continue
				}
				_, err = c.Inference(ctx, submit)
				mustInference(t, err)
			}
		case "post":
			g := domain.GlobalRequest{Session: id, Turn: id, Title: "Handoff", Input: "Reply OK.", Model: ref}
			_, err = clients[0].Inference(ctx, domain.InferenceCommand{Operation: "global-post", Global: g})
			mustInference(t, err)
		case "job":
			if !scanner.Scan() || !domain.ValidID(scanner.Text()) {
				t.Fatal("missing job")
			}
			job = scanner.Text()
		case "waiting":
			v, e := clients[1].Inference(ctx, domain.InferenceCommand{Operation: "job-state", ID: job})
			mustInference(t, e)
			if v.State != "queued" || len(v.Status.Awaiting) != 1 || v.Status.Awaiting[0] != plan.Workers[2] {
				t.Fatal("missing third voter was not reported")
			}
		case "running":
			v, e := clients[1].Inference(ctx, domain.InferenceCommand{Operation: "task", ID: job})
			mustInference(t, e)
			if v.Task == nil || v.Task.Claim.Executor != plan.Workers[1] || v.Task.Claim.Revision != r.Revision() || v.Task.Output != nil {
				t.Fatal("wrong executor or claim")
			}
			claim = v.Task.Claim
		case "offline":
			for _, c := range clients {
				_, err = c.Inference(ctx, domain.InferenceCommand{Operation: "task", ID: job})
				if err == nil {
					t.Fatal("read bypassed the locked relay")
				}
			}
		case "stop":
			g := domain.GlobalRequest{Session: id, Turn: id, Thinking: "false"}
			_, err = clients[0].Inference(ctx, domain.InferenceCommand{Operation: "global-control", Global: g})
			mustInference(t, err)
		case "finished", "stopped":
			finish, text := "stop", "OK"
			if cmd == "stopped" {
				finish, text = "cancelled", ""
			}
			expectedOwner := plan.Workers[0]
			if plan.Client {
				expectedOwner = plan.Sender
			}
			if !plan.Client {
				g := domain.GlobalRequest{Session: id}
				v, e := clients[0].Inference(ctx, domain.InferenceCommand{Operation: "global-get", Global: g})
				mustInference(t, e)
				stopped := ""
				if cmd == "stopped" {
					stopped = domain.UserStopped
				}
				if v.Artifact == nil || len(v.Artifact.Session.Turns) != 1 || v.Artifact.Session.Turns[0].Reply != text || v.Artifact.Session.Turns[0].Stopped != stopped {
					t.Fatal("session home disagrees with expected outcome")
				}
			}
			digest := ""
			for i, c := range clients {
				v, e := c.Inference(ctx, domain.InferenceCommand{Operation: "task", ID: job})
				mustInference(t, e)
				if v.State != "finished" || v.Task == nil || v.Task.Claim != claim || v.Task.Job.Owner != expectedOwner || v.Task.Output == nil || v.Task.Output.Finish != finish || v.Task.Output.Text != text {
					t.Fatal("inconsistent outcome", i, v.State)
				}
				got := domain.InferenceDigest(v.Task.Output)
				if digest != "" && digest != got {
					t.Fatal("output mismatch")
				}
				digest = got
			}
		case "end":
			return
		default:
			t.Fatal("unknown sender action")
		}
		fmt.Println("ok")
	}
	t.Fatal("sender driver lost")
}
