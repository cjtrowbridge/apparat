// Keep cluster closures at the daemon. The client receives a one-use reference
// scoped to this lease and the exact page revision that created the command.
package localclient

import (
	"context"
	"sync"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
)

const localNameSaved = "local_name_saved"

func pageNotice(err error) string {
	if err == domain.ErrClusterNameUnconfirmed {
		return localNameSaved
	}
	return ""
}

type pageCommands struct {
	sync.Mutex
	entries map[string]pageCommand
}

type pageCommand struct {
	until time.Time
	run   func(context.Context, string) error
	save  func(context.Context, []string) error
}

type optionView struct {
	Label, Input, Confirm, Handle string
	Route                         domain.ClusterRoute
}

type poolDevice struct {
	Option, Toggle      optionView
	Status              string
	Speed, ProjectSpeed domain.ModelSpeed
}

type overview struct {
	Tasks                     []domain.PoolTaskRow
	Devices                   []poolDevice
	Add, Policy               []optionView
	GlobalModel, ProjectModel domain.ModelRef
	Users                     []string
}

type pageView struct {
	InitialValue, Title, Detail, Save string
	Overview                          *overview
	Options                           []optionView
	Pools, Assigned                   []string
}

func (c *pageCommands) encode(page domain.ClusterPage) *pageView {
	c.Lock()
	defer c.Unlock()
	if c.entries == nil {
		c.entries = map[string]pageCommand{}
	}
	now := time.Now()
	for key, op := range c.entries {
		if !now.Before(op.until) {
			delete(c.entries, key)
		}
	}
	register := func(op pageCommand) string {
		if len(c.entries) >= 2048 {
			return ""
		}
		id := editID()
		op.until = now.Add(5 * time.Minute)
		c.entries[id] = op
		return id
	}
	option := func(v domain.ClusterOption) optionView {
		o := optionView{Label: v.Label, Input: v.Input, Confirm: v.Confirm, Route: v.Route}
		if v.Run != nil {
			o.Handle = register(pageCommand{run: v.Run})
		}
		return o
	}
	options := func(rows []domain.ClusterOption) []optionView {
		var result []optionView
		for _, row := range rows {
			result = append(result, option(row))
		}
		return result
	}
	result := &pageView{Title: page.Title, Detail: page.Detail, InitialValue: page.InitialValue, Pools: page.Pools, Assigned: page.Assigned, Options: options(page.Options)}
	if page.SavePools != nil {
		result.Save = register(pageCommand{save: page.SavePools})
	}
	v := page.Overview
	if v != nil {
		out := &overview{Tasks: v.Tasks, Users: v.Users, GlobalModel: v.GlobalModel, ProjectModel: v.ProjectModel, Add: options(v.Add), Policy: options(v.Policy)}
		for _, row := range v.Devices {
			out.Devices = append(out.Devices, poolDevice{Option: option(row.ClusterOption), Toggle: option(row.PoolToggle), Status: row.PoolStatus, Speed: row.Speed, ProjectSpeed: row.ProjectSpeed})
		}
		result.Overview = out
	}
	return result
}

func (c *pageCommands) invoke(ctx context.Context, q personalRequest) error {
	c.Lock()
	op, ok := c.entries[q.ID]
	delete(c.entries, q.ID)
	c.Unlock()
	if !ok || ctx.Err() != nil || !time.Now().Before(op.until) {
		return ErrUnavailable
	}
	if op.save != nil && q.Name == "" {
		return op.save(ctx, q.Pools)
	}
	if op.run != nil && q.Pools == nil {
		return op.run(ctx, q.Name)
	}
	return ErrUnavailable
}

func (p *Personal) ClusterPage(ctx context.Context, route domain.ClusterRoute) (domain.ClusterPage, error) {
	var empty domain.ClusterPage
	reply, err := p.call(ctx, personalRequest{Action: "cluster", Route: route})
	if err != nil || reply.Page == nil {
		return empty, ErrUnavailable
	}
	v := reply.Page
	option := func(o optionView) domain.ClusterOption {
		item := domain.ClusterOption{Label: o.Label, Input: o.Input, Confirm: o.Confirm, Route: o.Route}
		if o.Handle != "" {
			// Older daemons sent only a label. Give each such command a
			// display-only address that expires with this page, never its lease handle.
			if route.Page == "performance" && item.Route.Page == "" {
				item.Route = domain.ClusterRoute{Page: "capture-legacy", Target: editID()}
			}
			item.Run = func(call context.Context, value string) error {
				result, err := p.call(call, personalRequest{Action: "page-action", ID: o.Handle, Name: value})
				if err != nil && route.Page == "rename-local" && result.Notice == localNameSaved {
					return domain.ErrClusterNameUnconfirmed
				}
				if route.Page == "device-participation" && err == nil {
					p.participationChanged()
				}
				return err
			}
		}
		return item
	}
	options := func(rows []optionView) []domain.ClusterOption {
		var result []domain.ClusterOption
		for _, row := range rows {
			result = append(result, option(row))
		}
		return result
	}
	page := domain.ClusterPage{Title: v.Title, Detail: v.Detail, InitialValue: v.InitialValue, Pools: v.Pools, Assigned: v.Assigned, Options: options(v.Options)}
	if v.Save != "" {
		page.SavePools = func(call context.Context, pools []string) error {
			_, err := p.call(call, personalRequest{Action: "page-action", ID: v.Save, Pools: pools})
			return err
		}
	}
	info := v.Overview
	if info != nil {
		out := &domain.PoolOverview{Tasks: info.Tasks, Users: info.Users, GlobalModel: info.GlobalModel, ProjectModel: info.ProjectModel, Add: options(info.Add), Policy: options(info.Policy)}
		for _, row := range info.Devices {
			out.Devices = append(out.Devices, domain.PoolDeviceRow{ClusterOption: option(row.Option), PoolToggle: option(row.Toggle), PoolStatus: row.Status, Speed: row.Speed, ProjectSpeed: row.ProjectSpeed})
		}
		page.Overview = out
	}
	return page, nil
}
