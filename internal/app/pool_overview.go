// Builds routing pool tabs from authenticated SQLite replicas.
// Live administrative edits continue to use the worker's signed policy path.
package app

import (
	"cmp"
	"context"
	"github.com/cjtrowbridge/apparat/internal/adapters/persistence"
	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/identity"
	"slices"
	"strings"
	"time"
)

func poolAuthorized(v *persistence.GovernanceView, member persistence.Member, pool string) bool {
	if member.Admission != "approved" {
		return false
	}
	if member.Admin {
		return true
	}
	for _, g := range v.Grants {
		if g.Pool != pool || g.Service != persistence.HashService {
			continue
		}
		if g.Principal == "public" || g.Principal == member.ID {
			return true
		}
		for _, m := range v.Memberships {
			if m.User == member.ID && g.Principal == "group:"+m.Name {
				return true
			}
		}
	}
	return false
}

func (n *Runtime) poolOverview(ctx context.Context, r domain.ClusterRoute) (domain.ClusterPage, error) {
	reads := n.beginWorkerReads()
	overview := &domain.PoolOverview{}
	page := domain.ClusterPage{Title: r.Pool, Detail: "Tasks, workers and access at the last cluster synchronization.", Overview: overview}
	for _, p := range domain.DefaultPools() {
		if p.Name == r.Pool {
			page.Detail = p.Priority + " priority. " + page.Detail
		}
	}
	var cluster string
	var workers []domain.ClusterDevice
	var err error
	if r.Pool == "Chat Pool" {
		cluster, workers, err = n.modelCluster(ctx)
	} else {
		workers, err = n.KnownWorkers(ctx)
	}
	if err != nil {
		return page, err
	}
	n.mu.Lock()
	db := n.database
	n.mu.Unlock()
	if db == nil || n.Personal == nil {
		return page, nil
	}
	if r.Pool == "Chat Pool" {
		settings, err := db.ChatModels(ctx, cluster, "", "")
		if err != nil {
			return page, err
		}
		overview.GlobalModel = settings.Default.Model
		catalog := domain.ChatModelCatalog(n.LocalInventory(), n.LocalClusterDevice(), workers, time.Now())
		if len(catalog) > 0 {
			overview.ProjectModel = catalog[0].Model
			if !overview.GlobalModel.Valid() {
				overview.GlobalModel = overview.ProjectModel
			}
		}
	}
	workers, err = n.WorkerDirectory(ctx)
	if err != nil {
		return page, err
	}
	user := n.Personal.Fingerprint()
	device := n.LocalClusterDevice().ID
	users := map[string]string{}
	seenJobs := map[string]bool{}
	for _, w := range workers {
		if w.AccessDenied || r.Worker != "" && r.Worker != w.Fingerprint {
			continue
		}
		tasks, speeds := n.inferenceRows(ctx, w, r.Pool, seenJobs, overview.GlobalModel, overview.ProjectModel)
		overview.Tasks = append(overview.Tasks, tasks...)
		a := persistence.Access{Cluster: w.Cluster, User: user, Device: device}
		replica, _, err := db.LocalReplica(ctx, w.Fingerprint, a)
		if err != nil {
			return page, err
		}
		v := replica.View
		var device domain.PoolDevice
		for _, d := range v.Devices {
			if d.Worker && d.ID == w.Fingerprint {
				device = d
				break
			}
		}
		row := domain.PoolDeviceRow{ClusterOption: domain.ClusterOption{Label: w.DisplayName(), Route: domain.ClusterRoute{Page: "device-detail", Target: "worker-" + w.Fingerprint}}, Speed: speeds[overview.GlobalModel], ProjectSpeed: speeds[overview.ProjectModel]}
		if v.Revision == 0 {
			row.Label += " · Awaiting sync"
		} else {
			reads.configurePoolRow(&row, w, device, r.Pool, a, v.Admin, v.Governance)
		}
		if w.Paused {
			row.Label += " · Paused"
			row.PoolToggle.Run = nil
		} else if w.Inference != nil && w.Inference.OfflineSince > 0 {
			row.Label += " · Offline"
		}
		overview.Devices = append(overview.Devices, row)
		if v.Revision == 0 {
			continue
		}
		if slices.Contains(v.Pools, r.Pool) {
			users[user] = n.ScreenName()
			tasks, err := db.LocalPoolTasks(ctx, w.Fingerprint, a, r.Pool)
			if err != nil {
				return page, err
			}
			for _, t := range tasks {
				overview.Tasks = append(overview.Tasks, domain.PoolTaskRow{ID: t.ID, State: t.State, Changed: t.Changed, Worker: w.Fingerprint, Host: w.DisplayName()})
			}
		}
		gov := v.Governance
		if gov == nil || !v.Admin {
			continue
		}
		for _, m := range gov.Users {
			if poolAuthorized(gov, m, r.Pool) {
				users[m.ID] = m.Name
			}
		}
		opt := domain.ClusterOption{Label: w.DisplayName(), Route: domain.ClusterRoute{Page: "pool-add-user", Worker: w.Fingerprint, Pool: r.Pool}}
		if gov.Authority == w.Fingerprint {
			overview.Add = append(overview.Add, opt)
		}
		opt.Route.Page = "pool-policy"
		opt.Label = "Pool settings · " + w.DisplayName()
		overview.Policy = append(overview.Policy, opt)
	}
	for id, name := range users {
		if name == "" {
			name = id
		}
		if id == user {
			name += " (you)"
		}
		overview.Users = append(overview.Users, name)
	}
	if r.Pool == "Chat Pool" {
		slices.SortFunc(overview.Devices, comparePoolSpeed)
	}
	slices.Sort(overview.Users)
	slices.SortFunc(overview.Tasks, func(a, b domain.PoolTaskRow) int {
		if a.Changed > b.Changed {
			return -1
		}
		if a.Changed < b.Changed {
			return 1
		}
		if a.Worker != b.Worker {
			return strings.Compare(a.Worker, b.Worker)
		}
		return strings.Compare(a.ID, b.ID)
	})
	return page, nil
}

