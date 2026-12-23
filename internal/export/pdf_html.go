package export

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

const htmlCssPxMM = 25.4 / 96.0

// htmlCol is an sRGB colour with straight alpha for HTML/CSS painting.
type htmlCol struct {
	r, g, b int
	a       float64
}

func htmlColOf(c htmlcss.Color) (htmlCol, bool) {
	if !c.Set {
		return htmlCol{}, false
	}
	return htmlCol{r: int(c.R), g: int(c.G), b: int(c.B), a: float64(c.A) / 255.0}, true
}

func htmlColPDF(c htmlCol) pdfColor { return pdfColor{c.r, c.g, c.b} }

func htmlDefaultCol(c pdfColor) htmlCol { return htmlCol{r: c.r, g: c.g, b: c.b, a: 1} }

// htmlTextStyle is the resolved print style of one inline text run.
type htmlTextStyle struct {
	style  pdfTextStyle // bold/italic/underline/strike/mono bits
	sizePt float64
	color  htmlCol
	link   string
	hasBg  bool
	bg     htmlCol
}

func (s *htmlTextStyle) setBit(mask pdfTextStyle, on bool) {
	if on {
		s.style |= mask
	} else {
		s.style &^= mask
	}
}

// htmlStyleCtx carries inherited context while walking an htmlcss tree.
type htmlStyleCtx struct {
	base       htmlTextStyle
	baseFontPx float64
	align      htmlcss.TextAlign
	mono       bool
	link       string
	pre        bool
}

type htmlBoxMetrics struct {
	margin     [4]float64 // top,right,bottom,left (mm)
	marginAuto [4]bool
	padding    [4]float64
	borderW    float64
	borderCol  htmlCol
	hasBorder  bool
	dashed     bool
	radius     float64
	bg         htmlCol
	hasBg      bool
	width      float64
	hasWidth   bool
	height     float64
	hasHeight  bool
	fontPx     float64
}

type htmlBoxDraw struct {
	x, y, w, h float64
	hasBg      bool
	bg         htmlCol
	hasBorder  bool
	borderW    float64
	borderCol  htmlCol
	dashed     bool
	radius     float64
}

type htmlTextRunDraw struct {
	x, baseline float64
	width       float64
	text        string
	style       pdfTextStyle
	sizePt      float64
	color       htmlCol
	hasBg       bool
	bg          htmlCol
	link        string
}

type htmlAtomDraw struct {
	x, y                   float64 // outer top-left relative to the containing layout root
	width, height          float64 // outer box including margins
	baseline               float64 // baseline offset from outer top
	ox, oy                 float64 // offset from outer box to the border-box layout
	layout                 *htmlLayout
	hasImage               bool
	image                  []byte
	imgX, imgY, imgW, imgH float64 // image rect relative to outer box
	link                   string
	refit                  func(maxW float64) *htmlAtomDraw
	fitWidth               bool // re-resolve percentage width/max-width against the laid-out line
}

type htmlLineDraw struct {
	y, height float64
	runs      []htmlTextRunDraw
	atoms     []*htmlAtomDraw
}

type htmlLayout struct {
	boxes    []htmlBoxDraw
	lines    []htmlLineDraw
	width    float64
	height   float64
	baseline float64
}

func (dst *htmlLayout) appendTranslated(src *htmlLayout, dx, dy float64) {
	if src == nil {
		return
	}
	for _, b := range src.boxes {
		b.x += dx
		b.y += dy
		dst.boxes = append(dst.boxes, b)
	}
	for _, line := range src.lines {
		line.y += dy
		for i := range line.runs {
			line.runs[i].x += dx
			line.runs[i].baseline += dy
		}
		for i := range line.atoms {
			a := *line.atoms[i]
			a.x += dx
			a.y += dy
			cp := a
			line.atoms[i] = &cp
		}
		dst.lines = append(dst.lines, line)
	}
}

type htmlLayoutState struct {
	p          *pdfEngine
	out        *htmlLayout
	base       htmlTextStyle
	baseFontPx float64
}

func (p *pdfEngine) prepareHTML(doc *markdown.Doc) {
	p.htmlRules = nil
	p.htmlStyles = make(map[string]bool)
	if doc == nil {
		return
	}
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.HTMLBlock || strings.TrimSpace(n.Text) == "" {
			continue
		}
		root := htmlcss.ParseFragment(n.Text)
		p.addHTMLRules(root)
	}
}

// addHTMLRules registers the <style> blocks found in root once, so CSS in
// top-level and nested HTML blocks (quotes, list items) applies consistently.
func (p *pdfEngine) addHTMLRules(root *htmlcss.Node) {
	if root == nil {
		return
	}
	if p.htmlStyles == nil {
		p.htmlStyles = make(map[string]bool)
	}
	for _, css := range htmlcss.StyleTexts(root) {
		if p.htmlStyles[css] {
			continue
		}
		p.htmlStyles[css] = true
		p.htmlRules = append(p.htmlRules, htmlcss.ParseStylesheet(css)...)
	}
}

func htmlRenderableHTML(root *htmlcss.Node) bool {
	if root == nil {
		return false
	}
	var walk func(*htmlcss.Node) bool
	walk = func(n *htmlcss.Node) bool {
		if n.IsText() {
			return strings.TrimSpace(n.Text) != ""
		}
		if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
			return false
		}
		if n.Tag != "#root" {
			return true
		}
		for _, c := range n.Children {
			if walk(c) {
				return true
			}
		}
		return false
	}
	return walk(root)
}

func htmlStyleOnly(root *htmlcss.Node) bool {
	if root == nil {
		return false
	}
	var walk func(*htmlcss.Node) bool
	walk = func(n *htmlcss.Node) bool {
		if n.IsText() {
			return false
		}
		if n.Tag == "style" {
			return true
		}
		for _, c := range n.Children {
			if walk(c) {
				return true
			}
		}
		return false
	}
	return walk(root)
}

func htmlBlockText(r *renderer, n markdown.Node) string {
	if n.Start >= 0 && n.End > n.Start && n.End <= len(r.src) {
		return r.src[n.Start:n.End]
	}
	return n.Text
}

func (p *pdfEngine) renderHTMLBlock(r *renderer, n markdown.Node, ctx pdfCtx) int {
	raw := htmlBlockText(r, n)
	root := htmlcss.ParseFragment(raw)
	p.addHTMLRules(root)
	rootFontPx := float32(pdfBodyPt * 96.0 / 72.0)
	htmlcss.Compute(root, p.htmlRules, rootFontPx)
	last := r.nodeLastLine(n) + 1
	if !htmlRenderableHTML(root) {
		if htmlStyleOnly(root) {
			return last
		}
		p.renderCodeText(raw, ctx)
		p.gap(2.5)
		return last
	}
	avail := p.avail(ctx)
	base := htmlTextStyle{sizePt: pdfBodyPt, color: htmlDefaultCol(pdfColorBody)}
	state := &htmlLayoutState{p: p, out: &htmlLayout{}, base: base, baseFontPx: float64(rootFontPx)}
	rootCtx := htmlStyleCtx{
		base:       base,
		baseFontPx: float64(rootFontPx),
		align:      root.Style.TextAlign,
	}
	h := state.layoutBlockChildren(root, 0, 0, avail, rootCtx)
	layout := state.out
	layout.width = avail
	layout.height = h
	if layout.height > 0 && (len(layout.boxes) > 0 || len(layout.lines) > 0) {
		if p.y > p.marginTop+0.01 {
			p.gap(1.2)
		}
		p.drawHTMLLayout(layout, ctx)
		p.gap(2.0)
	}
	return last
}

