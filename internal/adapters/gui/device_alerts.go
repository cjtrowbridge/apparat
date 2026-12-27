//go:build gui

// Present pending requests inline on Cluster. The tab badge never takes focus.
// Commands can bring a request into view but cannot approve, deny or block.
package gui

import (
	"context"
	"image/color"
	"slices"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/cjtrowbridge/apparat/internal/hud"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

type requestSource interface {
	DeviceRequests(context.Context) ([]domain.DeviceRequest, error)
	DecideDevice(context.Context, string, string) error
}
type deviceAlerts struct {
	rows             []domain.DeviceRequest
	pending          chan []domain.DeviceRequest
	decision         chan error
	next             time.Time
	notice, selected string
}

func clusterAlertIcon() *ebiten.Image {
	const name = "cluster-alert"
	if tabIcons[name] == nil {
		icon := ebiten.NewImage(tabIconSize, tabIconSize)
		icon.DrawImage(emojiIcon("1f5a7"), &ebiten.DrawImageOptions{})
		vector.DrawFilledCircle(icon, 22, 6, 6, color.RGBA{255, 94, 62, 255}, true)
		tabIcons[name] = icon
	}
	return tabIcons[name]
}

// Detach old buffered replies and the frozen background of an open prompt.
func (g *Game) resetDeviceAlerts() {
	if len(g.cluster.devices.rows) > 0 || g.cluster.devices.notice != "" {
		g.actions.background = nil
		g.layoutDirty = true
	}
	g.cluster.devices = deviceAlerts{}
	g.reconcileDeviceChoices()
}

// Never renumber a spoken choice when one request disappears. Close the
// affected clarification and require a new lookup against the live inbox.
func (g *Game) reconcileDeviceChoices() {
	a := &g.cluster.devices
	live := func(id string) bool {
		return slices.ContainsFunc(a.rows, func(r domain.DeviceRequest) bool {
			return r.ID == id
		})
	}
	if a.selected != "" && !live(a.selected) {
		a.selected = ""
	}
	for _, choice := range g.actions.choices {
		if choice.Address.Kind == "device-request" && !live(choice.Address.Target) {
			g.closeActionScreen()
			return
		}
	}
}

func (g *Game) pollDeviceAlerts() {
	src, ok := g.runtimeInfo.Queries.(requestSource)
	a := &g.cluster.devices
	if !ok || g.serviceProjection.directoryLocked || g.runContext == nil || g.runContext.Err() != nil {
		return
	}
	now := time.Now()
	select {
	case err := <-a.decision:
		a.decision = nil
		a.notice = ""
		if err != nil {
			a.notice = "Request unavailable. Check whether it expired or was handled elsewhere."
		}
		a.next = time.Time{}
		g.layoutDirty = true
	default:
	}
	select {
	case rows := <-a.pending:
		a.pending = nil
		if !slices.Equal(rows, a.rows) {
			for _, old := range a.rows {
				if !slices.Contains(rows, old) {
					g.actions.background = nil
					break
				}
			}
			a.rows = rows
			g.layoutDirty = true
		}
	default:
	}
	before := len(a.rows)
	a.rows = slices.DeleteFunc(a.rows, func(r domain.DeviceRequest) bool {
		return r.Expires <= now.UnixMilli()
	})
	if before != len(a.rows) {
		g.actions.background = nil
		g.layoutDirty = true
	}
	g.reconcileDeviceChoices()
	if a.pending != nil || a.decision != nil || now.Before(a.next) {
		return
	}
	a.next = now.Add(2 * time.Second)
	ch := make(chan []domain.DeviceRequest, 1)
	a.pending = ch
	ctx := g.runContext
	go func() {
		call, cancel := context.WithTimeout(ctx, 2*time.Second)
		defer cancel()
		rows, err := src.DeviceRequests(call)
		if err != nil {
			rows = nil
		}
		ch <- rows
	}()
}
func (g *Game) decideDevice(r domain.DeviceRequest, choice string) {
	a := &g.cluster.devices
	src, ok := g.runtimeInfo.Queries.(requestSource)
	if !ok || a.decision != nil || !slices.Contains(a.rows, r) || time.Now().UnixMilli() >= r.Expires {
		return
	}
	ch := make(chan error, 1)
	a.pending = nil
	a.decision = ch
	a.rows = slices.DeleteFunc(a.rows, func(row domain.DeviceRequest) bool {
		return row.ID == r.ID
	})
	g.reconcileDeviceChoices()
	g.layoutDirty = true
	ctx := g.runContext
	go func() {
		call, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		ch <- src.DecideDevice(call, r.ID, choice)
	}()
}
func (g *Game) deviceAlerts(c *widget.Container) {
	width := max(72, g.masterPanePreferredWidth()-scrollbarGutter-36)
	label := func(s string) {
		c.AddChild(widget.NewText(widget.TextOpts.Text(wrapSelectorLabel(s, *g.theme.ButtonTheme.TextFace, width), g.theme.ButtonTheme.TextFace, g.theme.ButtonTheme.TextColor.Idle)))
	}
	a := &g.cluster.devices
	if a.notice != "" {
		label(a.notice)
	}
	rows := a.rows
	for i, r := range rows {
		if i > 0 && r.ID == a.selected {
			rows = slices.Clone(rows)
			copy(rows[1:i+1], rows[:i])
			rows[0] = r
			break
		}
	}
	for _, r := range rows {
		label("Device request · " + r.Host + " (" + r.OS + ")")
		label(r.Purpose())
		label("From " + r.Address + " · expires " + time.UnixMilli(r.Expires).Local().Format("15:04:05"))
		label("Verify the device key")
		label(r.Device)
		if r.Kind == "identity" {
			label("Approval sends a password-protected copy of your personal key.")
		}
		label("Block rejects future requests from this key.")
		for _, opt := range []struct{ title, choice string }{{"Deny", "deny"}, {"Approve", "approve"}, {"Block device", "block"}} {
			btn := g.projectButton(c, opt.title, func() {
				g.decideDevice(r, opt.choice)
			})
			btn.GetWidget().Disabled = a.decision != nil
		}
	}
}
func (g *Game) deviceAlertActions(add registerAction) {
	for i, tab := range g.shell.Snapshot().Tabs {
		if tab.ID() != hud.TabCluster || !tab.Descriptor.Enabled || !tab.Descriptor.Visible {
			continue
		}
		now := time.Now().UnixMilli()
		for _, r := range g.cluster.devices.rows {
			if r.Expires <= now {
				continue
			}
			title := "Review " + r.Kind + " request from " + r.Host
			pin := r.Device[:min(8, len(r.Device))]
			for _, other := range g.cluster.devices.rows {
				if other.ID == r.ID || other.Expires <= now {
					continue
				}
				if hud.CommandWords(other.Device[:min(8, len(other.Device))]) == hud.CommandWords(pin) {
					pin = r.Device
					break
				}
			}
			add("device-request", string(hud.TabCluster), r.ID, title, "Cluster / "+title+" / "+pin, func() {
				g.selectTab(i, nil)
				g.detailOpen[hud.TabCluster] = false
				g.cluster.devices.selected = r.ID
				if g.masterScroll.key == string(hud.TabCluster) && g.masterScroll.pane != nil {
					g.masterScroll.pane.ScrollTop = 0
				}
				g.layoutDirty = true
			})
		}
	}
}
