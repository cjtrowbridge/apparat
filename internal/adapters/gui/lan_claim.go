//go:build gui

// Runs claim I/O asynchronously and presents its trust questions on the selected host page.
// Each decision belongs to one probe and is abandoned when the operator leaves the page.
package gui

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/ebitenui/ebitenui/widget"
)

type claimQuestion struct {
	Op, Message string
	Options     []string
	answer      chan string
}

type inlineClaim struct {
	revision  uint64
	cancel    context.CancelFunc
	questions chan *claimQuestion
	result    chan string
	current   *claimQuestion
	status    string
	done      bool
}

func (g *Game) beginClaim(host string) {
	run := g.runtimeInfo.ClaimHost
	if run == nil || g.lan.claim != nil || !slices.Contains(g.discoverableNames(), host) {
		return
	}
	g.openPeer(host)
	g.startClaim(g.lan.device, host)
}
func (g *Game) directClaim() {
	host := strings.TrimSpace(g.lan.endpoint)
	if host == "" || g.lan.claim != nil || g.runtimeInfo.ClaimHost == nil {
		return
	}
	g.lan.selected = host
	g.lan.direct = true
	g.startClaim("manual-endpoint", host)
}
func (g *Game) startClaim(network, host string) {
	run := g.runtimeInfo.ClaimHost
	ctx, cancel := context.WithCancel(g.projects.ctx)
	c := &inlineClaim{cancel: cancel, questions: make(chan *claimQuestion), result: make(chan string, 1), status: "Checking worker identity…"}
	// A repeated probe can present exactly the same fingerprint and choices.
	g.lan.sequence++
	c.revision = g.lan.sequence
	g.lan.claim = c

	g.projects.workers.Go(func() {
		status, err := run(ctx, network, host, func(request string) string {
			return c.ask(ctx, request)
		})
		if err != nil {
			status = err.Error()
		}
		c.result <- status
	})
	g.layoutDirty = true
}

func (c *inlineClaim) ask(ctx context.Context, request string) string {
	q := &claimQuestion{answer: make(chan string, 1)}
	if json.Unmarshal([]byte(request), q) != nil || q.Op != "trust" || len(q.Options) == 0 {
		return "null"
	}
	select {
	case c.questions <- q:
	case <-ctx.Done():
		return "null"
	}
	select {
	case choice := <-q.answer:
		value, _ := json.Marshal(choice)
		return string(value)
	case <-ctx.Done():
		return "null"
	}
}

func (g *Game) pollClaim() {
	c := g.lan.claim
	if c == nil || c.done {
		return
	}
	select {
	case c.current = <-c.questions:
		if !g.lan.direct && !slices.Contains(g.discoverableNames(), g.lan.selected) {
			g.leavePeer()
			return
		}
		c.status = ""
	case c.status = <-c.result:
		c.done = true
		c.cancel()
	default:
		return
	}
	g.layoutDirty = true
}

func (g *Game) answerClaim(q *claimQuestion, choice string) {
	c := g.lan.claim
	if c == nil || q == nil || c.current != q || !slices.Contains(q.Options, choice) {
		return
	}
	c.current = nil
	c.status = "Finishing claim…"
	q.answer <- choice
	g.layoutDirty = true
}

func (g *Game) claimContent(parent *widget.Container) {
	c := g.lan.claim
	q := c.current
	if q == nil {
		parent.AddChild(g.detailText(c.status))
		return
	}
	parent.AddChild(g.formLabel("Verify worker fingerprint"))
	width := max(44, g.detailPanePreferredWidth()-40)
	for line := range strings.SplitSeq(q.Message, "\n") {
		parent.AddChild(widget.NewText(widget.TextOpts.Text(wrapSelectorLabel(line, *g.theme.ButtonTheme.TextFace, width), g.theme.ButtonTheme.TextFace, g.theme.LabelTheme.Color.Idle)))
	}
	for _, choice := range q.Options {
		g.projectButton(parent, choice, func() {
			g.answerClaim(q, choice)
		})
	}
}

func (g *Game) registerClaimStart(add registerAction, owner, path, name, label string, navigate func()) {
	if g.runtimeInfo.ClaimHost != nil && g.lan.claim == nil {
		add("claim-dialog", owner, g.candidateID(name), "Claim "+label, path+" / "+label+" / Claim host", func() {
			navigate()
			g.beginClaim(name)
		})
	}
}

func (g *Game) claimActions(add registerAction, owner, path string) {
	c := g.lan.claim
	if c == nil && g.runtimeInfo.ClaimHost != nil && strings.TrimSpace(g.lan.endpoint) != "" && g.lan.selected == "" {
		id := fmt.Sprintf("manual-endpoint/%x", sha256.Sum256([]byte(strings.TrimSpace(g.lan.endpoint))))
		add("claim-dialog", owner, id, "Check worker identity", path+" / Check worker identity", g.directClaim)
	}
	if c == nil || c.current == nil {
		return
	}
	q := c.current
	for _, choice := range q.Options {
		add("claim-decision", owner, fmt.Sprintf("claim/%d/%x/%s", c.revision, sha256.Sum256([]byte(q.Message)), choice), choice, path+" / "+g.lan.selected+" / "+choice, func() {
			g.answerClaim(q, choice)
		})
	}
}
