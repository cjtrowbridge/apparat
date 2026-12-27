// Check the worker OpenAPI contract against a real pinned session.
// Keep the test inside the disposable claim fixture so no production grants
// or registrations are needed. Never print credentials or response bodies.
package httpapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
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

// Run after the fixture revokes the second device. Only the disposable worker
// is paused. Its owner must retain the participation route for recovery.
func checkWorkerDenials(t *testing.T, admin, revoked *WorkerClient, person *identity.Personal, device *identity.Session) {
	t.Helper()
	data, err := os.ReadFile("../../../docs/openapi/apparat-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Paths map[string]map[string]json.RawMessage
	}
	err = json.Unmarshal(data, &doc)
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	pause, err := person.Propose(device, identity.PolicyEdit{Kind: "device_participation", ID: "fixture-pause", Base: 1, Target: admin.Worker, Cluster: admin.Access.Cluster, Value: "paused"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = admin.Participation(ctx, &pause)
	if err != nil {
		t.Fatal(err)
	}
	locked := workerClaims(nil, identity.NewSession(t.TempDir()), "", ctx)
	const id = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	expand := strings.NewReplacer("{id}", id, "{queue_id}", "aW50ZXJhY3RpdmU", "{lease_id}", id, "{digest}", strings.Repeat("a", 64), "{layer}", strings.Repeat("b", 64))
	examples := map[int]string{
		401: `{"error":"authentication_required"}`,
		403: `{"error":"membership_required"}`,
		423: `"worker participation paused"`,
		503: `{"error":"worker_locked"}`,
	}
	total, sessions := 0, 0
	for pattern, methods := range doc.Paths {
		for verb, raw := range methods {
			if verb == "servers" || verb == "parameters" {
				continue
			}
			var op struct {
				Phase     any `json:"x-phase"`
				Security  []map[string][]string
				Responses map[string]json.RawMessage
			}
			err = json.Unmarshal(raw, &op)
			if err != nil {
				t.Fatal(pattern, err)
			}
			if op.Phase != "worker" {
				continue
			}
			total++
			method, path := strings.ToUpper(verb), expand.Replace(pattern)
			verify := func(code, want int, cache string, body io.Reader) {
				t.Helper()
				if code != want || cache != "no-store" {
					t.Fatalf("%s %s status %d, want %d with no-store", method, pattern, code, want)
				}
				data, readErr := io.ReadAll(io.LimitReader(body, 256))
				if readErr != nil || string(data) != examples[want] {
					t.Fatalf("%s %s unexpected denial body for %d", method, pattern, want)
				}
				if op.Responses[strconv.Itoa(code)] == nil {
					t.Errorf("%s %s missing %d", method, pattern, code)
				}
			}
			rec := httptest.NewRecorder()
			locked.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
			verify(rec.Code, 503, rec.Header().Get("Cache-Control"), rec.Body)
			if len(op.Security) == 0 || op.Security[0]["workerBearer"] == nil {
				continue
			}
			sessions++
			send := func(c *WorkerClient, token string, want int) {
				t.Helper()
				req, err := http.NewRequestWithContext(ctx, method, c.base+path, nil)
				if err != nil {
					t.Fatal(err)
				}
				if token != "" {
					req.Header.Set("Authorization", "Bearer "+token)
				}
				res, err := c.http.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer func() {
					closeErr := res.Body.Close()
					if closeErr != nil {
						t.Error(closeErr)
					}
				}()
				verify(res.StatusCode, want, res.Header.Get("Cache-Control"), res.Body)
			}
			send(admin, "", 401)
			// The wrong client certificate must fail before membership lookup.
			send(revoked, admin.token, 401)
			send(revoked, revoked.token, 403)
			if pattern != "/v1/participation" {
				send(admin, admin.token, 423)
			}
		}
	}
	if total != 44 || sessions != 33 {
		t.Fatalf("worker operations %d, session operations %d", total, sessions)
	}
	_, err = admin.Inventory(ctx)
	if err == nil || !strings.Contains(err.Error(), "Cluster → Devices") || errors.Is(err, ErrDenied) || domain.ContactInterrupted(err) {
		t.Fatal("paused inventory must explain participation without revocation or transport retry", err)
	}
	_, err = admin.Participation(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
}

// Compare top-level names even for optional fields absent from the pinned
// session fixtures. The operation tests exercise actual serialized values.
func TestWorkerSchemaFields(t *testing.T) {
	data, err := os.ReadFile("../../../docs/openapi/apparat-v1.yaml")
	if err != nil {
		t.Fatal(err)
	}
	type schema struct {
		Properties map[string]json.RawMessage
	}
	type body struct {
		Content map[string]struct{ Schema schema }
	}
	var doc struct {
		Components struct{ Schemas map[string]schema }
		Paths      map[string]struct {
			Post struct {
				RequestBody body
				Responses   map[string]body
			}
		}
	}
	err = json.Unmarshal(data, &doc)
	if err != nil {
		t.Fatal(err)
	}
	check := func(name string, value any, fields map[string]json.RawMessage) {
		t.Helper()
		typ := reflect.TypeOf(value)
		count := 0
		for i := range typ.NumField() {
			field := typ.Field(i)
			key, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if !field.IsExported() || key == "-" {
				continue
			}
			if key == "" {
				key = field.Name
			}
			if fields[key] == nil {
				t.Errorf("%s missing field %s", name, key)
			}
			count++
		}
		if count != len(fields) {
			t.Errorf("%s documents %d fields, expected %d", name, len(fields), count)
		}
	}
	for name, value := range map[string]any{
		"InferenceClaim": domain.InferenceClaim{}, "ClaimAnswer": domain.ClaimAnswer{},
		"GlobalChunk": domain.GlobalChunk{},
		"DeviceJob":   persistence.DeviceJob{}, "JobStatus": persistence.JobStatus{},
		"DeviceResult": persistence.DeviceResult{}, "DeviceLease": persistence.DeviceLease{},
		"JobPoll": JobPoll{}, "WorkerAccess": persistence.Access{},
		"DeviceProof": identity.SignedBinding{}, "WorkerLogin": identity.Login{},
		"PolicyProposal": identity.Proposal{}, "PolicyEvent": persistence.PolicyEvent{},
		"PolicyCursor": persistence.PolicyCursor{}, "PolicyPage": persistence.PolicyPage{},
		"HardwareCapacity": domain.HardwareCapacity{}, "ChatModelRef": domain.ModelRef{},
		"ChatModelDefault": domain.ModelDefault{}, "ChatModelCommand": ModelCommand{},
		"ChatModelSettings": domain.ModelSettings{}, "GovernanceView": persistence.GovernanceView{},
		"GitWorkerProject": domain.Project{}, "GitProvider": domain.GitProvider{},
		"GitWorkerRequest": domain.GitRequest{}, "GitWorkerStatus": domain.GitStatus{},
	} {
		check(name, value, doc.Components.Schemas[name].Properties)
	}
	var edit schema
	err = json.Unmarshal(doc.Components.Schemas["PolicyProposal"].Properties["Edit"], &edit)
	if err != nil {
		t.Fatal(err)
	}
	check("PolicyProposal.Edit", identity.PolicyEdit{}, edit.Properties)
	checkRef := func(raw json.RawMessage, name string) {
		t.Helper()
		var ref map[string]string
		if json.Unmarshal(raw, &ref) != nil || ref["$ref"] != "#/components/schemas/"+name {
			t.Errorf("missing schema reference to %s", name)
		}
	}
	checkRef(doc.Components.Schemas["ClaimAnswer"].Properties["Holder"], "InferenceClaim")
	for _, path := range []string{"/v1/inference", "/v1/inference/peer"} {
		op := doc.Paths[path].Post
		checkRef(op.RequestBody.Content["application/json"].Schema.Properties["Claim"], "InferenceClaim")
		checkRef(op.Responses["200"].Content["application/json"].Schema.Properties["Answer"], "ClaimAnswer")
		check(path+" request", domain.InferenceCommand{}, op.RequestBody.Content["application/json"].Schema.Properties)
		check(path+" reply", domain.InferenceReply{}, op.Responses["200"].Content["application/json"].Schema.Properties)
	}
}

func TestDocumentedRecovery(t *testing.T) {
	data, err := os.ReadFile("../../../docs/api.md")
	if err != nil {
		t.Fatal(err)
	}
	_, section, _ := strings.Cut(string(data), "### Synthetic discovery and recovery")
	_, section, _ = strings.Cut(section, "```jsonl\n")
	body, _, _ := strings.Cut(section, "\n```")
	lines := strings.Split(body, "\n")
	if len(lines) != 4 {
		t.Fatal("missing recovery exchange")
	}
	for i, op := range []string{"job-state", "result", "cancel-generation", "result"} {
		r := httptest.NewRequest("POST", "/v1/inference", strings.NewReader(lines[i]))
		r.Header.Set("Content-Type", "application/json")
		var q domain.InferenceCommand
		ok := decodeInference(httptest.NewRecorder(), r, &q)
		if ok != (i < 3) || q.Operation != op || q.ID != "01ARZ3NDEKTSV4RRFFQ69G5FAV" || !domain.ValidID(q.ID) {
			t.Fatal("invalid documented recovery request", i)
		}
	}
}

func TestQueueWireBounds(t *testing.T) {
	const max = 1<<63 - 1
	cursor := persistence.SyncCursor{Revision: 1<<64 - 1, Queues: map[string]int64{}}
	page := persistence.SyncPage{Queues: map[string][]persistence.QueueChange{}, QueueSignature: make([]byte, 64),
		Usage: &domain.DeviceUsage{Prompts: 1<<64 - 1, Tokens: 1<<64 - 1}}
	for i := range 32 {
		pool := strings.Repeat("&", 127) + string(rune('A'+i))
		if i < syncBatchPools {
			cursor.Queues[pool] = max
		}
		for j := range 64 {
			row := persistence.QueueChange{ID: strings.Repeat("<", 127) + string(rune('0'+j)), State: "succeeded", Changed: max, Fence: max, Revision: max - 63 + int64(j)}
			page.Queues[pool] = append(page.Queues[pool], row)
		}
	}
	body, err := json.Marshal(cursor)
	if err != nil || len(body) > 16384 {
		t.Fatal("cursor exceeds request limit", len(body), err)
	}
	err = boundQueueReply(page.Queues)
	if err != nil {
		t.Fatal(err)
	}
	reply, err := json.Marshal(page)
	if err != nil || len(reply) > 1<<20 {
		t.Fatal("queue reply exceeds response limit", len(reply), err)
	}
	t.Logf("escaped request %d bytes, bounded reply %d bytes", len(body), len(reply))
	for pool := range page.Queues {
		page.Queues[pool] = make([]persistence.QueueChange, 64)
	}
	err = boundQueueReply(page.Queues)
	if err != nil {
		t.Fatal(err)
	}
	for _, rows := range page.Queues {
		if len(rows) != 64 {
			t.Fatal("ordinary page unnecessarily shortened")
		}
	}
}