func (p *pdfEngine) drawHTMLLayout(layout *htmlLayout, ctx pdfCtx) {
	if layout == nil || layout.height <= 0 {
		return
	}
	left := p.left(ctx)
	maxContentH := p.contentBottom - p.marginTop
	remaining := p.contentBottom - p.y
	if p.y > p.marginTop+0.01 && layout.height > remaining && layout.height <= maxContentH {
		p.newPage()
	} else if layout.height > maxContentH && remaining < maxContentH*0.3 {
		p.newPage()
	}
	startY := p.y
	lines := make([]htmlLineDraw, len(layout.lines))
	copy(lines, layout.lines)
	sort.SliceStable(lines, func(i, j int) bool { return lines[i].y < lines[j].y })

	type htmlSeg struct {
		origStart, origEnd float64
		physTop            float64
	}
	var segs []htmlSeg
	if len(lines) == 0 {
		// No text lines: split the box-only layout across pages if needed.
		orig := 0.0
		phys := startY
		for orig < layout.height-0.01 {
			segs = append(segs, htmlSeg{origStart: orig, origEnd: layout.height, physTop: phys})
			orig = layout.height
		}
		if len(segs) == 0 {
			segs = []htmlSeg{{origStart: 0, origEnd: layout.height, physTop: startY}}
		}
		// Only keep one segment if it fits; otherwise fall back to chunking.
		if layout.height > p.contentBottom-startY {
			segs = nil
			orig := 0.0
			physTop := startY
			for orig < layout.height-0.01 {
				avail := p.contentBottom - physTop
				if avail <= 1 {
					physTop = p.marginTop
					avail = p.contentBottom - p.marginTop
				}
				take := math.Min(avail, layout.height-orig)
				if take <= 0 {
					break
				}
				segs = append(segs, htmlSeg{origStart: orig, origEnd: orig + take, physTop: physTop})
				orig += take
				physTop = p.marginTop
			}
		}
	} else {
		var breaks []float64
		segOrigStart := 0.0
		physTop := startY
		for i, line := range lines {
			trailing := 0.0
			if i == len(lines)-1 {
				trailing = layout.height - (line.y + line.height)
				if trailing < 0 {
					trailing = 0
				}
			}
			if line.y < segOrigStart-0.01 {
				continue
			}
			linePhysTop := physTop + (line.y - segOrigStart)
			if linePhysTop+line.height+trailing > p.contentBottom+0.01 && linePhysTop > p.marginTop+0.01 {
				breaks = append(breaks, line.y)
				segOrigStart = line.y
				physTop = p.marginTop
			}
		}
		prevStart := 0.0
		prevPhys := startY
		for _, br := range breaks {
			if br <= 1e-6 {
				continue
			}
			segs = append(segs, htmlSeg{origStart: prevStart, origEnd: br, physTop: prevPhys})
			prevStart = br
			prevPhys = p.marginTop
		}
		segs = append(segs, htmlSeg{origStart: prevStart, origEnd: layout.height, physTop: prevPhys})
	}

	for si, seg := range segs {
		if si > 0 {
			p.newPage()
		}
		segH := seg.origEnd - seg.origStart
		if segH <= 0 {
			continue
		}
		if len(ctx.bars) > 0 {
			p.drawBars(ctx, seg.physTop, segH)
		}
		for _, b := range layout.boxes {
			top, bot := b.y, b.y+b.h
			sTop := math.Max(top, seg.origStart)
			sBot := math.Min(bot, seg.origEnd)
			if sBot <= sTop+1e-6 {
				continue
			}
			py := seg.physTop + (sTop - seg.origStart)
			p.drawHTMLBoxSlice(left+b.x, py, b.w, sBot-sTop, b, sTop <= top+1e-6, sBot >= bot-1e-6)
		}
		dy := seg.physTop - seg.origStart
		for _, line := range lines {
			if line.y < seg.origStart-1e-6 || line.y >= seg.origEnd-1e-6 {
				continue
			}
			p.drawHTMLLine(line, left, dy)
		}
		if si == len(segs)-1 {
			p.y = seg.physTop + (layout.height - seg.origStart)
			if p.y < seg.physTop {
				p.y = seg.physTop
			}
		}
	}
}

func (p *pdfEngine) drawHTMLSubLayout(sub *htmlLayout, dx, dy float64) {
	if sub == nil {
		return
	}
	for _, b := range sub.boxes {
		p.drawHTMLBoxSlice(dx+b.x, dy+b.y, b.w, b.h, b, true, true)
	}
	for _, line := range sub.lines {
		p.drawHTMLLine(line, dx, dy)
	}
}

func (p *pdfEngine) drawHTMLLine(line htmlLineDraw, dx, dy float64) {
	for _, run := range line.runs {
		p.drawHTMLTextRun(run, dx, dy)
	}
	for _, a := range line.atoms {
		p.drawHTMLAtom(a, dx, dy)
	}
}

func (p *pdfEngine) drawHTMLTextRun(run htmlTextRunDraw, dx, dy float64) {
	if run.text == "" || run.color.a <= 0 {
		return
	}
	x := dx + run.x
	baseline := dy + run.baseline
	if run.hasBg && run.bg.a > 0 {
		top := baseline - ptToMM(run.sizePt)*1.03
		h := ptToMM(run.sizePt) * 1.45
		p.drawHTMLBoxSlice(x, top, run.width, h, htmlBoxDraw{hasBg: true, bg: run.bg}, true, true)
	}
	changed := p.htmlSetAlpha(run.color.a)
	w := p.drawFontText(x, baseline, run.text, run.style, run.sizePt, htmlColPDF(run.color), run.style&styleBold != 0)
	if run.style&styleUnderline != 0 {
		p.f.SetDrawColor(run.color.r, run.color.g, run.color.b)
		p.f.SetLineWidth(0.16)
		ulY := baseline + ptToMM(run.sizePt)*0.16
		p.f.Line(x, ulY, x+w, ulY)
	}
	if run.style&styleStrike != 0 {
		p.f.SetDrawColor(run.color.r, run.color.g, run.color.b)
		p.f.SetLineWidth(0.16)
		sy := baseline - ptToMM(run.sizePt)*0.28
		p.f.Line(x, sy, x+w, sy)
	}
	if run.link != "" {
		p.addLinkRect(run.link, x, baseline-ptToMM(run.sizePt)*0.95, w, ptToMM(run.sizePt)*1.15)
	}
	p.htmlResetAlpha(changed)
}

func (p *pdfEngine) drawHTMLAtom(a *htmlAtomDraw, dx, dy float64) {
	if a == nil {
		return
	}
	ax, ay := dx+a.x, dy+a.y
	if a.layout != nil {
		p.drawHTMLSubLayout(a.layout, ax+a.ox, ay+a.oy)
	}
	if a.hasImage && len(a.image) > 0 && a.imgW > 0 && a.imgH > 0 {
		p.drawHTMLImageRect(a.image, ax+a.imgX, ay+a.imgY, a.imgW, a.imgH)
	}
	if a.link != "" {
		lx, ly, lw, lh := ax+a.ox, ay+a.oy, a.width-a.ox, a.height-a.oy
		if a.layout != nil {
			lw, lh = a.layout.width, a.layout.height
		}
		p.addLinkRect(a.link, lx, ly, lw, lh)
	}
}

func (p *pdfEngine) htmlSetAlpha(a float64) bool {
	if a >= 0.999 {
		return false
	}
	if a < 0 {
		a = 0
	}
	p.f.SetAlpha(a, "Normal")
	return true
}

func (p *pdfEngine) htmlResetAlpha(changed bool) {
	if changed {
		p.f.SetAlpha(1, "Normal")
	}
}

func (p *pdfEngine) htmlRoundRectPath(x, y, w, h, r float64) {
	if r <= 0.01 {
		p.f.MoveTo(x, y)
		p.f.LineTo(x+w, y)
		p.f.LineTo(x+w, y+h)
		p.f.LineTo(x, y+h)
		p.f.ClosePath()
		return
	}
	r = math.Min(r, math.Min(w, h)/2)
	k := 0.5522847498 * r
	p.f.MoveTo(x+r, y)
	p.f.LineTo(x+w-r, y)
	p.f.CurveBezierCubicTo(x+w-r+k, y, x+w, y+r-k, x+w, y+r)
	p.f.LineTo(x+w, y+h-r)
	p.f.CurveBezierCubicTo(x+w, y+h-r+k, x+w-r+k, y+h, x+w-r, y+h)
	p.f.LineTo(x+r, y+h)
	p.f.CurveBezierCubicTo(x+r-k, y+h, x, y+h-r+k, x, y+h-r)
	p.f.LineTo(x, y+r)
	p.f.CurveBezierCubicTo(x, y+r-k, x+r-k, y, x+r, y)
	p.f.ClosePath()
}

