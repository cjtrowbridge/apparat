// Use the private Unix control socket with a disposable runtime and loopback.
// Require explicit opt-in, stable public identity and fresh credentials on restart.
package app

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/localclient"
	"github.com/cjtrowbridge/apparat/internal/config"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func TestLocalDiagnosticService(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	mustInference(t, os.Chmod(root, 0700))
	cfg, err := config.Load(config.Options{Args: []string{"--desktop-service", "--runtime-dir", root}, BinaryName: "apparatd", DefaultMode: config.ModeHeadless})
	mustInference(t, err)
	keys := identity.NewSession(cfg.IdentityDir)
	mustInference(t, keys.Install(nil, "", "plain", "", "", true))
	fingerprint := identity.Fingerprint(keys.Public())
	keys.Lock()
	previous := ""
	client := http.Client{Timeout: 3 * time.Second}
	defer client.CloseIdleConnections()
	for pass := range 2 {
		n, e := NewRuntimeWithConfig(cfg)
		mustInference(t, e)
		mustInference(t, n.Initialize(ctx))
		defer func() {
			_ = n.Close()
		}()
		control, e := localclient.Publish(ctx, root, n)
		mustInference(t, e)
		defer control.Close()
		owner, e := localclient.Discover(root)
		mustInference(t, e)
		if n.Address() != "" {
			t.Fatal("implicit listener")
		}
		if pass == 0 {
			_, e = owner.Diagnostics(ctx, true)
			if e == nil || n.Address() != "" {
				t.Fatal("unapproved loopback")
			}
			active := map[string]bool{diagnosticProfile: true}
			state, e := n.database.InterfaceSelection(ctx, active, nil)
			mustInference(t, e)
			state.Selected = []string{diagnosticProfile}
			_, e = n.database.InterfaceSelection(ctx, active, &state)
			mustInference(t, e)
		}
		address, e := owner.Diagnostics(ctx, false)
		mustInference(t, e)
		if address.Token != "" || address.Address != n.Address() {
			t.Fatal("unexpected credential or listener")
		}
		read := func(path, token string, want int) {
			t.Helper()
			req, e := http.NewRequestWithContext(ctx, "GET", "http://"+address.Address+path, nil)
			mustInference(t, e)
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			response, e := client.Do(req)
			mustInference(t, e)
			defer func() {
				_ = response.Body.Close()
			}()
			if response.StatusCode != want {
				t.Fatal(path, response.StatusCode, want)
			}
			if path == "/v1/identity/public-key" {
				var value map[string]string
				mustInference(t, json.NewDecoder(response.Body).Decode(&value))
				if value["fingerprint"] != fingerprint || len(value) != 4 {
					t.Fatal("device projection mismatch")
				}
			}
		}
		read("/v1/identity/public-key", "", 200)
		read("/v1", previous, 401)
		deadline := time.Now().Add(5 * time.Second)
		for n.Keys.State() != "unlocked" && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		credential, e := owner.Diagnostics(ctx, true)
		mustInference(t, e)
		read("/v1", credential.Token, 200)
		read("/v1/health", credential.Token, 200)
		previous = credential.Token
		if pass == 1 {
			n.Keys.Lock()
			read("/v1/identity/public-key", "", 200)
			read("/v1", credential.Token, 401)
			_, e = owner.Diagnostics(ctx, true)
			if e == nil {
				t.Fatal("minted while locked")
			}
			state, e := n.NetworkInterfaces(ctx, "", nil)
			mustInference(t, e)
			state.Selected = nil
			_, e = n.NetworkInterfaces(ctx, "", &state)
			mustInference(t, e)
			if n.Address() != "" {
				t.Fatal("listener survived withdrawal")
			}
		}
		control.Close()
		mustInference(t, n.Close())
		c, e := net.DialTimeout("tcp", address.Address, time.Second)
		if e == nil {
			_ = c.Close()
			t.Fatal("listener survived shutdown")
		}
	}
}

type diagnosticDisplay struct {
	*fixtureConsent
	reviewed chan bool
}

func (d *diagnosticDisplay) ReviewDiagnosticToken(ctx context.Context, _ identity.Dialog) error {
	d.reviewed <- true
	return d.Runtime.ReviewDiagnosticToken(ctx, func(string) string {
		return "null"
	})
}

