// Verifies bounded storage, redaction, capture failure and the exported record format.
// No target hardware, remote credential or SQLite instance participates.
package telemetry

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"strings"
	"testing"
	"time"
)

func TestBoundedCapture(t *testing.T) {
	var r Ring
	for i := 0; i < capacity+9; i++ {
		r.Observe(Event{Operation: "save", Elapsed: int64(i)})
	}
	r.Observe(Event{Operation: "private-filename.txt"})
	c := r.Snapshot("worker", "test", 0)
	if len(c.Events) != capacity || c.Lost != 9 || c.Events[0].Seq != 10 {
		t.Fatal("wrong ring bounds")
	}
	f, err := Save(context.Background(), t.TempDir(), c)
	if err != nil {
		t.Fatal(err)
	}
	lines, next, err := ReadPage(f, 0)
	if err != nil || len(lines) != 24 || next == 0 || !strings.Contains(lines[0], `"schema":1`) {
		t.Fatal("invalid first capture page", err)
	}
	_, err = Save(context.Background(), filepath.Join(f, "directory"), c)
	if err == nil {
		t.Fatal("failed disk write reported success")
	}
	start := time.Now()
	r.Observe(Event{Operation: "read"})
	if time.Since(start) > time.Second {
		t.Fatal("failed capture blocked observer")
	}
	info, err := os.Stat(f)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal("capture was not private")
	}
}

func TestCapturePageBoundaries(t *testing.T) {
	ctx := t.Context()
	var ring Ring
	for range 23 {
		ring.Observe(Event{Operation: "read"})
	}
	full := ring.Snapshot("worker", "test", 0)
	for _, wide := range []bool{false, true} {
		if wide {
			full.Inference = &domain.InferenceStatus{}
			for range 128 {
				full.Inference.Awaiting = append(full.Inference.Awaiting, strings.Repeat("x", 43))
			}
		}
		path, err := Save(ctx, t.TempDir(), full)
		if err != nil {
			t.Fatal(err)
		}
		rows, next, err := ReadPage(path, 0)
		if err != nil || len(rows) != 24 || next != 0 {
			t.Error("complete final page", wide, len(rows), next, err)
		}
		var rest strings.Builder
		err = full.Write(&rest)
		if err != nil {
			t.Fatal(err)
		}
		pair, err := SavePair(ctx, t.TempDir(), full, rest.String())
		if err != nil {
			t.Fatal(err)
		}
		first, cursor, err := ReadPage(pair, 0)
		if err != nil || cursor != int64(rest.Len()) || len(first) != 24 {
			t.Error("wrong byte cursor at worker boundary", wide, cursor, err)
			continue
		}
		last, done, err := ReadPage(pair, cursor)
		if err != nil || done != 0 || !slices.Equal(first, last) {
			t.Error("incorrect paired page", wide, done, err)
		}
	}
}

func TestCaptureByteLimit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.ndjson")
	header := strings.Repeat("x", pageBytes-2) + "\n"
	err := os.WriteFile(path, []byte(header+"{}\n"), 0600)
	if err != nil {
		t.Fatal(err)
	}
	rows, next, err := ReadPage(path, 0)
	if err != nil || len(rows) != 1 || next != int64(len(header)) {
		t.Fatal("page split the last line", err)
	}
	rows, end, err := ReadPage(path, next)
	if err != nil || end != 0 || !slices.Equal(rows, []string{"{}"}) {
		t.Fatal("missing final record", err)
	}
	for _, offset := range []int64{-1, 1, next + 4} {
		_, _, err = ReadPage(path, offset)
		if err == nil {
			t.Fatal("invalid record offset accepted")
		}
	}
	for _, bad := range []string{"truncated", strings.Repeat("x", pageBytes) + "\n"} {
		err = os.WriteFile(path, []byte(bad), 0600)
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = ReadPage(path, 0)
		if err == nil {
			t.Fatal("invalid record appeared complete")
		}
	}
}

func TestTaskTiming(t *testing.T) {
	var r Ring
	r.Observe(Event{Operation: "task-admission"})
	r.Observe(Event{Operation: "task-completion"})
	end := r.TaskAdmitted(time.Now().Add(-time.Second), "private")
	end(context.Canceled)
	events := r.Snapshot("fixture", "test", 0).Events
	if len(events) != 2 || events[0].Elapsed < 1000000 || events[0].Failed || !events[1].Failed {
		t.Fatal("missing or forged task measurement")
	}
	if events[0].Correlation != "" || events[1].Correlation != "" {
		t.Fatal("invalid correlation retained")
	}
}