func (p *pdfEngine) drawHTMLBoxSlice(x, y, w, h float64, b htmlBoxDraw, topEdge, bottomEdge bool) {
	if w <= 0 || h <= 0 {
		return
	}
	full := topEdge && bottomEdge
	r := 0.0
	if full && b.radius > 0 {
		r = math.Min(b.radius, math.Min(w, h)/2)
	}
	if b.hasBg && b.bg.a > 0 {
		changed := p.htmlSetAlpha(b.bg.a)
		p.f.SetFillColor(b.bg.r, b.bg.g, b.bg.b)
		if r > 0.01 {
			p.htmlRoundRectPath(x, y, w, h, r)
			p.f.DrawPath("F")
		} else {
			p.f.Rect(x, y, w, h, "F")
		}
		p.htmlResetAlpha(changed)
	}
	if b.hasBorder && b.borderW > 0 && b.borderCol.a > 0 {
		changed := p.htmlSetAlpha(b.borderCol.a)
		p.f.SetDrawColor(b.borderCol.r, b.borderCol.g, b.borderCol.b)
		p.f.SetLineWidth(b.borderW)
		if b.dashed {
			p.f.SetDashPattern([]float64{1.5, 1.0}, 0)
		}
		if full {
			if r > 0.01 {
				p.htmlRoundRectPath(x, y, w, h, r)
				p.f.DrawPath("S")
			} else {
				p.f.Rect(x, y, w, h, "D")
			}
		} else {
			hw := b.borderW / 2
			lx := x + hw
			rx := x + w - hw
			p.f.Line(lx, y, lx, y+h)
			p.f.Line(rx, y, rx, y+h)
			if topEdge {
				p.f.Line(x+hw, y+hw, x+w-hw, y+hw)
			}
			if bottomEdge {
				p.f.Line(x+hw, y+h-bwHalf(b.borderW), x+w-hw, y+h-bwHalf(b.borderW))
			}
		}
		if b.dashed {
			p.f.SetDashPattern([]float64{}, 0)
		}
		p.htmlResetAlpha(changed)
	}
}

func bwHalf(w float64) float64 { return w / 2 }

// resolveHTMLBox resolves CSS box metrics into millimetres. parentContentW is
// the containing block width used for percentages; baseFontPx is the fallback
// CSS font size in DIPs when the element has no explicit computed size.
func resolveHTMLBox(st htmlcss.Style, tag string, parentContentW, baseFontPx float64) htmlBoxMetrics {
	var m htmlBoxMetrics
	m.fontPx = baseFontPx
	if st.HasFontSize() && st.FontSize.IsSet() && st.FontSize.Unit == htmlcss.UnitPx && st.FontSize.Value > 0 {
		m.fontPx = float64(st.FontSize.Value)
	}
	for i := 0; i < 4; i++ {
		if st.Margin[i].IsAuto() {
			m.marginAuto[i] = true
		} else if v, ok := htmlLengthMM(st.Margin[i], parentContentW); ok {
			m.margin[i] = v
		}
		if v, ok := htmlLengthMM(st.Padding[i], parentContentW); ok {
			m.padding[i] = v
		}
	}
	if st.HasBorder() && st.Border.Style != htmlcss.BorderNone && st.Border.Style != htmlcss.BorderUnset {
		if w, ok := htmlLengthMM(st.Border.Width, parentContentW); ok && w > 0 {
			m.hasBorder = true
			m.borderW = w
			m.dashed = st.Border.Style == htmlcss.BorderDashed
			if c, ok := htmlColOf(st.Border.Color); ok {
				m.borderCol = c
			} else if c, ok := htmlColOf(st.Color); ok {
				m.borderCol = c
			} else {
				m.borderCol = htmlDefaultCol(pdfColorBorder)
			}
		}
	}
	if st.HasBackgroundColor() {
		if c, ok := htmlColOf(st.BackgroundColor); ok && c.a > 0 {
			m.hasBg = true
			m.bg = c
		}
	}
	if st.HasBorderRadius() {
		if r, ok := htmlLengthMM(st.BorderRadius, parentContentW); ok && r > 0 {
			m.radius = r
		}
	}
	if st.HasWidth() && st.Width.IsSet() && !st.Width.IsAuto() {
		if w, ok := htmlLengthMM(st.Width, parentContentW); ok && w >= 0 {
			m.width = w
			m.hasWidth = true
		}
	}
	if st.HasHeight() && st.Height.IsSet() && !st.Height.IsAuto() && st.Height.Unit == htmlcss.UnitPx {
		m.height = float64(st.Height.Value) * htmlCssPxMM
		m.hasHeight = true
	}
	if tag == "hr" {
		if !m.hasHeight {
			m.height = htmlCssPxMM
			m.hasHeight = true
		}
		if !m.hasBg {
			m.hasBg = true
			m.bg = htmlDefaultCol(pdfColorBorder)
		}
		if !st.HasMargin() {
			v := 8 * htmlCssPxMM
			m.margin[0], m.margin[2] = v, v
		}
	}
	return m
}

func htmlLengthMM(l htmlcss.Length, baseMM float64) (float64, bool) {
	if !l.IsSet() || l.IsAuto() {
		return 0, false
	}
	basePx := float32(0)
	if baseMM > 0 {
		basePx = float32(baseMM / htmlCssPxMM)
	}
	px, ok := htmlcss.ResolvePx(l, basePx)
	if !ok {
		return 0, false
	}
	return float64(px) * htmlCssPxMM, true
}

func defaultMonoTag(tag string) bool {
	switch tag {
	case "code", "kbd", "samp", "tt", "pre":
		return true
	}
	return false
}

func isMonoFamily(family string) bool {
	f := strings.ToLower(family)
	for _, key := range []string{"mono", "courier", "consolas", "menlo", "monaco", "code", "fixed", "terminal"} {
		if strings.Contains(f, key) {
			return true
		}
	}
	return false
}

func (s *htmlLayoutState) applyNodeCtx(n *htmlcss.Node, ctx htmlStyleCtx) htmlStyleCtx {
	out := ctx
	if n == nil {
		return out
	}
	if n.Style.HasTextAlign() {
		out.align = n.Style.TextAlign
	}
	if n.Tag == "pre" {
		out.pre = true
	}
	if n.Tag == "a" {
		if href := n.Attr("href"); href != "" {
			if safe, ok := safeURL(href); ok && safe != "" {
				out.link = safe
			}
		}
	}
	if defaultMonoTag(n.Tag) {
		out.mono = true
	}
	if n.Style.HasFontFamily() && n.Style.FontFamily != "" {
		out.mono = isMonoFamily(n.Style.FontFamily)
	}
	return out
}

func (s *htmlLayoutState) textStyleFor(n *htmlcss.Node, ctx htmlStyleCtx) htmlTextStyle {
	out := ctx.base
	out.link = ctx.link
	st := n.Style
	if st.HasFontSize() && st.FontSize.IsSet() && st.FontSize.Unit == htmlcss.UnitPx && st.FontSize.Value > 0 {
		out.sizePt = float64(st.FontSize.Value) * 0.75
	}
	if st.HasFontWeight() {
		out.setBit(styleBold, st.FontWeight >= 600)
	}
	if st.HasFontStyle() {
		out.setBit(styleItalic, st.FontStyle == htmlcss.FontStyleItalic || st.FontStyle == htmlcss.FontStyleOblique)
	}
	if st.HasTextDecoration() {
		out.setBit(styleUnderline, st.TextDecoration&htmlcss.DecorationUnderline != 0)
		out.setBit(styleStrike, st.TextDecoration&htmlcss.DecorationLineThrough != 0)
	}
	if st.Color.Set {
		if c, ok := htmlColOf(st.Color); ok {
			out.color = c
		}
	}
	mono := ctx.mono
	if st.HasFontFamily() && st.FontFamily != "" {
		mono = isMonoFamily(st.FontFamily)
	}
	out.setBit(styleMono, mono)
	out.hasBg = false
	if st.HasBackgroundColor() {
		if c, ok := htmlColOf(st.BackgroundColor); ok && c.a > 0 {
			out.hasBg = true
			out.bg = c
		}
	}
	return out
}

