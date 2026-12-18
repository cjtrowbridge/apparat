//go:build gui

// Edits a snapshot of one device's network grants in the shared in-app modal.
// Reads and writes leave the render thread and only explicit Save changes the listener.
package gui

import (
	"context"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/cjtrowbridge/apparat/internal/domain"
	"github.com/ebitenui/ebitenui/widget"
)

const networkTitle = "Select network interfaces for Apparat to use"

type networkSource interface {
	NetworkInterfaces(context.Context, string, *domain.NetworkInterfaces) (domain.NetworkInterfaces, error)
}

type interfaceResult struct {
	state domain.NetworkInterfaces
	err   error
}
type interfaceSelection struct {
	worker  string
	state   domain.NetworkInterfaces
	pending chan interfaceResult
	message string
	saving  bool
}

func (g *Game) clusterBackControl(c *widget.Container, f *clusterFrame) {
	if f.route.Page == "remove-worker" {
		g.projectButton(c, "Cancel", g.clusterBack)
	} else {
		c.AddChild(g.hudIcon("1f519", g.clusterBack))
	}
}

func (g *Game) configureAPI() {
	g.selectNetworks("")
}

func (g *Game) selectNetworks(worker string) {
	s := &interfaceSelection{worker: worker}
	g.actions.networks = s
	g.actions.panelTitle = networkTitle
	name := "this device"
	for _, w := range g.serviceProjection.Devices {
		if w.Fingerprint == worker {
			name = w.DisplayName()
		}
	}
	g.actions.panelDescription = "Allow incoming Apparat connections on " + name + ". Leave all unchecked for client only. Transit lets authorized peers reach other Apparat workers through this device. Removing a network can disconnect you."
	g.actions.panelBody = func(c *widget.Container) {
		g.networkForm(c, s)
	}
	g.loadNetworks(s, nil)
	g.actionNotice(networkTitle, nil)
}

func (g *Game) loadNetworks(s *interfaceSelection, save *domain.NetworkInterfaces) {
	source, ok := g.runtimeInfo.Queries.(networkSource)
	if !ok || s.pending != nil {
		s.message = "Network settings unavailable."
		return
	}
	s.saving = save != nil
	s.message = "Checking interfaces…"
	if s.saving {
		s.message = "Saving selection…"
	}
	ch := make(chan interfaceResult, 1)
	s.pending = ch
	g.layoutDirty = true
	ctx := g.runContext
	if ctx == nil {
		ctx = context.Background()
	}
	go func() {
		call, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		state, err := source.NetworkInterfaces(call, s.worker, save)
		ch <- interfaceResult{state, err}
	}()
}

func (g *Game) pollNetworkSelection() {
	s := g.actions.networks
	if s == nil {
		source, ok := g.runtimeInfo.Queries.(interface{ TakeNetworkSetupRequest() bool })
		if ok && runtime.GOOS == "linux" && g.actions.mode == "" && source.TakeNetworkSetupRequest() {
			g.configureAPI()
		}
		return
	}
	select {
	case result := <-s.pending:
		s.pending = nil
		g.layoutDirty = true
		if result.err != nil {
			s.message = "Could not confirm settings. Check your connection and reload."
			return
		}
		if s.saving {
			g.backActionScreen()
			return
		}
		s.state = result.state
		s.message = ""
	default:
	}
}

func (g *Game) networkForm(c *widget.Container, s *interfaceSelection) {
	width := float64(max(48, g.choiceBounds().Dx()-52))
	text := func(value string) {
		c.AddChild(widget.NewText(widget.TextOpts.Text(value, g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color.Idle), widget.TextOpts.MaxWidth(width)))
	}
	if s.message != "" {
		text(s.message)
	}
	if s.pending != nil {
		return
	}
	if s.state.Revision != "" {
		choices := append(slices.Clone(s.state.Available), s.state.Selected...)
		slices.Sort(choices)
		for _, key := range slices.Compact(choices) {
			fields := strings.Split(key, "/")
			if len(fields) != 4 {
				continue
			}
			label := fields[0] + " · " + fields[3]
			if fields[0] == "tailscale0" {
				label = "Tailscale · " + fields[3]
				if s.worker != "" {
					label += ":44571"
				}
			}
			if !slices.Contains(s.state.Available, key) {
				label += " (unavailable)"
			}
			checked := slices.Contains(s.state.Selected, key)
			if checked {
				label = "[✓] " + label
			} else {
				label = "[  ] " + label
			}
			g.projectButton(c, wrapSelectorLabel(label, *g.theme.ButtonTheme.TextFace, int(width)-32), func() {
				if checked {
					s.state.Transit = slices.DeleteFunc(s.state.Transit, func(v string) bool {
						return v == key
					})
					s.state.Selected = slices.DeleteFunc(s.state.Selected, func(v string) bool {
						return v == key
					})
				} else if slices.Contains(s.state.Available, key) {
					s.state.Selected = append(s.state.Selected, key)
				}
				g.layoutDirty = true
			})
			if checked {
				transit := slices.Contains(s.state.Transit, key)
				name := "[  ] Allow Apparat transit on " + fields[0]
				if transit {
					name = "[✓] Allow Apparat transit on " + fields[0]
				}
				g.projectButton(c, wrapSelectorLabel(name, *g.theme.ButtonTheme.TextFace, int(width)-32), func() {
					if transit {
						s.state.Transit = slices.DeleteFunc(s.state.Transit, func(v string) bool {
							return v == key
						})
					} else {
						s.state.Transit = append(s.state.Transit, key)
					}
					g.layoutDirty = true
				})
			}
		}
		g.projectButton(c, "Save selection", func() {
			snapshot := s.state
			snapshot.Selected = append([]string{}, s.state.Selected...)
			g.loadNetworks(s, &snapshot)
		})
	}
	g.projectButton(c, "Reload interfaces", func() {
		g.loadNetworks(s, nil)
	})
}
