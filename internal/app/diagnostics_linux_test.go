// Use the private Unix control socket with a disposable runtime and loopback.
// Require explicit opt-in, stable public identity and fresh credentials on restart.
package app

import (
	"encoding/json"
	"net"
	"net/http"
	"os"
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