func (s *htmlLayoutState) layoutBlockChildren(parent *htmlcss.Node, x, y, w float64, ctx htmlStyleCtx) float64 {
	startY := y
	var group []*htmlcss.Node
	flush := func() {
		if len(group) == 0 {
			return
		}
		h := s.layoutInlineParagraph(group, x, y, w, ctx)
		if h > 0 {
			y += h
		}
		group = nil
	}
	for _, ch := range parent.Children {
		if ch == nil {
			continue
		}
		if ch.IsText() {
			group = append(group, ch)
			continue
		}
		if htmlcss.IsSkippedTag(ch.Tag) || ch.Style.Display == htmlcss.DisplayNone {
			continue
		}
		if htmlIsBlockLevel(ch) {
			flush()
			m := resolveHTMLBox(ch.Style, ch.Tag, w, ctx.baseFontPx)
			if ch.Tag == "hr" && !ch.Style.HasMargin() {
				// default margins already applied by resolveHTMLBox
			}
			availForBox := w - m.margin[1] - m.margin[3]
			if availForBox < 0 {
				availForBox = 0
			}
			bw := availForBox
			if m.hasWidth {
				bw = m.width
				if bw > availForBox {
					bw = availForBox
				}
			}
			free := w - bw - m.margin[1] - m.margin[3]
			if free < 0 {
				free = 0
			}
			offset := 0.0
			switch {
			case m.marginAuto[1] && m.marginAuto[3]:
				offset = free / 2
			case m.marginAuto[3]:
				offset = 0
			case m.marginAuto[1]:
				offset = free
			}
			childX := x + m.margin[3] + offset
			childY := y + m.margin[0]
			h := s.layoutBlockWithMetrics(ch, m, childX, childY, bw, nil, ctx)
			y = childY + h + m.margin[2]
			continue
		}
		group = append(group, ch)
	}
	flush()
	return y - startY
}

func htmlIsBlockLevel(n *htmlcss.Node) bool {
	if n == nil || n.IsText() {
		return false
	}
	switch n.Style.Display {
	case htmlcss.DisplayBlock, htmlcss.DisplayFlex:
		return true
	}
	return false
}

func (s *htmlLayoutState) layoutBlockWithMetrics(n *htmlcss.Node, m htmlBoxMetrics, borderX, borderY, borderW float64, forcedH *float64, parentCtx htmlStyleCtx) float64 {
	boxIndex := -1
	if m.hasBg || m.hasBorder {
		boxIndex = len(s.out.boxes)
		s.out.boxes = append(s.out.boxes, htmlBoxDraw{
			x: borderX, y: borderY, w: borderW, h: 0,
			hasBg: m.hasBg, bg: m.bg,
			hasBorder: m.hasBorder, borderW: m.borderW, borderCol: m.borderCol, dashed: m.dashed,
			radius: m.radius,
		})
	}
	selfCtx := s.applyNodeCtx(n, parentCtx)
	contentX := borderX + m.borderW + m.padding[3]
	contentY := borderY + m.borderW + m.padding[0]
	contentW := borderW - 2*m.borderW - m.padding[1] - m.padding[3]
	if contentW < 0 {
		contentW = 0
	}
	var contentH float64
	if n.Tag == "hr" {
		contentH = 0
	} else if n.Style.Display == htmlcss.DisplayFlex {
		contentH = s.layoutFlexChildren(n, contentX, contentY, contentW, selfCtx)
	} else {
		contentH = s.layoutBlockChildren(n, contentX, contentY, contentW, selfCtx)
	}
	borderH := contentH + 2*m.borderW + m.padding[0] + m.padding[2]
	if m.hasHeight && m.height > borderH {
		borderH = m.height
	}
	if forcedH != nil && *forcedH > borderH {
		borderH = *forcedH
	}
	if boxIndex >= 0 {
		s.out.boxes[boxIndex].h = borderH
	}
	return borderH
}

