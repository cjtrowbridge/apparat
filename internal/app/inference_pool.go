// Hosts one enrolled inference worker's authenticated replica and hot reservation table.
// Inputs and irreversible dispatch receipts are durable. Ordinary confirmations read only RAM.
package app

import (
	"context"
	"database/sql"
	"errors"

	"strings"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/adapters/httpapi"
	"github.com/cjtrowbridge/apparat/internal/adapters/inventory"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
)

type inferencePool struct {
	setup             setupQueue
	titleDownloads    chan string
	previews          sync.Map
	generationCancels sync.Map
	waitingOwner      sync.Map
	forkMu            sync.Mutex
	maintenanceMu     sync.Mutex
	installing        bool
	withdrawal        persistence.WorkerWithdrawal
	transcripts       [64]sync.Mutex
	lastAttempt       time.Time
	observer          inferenceObserver
	clientsMu         sync.Mutex
	clients           map[string]peerConnection
	runtime           *Runtime
	mu                sync.RWMutex
	db                *persistence.DB
	keys              *identity.Session
	inventory         *inventory.Monitor
	self              string
	roster            domain.InferenceRoster
	table             *domain.ClaimTable
	timing            domain.InferenceTiming
	wake              chan struct{}
	executing         int
	active            map[string]domain.InferenceClaim
}

func newInferencePool(ctx context.Context, db *persistence.DB, keys *identity.Session, inventory *inventory.Monitor) (*inferencePool, error) {
	p := &inferencePool{titleDownloads: make(chan string, 1), db: db, keys: keys, inventory: inventory, self: identity.Fingerprint(keys.Public()), wake: make(chan struct{}, 1), active: map[string]domain.InferenceClaim{}}
	results, err := db.LoadModelSetups(ctx)
	if err != nil {
		return nil, err
	}
	err = p.restoreSetups(ctx, results)
	if err != nil {
		return nil, err
	}
	r, err := db.InferenceRoster(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return p, nil
	}
	if err != nil {
		return nil, err
	}
	err = db.RecoverInterrupted(ctx, p.self)
	if err != nil {
		return nil, err
	}
	p.withdrawal, err = db.Withdrawal(ctx)
	if err != nil {
		return nil, err
	}
	return p, p.install(ctx, r)
}
func (p *inferencePool) install(ctx context.Context, r domain.InferenceRoster) error {
	err := r.Validate(p.self)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	r, err = p.mergeMembership(ctx, r)
	if err != nil {
		return err
	}
	if p.table != nil && domain.InferenceDigest(p.roster) == domain.InferenceDigest(r) {
		return nil
	}
	err = p.db.InstallInferenceRoster(ctx, r)
	if err != nil {
		return err
	}
	if p.table != nil && p.roster.Revision() == r.Revision() {
		p.roster = r
		return nil
	}
	return p.rebuildLocked(ctx, r)
}

