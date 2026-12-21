// Keep requester submissions and executor pulls on independently pinned transports.
// No lease is authority to finish another attempt or publish an unverified result.
package httpapi

import (
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

func (c *WorkerClient) SubmitDeviceJob(ctx context.Context, db *persistence.DB, j persistence.DeviceJob) error {
	if j.Owner != c.Worker || db == nil {
		return ErrDenied
	}
	err := db.StageDeviceJob(ctx, c.Access, j)
	if err != nil {
		return err
	}
	var ack struct{ ID string }
	err = c.call(ctx, "POST", queuePath(j.Pool)+"/jobs", j, &ack)
	if err == nil && ack.ID != j.ID {
		return ErrDenied
	}
	return err
}

func (c *WorkerClient) DeviceJobStatus(ctx context.Context, db *persistence.DB, id string, cancel bool) (persistence.JobStatus, error) {
	var status persistence.JobStatus
	if db == nil || !domain.ValidID(id) {
		return status, ErrDenied
	}
	j, err := db.OutboundDeviceJob(ctx, c.Access, c.Worker, id)
	if err != nil {
		return status, err
	}
	method, path := "GET", "/v1/jobs/"+id
	if cancel {
		method, path = "POST", path+"/cancel"
	}
	err = c.call(ctx, method, path, nil, &status)
	if err != nil {
		return persistence.JobStatus{}, err
	}
	if !status.ValidFor(j) || cancel && status.State != "cancelled" {
		return persistence.JobStatus{}, ErrDenied
	}
	err = db.RememberDeviceStatus(ctx, c.Access, status)
	if err != nil {
		return persistence.JobStatus{}, err
	}
	return status, nil
}

type DeviceExecutor struct {
	peer          *InferenceClient
	transport     WorkerClient
	owner, worker string
}

func NewDeviceExecutor(target domain.InferencePeer, keys *identity.Session, routes ...RouteDial) (*DeviceExecutor, error) {
	if len(target.ID) != 43 {
		return nil, ErrDenied
	}
	c, err := NewInferenceClient(target, keys, routes...)
	if err != nil {
		return nil, err
	}
	return &DeviceExecutor{peer: c, owner: target.ID, worker: identity.Fingerprint(keys.Public()), transport: WorkerClient{http: c.client, base: "https://" + target.Address}}, nil
}

func (c *DeviceExecutor) Close() {
	c.peer.Close()
}

func (c *DeviceExecutor) Claim(ctx context.Context, pool, poll string) (persistence.DeviceLease, error) {
	var l persistence.DeviceLease
	if !domain.ValidID(poll) {
		return l, ErrDenied
	}
	err := c.transport.call(ctx, "POST", queuePath(pool)+"/claims", JobPoll{Poll: poll, Version: 1, Service: persistence.DirectHash, Slots: 1}, &l)
	if err != nil {
		return persistence.DeviceLease{}, err
	}
	if l.Lease != "" && (!domain.ValidID(l.Lease) || !l.Job.Valid() || l.Job.Executor != c.worker || l.Job.Owner != c.owner || l.Job.Pool != pool || l.Fence <= 0) {
		return persistence.DeviceLease{}, ErrDenied
	}
	return l, nil
}

func (c *DeviceExecutor) Update(ctx context.Context, l persistence.DeviceLease, until int64, result *persistence.DeviceResult) error {
	if !domain.ValidID(l.Lease) || l.Job.Owner != c.owner || l.Job.Executor != c.worker {
		return ErrDenied
	}
	op := "heartbeat"
	if result != nil {
		op = "complete"
	}
	var ack struct{ Lease string }
	err := c.transport.call(ctx, "POST", queuePath(l.Job.Pool)+"/leases/"+l.Lease+"/"+op, LeaseUpdate{Fence: l.Fence, Until: until, Result: result}, &ack)
	if err == nil && ack.Lease != l.Lease {
		return ErrDenied
	}
	return err
}