func (s *htmlLayoutState) layoutFlexChildren(parent *htmlcss.Node, x, y, w float64, ctx htmlStyleCtx) float64 {
	var items []*htmlcss.Node
	for _, ch := range parent.Children {
		if ch == nil || ch.IsText() {
			if ch != nil && ch.IsText() && !ctx.pre && strings.TrimSpace(ch.Text) == "" {
				continue
			}
			if ch != nil {
				items = append(items, ch)
			}
			continue
		}
		if htmlcss.IsSkippedTag(ch.Tag) || ch.Style.Display == htmlcss.DisplayNone {
			continue
		}
		items = append(items, ch)
	}
	if len(items) == 0 {
		return 0
	}
	row := parent.Style.FlexDirection == 0 || parent.Style.FlexDirection == htmlcss.FlexRow || parent.Style.FlexDirection == htmlcss.FlexRowReverse
	reverse := parent.Style.FlexDirection == htmlcss.FlexRowReverse || parent.Style.FlexDirection == htmlcss.FlexColumnReverse
	if reverse {
		for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
			items[i], items[j] = items[j], items[i]
		}
	}
	gap := 0.0
	if parent.Style.HasGap() {
		if v, ok := htmlLengthMM(parent.Style.Gap, w); ok && v > 0 {
			gap = v
		}
	}
	type flexItem struct {
		node    *htmlcss.Node
		m       htmlBoxMetrics
		w, h    float64
		forcedH float64
	}
	fi := make([]flexItem, len(items))
	for i, n := range items {
		if n.IsText() {
			fi[i] = flexItem{node: n}
			continue
		}
		fi[i].m = resolveHTMLBox(n.Style, n.Tag, w, ctx.baseFontPx)
		fi[i].node = n
	}
	cross := 0.0
	if row {
		// Resolve item widths: explicit CSS width or max-content intrinsic width.
		totalOuter := 0.0
		for i := range fi {
			it := &fi[i]
			if it.node.IsText() {
				it.w = s.textMaxContentWidth(it.node, ctx)
			} else if it.m.hasWidth {
				it.w = it.m.width
			} else if it.node.Tag == "img" {
				it.w = s.htmlImageNaturalWidth(it.node, w, ctx)
			} else {
				it.w = s.intrinsicBoxWidth(it.node, w, ctx, it.m)
			}
			if it.w < 0 {
				it.w = 0
			}
			totalOuter += it.m.margin[3] + it.w + it.m.margin[1]
		}
		if len(fi) > 1 {
			totalOuter += gap * float64(len(fi)-1)
		}
		if totalOuter > w && totalOuter > 0 {
			// Shrink auto-width items first, then all items proportionally, so
			// flex rows never spill past the printable content width.
			avail := w - gap*float64(len(fi)-1)
			if avail < 0 {
				avail = 0
			}
			for i := range fi {
				it := &fi[i]
				if it.node.IsText() || it.m.hasWidth {
					continue
				}
				other := 0.0
				for j := range fi {
					if j != i {
						other += fi[j].m.margin[3] + fi[j].w + fi[j].m.margin[1]
					}
				}
				maxW := avail - other
				if maxW < 0 {
					maxW = 0
				}
				if it.w > maxW {
					it.w = maxW
				}
			}
			totalOuter = gap * float64(len(fi)-1)
			for i := range fi {
				totalOuter += fi[i].m.margin[3] + fi[i].w + fi[i].m.margin[1]
			}
			if totalOuter > w && totalOuter > 0 {
				scale := w / totalOuter
				for i := range fi {
					fi[i].w *= scale
				}
			}
		}
		// First pass: layout each item to learn heights.
		for i := range fi {
			it := &fi[i]
			it.h = s.layoutFlexItemInto(nil, it.node, it.m, it.w, w, ctx, 0)
			outerH := it.m.margin[0] + it.h + it.m.margin[2]
			if outerH > cross {
				cross = outerH
			}
		}
		align := parent.Style.AlignItems
		// Stretch items whose height is auto to the flex line height.
		for i := range fi {
			it := &fi[i]
			if it.node.IsText() || it.m.hasHeight {
				continue
			}
			if align == 0 || align == htmlcss.AlignStretch {
				target := cross - it.m.margin[0] - it.m.margin[2]
				if target > it.h {
					it.forcedH = target
					it.h = target
				}
			}
		}
		remaining := w - gap*float64(len(fi)-1)
		for i := range fi {
			remaining -= fi[i].m.margin[3] + fi[i].w + fi[i].m.margin[1]
		}
		if remaining < 0 {
			remaining = 0
		}
		start := 0.0
		extraGap := gap
		switch parent.Style.JustifyContent {
		case htmlcss.JustifyCenter:
			start = remaining / 2
		case htmlcss.JustifyEnd:
			start = remaining
		case htmlcss.JustifySpaceBetween:
			if len(fi) > 1 {
				extraGap += remaining / float64(len(fi)-1)
			}
		case htmlcss.JustifySpaceAround:
			space := 0.0
			if len(fi) > 0 {
				space = remaining / float64(len(fi))
			}
			start = space / 2
			extraGap += space
		case htmlcss.JustifySpaceEvenly:
			space := 0.0
			if len(fi) > 0 {
				space = remaining / float64(len(fi)+1)
			}
			start = space
			extraGap += space
		}
		curX := x + start
		for i := range fi {
			it := &fi[i]
			outerX := curX + it.m.margin[3]
			iy := it.m.margin[0]
			switch align {
			case htmlcss.AlignCenter:
				iy = it.m.margin[0] + (cross-it.m.margin[0]-it.m.margin[2]-it.h)/2
			case htmlcss.AlignEnd:
				iy = cross - it.m.margin[2] - it.h
			}
			if iy < 0 {
				iy = 0
			}
			s.layoutFlexItemInto(s.out, it.node, it.m, it.w, w, ctx, it.forcedH, outerX, y+iy)
			curX += it.m.margin[3] + it.w + it.m.margin[1] + extraGap
		}
		return cross
	}
	// Column direction.
	totalH := 0.0
	for i := range fi {
		it := &fi[i]
		align := parent.Style.AlignItems
		if it.node.IsText() {
			it.w = s.textMaxContentWidth(it.node, ctx)
		} else {
			availW := w - it.m.margin[1] - it.m.margin[3]
			if availW < 0 {
				availW = 0
			}
			if it.m.hasWidth {
				it.w = it.m.width
				if it.w > availW {
					it.w = availW
				}
			} else if align == 0 || align == htmlcss.AlignStretch {
				it.w = availW
			} else {
				it.w = s.intrinsicBoxWidth(it.node, w, ctx, it.m)
				if it.w > availW {
					it.w = availW
				}
			}
		}
		it.h = s.layoutFlexItemInto(nil, it.node, it.m, it.w, w, ctx, 0)
		totalH += it.m.margin[0] + it.h + it.m.margin[2]
	}
	if len(fi) > 1 {
		totalH += gap * float64(len(fi)-1)
	}
	explicitH := 0.0
	if parent.Style.HasHeight() && parent.Style.Height.Unit == htmlcss.UnitPx {
		pm := resolveHTMLBox(parent.Style, parent.Tag, w, ctx.baseFontPx)
		explicitH = float64(parent.Style.Height.Value)*htmlCssPxMM - 2*pm.borderW - pm.padding[0] - pm.padding[2]
		if explicitH < totalH {
			explicitH = totalH
		}
	}
	remaining := explicitH - totalH
	if remaining < 0 {
		remaining = 0
	}
	startY := 0.0
	extraGap := gap
	switch parent.Style.JustifyContent {
	case htmlcss.JustifyCenter:
		startY = remaining / 2
	case htmlcss.JustifyEnd:
		startY = remaining
	case htmlcss.JustifySpaceBetween:
		if len(fi) > 1 {
			extraGap += remaining / float64(len(fi)-1)
		}
	case htmlcss.JustifySpaceAround:
		space := 0.0
		if len(fi) > 0 {
			space = remaining / float64(len(fi))
		}
		startY = space / 2
		extraGap += space
	case htmlcss.JustifySpaceEvenly:
		space := 0.0
		if len(fi) > 0 {
			space = remaining / float64(len(fi)+1)
		}
		startY = space
		extraGap += space
	}
	curY := y + startY
	for i := range fi {
		it := &fi[i]
		ix := x + it.m.margin[3]
		align := parent.Style.AlignItems
		if align == htmlcss.AlignCenter {
			ix = x + it.m.margin[3] + (w-it.m.margin[3]-it.m.margin[1]-it.w)/2
		} else if align == htmlcss.AlignEnd {
			ix = x + w - it.m.margin[1] - it.w
		}
		if ix < x {
			ix = x
		}
		iy := curY + it.m.margin[0]
		s.layoutFlexItemInto(s.out, it.node, it.m, it.w, w, ctx, -1, ix, iy)
		curY += it.m.margin[0] + it.h + it.m.margin[2] + extraGap
	}
	if explicitH > totalH {
		return explicitH
	}
	return totalH
}

// layoutFlexItemInto lays out one flex item. With into==nil it measures only
// and returns the item border-box height; with into!=nil it appends at
// (outerX, outerY) (border box coordinates already offset for margins) and
// returns the height used for measurement.
func (s *htmlLayoutState) layoutFlexItemInto(into *htmlLayout, n *htmlcss.Node, m htmlBoxMetrics, bw, parentW float64, ctx htmlStyleCtx, forcedH float64, coords ...float64) float64 {
	measureOnly := into == nil
	st := s
	if measureOnly {
		st = &htmlLayoutState{p: s.p, out: &htmlLayout{}, base: s.base, baseFontPx: s.baseFontPx}
	} else {
		st.out = into
	}
	if n.IsText() {
		if measureOnly {
			style := s.textStyleFor(n, ctx)
			if strings.TrimSpace(n.Text) == "" {
				return 0
			}
			return ptToMM(style.sizePt) * 1.45
		}
		outerX, outerY := coords[0], coords[1]
		return st.layoutInlineParagraph([]*htmlcss.Node{n}, outerX, outerY, bw, ctx)
	}
	if n.Tag == "img" {
		var bx, by float64
		if !measureOnly {
			bx, by = coords[0], coords[1]
		}
		return st.layoutHTMLImageElement(n, m, bx, by, bw, parentW, ctx, measureOnly)
	}
	var fh *float64
	if !measureOnly && forcedH > 0 {
		fh = &forcedH
	}
	var bx, by float64
	if !measureOnly {
		bx, by = coords[0], coords[1]
	}
	return st.layoutBlockWithMetrics(n, m, bx, by, bw, fh, ctx)
}

func (s *htmlLayoutState) htmlImageNaturalWidth(n *htmlcss.Node, parentW float64, ctx htmlStyleCtx) float64 {
	m := resolveHTMLBox(n.Style, n.Tag, parentW, ctx.baseFontPx)
	if m.hasWidth {
		return m.width
	}
	data, nw, _ := s.p.loadHTMLImage(n.Attr("src"))
	if len(data) == 0 || nw <= 0 {
		return 0
	}
	return float64(nw) * htmlCssPxMM
}

