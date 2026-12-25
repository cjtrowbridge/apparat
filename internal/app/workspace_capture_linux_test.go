//go:build linux && !android

// Compare separate routed workspace readers and inspect their private capture
// files. Only the synthetic owner has access to this temporary checkout.
package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/telemetry"
	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestMeshConcurrentWorkspace(t *testing.T) {
	ctx := t.Context()
	n, _, owner, id, root, _ := meshWorkspace(t)
	provider := newPriorityProvider(t, "fixture", "chosen")
	target := owner
	other, _ := routeFixtureClients(t, n.Personal, fixtureDevice(t), provider.port, &target)
	if target.c.Access.Device == owner.c.Access.Device {
		t.Fatal("shared device identity")
	}
	display, _ := attachFixture(t, other, displayRoot(t))
	calls := []workspaceCall{n.Workspace, display.Workspace}
	path := filepath.Join(root, "shared.txt")
	mustInference(t, os.WriteFile(path, []byte("initial"), 0600))
	read := domain.WorkspaceRequest{ProjectID: id, Action: "read", Path: filepath.Base(path)}
	view, err := calls[0](ctx, read)
	mustInference(t, err)
	start := make(chan struct{})
	var workers sync.WaitGroup
	times := [2][]time.Duration{}
	for i, call := range calls {
		workers.Go(func() {
			<-start
			for range 32 {
				begin := time.Now()
				v, e := call(ctx, read)
				if e != nil || v.Text != "initial" || v.Base != view.Base || v.ReadOnly {
					t.Error("read changed before first edit", i, e)
					return
				}
				times[i] = append(times[i], time.Since(begin))
			}
		})
	}
	close(start)
	workers.Wait()
	for i, elapsed := range times {
		if len(elapsed) != 32 {
			t.Fatal("missing concurrent reads")
		}
		slices.Sort(elapsed)
		t.Log("client", i, "32 reads median", elapsed[15], "p95", elapsed[30])
	}
	var saves [2]domain.WorkspaceRequest
	var failures [2]error
	release := make(chan struct{})
	for i, call := range calls {
		save := read
		save.ID, err = domain.NewID(time.Now(), nil)
		mustInference(t, err)
		save.Action, save.Base, save.Text = "save", view.Base, fmt.Sprintf("edit-%d", i)
		saves[i] = save
		workers.Go(func() {
			<-release
			_, failures[i] = call(ctx, save)
		})
	}
	close(release)
	workers.Wait()
	if (failures[0] == nil) == (failures[1] == nil) {
		t.Fatal("edits from a shared base need exactly one winner", failures)
	}
	winner := 0
	if failures[0] != nil {
		winner = 1
	}
	loser := 1 - winner
	_, err = calls[winner](ctx, saves[winner])
	mustInference(t, err)
	data, err := os.ReadFile(path)
	mustInference(t, err)
	if string(data) != saves[winner].Text {
		t.Fatal("duplicate save changed owner contents")
	}
	draft, err := calls[loser](ctx, read)
	mustInference(t, err)
	if !draft.Editing || draft.Text != saves[loser].Text || draft.Base != view.Base {
		t.Fatal("conflicting draft lost")
	}
	compare := read
	compare.Action = "compare"
	observed, err := calls[loser](ctx, compare)
	mustInference(t, err)
	if observed.ComparedBase == "" || !strings.Contains(observed.Report, saves[winner].Text) || observed.Text != draft.Text {
		t.Fatal("owner and draft not available for conflict recovery")
	}
}

type captureExport struct {
	ProjectDocuments
	path string
}

func (c *captureExport) ExportCapture(path string) error {
	c.path = path
	return errors.New("fixture export cancelled")
}

