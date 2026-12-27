// Verifies timing changes only the inspection interval and delayed attempts cannot steal work.
// Tests deliberately reordered messages, a cold validator and a long propagation tail.
package domain

import (
	"testing"
	"time"
)

func TestInferenceRecheck(t *testing.T) {
	var timing InferenceTiming
	if timing.Snapshot().Recheck != 3*time.Second {
		t.Fatal("unexpected cold recheck interval")
	}
	for range 5 {
		timing.Observe(false, true, time.Millisecond)
		timing.Observe(true, true, 4*time.Second)
	}
	v := timing.Snapshot()
	if v.Recheck != 12*time.Second || v.Propagation.P99 != 4*time.Second {
		t.Fatal(v)
	}
	timing.Observe(true, false, 20*time.Second)
	v = timing.Snapshot()
	if v.Incomplete != 1 || v.Propagation.Count != 5 || v.Recheck != 12*time.Second {
		t.Fatal(v)
	}
	for range 256 {
		timing.Observe(true, true, time.Millisecond)
	}
	if timing.Snapshot().Recheck != 250*time.Millisecond {
		t.Fatal(timing.Snapshot())
	}
}
func TestInferenceReservationReplay(t *testing.T) {
	id, err := NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	table, err := NewClaimTable("r", []string{"first", "second"})
	if err != nil {
		t.Fatal(err)
	}
	err = table.Admit(id, "digest")
	if err != nil {
		t.Fatal(err)
	}
	c := InferenceClaim{Revision: "r", Job: id, Digest: "digest", Executor: "first", Attempt: id}
	other := c
	other.Executor = "second"
	if table.Transition(c.Executor, "confirm", c).State != "recovering" {
		t.Fatal("voted before recovery")
	}
	table.Recovered()
	table.Transition(c.Executor, "withdraw", c)
	if table.Transition(c.Executor, "confirm", c).State != "withdrawn" {
		t.Fatal("revived withdrawn attempt")
	}
	table.Transition(other.Executor, "confirm", other)
	table.Transition(other.Executor, "own", other)
	if table.Transition(other.Executor, "withdraw", other).State != "owned" {
		t.Fatal("withdrawn durable owner")
	}
	if table.Transition("first", "finish", other).State != "invalid" {
		t.Fatal("unrelated caller finished job")
	}
}

// A delayed withdrawal of the live reservation must not undo the later
// withdrawal that already fenced a different attempt from the same proposer.
func TestInferenceWithdrawalOrder(t *testing.T) {
	now := time.Now()
	id, err := NewID(now, nil)
	if err != nil {
		t.Fatal(err)
	}
	newer, err := NewID(now.Add(time.Second), nil)
	if err != nil {
		t.Fatal(err)
	}
	table, err := NewClaimTable("r", []string{"worker"})
	if err != nil {
		t.Fatal(err)
	}
	err = table.Admit(id, "digest")
	if err != nil {
		t.Fatal(err)
	}
	table.Recovered()
	first := InferenceClaim{Revision: "r", Job: id, Digest: "digest", Executor: "worker", Attempt: id}
	next := first
	next.Attempt = newer
	table.Transition("worker", "confirm", first)
	table.Transition("worker", "withdraw", next)
	table.Transition("worker", "withdraw", first)
	if table.Transition("worker", "confirm", next).State != "withdrawn" {
		t.Fatal("delayed withdrawal resurrected the later attempt")
	}
}

func TestHistoricalExecutorClaim(t *testing.T) {
	job, err := NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	current := InferenceClaim{Revision: "now", Job: job, Digest: "packet", Executor: "active", Attempt: job}
	old := current
	old.Executor = "paused"
	old.Revision = "before"
	table, err := NewClaimTable(current.Revision, []string{current.Executor})
	if err != nil {
		t.Fatal(err)
	}
	if table.RestoreClaim(job, old, true) == nil {
		t.Fatal("accepted an unknown job")
	}
	err = table.Admit(job, current.Digest)
	if err != nil {
		t.Fatal(err)
	}
	bad := []InferenceClaim{old, old, old, old, old}
	bad[0].Executor = ""
	bad[1].Attempt = ""
	bad[2].Digest = "other"
	bad[3].Job = "other"
	bad[4].Revision = ""
	for _, wrong := range bad {
		if table.RestoreClaim(job, wrong, true) == nil {
			t.Fatal("accepted malformed receipt")
		}
	}
	err = table.RestoreClaim(job, old, true)
	if err != nil {
		t.Fatal(err)
	}
	if table.RestoreClaim(job, current, false) == nil {
		t.Fatal("overwrote a terminal receipt")
	}
	if table.Transition(current.Executor, "inspect", current).State != "recovering" {
		t.Fatal("opened voting during recovery")
	}
	table.Recovered()
	old.Revision = current.Revision
	for _, op := range []string{"inspect", "confirm", "own", "finish"} {
		if table.Transition(old.Executor, op, old).State != "invalid" {
			t.Fatal("historical executor gained access", op)
		}
		got := table.Transition(current.Executor, op, current)
		if got.State != "finished" || got.Holder != old {
			t.Fatal("lost historical completion", op)
		}
	}
	other, err := NewID(time.Now(), nil)
	if err != nil {
		t.Fatal(err)
	}
	current.Job = other
	if table.Admit(other, current.Digest) != nil || table.RestoreClaim(other, current, true) == nil {
		t.Fatal("live table accepted a recovery write")
	}
}