func (s *htmlLayoutState) layoutHTMLImageElement(n *htmlcss.Node, m htmlBoxMetrics, bx, by, bw, parentW float64, ctx htmlStyleCtx, measureOnly bool) float64 {
	data, nw, nh := s.p.loadHTMLImage(n.Attr("src"))
	padLR := m.padding[1] + m.padding[3]
	padTB := m.padding[0] + m.padding[2]
	contentW := bw - 2*m.borderW - padLR
	if contentW < 0 {
		contentW = 0
	}
	imgW, imgH := s.fitHTMLImageSize(n, m, nw, nh, contentW, parentW)
	borderH := imgH + 2*m.borderW + padTB
	if m.hasHeight && m.height > borderH {
		borderH = m.height
	}
	if measureOnly {
		return borderH
	}
	if m.hasBg || m.hasBorder {
		s.out.boxes = append(s.out.boxes, htmlBoxDraw{
			x: bx, y: by, w: bw, h: borderH,
			hasBg: m.hasBg, bg: m.bg,
			hasBorder: m.hasBorder, borderW: m.borderW, borderCol: m.borderCol, dashed: m.dashed, radius: m.radius,
		})
	}
	if len(data) > 0 && imgW > 0 && imgH > 0 {
		ix := bx + m.borderW + m.padding[3]
		iy := by + m.borderW + m.padding[0]
		atom := &htmlAtomDraw{
			x: ix, y: iy, width: imgW, height: imgH, baseline: imgH,
			hasImage: true, image: data, imgW: imgW, imgH: imgH,
			link: ctx.link,
		}
		line := htmlLineDraw{y: by, height: borderH, atoms: []*htmlAtomDraw{atom}}
		s.out.lines = append(s.out.lines, line)
	} else if alt := strings.TrimSpace(n.Attr("alt")); alt != "" {
		style := s.textStyleFor(n, ctx)
		text := s.p.cov.sanitize(alt)
		lineH := ptToMM(style.sizePt) * 1.45
		line := htmlLineDraw{
			y: by, height: borderH,
			runs: []htmlTextRunDraw{{
				x: bx + m.borderW + m.padding[3], baseline: by + m.borderW + m.padding[0] + ptToMM(style.sizePt)*1.03,
				width: s.p.measureText(text, style.style, style.sizePt), text: text,
				style: style.style, sizePt: style.sizePt, color: style.color, hasBg: style.hasBg, bg: style.bg, link: style.link,
			}},
		}
		if lineH > borderH {
			line.height = lineH
		}
		s.out.lines = append(s.out.lines, line)
	}
	return borderH
}

func (s *htmlLayoutState) fitHTMLImageSize(n *htmlcss.Node, m htmlBoxMetrics, nw, nh int, contentW, maxWidthBase float64) (float64, float64) {
	if nw <= 0 || nh <= 0 {
		return 0, 0
	}
	ratio := float64(nw) / float64(nh)
	wmm := float64(nw) * htmlCssPxMM
	hmm := float64(nh) * htmlCssPxMM
	if attrW, ok := parseHTMLAttrPx(n.Attr("width")); ok {
		wmm = attrW * htmlCssPxMM
		hmm = wmm / ratio
	}
	if attrH, ok := parseHTMLAttrPx(n.Attr("height")); ok {
		hmm = attrH * htmlCssPxMM
		wmm = hmm * ratio
	}
	if m.hasWidth {
		wmm = m.width - 2*m.borderW - m.padding[1] - m.padding[3]
		hmm = wmm / ratio
	}
	if m.hasHeight {
		hmm = m.height - 2*m.borderW - m.padding[0] - m.padding[2]
		wmm = hmm * ratio
	}
	baseW := maxWidthBase
	if baseW <= 0 {
		baseW = contentW
	}
	if maxW, ok := htmlLengthMM(n.Style.MaxWidth, baseW); ok && maxW > 0 && wmm > maxW {
		scale := maxW / wmm
		wmm = maxW
		hmm *= scale
	}
	if contentW > 0 && wmm > contentW {
		scale := contentW / wmm
		wmm = contentW
		hmm *= scale
	}
	maxH := s.p.contentBottom - s.p.marginTop
	if maxH > 0 && hmm > maxH {
		scale := maxH / hmm
		hmm = maxH
		wmm *= scale
	}
	if wmm < 0 {
		wmm = 0
	}
	if hmm < 0 {
		hmm = 0
	}
	return wmm, hmm
}

func htmlPercentLength(l htmlcss.Length) bool {
	return l.IsSet() && !l.IsAuto() && l.Unit == htmlcss.UnitPercent
}

func parseHTMLAttrPx(v string) (float64, bool) {
	v = strings.TrimSpace(v)
	if v == "" {
		return 0, false
	}
	v = strings.TrimSuffix(strings.ToLower(v), "px")
	f, err := strconv.ParseFloat(v, 64)
	if err != nil || f <= 0 {
		return 0, false
	}
	return f, true
}

func (s *htmlLayoutState) intrinsicBoxWidth(n *htmlcss.Node, parentW float64, ctx htmlStyleCtx, m htmlBoxMetrics) float64 {
	if m.hasWidth {
		return m.width
	}
	content := s.intrinsicContentWidth(n, parentW, ctx)
	return content + m.padding[1] + m.padding[3] + 2*m.borderW
}

func (s *htmlLayoutState) intrinsicContentWidth(n *htmlcss.Node, parentW float64, ctx htmlStyleCtx) float64 {
	childCtx := s.applyNodeCtx(n, ctx)
	if n.Tag == "img" {
		return s.htmlImageNaturalWidth(n, parentW, ctx)
	}
	if n.Style.Display == htmlcss.DisplayFlex {
		row := n.Style.FlexDirection == 0 || n.Style.FlexDirection == htmlcss.FlexRow || n.Style.FlexDirection == htmlcss.FlexRowReverse
		sum, maxW := 0.0, 0.0
		for _, c := range n.Children {
			if c == nil {
				continue
			}
			if !c.IsText() && (htmlcss.IsSkippedTag(c.Tag) || c.Style.Display == htmlcss.DisplayNone) {
				continue
			}
			var w float64
			if c.IsText() {
				w = s.textMaxContentWidth(c, childCtx)
			} else {
				cm := resolveHTMLBox(c.Style, c.Tag, parentW, childCtx.baseFontPx)
				w = s.intrinsicBoxWidth(c, parentW, childCtx, cm) + cm.margin[1] + cm.margin[3]
			}
			sum += w
			if w > maxW {
				maxW = w
			}
		}
		if row {
			return sum
		}
		return maxW
	}
	var inlineW, blockMax float64
	for _, c := range n.Children {
		if c == nil {
			continue
		}
		if c.IsText() {
			inlineW += s.textMaxContentWidth(c, childCtx)
			continue
		}
		if htmlcss.IsSkippedTag(c.Tag) || c.Style.Display == htmlcss.DisplayNone {
			continue
		}
		cm := resolveHTMLBox(c.Style, c.Tag, parentW, childCtx.baseFontPx)
		if htmlIsBlockLevel(c) {
			w := s.intrinsicBoxWidth(c, parentW, childCtx, cm) + cm.margin[1] + cm.margin[3]
			if w > blockMax {
				blockMax = w
			}
		} else {
			inlineW += s.intrinsicBoxWidth(c, parentW, childCtx, cm) + cm.margin[1] + cm.margin[3]
		}
	}
	if inlineW > blockMax {
		return inlineW
	}
	return blockMax
}

func (s *htmlLayoutState) textMaxContentWidth(n *htmlcss.Node, ctx htmlStyleCtx) float64 {
	style := s.textStyleFor(n, ctx)
	if n == nil || n.IsText() == false {
		return 0
	}
	text := n.Text
	if ctx.pre {
		text = strings.ReplaceAll(text, "\t", "    ")
		maxW := 0.0
		for _, line := range strings.Split(text, "\n") {
			line = s.p.cov.sanitize(line)
			w := s.p.measureText(line, style.style, style.sizePt)
			if w > maxW {
				maxW = w
			}
		}
		return maxW
	}
	text = s.p.cov.sanitize(collapseHTMLSpaces(text))
	return s.p.measureText(text, style.style, style.sizePt)
}

