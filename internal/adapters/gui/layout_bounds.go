//go:build gui

// Computes bounded tab and content geometry.
// Dependencies: github.com/ebitenui/ebitenui/input, github.com/ebitenui/ebitenui/widget, github.com/hajimehoshi/ebiten/v2.
package gui

import (
	"github.com/cjtrowbridge/apparat/internal/hud"
	"image"
	"image/color"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/ebitenui/ebitenui/input"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	ebitentext "github.com/hajimehoshi/ebiten/v2/text/v2"
)

type boundedPreferredWidget struct {
	child    widget.PreferredSizeLocateableWidget
	maxWidth func() int
	fixed    bool
}

func boundPreferredWidth(child widget.PreferredSizeLocateableWidget, maxWidth func() int) widget.PreferredSizeLocateableWidget {
	return &boundedPreferredWidget{child: child, maxWidth: maxWidth}
}

func (b *boundedPreferredWidget) GetWidget() *widget.Widget {
	return b.child.GetWidget()
}

func (b *boundedPreferredWidget) PreferredSize() (int, int) {
	width, height := b.child.PreferredSize()
	if b.maxWidth == nil {
		return width, height
	}
	limit := b.maxWidth()
	if limit > 0 && (b.fixed || width > limit) {
		width = limit
	}
	return width, height
}

func (b *boundedPreferredWidget) SetLocation(rect image.Rectangle) {
	b.child.SetLocation(rect)
}

func (b *boundedPreferredWidget) Validate() {
	b.child.Validate()
}

func (b *boundedPreferredWidget) RequestRelayout() {
	{
		relayoutable, ok := b.child.(widget.Relayoutable)
		if ok {
			relayoutable.RequestRelayout()
		}
	}
}

func (b *boundedPreferredWidget) Render(screen *ebiten.Image) {
	{
		renderer, ok := b.child.(widget.Renderer)
		if ok {
			renderer.Render(screen)
		}
	}
}

func (b *boundedPreferredWidget) Update(updObj *widget.UpdateObject) {
	{
		updater, ok := b.child.(widget.Updater)
		if ok {
			updater.Update(updObj)
		}
	}
}

func (b *boundedPreferredWidget) SetupInputLayer(def input.DeferredSetupInputLayerFunc) {
	{
		layerer, ok := b.child.(input.Layerer)
		if ok {
			layerer.SetupInputLayer(def)
		}
	}
}

func (b *boundedPreferredWidget) GetFocusers() []widget.Focuser {
	{
		container, ok := b.child.(interface{ GetFocusers() []widget.Focuser })
		if ok {
			return container.GetFocusers()
		}
	}
	return nil
}

func (b *boundedPreferredWidget) GetDropTargets() []widget.HasWidget {
	{
		dropper, ok := b.child.(widget.Dropper)
		if ok {
			return dropper.GetDropTargets()
		}
	}
	return nil
}

func (game *Game) hudPreferredWidth() int {
	return max(120, game.contentWidth()-(windowMargin*2))
}

func (game *Game) hudTextMaxWidth() float64 {
	return float64(max(120, game.hudPreferredWidth()-72))
}

func (game *Game) detailTextMaxWidth() float64 {
	// Keep readable detail text outside the floating PTT capture region.
	width := game.hudPreferredWidth() - 72 - (2*pttRadius + pttMargin)
	if !game.collapsed() {
		width -= game.masterListWidth() + 24 + 2*windowMargin
	}
	return float64(max(120, width))
}

func (game *Game) hudText(value string) *widget.Text {
	return widget.NewText(
		widget.TextOpts.Text(value, game.theme.ButtonTheme.TextFace, color.White),
		widget.TextOpts.MaxWidth(game.hudTextMaxWidth()),
	)
}

func (game *Game) detailText(value string) *widget.Text {
	return widget.NewText(
		widget.TextOpts.Text(value, game.theme.ButtonTheme.TextFace, color.White),
		widget.TextOpts.MaxWidth(game.detailTextMaxWidth()),
	)
}

