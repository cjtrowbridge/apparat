// Check the restricted first-pairing control path with a real private socket.
// The disposable receiver stands in for the code exchange tested by HTTP API.
package app

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/config"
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