func collapseHTMLSpaces(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range s {
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f' {
			if !space {
				b.WriteByte(' ')
				space = true
			}
			continue
		}
		space = false
		b.WriteRune(r)
	}
	return strings.Trim(b.String(), " ")
}

// htmlWhitespace tracks cross-node whitespace collapse in a paragraph.
type htmlWhitespace struct {
	prevSpace bool
}

type htmlTokenKind uint8

const (
	htmlTokWord htmlTokenKind = iota
	htmlTokSpace
	htmlTokBreak
	htmlTokAtom
	htmlTokPre
)

type htmlToken struct {
	kind  htmlTokenKind
	text  string
	style htmlTextStyle
	width float64
	atom  *htmlAtomDraw
}

type htmlLineItem struct {
	kind  htmlTokenKind
	text  string
	style htmlTextStyle
	atom  *htmlAtomDraw
	width float64
}

type htmlWrapLine struct {
	items []htmlLineItem
	width float64
}

type htmlPendingWord struct {
	text     string
	style    htmlTextStyle
	pre      bool
	hasStyle bool
}

func (s *htmlLayoutState) addTokenWord(toks *[]htmlToken, pending *htmlPendingWord, text string, style htmlTextStyle, pre bool, ws *htmlWhitespace) {
	if text == "" {
		return
	}
	if pending.hasStyle && (pending.style.style != style.style || pending.style.sizePt != style.sizePt || pending.style.color != style.color || pending.style.link != style.link || pending.pre != pre) {
		s.flushPendingWord(toks, pending)
	}
	pending.hasStyle = true
	pending.pre = pre
	pending.style = style
	pending.text += text
	if !pre {
		ws.prevSpace = false
	}
}

func (s *htmlLayoutState) flushPendingWord(toks *[]htmlToken, pending *htmlPendingWord) {
	if !pending.hasStyle || pending.text == "" {
		pending.hasStyle = false
		pending.text = ""
		return
	}
	txt := s.p.cov.sanitize(pending.text)
	if txt != "" {
		kind := htmlTokWord
		if pending.pre {
			kind = htmlTokPre
		}
		*toks = appendToken(*toks, htmlToken{
			kind: kind, text: txt, style: pending.style,
			width: s.p.measureText(txt, pending.style.style, pending.style.sizePt),
		})
	}
	pending.hasStyle = false
	pending.text = ""
}

func appendToken(toks []htmlToken, t htmlToken) []htmlToken {
	return append(toks, t)
}

func (s *htmlLayoutState) collectInlineNodes(nodes []*htmlcss.Node, ctx htmlStyleCtx, maxW float64, toks *[]htmlToken, pending *htmlPendingWord, ws *htmlWhitespace) {
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if n.IsText() {
			style := s.textStyleFor(n, ctx)
			raw := n.Text
			if ctx.pre {
				raw = strings.ReplaceAll(raw, "\t", "    ")
				parts := strings.Split(raw, "\n")
				for i, part := range parts {
					if i > 0 {
						s.flushPendingWord(toks, pending)
						*toks = appendToken(*toks, htmlToken{kind: htmlTokBreak})
					}
					if part != "" {
						s.addTokenWord(toks, pending, part, style, true, ws)
					}
				}
				continue
			}
			for _, r := range raw {
				switch {
				case r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f':
					s.flushPendingWord(toks, pending)
					if !ws.prevSpace {
						styleCopy := style
						sp := " "
						tw := s.p.measureText(sp, styleCopy.style, styleCopy.sizePt)
						*toks = appendToken(*toks, htmlToken{kind: htmlTokSpace, text: sp, style: styleCopy, width: tw})
						ws.prevSpace = true
					}
				case isWideBreak(r):
					s.flushPendingWord(toks, pending)
					part := s.p.cov.sanitize(string(r))
					if part != "" {
						tw := s.p.measureText(part, style.style, style.sizePt)
						*toks = appendToken(*toks, htmlToken{kind: htmlTokWord, text: part, style: style, width: tw})
					}
					ws.prevSpace = false
				default:
					s.addTokenWord(toks, pending, string(r), style, false, ws)
				}
			}
			continue
		}
		if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
			continue
		}
		if n.Tag == "br" {
			s.flushPendingWord(toks, pending)
			*toks = appendToken(*toks, htmlToken{kind: htmlTokBreak})
			ws.prevSpace = true
			continue
		}
		if n.Tag == "img" {
			s.flushPendingWord(toks, pending)
			atom := s.buildHTMLImageAtom(n, ctx, maxW)
			if atom != nil {
				*toks = appendToken(*toks, htmlToken{kind: htmlTokAtom, atom: atom, width: atom.width})
			} else {
				alt := strings.TrimSpace(n.Attr("alt"))
				if alt == "" {
					alt = "[image]"
				}
				style := s.textStyleFor(n, ctx)
				part := s.p.cov.sanitize(alt)
				*toks = appendToken(*toks, htmlToken{kind: htmlTokWord, text: part, style: style, width: s.p.measureText(part, style.style, style.sizePt)})
			}
			ws.prevSpace = false
			continue
		}
		if n.Style.Display == htmlcss.DisplayInlineBlock || htmlInlineHasBox(n, maxW, ctx) {
			s.flushPendingWord(toks, pending)
			atom := s.buildHTMLInlineAtom(n, ctx, maxW)
			if atom != nil {
				*toks = appendToken(*toks, htmlToken{kind: htmlTokAtom, atom: atom, width: atom.width})
				ws.prevSpace = false
				continue
			}
		}
		cctx := s.applyNodeCtx(n, ctx)
		s.collectInlineNodes(n.Children, cctx, maxW, toks, pending, ws)
	}
}

func htmlInlineHasBox(n *htmlcss.Node, maxW float64, ctx htmlStyleCtx) bool {
	if n == nil || n.IsText() {
		return false
	}
	st := n.Style
	if st.Display == htmlcss.DisplayBlock || st.Display == htmlcss.DisplayFlex || st.Display == htmlcss.DisplayInlineBlock {
		return true
	}
	m := resolveHTMLBox(st, n.Tag, maxW, ctx.baseFontPx)
	if m.hasBg || m.hasBorder || m.radius > 0 {
		return true
	}
	for i := 0; i < 4; i++ {
		if m.padding[i] > 0 || m.margin[i] > 0 || m.marginAuto[i] {
			return true
		}
	}
	return m.hasWidth || m.hasHeight
}

func (s *htmlLayoutState) buildHTMLInlineAtom(n *htmlcss.Node, ctx htmlStyleCtx, maxW float64) *htmlAtomDraw {
	m := resolveHTMLBox(n.Style, n.Tag, maxW, ctx.baseFontPx)
	var bw float64
	if m.hasWidth {
		bw = m.width
	} else {
		bw = s.intrinsicBoxWidth(n, maxW, ctx, m)
	}
	marginLR := m.margin[1] + m.margin[3]
	if maxW > 0 {
		avail := maxW - marginLR
		if avail < 0 {
			avail = 0
		}
		if bw > avail {
			bw = avail
		}
	}
	if bw < 0 {
		bw = 0
	}
	temp := &htmlLayout{width: bw}
	st := &htmlLayoutState{p: s.p, out: temp, base: s.base, baseFontPx: s.baseFontPx}
	h := st.layoutBlockWithMetrics(n, m, 0, 0, bw, nil, ctx)
	temp.height = h
	temp.baseline = firstHTMLBaseline(temp)
	atom := &htmlAtomDraw{
		width:    marginLR + bw,
		height:   m.margin[0] + h + m.margin[2],
		baseline: m.margin[0] + temp.baseline,
		ox:       m.margin[1], oy: m.margin[0],
		layout: temp,
	}
	// Capture a refit closure: rebuild with the requested width if a parent
	// asks for a narrower line or cell.
	src := n
	cctx := ctx
	atom.refit = func(w float64) *htmlAtomDraw {
		return s.buildHTMLInlineAtom(src, cctx, w)
	}
	return atom
}