// Keep words intact where possible, then break long names at rune boundaries.
func wrapSelectorLabel(label string, face ebitentext.Face, width int) string {
	fits := func(line string) bool {
		measured, _ := ebitentext.Measure(line, face, 0)
		return measured <= float64(width)
	}
	if fits(label) {
		return label
	}

	var lines []string
	line := ""
	for _, word := range strings.Fields(label) {
		if line != "" {
			candidate := line + " " + word
			if fits(candidate) {
				line = candidate
				continue
			}
			lines = append(lines, line)
			line = ""
		}
		if fits(word) {
			line = word
			continue
		}
		for _, letter := range word {
			candidate := line + string(letter)
			if line != "" && !fits(candidate) {
				lines = append(lines, line)
				line = string(letter)
			} else {
				line = candidate
			}
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// Preserve every character, including repeated spaces in directory names.
func wrapSelectorPath(path string, face ebitentext.Face, width int) string {
	var result strings.Builder
	start := 0
	for offset := range path {
		_, bytes := utf8.DecodeRuneInString(path[offset:])
		end := offset + bytes
		size, _ := ebitentext.Measure(path[start:end], face, 0)
		if offset > start && size > float64(width) {
			result.WriteString(path[start:offset])
			result.WriteByte('\n')
			start = offset
		}
	}
	result.WriteString(path[start:])
	return result.String()
}

const railGutter = tabIconButtonWidth + bodyGap

func placementLabel(setting string) string {
	switch setting {
	case "bottom":
		return "Bottom"
	case "left_rail":
		return "Left"
	case "right_rail":
		return "Right"
	case "responsive":
		return "Responsive"
	default:
		return "Top"
	}
}

func (game *Game) bottomTabs() bool {
	return game.prefs.Placement == "bottom" || game.prefs.Placement == "responsive" && game.height > game.width
}

// Fall back to the scrollable top strip when a rail cannot fit every tab.
func (game *Game) sideRail() string {
	mode := game.prefs.Placement
	if game.bottomTabs() || mode == "top" || mode == "" {
		return ""
	}
	count := len(game.shell.Snapshot().Tabs)
	if game.height-tabTop-diagnosticsHeight < count*tabHeight+(count-1)*tabGap {
		return ""
	}
	if mode == "responsive" {
		if game.width-railGutter < collapsedWidth {
			return ""
		}
		return "left_rail"
	}
	return mode
}
func (game *Game) contentWidth() int {
	if game.sideRail() != "" {
		return game.width - railGutter
	}
	return game.width
}

func (game *Game) pttCenter() (int, int) {
	if game.actions.mode == "choose" {
		bounds := game.choiceBounds()
		return bounds.Max.X - pttRadius - 8, bounds.Max.Y - pttRadius - 4
	}
	if game.actions.mode != "" {
		return game.width - windowMargin - pttRadius, game.height - pttRadius - 4
	}
	x := game.width - pttMargin - pttRadius
	if game.sideRail() == "right_rail" {
		x -= railGutter
	}
	y := game.height - diagnosticsHeight - pttMargin - pttRadius
	slot := game.planning.pttSlot
	if slot != nil && !slot.Rect.Empty() {
		return slot.Rect.Min.X + slot.Rect.Dx()/2, slot.Rect.Min.Y + slot.Rect.Dy()/2
	}
	if game.bottomTabs() {
		y -= tabHeight + bodyGap
	}
	return x, y
}

func (game *Game) detailSections(tabData hud.Tab) []hud.Section {
	if len(tabData.Sections) == 0 {
		return nil
	}
	index := game.selectedSectionIndex(tabData)
	if index < 0 {
		return nil
	}
	return []hud.Section{tabData.Sections[index]}
}

func (game *Game) collapsed() bool {
	return game.contentWidth() < collapsedWidth
}

func (game *Game) masterListWidth() int {
	if game.collapsed() {
		return 0
	}
	return game.splitWidth
}

func (game *Game) masterPanePreferredWidth() int {
	if game.collapsed() {
		return game.hudPreferredWidth()
	}
	return min(game.masterListWidth(), game.hudPreferredWidth())
}

func (game *Game) detailPanePreferredWidth() int {
	if game.collapsed() {
		return game.hudPreferredWidth()
	}
	return max(120, game.hudPreferredWidth()-game.masterListWidth()-24-2*windowMargin)
}

func (f *clusterFrame) policyText() bool {
	switch f.route.Page {
	case "settings", "remove-worker", "user", "group", "people", "access", "pool-add-user", "pool-policy":
		return true
	}
	return f.form != nil && f.form.Confirm != ""
}

// Leave ordinary line breaks to the widget. Only unbroken identifiers
// longer than the pane need extra breaks before layout.
var policyWord = regexp.MustCompile(`\S+`)

func fitPolicyWords(text string, face ebitentext.Face, width int) string {
	return policyWord.ReplaceAllStringFunc(text, func(word string) string {
		return wrapSelectorLabel(word, face, width)
	})
}

func (g *Game) clusterPageTitle(f *clusterFrame) *widget.Text {
	title := f.page.Title
	if f.policyText() {
		title = fitPolicyWords(title, *g.pageTitleFace, max(120, g.detailPanePreferredWidth()-72))
	} else if f.route.Page == "performance" && f.route.Target != "" {
		title = wrapSelectorPath(title, *g.pageTitleFace, int(g.detailTextMaxWidth()))
	}
	return widget.NewText(widget.TextOpts.Text(title, g.pageTitleFace, g.theme.ButtonTheme.TextColor.Idle), widget.TextOpts.MaxWidth(float64(max(1, g.detailPanePreferredWidth()-24))))
}

func (g *Game) clusterPageDetail(f *clusterFrame) *widget.Text {
	if f.policyText() {
		return g.detailText(fitPolicyWords(f.page.Detail, *g.theme.ButtonTheme.TextFace, int(g.detailTextMaxWidth())))
	}
	records := f.route.Page == "performance" && f.route.Target != ""
	if !records && f.route.Page != "sync" && f.route.Page != "task" && f.route.Page != "inference-task" {
		return g.detailText(f.page.Detail)
	}
	return g.recordText(f.page.Detail)
}

func (g *Game) recordText(source string) *widget.Text {
	face := g.theme.ButtonTheme.TextFace
	value := wrapCaptureRecords(source, *face, int(g.detailTextMaxWidth()))
	return widget.NewText(widget.TextOpts.Text(value, face, color.White))
}

// Bound unbroken fingerprints, digests and JSON before layout. Keep source bytes and
// continuation offsets on the frame, independent of the current display width.
func wrapCaptureRecords(value string, face ebitentext.Face, width int) string {
	var out strings.Builder
	advances := make(map[rune]float64)
	start := 0
	var used float64
	write := func(end int) {
		line := value[start:end]
		if ebitentext.Advance(line, face) > float64(width) {
			line = wrapSelectorPath(line, face, width)
		}
		out.WriteString(line)
	}
	for i, r := range value {
		if r == '\n' {
			write(i)
			out.WriteByte('\n')
			start, used = i+1, 0
			continue
		}
		size, ok := advances[r]
		if !ok {
			size = ebitentext.Advance(string(r), face)
			advances[r] = size
		}
		if i > start && (used+size > float64(width) || i-start >= 1024) {
			write(i)
			out.WriteByte('\n')
			start, used = i, 0
		}
		used += size
	}
	write(len(value))
	return out.String()
}