func TestLocalDiagnosticReview(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	mustInference(t, os.Chmod(root, 0700))
	cfg, err := config.Load(config.Options{Args: []string{"--desktop-service", "--runtime-dir", root}, BinaryName: "apparatd", DefaultMode: config.ModeHeadless})
	mustInference(t, err)
	n, err := NewRuntimeWithConfig(cfg)
	mustInference(t, err)
	mustInference(t, n.Initialize(ctx))
	defer func() {
		_ = n.Close()
	}()
	mustInference(t, n.Keys.Install(nil, "", "plain", "", "", true))
	password := []byte("test only")
	mustInference(t, n.Personal.Create("Fixture", password))
	grant := func(enable bool) {
		active := map[string]bool{diagnosticProfile: true}
		state, e := n.database.InterfaceSelection(ctx, active, nil)
		mustInference(t, e)
		state.Selected = []string{}
		if enable {
			state.Selected = []string{diagnosticProfile}
		}
		_, e = n.database.InterfaceSelection(ctx, active, &state)
		mustInference(t, e)
	}
	var token, last string
	var beforeApproval func()
	accept := false
	dialog := func(packet string) string {
		var request struct{ Op, Message string }
		mustInference(t, json.Unmarshal([]byte(packet), &request))
		last = request.Op
		switch last {
		case "choose":
			if beforeApproval != nil {
				beforeApproval()
			}
			if accept {
				return `"Issue read token"`
			}
		case "diagnostic-token":
			lines := strings.Split(request.Message, "\n\n")
			if len(lines) != 3 || lines[1] != "http://"+n.Address() || len(lines[2]) != 43 {
				t.Fatal("invalid private notice")
			}
			token = lines[2]
		case "notice":
		default:
			t.Fatal("unexpected prompt")
		}
		return "null"
	}
	err = n.ReviewDiagnosticToken(ctx, dialog)
	if err == nil || last != "notice" || n.Address() != "" {
		t.Fatal("missing grant")
	}
	grant(true)
	mustInference(t, n.ReviewDiagnosticToken(ctx, dialog))
	if last != "choose" || n.Address() != "" {
		t.Fatal("cancelled review opened listener")
	}
	accept = true
	beforeApproval = func() {
		grant(false)
	}
	err = n.ReviewDiagnosticToken(ctx, dialog)
	if err == nil || token != "" || n.Address() != "" {
		t.Fatal("withdrawal during approval")
	}
	grant(true)
	beforeApproval = func() {
		grant(false)
		grant(true)
	}
	err = n.ReviewDiagnosticToken(ctx, dialog)
	if err == nil || token != "" || n.Address() != "" {
		t.Fatal("approval survived loopback replacement")
	}
	beforeApproval = func() {
		n.Personal.Lock()
		mustInference(t, n.Personal.Unlock(password))
	}
	err = n.ReviewDiagnosticToken(ctx, dialog)
	if err == nil || token != "" {
		t.Fatal("approval survived re-unlock")
	}
	beforeApproval = nil
	mustInference(t, n.ReviewDiagnosticToken(ctx, dialog))
	if last != "diagnostic-token" {
		t.Fatal("missing private notice")
	}
	read := func(want int) {
		req, e := http.NewRequestWithContext(ctx, "GET", "http://"+n.Address()+"/v1", nil)
		mustInference(t, e)
		req.Header.Set("Authorization", "Bearer "+token)
		response, e := http.DefaultClient.Do(req)
		mustInference(t, e)
		_ = response.Body.Close()
		if response.StatusCode != want {
			t.Fatal("unexpected read status", response.StatusCode)
		}
	}
	read(200)
	grant(false)
	grant(true)
	n.checkDiagnostics(ctx)
	if n.Address() != "" {
		t.Fatal("listener survived loopback replacement")
	}
	_, _, err = n.LocalDiagnostics(ctx, false)
	mustInference(t, err)
	read(401)
	mustInference(t, n.ReviewDiagnosticToken(ctx, dialog))
	read(200)
	display := &diagnosticDisplay{&fixtureConsent{Runtime: n}, make(chan bool, 2)}
	display.approved.Store(true)
	server, err := localclient.Publish(ctx, root, display)
	mustInference(t, err)
	defer server.Close()
	client, err := localclient.Attach(ctx, root)
	mustInference(t, err)
	session, stop := context.WithCancel(ctx)
	defer stop()
	personal, err := client.Unlock(session)
	mustInference(t, err)
	mustInference(t, personal.ReviewLocalDiagnostics(ctx))
	if len(display.reviewed) != 1 {
		t.Fatal("missing local review")
	}
	read(200)
	stop()
	err = personal.ReviewLocalDiagnostics(ctx)
	if err == nil || len(display.reviewed) != 1 {
		t.Fatal("expired lease opened review")
	}
	n.Personal.Lock()
	read(401)
	mustInference(t, n.Personal.Unlock(password))
	read(401)
}