func (p *inferencePool) rebuildClaimTable(ctx context.Context, r domain.InferenceRoster) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rebuildLocked(ctx, r)
}
func (p *inferencePool) rebuildLocked(ctx context.Context, r domain.InferenceRoster) error {
	table, err := domain.NewClaimTable(r.Revision(), r.IDs())
	if err != nil {
		return err
	}
	table.Recovered()
	err = p.db.InferenceRecords(ctx, func(row domain.InferenceRecord) error {

		e := table.Admit(row.Job.Packet.Job, domain.InferenceDigest(row.Job))
		if e != nil {
			return e
		}
		if row.State != "queued" {
			c := row.Claim
			if row.State == "finished" {
				c.Revision = r.Revision()
			}
			table.Transition(c.Executor, "confirm", c)
			table.Transition(c.Executor, "own", c)
			if row.State == "finished" {
				table.Transition(c.Executor, "finish", c)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	p.roster = r
	p.table = table
	p.signal()
	return nil
}
func (p *inferencePool) InferenceUser(ctx context.Context, a persistence.Access, q domain.InferenceCommand) (v domain.InferenceReply, err error) {
	switch q.Operation {
	case "decision-check":
		return p.checkDecision(ctx, a.Cluster, a.User, q)
	case "install-model", "check-model", "cancel-model":
		return v, p.orderModel(ctx, a, q)
	case "network-interfaces":
		if p.runtime == nil || !p.setupAllowed(ctx, a) {
			return v, httpapi.ErrDenied
		}
		info, e := p.runtime.NetworkInterfaces(ctx, "", q.Interfaces)
		v.Interfaces = &info
		return v, e
	case "cancel-generation":
		return p.cancelGeneration(ctx, a.Device, a.User, q.ID)
	case "ensure-title-model":
		return v, p.ensureTitleModel(a.Admin, q.Model)
	case "session-home":
		_, err = p.db.GlobalVersion(ctx, a.User, q.Global.Session)
		if err == nil {
			p.mu.RLock()
			v.State = p.sessionWriter(ctx, a.User, q.Global.Session, p.roster)
			p.mu.RUnlock()
		}
	case "global-intake":
		return p.receiveTurn(ctx, a, q.Global)
	case "global-chunk":
		chunk, e := p.db.GlobalChunk(ctx, a.User, q.Global.Session, q.Chunk.Revision, q.Chunk.Offset)
		v.Chunk = &chunk
		return v, e
	case "global-version":
		rev, e := p.db.GlobalVersion(ctx, a.User, q.Global.Session)
		if errors.Is(e, sql.ErrNoRows) {
			e = nil
		}
		v.Chunk = &domain.GlobalChunk{Revision: rev}
		return v, e
	case "global-control", "global-fork", "global-get", "global-list", "global-context", "global-thinking", "global-post", "global-rename", "global-terminal-result", "global-terminal-decide", "global-terminal-started":
		return p.globalOperation(ctx, a, q)
	case "status":
		if len(q.Roster.Peers) != 0 && a.Admin && q.Roster.Cluster == a.Cluster {
			err = p.install(ctx, q.Roster)
			if err != nil {
				v.State = "membership-pending"
			}
		}
		p.mu.RLock()
		v.Protocol = 2
		v.Status.Host, _ = p.keys.Hostname()
		p.modelStatus(&v.Status)
		v.Roster = p.roster
		v.Status.Validators = len(p.roster.Peers)
		v.Status.Updating = p.withdrawal.Worker
		p.mu.RUnlock()
		p.observer.populate(a.User, &v.Status)
		v.Status.Timing = p.timing.Snapshot()
		err = p.db.InferenceCounts(ctx, a.User, &v.Status)
		if err == nil {
			v.Status.Benchmarks, err = p.db.RecentBenchmarks(ctx, a.User, p.self)
		}
	case "submit":
		if q.Job.User != a.User || q.Job.Owner != a.Device {
			return v, httpapi.ErrDenied
		}
		err = p.admit(ctx, q.Job)
	case "model-speed":
		if !q.Model.Valid() {
			return v, domain.ErrUnavailable
		}
		speed, e := p.db.ModelSpeed(ctx, p.self, q.Model)
		v.Speed = &speed
		return v, e
	case "tasks":
		v.Tasks, err = p.db.InferenceTasks(ctx, a.User, q.Pool, q.ID)
	case "task", "result", "job-state":
		row, e := p.db.InferenceRecord(ctx, q.ID)
		if errors.Is(e, sql.ErrNoRows) && q.Operation == "task" {
			v.Task, err = p.db.ReceiptTask(ctx, a.User, q.ID)
			return v, err
		}
		if e != nil || row.Job.User != a.User {
			return v, httpapi.ErrDenied
		}
		v.State = row.State
		if q.Operation == "job-state" && row.State == "queued" {
			_, waiting := p.waitingOwner.Load(q.ID)
			if waiting {
				v.Status.Awaiting = []string{row.Job.Owner}
			}
		}
		if q.Operation == "job-state" && row.Claim.Executor != "" {
			p.mu.RLock()
			for _, peer := range p.roster.Peers {
				if peer.ID == row.Claim.Executor {
					v.Executor = peer
					break
				}
			}
			p.mu.RUnlock()
		}
		if q.Operation != "job-state" {
			v.Output = row.Output
		}
		if q.Operation == "task" {
			v.Task = &row
		}
	default:
		return v, httpapi.ErrDenied
	}
	return
}
func (p *inferencePool) admit(ctx context.Context, j domain.InferenceJob) error {
	p.mu.RLock()
	defer p.mu.RUnlock()
	if p.table == nil || !j.Valid() {
		return errors.New("incompatible inference job")
	}
	ok, err := p.db.InferenceAccess(ctx, p.roster.Cluster, j.User, j.Pool, "", false, j.Packet.Decision != nil)
	if err != nil || !ok {
		return httpapi.ErrDenied
	}
	err = p.db.AdmitInference(ctx, j)
	if err != nil {
		return err
	}
	err = p.table.Admit(j.Packet.Job, domain.InferenceDigest(j))
	p.signal()
	return err
}
func (p *inferencePool) InferencePeer(ctx context.Context, caller string, q domain.InferenceCommand) (v domain.InferenceReply, err error) {
	p.mu.RLock()
	table := p.table
	cluster := p.roster.Cluster
	valid := table != nil && table.Member(caller)
	p.mu.RUnlock()
	if q.Operation == "rejoin-ledger" {
		return p.rejoinLedger(ctx, caller, q)
	}
	if q.Operation == "participation-state" {
		return p.peerParticipation(ctx, caller)
	}
	paused, readErr := p.db.IsPaused(ctx, cluster, p.self)
	callerPaused, callerErr := p.db.IsPaused(ctx, cluster, caller)
	if !valid || paused || readErr != nil || callerPaused || callerErr != nil {
		return v, httpapi.ErrDenied
	}
	if q.Operation == "model-manifest" || q.Operation == "model-block" || q.Operation == "model-progress" {
		return p.serveModelPeer(ctx, caller, q)
	}
	if q.Operation == "decision-check" {
		return p.checkDecision(ctx, cluster, q.Job.User, q)
	}
	if q.Operation == "approved-terminal" {
		return p.approvedTerminalPeer(ctx, caller, q)
	}
	if q.Operation == "sealed-receipt" {
		if q.Claim.Executor != caller {
			return v, httpapi.ErrDenied
		}
		row, e := p.db.InferenceRecord(ctx, q.Claim.Job)
		if e != nil || row.Claim != q.Claim {
			return v, httpapi.ErrDenied
		}
		v.State = row.State
		return v, nil
	}
	if q.Operation == "restore-result" {
		return p.restoreResult(ctx, caller, q)
	}
	if q.Operation == "cancel-generation" {
		return p.cancelGeneration(ctx, caller, q.Job.User, q.ID)
	}
	if strings.HasPrefix(q.Operation, "maintenance-") {
		return p.maintenance(ctx, caller, q)
	}
	if q.Operation == "forward-turn" {
		return p.forwardedTurn(ctx, q.ID, q.Global)
	}
	if q.Operation == "catalog" {
		return p.readProjectCatalog(ctx, caller, q)
	}
	if q.Operation == "global-chunk" {
		p.mu.RLock()
		writer := p.sessionWriter(ctx, q.Chunk.User, q.Global.Session, p.roster)
		p.mu.RUnlock()
		if writer != p.self {
			return v, httpapi.ErrDenied
		}
		chunk, e := p.db.GlobalChunk(ctx, q.Chunk.User, q.Global.Session, q.Chunk.Revision, q.Chunk.Offset)
		v.Chunk = &chunk
		return v, e
	}
	if q.Operation == "global-replica" {
		return v, p.receiveGlobal(ctx, caller, q.Artifact)
	}
	if q.Operation == "replicate-queued" {
		return v, p.admit(ctx, q.Job)
	}
	if q.Operation == "replicate" {
		if caller != q.Job.Owner {
			return v, httpapi.ErrDenied
		}
		return v, p.admit(ctx, q.Job)
	}
	c := q.Claim
	localRecheck := q.Operation == "recheck" && c.Executor == p.self
	if caller != c.Executor && !localRecheck {
		return v, httpapi.ErrDenied
	}
	switch q.Operation {
	case "confirm", "withdraw", "inspect":
		return p.inspectClaim(ctx, table, caller, q)
	case "recheck":
		p.mu.RLock()
		active := p.active[c.Job] == c
		p.mu.RUnlock()
		if active {
			v.State = "active"
			return v, nil
		}
		row, e := p.db.InferenceRecord(ctx, c.Job)
		if e != nil {
			return v, e
		}
		v.State = row.State
		if row.Claim != c {
			v.State = "withdrawn"
		}
		return v, nil
	case "own", "finish":
		p.mu.Lock()
		defer p.mu.Unlock()
		if table != p.table || !p.mayVote(caller) {
			return v, httpapi.ErrDenied
		}
		// The RAM grant must still match before recording an irrevocable ownership receipt.
		v.Answer = table.Transition(caller, "inspect", c)
		if v.Answer.Holder != c {
			return v, nil
		}
		if q.Operation == "own" {
			if v.Answer.State != "owned" && v.Answer.State != "reserved" {
				return v, nil
			}
			err = p.db.SealInference(ctx, c)
		} else {
			if q.Output == nil {
				return v, errors.New("missing terminal output")
			}
			err = p.db.FinishInference(ctx, c, *q.Output)
		}
		if err == nil {
			v.Answer = table.Transition(caller, q.Operation, c)
			p.waitingOwner.Delete(c.Job)
		}
	default:
		return v, httpapi.ErrDenied
	}
	return
}