func TestMeshWorkspaceCapture(t *testing.T) {
	ctx := t.Context()
	n, relay, owner, id, root, _ := meshWorkspace(t)
	n.config.RootDir = t.TempDir()
	_, err := owner.c.Sync(ctx, n.database)
	mustInference(t, err)
	const private = "private-capture-fixture"
	mustInference(t, os.WriteFile(filepath.Join(root, private), []byte(private), 0600))
	correlation, err := domain.NewID(time.Now(), nil)
	mustInference(t, err)
	_, err = n.Workspace(ctx, domain.WorkspaceRequest{ProjectID: id, Path: private, Action: "read", Correlation: correlation})
	mustInference(t, err)
	page := func(node *Runtime, target string) domain.ClusterPage {
		t.Helper()
		v, e := node.ClusterPage(ctx, domain.ClusterRoute{Page: "performance", Target: target})
		mustInference(t, e)
		return v
	}
	action := func(p domain.ClusterPage, label string) domain.ClusterOption {
		t.Helper()
		for _, o := range p.Options {
			if strings.HasPrefix(o.Label, label) && o.Run != nil {
				return o
			}
		}
		t.Fatal("missing capture action", label)
		return domain.ClusterOption{}
	}
	save := action(page(n, ""), "Save capture with ")
	mustInference(t, save.Run(ctx, ""))
	find := func(pattern string) string {
		t.Helper()
		paths, e := filepath.Glob(filepath.Join(n.captureDir(), pattern))
		mustInference(t, e)
		if len(paths) != 1 {
			t.Fatal("unexpected capture count", pattern, len(paths))
		}
		return paths[0]
	}
	pair := find("paired-*.ndjson")
	data, err := os.ReadFile(pair)
	mustInference(t, err)
	if bytes.Contains(data, []byte(private)) {
		t.Fatal("private file contents or path in telemetry")
	}
	headers := 0
	var matched []int
	for _, line := range bytes.Split(bytes.TrimSpace(data), []byte("\n")) {
		var row struct {
			Schema int
			telemetry.Event
		}
		mustInference(t, json.Unmarshal(line, &row))
		if row.Schema == 1 {
			headers++
		}
		if row.Operation == "read" && row.Correlation == correlation {
			matched = append(matched, headers)
		}
	}
	if headers != 2 || !slices.Equal(matched, []int{1, 2}) {
		t.Fatal("unmatched client and owner events", headers, matched)
	}
	relay.Keys.Lock()
	err = save.Run(ctx, "")
	if err == nil || !strings.Contains(err.Error(), "local capture") {
		t.Fatal("unavailable peer reported paired success", err)
	}
	find("capture-*.ndjson")
	start := action(page(n, ""), "Record a diagnostic session")
	mustInference(t, start.Run(ctx, ""))
	if start.Run(ctx, "") == nil {
		t.Fatal("two recorders started")
	}
	n.stopCapture()
	find("session-*.ndjson")
	export := new(captureExport)
	reopened := &Runtime{documents: export}
	reopened.config.RootDir = n.config.RootDir
	history := page(reopened, filepath.Base(pair))
	if history.Detail == "" || !strings.Contains(history.Detail, correlation) {
		t.Fatal("capture unavailable after reopen")
	}
	err = action(history, "Export capture").Run(ctx, "")
	if err == nil || export.path != pair {
		t.Fatal("cancelled export reported success or wrong target")
	}
	after, err := os.ReadFile(pair)
	mustInference(t, err)
	if !bytes.Equal(data, after) {
		t.Fatal("export changed saved capture")
	}
}

