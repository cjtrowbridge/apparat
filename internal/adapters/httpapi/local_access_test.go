// Verify every diagnostic route through the same credential boundary.
// Use disposable installation keys and never include credentials in failures.
package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/identity"
)

func accessFixture(t *testing.T) (*LocalAccess, string) {
	t.Helper()
	keys := identity.NewSession(t.TempDir())
	err := keys.Install(nil, "", "plain", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	a := NewLocalAccess(keys, nil, func(context.Context) bool {
		return true
	})
	token, err := a.Issue(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return a, token
}

func authorizedHandler(t *testing.T, q Queries) http.Handler {
	t.Helper()
	a, token := accessFixture(t)
	handler := Handler(q, a)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		r.RemoteAddr = "127.0.0.1:30100"
		r.Header.Set("Authorization", "Bearer "+token)
		handler.ServeHTTP(w, r)
	})
}

func TestLocalCredentials(t *testing.T) {
	a, token := accessFixture(t)
	h := Handler(fixture{}, a)
	check := func(path string, want int, headers ...string) {
		t.Helper()
		r := httptest.NewRequest("GET", path, nil)
		r.RemoteAddr = "[::1]:30100"
		for _, value := range headers {
			r.Header.Add("Authorization", value)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != "application/json" || w.Header().Get("X-Request-ID") == "" || strings.Contains(w.Body.String(), token) {
			t.Fatal("invalid diagnostic response", w.Code, want)
		}
		if want == 401 && w.Header().Get("WWW-Authenticate") != "Bearer" {
			t.Fatal("missing challenge")
		}
		if want != 200 {
			var result struct {
				Error struct{ Code, Message string }
			}
			if json.Unmarshal(w.Body.Bytes(), &result) != nil || result.Error.Code == "" || result.Error.Message == "" {
				t.Fatal("unsafe error shape")
			}
			if want == 401 && (result.Error.Code != "authentication_required" || result.Error.Message != "Authentication is needed to use the API.") {
				t.Fatal("incorrect authentication response")
			}
		}
	}
	bearer := "Bearer " + token
	for _, path := range []string{"/v1", "/v1/health", "/v1/services", "/v1/absent", "/v1?token=" + token} {
		check(path, 401)
		check(path, 401, "Bearer invalid")
		check(path, 401, bearer, bearer)
	}
	check("/v1", 200, bearer)
	check("/v1/identity/public-key", 200)
	check("/v1/identity/public-key", 200, bearer)
	check("/v1/absent", 404, bearer)
	a.read = false
	check("/v1/health", 403, bearer)
	a.read = true
	now := time.Now()
	a.now = func() time.Time {
		return now
	}
	now = now.Add(5 * time.Minute)
	check("/v1", 401, bearer)
	rotated, err := a.Issue(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	check("/v1", 401, bearer)
	bearer = "Bearer " + rotated
	check("/v1", 200, bearer)
	a.keys.Lock()
	check("/v1/identity/public-key", 200)
	check("/v1", 401, bearer)
	_, err = a.Issue(t.Context())
	if err == nil {
		t.Fatal("issued token while locked")
	}
	err = a.keys.Unlock("")
	if err != nil {
		t.Fatal(err)
	}
	check("/v1", 401, bearer)
}

func TestLocalDiagnosticOwner(t *testing.T) {
	keys := identity.NewSession(t.TempDir())
	owner := identity.NewPersonal(t.TempDir())
	err := keys.Install(nil, "", "password", "disposable fixture password", "", true)
	if err != nil {
		t.Fatal(err)
	}
	access := NewLocalAccess(keys, owner, func(context.Context) bool {
		return true
	})
	_, err = access.Issue(t.Context())
	if err == nil {
		t.Fatal("device key alone authorized an encrypted installation")
	}
	password := []byte("fixture owner password")
	err = owner.Create("Fixture", password)
	if err != nil {
		t.Fatal(err)
	}
	token, err := access.Issue(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest("GET", "/v1/health", nil)
	r.RemoteAddr = "127.0.0.1:5000"
	r.Header.Set("Authorization", "Bearer "+token)
	h := Handler(fixture{}, access)
	check := func(want int) {
		t.Helper()
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal("unexpected owner authorization", w.Code)
		}
	}
	check(200)
	owner.Lock()
	check(401)
	err = owner.Unlock(password)
	if err != nil {
		t.Fatal(err)
	}
	check(401)
}

func TestLocalDiagnosticManifest(t *testing.T) {
	root := t.TempDir()
	keys := identity.NewSession(root)
	access := NewLocalAccess(keys, nil, func(context.Context) bool {
		return true
	})
	h := Handler(fixture{}, access)
	check := func() {
		t.Helper()
		r := httptest.NewRequest("GET", "/v1/identity/public-key", nil)
		r.RemoteAddr = "127.0.0.1:5000"
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 503 || !strings.Contains(w.Body.String(), "identity_unavailable") || strings.Contains(w.Body.String(), "fingerprint") {
			t.Fatal("unavailable identity exposed")
		}
	}
	check()
	err := keys.Install(nil, "", "plain", "", "", true)
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join(root, "pair-*", "device.manifest.json"))
	if err != nil || len(paths) != 1 {
		t.Fatal("missing fixture manifest")
	}
	err = identity.RevokeManifest(paths[0])
	if err != nil {
		t.Fatal(err)
	}
	check()
	err = os.WriteFile(paths[0], []byte("{"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	check()
}