func (b *clusterPageBuilder) poolOrderingReview() error {
	b.Title = b.route.Pool
	b.Detail += "\nThe cluster owner must enable worker ordering before editing pool settings. Open Synchronization to review which device orders policy changes."
	b.link("Synchronization", "sync", "", "")
	return nil
}

func (b *clusterPageBuilder) poolAddUser() {
	b.Title = "Add authorized user"
	b.Detail = b.route.Pool + " · " + b.worker.DisplayName()
	for _, m := range b.view.Users {
		if m.Admission == "approved" && !poolAuthorized(&b.view, m, b.route.Pool) {
			b.edit(m.Name+" · "+m.ID[:min(8, len(m.ID))], "", "Allow "+m.Name+" to use "+b.route.Pool+" on "+b.worker.DisplayName()+"?", identity.PolicyEdit{Kind: "pool_grant", Pool: b.route.Pool, Service: persistence.HashService, Target: m.ID, Value: "add"})
			b.Options[len(b.Options)-1].Route = domain.ClusterRoute{Page: "pool-add-user", Worker: b.route.Worker, Pool: b.route.Pool, Target: m.ID}
		}
	}
	if len(b.Options) == 0 {
		b.Detail += "\nAll approved users already have access."
	}
}

func comparePoolSpeed(a, b domain.PoolDeviceRow) int {
	value := func(rate *float64) float64 {
		if rate == nil {
			return -1
		}
		return *rate
	}
	return cmp.Or(cmp.Compare(value(b.Speed.Prefill), value(a.Speed.Prefill)),
		cmp.Compare(value(b.Speed.Eval), value(a.Speed.Eval)),
		strings.Compare(a.Label, b.Label), strings.Compare(a.Route.Target, b.Route.Target))
}
