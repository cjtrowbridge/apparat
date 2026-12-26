// Check the restricted first-pairing control path with a real private socket.
// Test interrupted saves with synthetic approved transfers and a reopened database.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type pairingFixture struct {
	*Runtime
}

func (n *pairingFixture) BeginDesktopSession(ctx context.Context, pid int) (string, func(), error) {
	return n.beginDesktopSession(ctx, pid, func(packet string) string {
		var q struct{ Title string }
		_ = json.Unmarshal([]byte(packet), &q)
		switch q.Title {
		case "Connect Apparat display":
			return `"Allow this client"`
		case "Your Apparat identity":
			return `"Join my existing cluster"`
		case "Join your existing cluster":
			return `"Pair with another device"`
		}
		return "null"
	})
}

func (n *pairingFixture) ReceiveDesktopIdentity(_ context.Context, network, host string) error {
	if network != "fixture" || host != "approved" {
		return errors.New("denied")
	}
	return n.Personal.Create("test", []byte("fixture password"))
}

func TestEnrollmentBoundary(t *testing.T) {
	root, err := os.MkdirTemp("", "pair-")
	mustInference(t, err)
	defer func() {
		_ = os.RemoveAll(root)
	}()
	ctx := t.Context()
	cfg, err := config.Load(config.Options{DefaultMode: config.ModeHeadless, BinaryName: "apparatd", Args: []string{"--runtime-dir", root, "--desktop-service"}})
	mustInference(t, err)
	n, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	mustInference(t, n.Initialize(ctx))
	defer func() {
		mustInference(t, n.Close())
	}()
	mustInference(t, n.Keys.Install(nil, "", "plain", "", "", true))
	service, err := localclient.Publish(ctx, root, &pairingFixture{n})
	mustInference(t, err)
	defer service.Close()
	client, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	control, stop := context.WithCancel(ctx)
	defer stop()
	session, err := client.Unlock(control)
	mustInference(t, err)
	enroll := session.Enrollment(stop)
	if enroll == nil || !enroll.TakePairingDiscoveryRequest() || enroll.TakePairingDiscoveryRequest() {
		t.Fatal("missing or repeated discovery")
	}
	_, _, err = session.ProjectCatalog(ctx)
	if err == nil {
		t.Fatal("personal read before pairing")
	}
	_, err = client.Unlock(ctx)
	if err == nil {
		t.Fatal("parallel enrollment")
	}
	enroll.PairPersonal("fixture", "")
	enroll.PairPersonal("fixture", "denied")
	if enroll.Paired() || n.DirectoryOwner() != "" {
		t.Fatal("unapproved transfer")
	}
	enroll.PairPersonal("fixture", "approved")
	if !enroll.Paired() || control.Err() == nil {
		t.Fatal("expected reauthorization")
	}
	_, _, err = session.ProjectCatalog(ctx)
	if err == nil {
		t.Fatal("transfer elevated a restricted client")
	}
	service.Close()
	if n.DirectoryOwner() != "" || n.Keys.State() != "unlocked" {
		t.Fatal("incorrect post-transfer lock")
	}
}

func TestInterruptedIdentitySave(t *testing.T) {
	ctx := t.Context()
	path, _ := windowFixture(t)
	db := openWindow(t, path).database
	dir := t.TempDir()
	owner := fixtureActor(t, "Owner")
	sender := identity.Fingerprint(owner.device.Public())
	receiver := fixtureDevice(t)
	other := fixtureActor(t, "Other")
	pin := identity.Fingerprint(other.device.Public())
	password := []byte("acceptance fixture password")
	a := domain.ClusterDevice{Host: "fixture", Fingerprint: pin, Cluster: "c", Address: "192.0.2.1:44571"}
	b := a
	b.Fingerprint = sender
	raw, err := owner.person.PairOffer(receiver.Public(), []domain.ClusterDevice{a, b})
	mustInference(t, err)
	if receiveStoppedIdentity(ctx, db, dir, receiver, sender, raw, password) == nil {
		t.Fatal("conflicting worker pins accepted")
	}
	read := func() []byte {
		data, e := os.ReadFile(filepath.Join(dir, "user.json"))
		mustInference(t, e)
		return data
	}
	before := read()
	if !pendingIdentitySave(ctx, db, dir, receiver, sender) || pendingIdentitySave(ctx, db, dir, fixtureDevice(t), sender) {
		t.Fatal("interrupted save not bound to original receiver")
	}
	mustInference(t, db.Close())
	db = openWindow(t, path).database
	workers, err := db.KnownWorkers(ctx, owner.person.Fingerprint())
	mustInference(t, err)
	if len(workers) != 0 {
		t.Fatal("partial directory committed")
	}
	valid, err := owner.person.PairOffer(receiver.Public(), []domain.ClusterDevice{a})
	mustInference(t, err)
	different, err := other.person.PairOffer(receiver.Public(), nil)
	mustInference(t, err)
	if receiveStoppedIdentity(ctx, db, dir, receiver, sender, different, password) == nil ||
		receiveStoppedIdentity(ctx, db, dir, receiver, pin, valid, password) == nil ||
		receiveStoppedIdentity(ctx, db, dir, receiver, sender, valid, []byte("wrong")) == nil {
		t.Fatal("retry accepted changed user, sender or password")
	}
	mustInference(t, receiveStoppedIdentity(ctx, db, dir, receiver, sender, valid, password))
	workers, err = db.KnownWorkers(ctx, owner.person.Fingerprint())
	mustInference(t, err)
	if len(workers) != 1 || workers[0].Fingerprint != pin || !bytes.Equal(before, read()) {
		t.Fatal("directory missing or saved identity replaced")
	}
	if pendingIdentitySave(ctx, db, dir, receiver, sender) || receiveStoppedIdentity(ctx, db, dir, receiver, sender, valid, password) == nil {
		t.Fatal("completed transfer was still pending")
	}
}

