// Check the worker OpenAPI contract against a real pinned session.
// Keep the test inside the disposable claim fixture so no production grants
// or registrations are needed. Never print credentials or response bodies.
package httpapi

import (
	"encoding/json"
	"os"
	"runtime"
	"testing"

	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func checkWorkerContract(t *testing.T, client *WorkerClient, db *persistence.DB, owner *identity.Personal, phone *identity.Session) {
	t.Helper()
	data, err := os.ReadFile("../../../docs/openapi/apparat-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var contract map[string]any
	err = json.Unmarshal(data, &contract)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	check := func(path string, q any) any {
		t.Helper()
		method, key := "GET", "get"
		if q != nil {
			method, key = "POST", "post"
		}
		entry := contract["paths"].(map[string]any)[path].(map[string]any)
		op := entry[key].(map[string]any)
		schema := func(body any) map[string]any {
			content := body.(map[string]any)["content"].(map[string]any)
			return content["application/json"].(map[string]any)["schema"].(map[string]any)
		}
		if q != nil {
			wire, err := json.Marshal(q)
			if err != nil {
				t.Fatal(err)
			}
			var request any
			err = json.Unmarshal(wire, &request)
			if err != nil {
				t.Fatal(err)
			}
			validateSchema(t, contract, schema(op["requestBody"]), request)
		}
		var reply any
		err := client.call(ctx, method, path, q, &reply)
		if err != nil {
			t.Fatal(path, err)
		}
		validateSchema(t, contract, schema(op["responses"].(map[string]any)["200"]), reply)
		return reply
	}
	check("/v1/public-key", nil)
	challenge := check("/v1/auth/challenge", nil).(map[string]any)
	if challenge["worker"] != client.Worker {
		t.Fatal("unexpected challenge issuer")
	}
	login, err := owner.SignLogin(phone, client.Worker, challenge["challenge"].(string), runtime.GOOS)
	if err != nil {
		t.Fatal(err)
	}
	session := check("/v1/auth", login).(map[string]any)
	if session["token"] == "" || session["access"].(map[string]any)["Device"] != client.Access.Device {
		t.Fatal("missing device-bound session")
	}
	for _, path := range []string{"/v1/me", "/v1/participation", "/v1/admin/view"} {
		check(path, nil)
	}
	check("/v1/admin/policy", persistence.PolicyCursor{})
	check("/v1/chat/models", ModelCommand{Action: "read"})
	check("/v1/inventory/hardware", domain.HardwareCapacity{Cores: 1, Threads: 2, INT8: 1.25})
	const pool = "interactive"
	check("/v1/tasks/submit", TaskRequest{Pool: pool, ID: "contract", Prompt: "fixture"})
	check("/v1/tasks/changes", TaskRequest{Pool: pool})
	check("/v1/tasks/result", TaskRequest{Pool: pool, ID: "contract"})
	err = db.SubmitHash(ctx, client.Access, pool, "pending", "fixture")
	if err != nil {
		t.Fatal(err)
	}
	check("/v1/tasks/cancel", TaskRequest{Pool: pool, ID: "pending"})
}

func TestDirectJobContract(t *testing.T) {
	data, err := os.ReadFile("../../../docs/openapi/apparat-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	err = json.Unmarshal(data, &doc)
	if err != nil {
		t.Fatal(err)
	}
	result := persistence.DeviceResult{Key: []byte("key"), Signature: []byte("signature")}
	samples := map[string]any{
		"DeviceJob":       persistence.DeviceJob{},
		"JobStatus":       persistence.JobStatus{Result: &result},
		"JobPoll":         JobPoll{},
		"DeviceLease":     persistence.DeviceLease{},
		"LeaseHeartbeat":  LeaseUpdate{},
		"LeaseCompletion": LeaseUpdate{Result: &result},
	}
	for name, sample := range samples {
		raw, e := json.Marshal(sample)
		if e != nil {
			t.Fatal(e)
		}
		var wire any
		e = json.Unmarshal(raw, &wire)
		if e != nil {
			t.Fatal(e)
		}
		validateSchema(t, doc, map[string]any{"$ref": "#/components/schemas/" + name}, wire)
	}
}