func (s *htmlLayoutState) buildHTMLImageAtom(n *htmlcss.Node, ctx htmlStyleCtx, maxW float64) *htmlAtomDraw {
	data, nw, nh := s.p.loadHTMLImage(n.Attr("src"))
	alt := strings.TrimSpace(n.Attr("alt"))
	if len(data) == 0 || nw <= 0 || nh <= 0 {
		if alt == "" {
			return nil
		}
		return nil
	}
	m := resolveHTMLBox(n.Style, n.Tag, maxW, ctx.baseFontPx)
	padLR := m.padding[1] + m.padding[3]
	padTB := m.padding[0] + m.padding[2]
	availImgW := 0.0
	if maxW > 0 {
		availImgW = maxW - m.margin[1] - m.margin[3] - 2*m.borderW - padLR
		if availImgW < 0 {
			availImgW = 0
		}
	}
	imgW, imgH := s.fitHTMLImageSize(n, m, nw, nh, availImgW, maxW)
	borderW := 2*m.borderW + padLR + imgW
	borderH := 2*m.borderW + padTB + imgH
	sub := &htmlLayout{width: borderW, height: borderH}
	if m.hasBg || m.hasBorder {
		sub.boxes = append(sub.boxes, htmlBoxDraw{
			x: 0, y: 0, w: borderW, h: borderH,
			hasBg: m.hasBg, bg: m.bg,
			hasBorder: m.hasBorder, borderW: m.borderW, borderCol: m.borderCol, dashed: m.dashed, radius: m.radius,
		})
	}
	atom := &htmlAtomDraw{
		width:    m.margin[1] + borderW + m.margin[3],
		height:   m.margin[0] + borderH + m.margin[2],
		baseline: m.margin[0] + borderH + m.margin[2],
		ox:       m.margin[1], oy: m.margin[0],
		layout:   sub,
		hasImage: true, image: data,
		imgX: m.margin[1] + m.borderW + m.padding[3],
		imgY: m.margin[0] + m.borderW + m.padding[0],
		imgW: imgW, imgH: imgH,
		link:     ctx.link,
		fitWidth: htmlPercentLength(n.Style.Width) || htmlPercentLength(n.Style.MaxWidth),
	}
	src := n
	cctx := ctx
	atom.refit = func(w float64) *htmlAtomDraw { return s.buildHTMLImageAtom(src, cctx, w) }
	return atom
}

func (s *htmlLayoutState) layoutInlineParagraph(nodes []*htmlcss.Node, x, y, maxW float64, ctx htmlStyleCtx) float64 {
	if maxW < 1 {
		maxW = 1
	}
	var toks []htmlToken
	var pending htmlPendingWord
	ws := htmlWhitespace{prevSpace: true}
	s.collectInlineNodes(nodes, ctx, maxW, &toks, &pending, &ws)
	s.flushPendingWord(&toks, &pending)
	if len(toks) == 0 {
		return 0
	}
	fallbackSize := ctx.base.sizePt
	if fallbackSize <= 0 {
		fallbackSize = pdfBodyPt
	}
	var lines []htmlWrapLine
	var cur []htmlLineItem
	curW := 0.0
	flush := func(force bool) {
		if len(cur) == 0 && !force {
			return
		}
		// Trim trailing collapsible spaces.
		for len(cur) > 0 && cur[len(cur)-1].kind == htmlTokSpace {
			curW -= cur[len(cur)-1].width
			cur = cur[:len(cur)-1]
		}
		if len(cur) == 0 && !force {
			curW = 0
			return
		}
		lines = append(lines, htmlWrapLine{items: cur, width: curW})
		cur = nil
		curW = 0
	}
	addItem := func(it htmlLineItem) {
		cur = append(cur, it)
		curW += it.width
	}
	for _, tok := range toks {
		switch tok.kind {
		case htmlTokBreak:
			flush(true)
		case htmlTokSpace:
			if len(cur) == 0 {
				continue
			}
			if curW+tok.width > maxW {
				flush(false)
				continue
			}
			addItem(htmlLineItem{kind: htmlTokSpace, text: tok.text, style: tok.style, width: tok.width})
		case htmlTokAtom:
			a := tok.atom
			if a == nil {
				continue
			}
			if a.refit != nil && (a.fitWidth || a.width > maxW+0.01) {
				if na := a.refit(maxW); na != nil {
					a = na
				}
			}
			if curW+a.width > maxW+0.01 && len(cur) > 0 {
				flush(true)
			}
			addItem(htmlLineItem{kind: htmlTokAtom, atom: a, width: a.width})
		default: // word or pre text
			if tok.width <= 0 {
				continue
			}
			if curW+tok.width > maxW+0.01 && len(cur) > 0 {
				flush(true)
			}
			if tok.width > maxW+0.01 && len(cur) == 0 {
				// Split an oversized word/pre text rune by rune.
				for _, r := range tok.text {
					part := string(r)
					rw := s.p.measureText(part, tok.style.style, tok.style.sizePt)
					if curW+rw > maxW+0.01 && len(cur) > 0 {
						flush(true)
					}
					addItem(htmlLineItem{kind: tok.kind, text: part, style: tok.style, width: rw})
					if rw > maxW+0.01 {
						flush(true)
					}
				}
			} else {
				addItem(htmlLineItem{kind: tok.kind, text: tok.text, style: tok.style, width: tok.width})
			}
		}
	}
	if len(cur) > 0 {
		flush(false)
	}
	if len(lines) == 0 {
		return 0
	}
	startY := y
	curY := y
	align := ctx.align
	for _, wl := range lines {
		baseline := ptToMM(fallbackSize) * 1.03
		descent := ptToMM(fallbackSize) * 0.42
		if len(wl.items) > 0 {
			baseline, descent = 0, 0
			for _, it := range wl.items {
				if it.kind == htmlTokAtom && it.atom != nil {
					if it.atom.baseline > baseline {
						baseline = it.atom.baseline
					}
					d := it.atom.height - it.atom.baseline
					if d > descent {
						descent = d
					}
				} else {
					asc := ptToMM(it.style.sizePt) * 1.03
					if asc > baseline {
						baseline = asc
					}
					d := ptToMM(it.style.sizePt) * 0.42
					if d > descent {
						descent = d
					}
				}
			}
		}
		lineH := baseline + descent
		if lineH <= 0 {
			lineH = ptToMM(fallbackSize) * 1.45
			baseline = ptToMM(fallbackSize) * 1.03
		}
		offset := 0.0
		switch align {
		case htmlcss.TextAlignCenter:
			offset = (maxW - wl.width) / 2
		case htmlcss.TextAlignRight:
			offset = maxW - wl.width
		}
		if offset < 0 {
			offset = 0
		}
		line := htmlLineDraw{y: curY, height: lineH}
		pos := offset
		for _, it := range wl.items {
			if it.kind == htmlTokAtom && it.atom != nil {
				cp := *it.atom
				cp.x = x + pos
				cp.y = curY + baseline - cp.baseline
				if cp.y < curY {
					// Keep tall inline boxes inside the line box.
				}
				line.atoms = append(line.atoms, &cp)
			} else {
				style := it.style
				line.runs = append(line.runs, htmlTextRunDraw{
					x: x + pos, baseline: curY + baseline, width: it.width,
					text: it.text, style: style.style, sizePt: style.sizePt,
					color: style.color, hasBg: style.hasBg, bg: style.bg, link: style.link,
				})
			}
			pos += it.width
		}
		s.out.lines = append(s.out.lines, line)
		curY += lineH
	}
	return curY - startY
}

func firstHTMLBaseline(l *htmlLayout) float64 {
	if l == nil || len(l.lines) == 0 {
		if l != nil {
			return l.height * 0.8
		}
		return 0
	}
	best := l.lines[0]
	for _, line := range l.lines[1:] {
		if line.y < best.y {
			best = line
		}
	}
	if len(best.runs) > 0 {
		return best.runs[0].baseline
	}
	if len(best.atoms) > 0 {
		a := best.atoms[0]
		return a.y + a.baseline
	}
	return best.y + best.height*0.8
}