func TestMeshTaskHistory(t *testing.T) {
	ctx := t.Context()
	n, _, owner, id, root, _ := meshWorkspace(t)
	_, project, _ := strings.Cut(id, "/")
	local := owner.p.runtime
	write := func(path, text string) {
		t.Helper()
		path = filepath.Join(root, path)
		mustInference(t, os.MkdirAll(filepath.Dir(path), 0700))
		mustInference(t, os.WriteFile(path, []byte(text), 0600))
	}
	write(".apparat/tasks.json", `{"version":1,"tasks":[
		{"id":"snapshot","label":"private-label","enabled":true,"action":"snapshot-text","path":"private-input"},
		{"id":"unsupported","action":"custom","enabled":true}]}`)
	var labels []string
	for i := range 32 {
		labels = append(labels, fmt.Sprintf(`{"label":"fixture-%d"}`, i))
	}
	write(".vscode/tasks.json", "{// JSONC\n\"tasks\":["+strings.Join(labels, ",")+",]}")
	write(".vscode/launch.json", `{"configurations":[{"name":"fixture launch"}]}`)
	catalog := domain.WorkspaceRequest{ProjectID: id, Path: ".", Action: "tasks"}
	page, err := n.Workspace(ctx, catalog)
	mustInference(t, err)
	if len(page.Choices) != 32 || page.Choices[0].ID != "snapshot" || page.Cursor != "32" || !strings.Contains(page.Report, "unavailable") {
		t.Fatal("missing task group, reason or page boundary")
	}
	catalog.Argument = page.Cursor
	page, err = n.Workspace(ctx, catalog)
	mustInference(t, err)
	if len(page.Choices) != 2 || page.Cursor != "" || !strings.Contains(page.Choices[0].Detail, "executor") || !strings.Contains(page.Choices[1].Detail, "debugger") {
		t.Fatal("missing executor requirements on second page")
	}
	for _, choice := range page.Choices {
		if choice.ID != "" || choice.State != "definition" {
			t.Fatal("external definition became runnable")
		}
	}
	run := domain.WorkspaceRequest{Action: "run", ProjectID: project, Path: ".", Approved: true, Argument: "snapshot"}
	var ids []string
	start := time.Now()
	for i := range 31 {
		if i == 1 {
			write("private-input", "private-result")
		}
		run.ID, err = domain.NewID(start.Add(time.Duration(i)*time.Millisecond), nil)
		mustInference(t, err)
		ids = append(ids, run.ID)
		_, err = local.Workspace(ctx, run)
		if (err != nil) != (i == 0) {
			t.Fatal("unexpected task result", i, err)
		}
	}
	history := domain.WorkspaceRequest{Action: "runs", ProjectID: id, Path: "."}
	page, err = n.Workspace(ctx, history)
	mustInference(t, err)
	if len(page.Choices) != 30 || page.Cursor != ids[1] {
		t.Fatal("incorrect first history page")
	}
	for i, row := range page.Choices {
		if row.ID != ids[30-i] || row.State != "completed" {
			t.Fatal("unexpected history row", i)
		}
	}
	history.Argument = page.Cursor
	page, err = n.Workspace(ctx, history)
	mustInference(t, err)
	if len(page.Choices) != 1 || page.Cursor != "" || page.Choices[0].ID != ids[0] || page.Choices[0].State != "failed" {
		t.Fatal("failed run missing from history")
	}
	run.ID, err = domain.NewID(time.Now(), nil)
	mustInference(t, err)
	write(".apparat/tasks.json", `{"version":1,"tasks":[]}`)
	_, err = local.Workspace(ctx, run)
	if err == nil {
		t.Fatal("removed definition admitted a new run")
	}
	events := local.observations.Snapshot("worker", "fixture", 0)
	var raw bytes.Buffer
	mustInference(t, events.Write(&raw))
	if strings.Contains(raw.String(), "private-") {
		t.Fatal("private task data in capture")
	}
	var admissions, completions, failures int
	for _, e := range events.Events {
		switch e.Operation {
		case "task-admission":
			admissions++
		case "task-completion":
			completions++
			if e.Failed {
				failures++
			}
		}
	}
	if admissions != 31 || completions != 31 || failures != 1 {
		t.Fatal("incorrect task timing counts", admissions, completions, failures)
	}
}

func TestMeshSharedDirectory(t *testing.T) {
	n, _, owner, id, root, _ := meshWorkspace(t)
	ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
	var wg sync.WaitGroup
	defer func() {
		cancel()
		wg.Wait()
	}()
	start := func(dir string, block <-chan struct{}) <-chan bool {
		events := make(chan bool, 8)
		wg.Go(func() {
			_ = n.WatchDirectory(ctx, id, dir, "", func(view *domain.WorkspaceView) {
				select {
				case events <- view != nil && view.AccessRevoked:
				case <-ctx.Done():
				}
				if block != nil {
					select {
					case <-block:
					case <-ctx.Done():
					}
				}
			})
		})
		return events
	}
	wait := func(ch <-chan bool) {
		t.Helper()
		select {
		case revoked := <-ch:
			if revoked {
				t.Fatal("unrelated view denied")
			}
		case <-ctx.Done():
			t.Fatal("missing directory update")
		}
	}
	mustInference(t, os.Mkdir(filepath.Join(root, "sub"), 0700))
	gate := make(chan struct{})
	slow := start(".", gate)
	first := start(".", nil)
	second := start("sub", nil)
	wait(slow)
	wait(first)
	wait(second)
	count := func() int {
		total := 0
		for _, e := range owner.p.runtime.observations.Snapshot("worker", "test", 0).Events {
			if e.Operation == "subscribe" {
				total++
			}
		}
		return total
	}
	time.Sleep(350 * time.Millisecond)
	before := count()
	mustInference(t, os.WriteFile(filepath.Join(root, "change"), nil, 0600))
	wait(first)
	time.Sleep(450 * time.Millisecond)
	delta := count() - before
	if delta != 1 {
		t.Fatalf("owner sent %d notices for one change to two readers", delta)
	}
	mustInference(t, os.WriteFile(filepath.Join(root, "sub", "change"), nil, 0600))
	wait(second)
	close(gate)
	wait(slow)
	cancel()
	wg.Wait()
	until := time.Now().Add(2 * time.Second)
	for {
		n.workspaceConnection.mu.Lock()
		active := len(n.workspaceConnection.watches)
		n.workspaceConnection.mu.Unlock()
		if active == 0 {
			return
		}
		if time.Now().After(until) {
			t.Fatal("last reader left an upstream watch open")
		}
		time.Sleep(10 * time.Millisecond)
	}
}
