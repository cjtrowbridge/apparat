// Verify bounded frame parsing and separation between authenticated messages.
// No device credentials or live listeners are required for these checks.
package localclient

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"testing"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

func TestFrameLimits(t *testing.T) {
	for _, data := range [][]byte{{0, 0, 0, 0}, {0xff, 0xff, 0xff, 0xff}, {0, 0, 0, 4, 1}} {
		_, err := receive(bytes.NewReader(data))
		if err == nil {
			t.Fatal("malformed frame accepted")
		}
	}
	e := Endpoint{Installation: "fixture"}
	_, _ = rand.Read(e.Secret[:])
	var wire bytes.Buffer
	err := e.write(&wire, "request", []byte("challenge"), command{Method: "read"})
	if err != nil {
		t.Fatal(err)
	}
	for _, attempt := range []struct{ role, nonce string }{{"result", "challenge"}, {"request", "old"}} {
		err = e.read(bytes.NewReader(wire.Bytes()), attempt.role, []byte(attempt.nonce), new(command))
		if !errors.Is(err, ErrPeer) {
			t.Fatal("accepted replay")
		}
	}
	wire.Bytes()[5] ^= 1
	err = e.read(&wire, "request", []byte("challenge"), new(command))
	if !errors.Is(err, ErrPeer) {
		t.Fatal("accepted tampered frame")
	}
	unauthorized := new(Server).run(context.Background(), command{Method: "shell"})
	if unauthorized.Code != "invalid" {
		t.Fatal("unknown method")
	}
}

func TestPersonalFrames(t *testing.T) {
	e := Endpoint{Installation: "fixture"}
	_, _ = rand.Read(e.Secret[:])
	h := greeting{}
	_, _ = rand.Read(h.Nonce[:])
	for _, role := range []string{"input", "output"} {
		var wire bytes.Buffer
		message := string(bytes.Repeat([]byte("test"), 19000))
		err := e.writePersonal(&wire, h, role, message)
		if err != nil {
			t.Fatal(err)
		}
		var out string
		data := wire.Bytes()
		err = e.readPersonal(bytes.NewReader(data), h, role, &out)
		if err != nil || out != message {
			t.Fatal("segmented round trip", err)
		}
		for _, bad := range [][]byte{data[:len(data)-1], data[1:], append(bytes.Clone(data[:1024]), data...)} {
			err = e.readPersonal(bytes.NewReader(bad), h, role, &out)
			if err == nil {
				t.Fatal("accepted malformed segments")
			}
		}
		err = e.readPersonal(bytes.NewReader(data), h, "other", &out)
		if err == nil {
			t.Fatal("accepted reflection")
		}
	}
	err := e.writePersonal(&bytes.Buffer{}, h, "input", string(bytes.Repeat([]byte("x"), personalLimit)))
	if !errors.Is(err, ErrFrame) {
		t.Fatal("oversize personal message")
	}
}

func TestLeasePageReferences(t *testing.T) {
	var owner, other pageCommands
	count := 0
	run := func(context.Context, string) error {
		count++
		return nil
	}
	page := domain.ClusterPage{Options: []domain.ClusterOption{{Run: run}}}
	req := personalRequest{ID: owner.encode(page).Options[0].Handle}
	if req.ID == "" || other.invoke(t.Context(), req) == nil || owner.invoke(t.Context(), req) != nil || owner.invoke(t.Context(), req) == nil || count != 1 {
		t.Fatal("one-use lease binding failed")
	}
	req.ID = owner.encode(page).Options[0].Handle
	op := owner.entries[req.ID]
	op.until = time.Now().Add(-time.Second)
	owner.entries[req.ID] = op
	if owner.invoke(t.Context(), req) == nil || count != 1 {
		t.Fatal("expired action executed")
	}
}

type modelSessionFixture struct {
	domain.WindowService
	personalService
	job  domain.InferenceCommand
	fail error
}

func (s *modelSessionFixture) DirectoryOwner() string {
	return "fixture"
}

func (s *modelSessionFixture) ModelOperation(_ context.Context, _ string, q domain.InferenceCommand) error {
	s.job = q
	return s.fail
}

func TestPersonalSessionBoundaryModelAction(t *testing.T) {
	fixture := &modelSessionFixture{fail: domain.ErrSetupBusy}
	server := Server{service: fixture}
	req := personalRequest{Action: "install-model", Source: "peer", Variant: "pin", Registry: true}
	reply := server.handlePersonal(t.Context(), nil, req)
	if !reply.Failed || reply.Notice != domain.ErrSetupBusy.Error() || fixture.job.Variant != "pin" || !fixture.job.Registry || fixture.job.Source != "peer" {
		t.Fatal(reply.Notice, fixture.job)
	}
	fixture.fail = errors.New("private provider details")
	req = personalRequest{Action: "cancel-model", ID: "attempt"}
	reply = server.handlePersonal(t.Context(), nil, req)
	if !reply.Failed || reply.Notice != domain.ErrSetupUnavailable.Error() || fixture.job.ID != "attempt" {
		t.Fatal("unexpected detail or lost cancel target")
	}
}