// A failure before file installation and a changed receipt at commit must
// both leave the destination without a usable registration.
func TestIdentitySaveReceipt(t *testing.T) {
	ctx := t.Context()
	path, _ := windowFixture(t)
	db := openWindow(t, path).database
	owner := fixtureActor(t, "Owner")
	sender := identity.Fingerprint(owner.device.Public())
	receiver := fixtureDevice(t)
	target := identity.Fingerprint(receiver.Public())
	user := owner.person.Fingerprint()
	directory := []domain.ClusterDevice{{Host: "fixture", Fingerprint: sender, Cluster: "c", Address: "192.0.2.1:44571"}}
	packet, err := owner.person.PairOffer(receiver.Public(), directory)
	mustInference(t, err)
	receiverDir := t.TempDir()
	if receiveStoppedIdentity(ctx, db, receiverDir, receiver, sender, packet, []byte("incorrect")) == nil || db.IdentitySavePending(ctx, sender, target, user) {
		t.Fatal("incorrect password created a pending receipt")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if receiveStoppedIdentity(cancelled, db, receiverDir, receiver, sender, packet, []byte("acceptance fixture password")) == nil {
		t.Fatal("cancelled receipt installed an identity")
	}
	_, err = os.Lstat(filepath.Join(receiverDir, "user.json"))
	if !os.IsNotExist(err) {
		t.Fatal("wrote a personal file without a durable pending record")
	}
	profile, binding, err := owner.person.Credentials(receiver.Public())
	mustInference(t, err)
	mustInference(t, db.BeginIdentitySave(ctx, sender, target, user))
	if db.FinishIdentitySave(ctx, target, profile, binding, directory) == nil || !db.IdentitySavePending(ctx, sender, target, user) {
		t.Fatal("nonmatching sender consumed the pending receipt")
	}
	rows, err := db.KnownWorkers(ctx, user)
	mustInference(t, err)
	if len(rows) != 0 {
		t.Fatal("nonmatching receipt left a partial registration")
	}
}

// Consume the actual Cluster approval using only the receiver's installation
// key, its local password input and the worker directory carried by the reply.
func checkApprovedIdentity(t *testing.T, receiver *identity.Session, sender string, raw []byte, worker inferenceFixture) {
	t.Helper()
	ctx := t.Context()
	path, _ := windowFixture(t)
	db := openWindow(t, path).database
	dir := t.TempDir()
	pass := []byte("acceptance fixture password")
	device := identity.Fingerprint(receiver.Public())
	if bytes.Contains(raw, pass) || device == sender {
		t.Fatal("unexpected identity transfer contents or receiver")
	}
	if receiveStoppedIdentity(ctx, db, dir, fixtureDevice(t), sender, raw, pass) == nil ||
		receiveStoppedIdentity(ctx, db, dir, receiver, sender, raw, []byte("wrong")) == nil {
		t.Fatal("identity accepted by another device or with wrong password")
	}
	file := filepath.Join(dir, "user.json")
	_, err := os.Lstat(file)
	if !os.IsNotExist(err) {
		t.Fatal("rejected transfer wrote personal identity")
	}
	mustInference(t, receiveStoppedIdentity(ctx, db, dir, receiver, sender, raw, pass))
	mustInference(t, db.Close())
	db = openWindow(t, path).database
	saved, err := os.ReadFile(file)
	mustInference(t, err)
	if bytes.Contains(saved, pass) || receiveStoppedIdentity(ctx, db, dir, receiver, sender, raw, pass) == nil {
		t.Fatal("stored plaintext password or accepted completed transfer again")
	}
	person := identity.NewPersonal(dir)
	defer person.Lock()
	mustInference(t, person.Unlock(pass))
	rows, err := db.KnownWorkers(ctx, person.Fingerprint())
	mustInference(t, err)
	if len(rows) != 1 || rows[0].Fingerprint != worker.peer.ID || rows[0].Address != worker.peer.Address || person.Fingerprint() != worker.c.Access.User {
		t.Fatal("approved identity or worker registration missing after reopen")
	}
	client, err := httpapi.OpenWorker(ctx, rows[0].Address, rows[0].Fingerprint, person, receiver)
	mustInference(t, err)
	who, err := client.WhoAmI(ctx)
	mustInference(t, err)
	if who.User != worker.c.Access.User || who.Device != device || who.Cluster != worker.c.Access.Cluster {
		t.Fatal("wrong identity on first authenticated worker read")
	}
}
