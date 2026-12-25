package shell

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/projection"
)

// htmlContentWidth is the width used to resolve percentage padding, margins,
// radii and gaps before the editor has laid out its first frame.
func (a *App) htmlContentWidth() float32 {
	if a.mounted {
		if w := a.tableAvailableWidth(); w > 0 {
			return w
		}
	}
	return 600
}

// htmlBlock turns a projected HTML block into an editor block. The source
// lines stay hidden by the projection's replacement while the block is not
// revealed; a revealed block shows its source too, as a Mermaid block does.
func (a *App) htmlBlock(hb projection.HTMLBlock, width float32, imgs htmlImageSet) editor.Block {
	root := hb.Root
	return editor.Block{
		Line:   hb.Line,
		Above:  true,
		Height: htmlBlockHeightFor(root, width, imgs, a.bodyFontSize()),
		Label:  "HTML",
		Content: func(e ui.Element, _ editor.Block) {
			// The block wrapper is named "HTML" by the editor as an image-like
			// leaf; expose its rendered children as a group so images inside
			// keep their own accessible names.
			e.Role(ui.RoleGroup)
			e.Style(s.Of(s.Width(s.Fill), s.Direction(s.Vertical))).Children(func() {
				a.emitHTMLChildren(root.Children, width, root.Style, false, false, imgs)
			})
		},
	}
}

func cssColor(c htmlcss.Color) s.Color {
	if !c.Set {
		return s.Color{}
	}
	if c.A == 0 {
		return s.Transparent
	}
	if c.A == 255 {
		return s.RGB(c.R, c.G, c.B)
	}
	return s.RGBA(c.R, c.G, c.B, float32(c.A)/255)
}

func cssLengthAttrs(l htmlcss.Length, height bool, width float32) []s.Attr {
	if !l.IsSet() || l.IsAuto() {
		return nil
	}
	var v s.Length
	switch l.Unit {
	case htmlcss.UnitPx:
		if l.Value > 0 {
			v = s.Px(l.Value)
		}
	case htmlcss.UnitPercent:
		v = s.Percent(l.Value)
	}
	if v == 0 {
		return nil
	}
	if height {
		return []s.Attr{s.Height(v)}
	}
	return []s.Attr{s.Width(v)}
}

func cssTextAlignAttr(a htmlcss.TextAlign) []s.Attr {
	switch a {
	case htmlcss.TextAlignCenter:
		return []s.Attr{s.TextAlign(s.Center)}
	case htmlcss.TextAlignRight:
		return []s.Attr{s.TextAlign(s.End)}
	case htmlcss.TextAlignLeft:
		return []s.Attr{s.TextAlign(s.Start)}
	case htmlcss.TextAlignJustify:
		return []s.Attr{s.TextAlign(s.Start)}
	}
	return nil
}

func cssPadding(st htmlcss.Style, width float32) []s.Attr {
	if !st.HasPadding() {
		return nil
	}
	var v [4]float32
	for i := 0; i < 4; i++ {
		if px, ok := htmlcss.ResolvePx(st.Padding[i], width); ok && px > 0 {
			v[i] = px
		}
	}
	if v[0] == 0 && v[1] == 0 && v[2] == 0 && v[3] == 0 {
		return nil
	}
	return []s.Attr{s.Padding(v[0], v[1], v[2], v[3])}
}

func cssMargin(st htmlcss.Style, width float32) []s.Attr {
	if !st.HasMargin() {
		return nil
	}
	var v [4]float32
	any := false
	for i := 0; i < 4; i++ {
		l := st.Margin[i]
		if l.IsAuto() {
			v[i] = s.AutoMargin
			any = true
			continue
		}
		if px, ok := htmlcss.ResolvePx(l, width); ok {
			v[i] = px
			if px != 0 {
				any = true
			}
		}
	}
	if !any {
		return nil
	}
	return []s.Attr{s.Margin(v[0], v[1], v[2], v[3])}
}

func cssBorder(st htmlcss.Style, width float32) []s.Attr {
	if !st.HasBorder() || st.Border.Style == htmlcss.BorderNone || st.Border.Style == htmlcss.BorderUnset {
		return nil
	}
	w, ok := htmlcss.ResolvePx(st.Border.Width, width)
	if !ok || w <= 0 {
		return nil
	}
	var attrs []s.Attr
	attrs = append(attrs, s.BorderWidth(w))
	if st.Border.Color.Set {
		attrs = append(attrs, s.BorderColor(cssColor(st.Border.Color)))
	} else if st.Color.Set {
		attrs = append(attrs, s.BorderColor(cssColor(st.Color)))
	} else {
		attrs = append(attrs, s.BorderColor(s.Palette.Border))
	}
	if st.Border.Style == htmlcss.BorderDashed {
		attrs = append(attrs, s.BorderStyle(s.Dashed))
	} else {
		attrs = append(attrs, s.BorderStyle(s.Solid))
	}
	return attrs
}

func cssRadius(st htmlcss.Style, width float32) []s.Attr {
	if !st.HasBorderRadius() || st.BorderRadius.IsAuto() {
		return nil
	}
	r, ok := htmlcss.ResolvePx(st.BorderRadius, width)
	if !ok || r <= 0 {
		return nil
	}
	return []s.Attr{s.Radius(r)}
}

func cssJustify(j htmlcss.Justify) []s.Attr {
	switch j {
	case htmlcss.JustifyCenter:
		return []s.Attr{s.Justify(s.Center)}
	case htmlcss.JustifyEnd:
		return []s.Attr{s.Justify(s.End)}
	case htmlcss.JustifySpaceBetween:
		return []s.Attr{s.Justify(s.SpaceBetween)}
	case htmlcss.JustifySpaceAround:
		return []s.Attr{s.Justify(s.SpaceAround)}
	case htmlcss.JustifySpaceEvenly:
		return []s.Attr{s.Justify(s.SpaceEvenly)}
	case htmlcss.JustifyStart:
		return []s.Attr{s.Justify(s.Start)}
	}
	return nil
}

func cssAlignItems(a htmlcss.AlignItems) []s.Attr {
	switch a {
	case htmlcss.AlignCenter:
		return []s.Attr{s.Align(s.Center)}
	case htmlcss.AlignEnd:
		return []s.Attr{s.Align(s.End)}
	case htmlcss.AlignStart:
		return []s.Attr{s.Align(s.Start)}
	case htmlcss.AlignStretch:
		return []s.Attr{s.Align(s.Stretch)}
	case htmlcss.AlignBaseline:
		return []s.Attr{s.Align(s.Baseline)}
	}
	return nil
}

// boxAttrs maps a computed CSS box and flex style to native attributes.
// When hasAllocated is true, allocated is the border-box width assigned by
// the parent flex row and overrides the child's own CSS width/percentage.
func boxAttrs(st htmlcss.Style, block, inFlex bool, width, allocated float32, hasAllocated bool) s.Attr {
	var attrs []s.Attr
	if st.BackgroundColor.Set {
		attrs = append(attrs, s.Background(cssColor(st.BackgroundColor)))
	}
	if hasAllocated {
		if allocated > 0 {
			attrs = append(attrs, s.Width(s.Px(allocated)))
		}
	} else if st.Width.IsSet() && !st.Width.IsAuto() {
		attrs = append(attrs, cssLengthAttrs(st.Width, false, width)...)
	} else if block && !inFlex {
		attrs = append(attrs, s.Width(s.Fill))
	}
	if st.Height.IsSet() && !st.Height.IsAuto() {
		attrs = append(attrs, cssLengthAttrs(st.Height, true, width)...)
	}
	// An HTML align presentation attribute (or CSS text-align) on a block
	// container also aligns its boxes, not only its text runs.
	if !inFlex && st.Display != htmlcss.DisplayFlex {
		switch st.TextAlign {
		case htmlcss.TextAlignCenter:
			attrs = append(attrs, s.Align(s.Center))
		case htmlcss.TextAlignRight:
			attrs = append(attrs, s.Align(s.End))
		case htmlcss.TextAlignLeft:
			attrs = append(attrs, s.Align(s.Start))
		}
	}
	attrs = append(attrs, cssPadding(st, width)...)
	attrs = append(attrs, cssMargin(st, width)...)
	attrs = append(attrs, cssBorder(st, width)...)
	attrs = append(attrs, cssRadius(st, width)...)
	if st.Display == htmlcss.DisplayFlex {
		row := st.FlexDirection == 0 || st.FlexDirection == htmlcss.FlexRow || st.FlexDirection == htmlcss.FlexRowReverse
		if row {
			attrs = append(attrs, s.Direction(s.Horizontal))
		} else {
			attrs = append(attrs, s.Direction(s.Vertical))
		}
		if st.FlexDirection == htmlcss.FlexRowReverse || st.FlexDirection == htmlcss.FlexColumnReverse {
			attrs = append(attrs, s.Reverse(true))
		}
		attrs = append(attrs, cssJustify(st.JustifyContent)...)
		attrs = append(attrs, cssAlignItems(st.AlignItems)...)
		if st.HasGap() {
			if px, ok := htmlcss.ResolvePx(st.Gap, width); ok && px > 0 {
				attrs = append(attrs, s.Gap(px))
			}
		}
	}
	return s.Of(attrs...)
}

// inlineBoxAttrs maps the inline-box properties MyGo's spans support:
// background, padding, margins and radius.
func inlineBoxAttrs(st htmlcss.Style, width float32) []s.Attr {
	var attrs []s.Attr
	if st.BackgroundColor.Set {
		attrs = append(attrs, s.Background(cssColor(st.BackgroundColor)))
	}
	attrs = append(attrs, cssPadding(st, width)...)
	attrs = append(attrs, cssMargin(st, width)...)
	attrs = append(attrs, cssRadius(st, width)...)
	return attrs
}

func spanTextAttrs(st htmlcss.Style, box, base []s.Attr) s.Attr {
	attrs := make([]s.Attr, 0, len(box)+len(base)+8)
	attrs = append(attrs, box...)
	attrs = append(attrs, base...)
	if st.Color.Set {
		attrs = append(attrs, s.TextColor(cssColor(st.Color)))
	}
	if st.HasFontSize() && st.FontSize.IsSet() && st.FontSize.Unit == htmlcss.UnitPx && st.FontSize.Value > 0 {
		attrs = append(attrs, s.FontSize(st.FontSize.Value))
	}
	if st.HasFontWeight() && st.FontWeight > 0 {
		attrs = append(attrs, s.FontWeight(s.Weight(st.FontWeight)))
	}
	if st.HasFontStyle() {
		italic := st.FontStyle == htmlcss.FontStyleItalic || st.FontStyle == htmlcss.FontStyleOblique
		attrs = append(attrs, s.Italic(italic))
	}
	if st.HasTextDecoration() {
		attrs = append(attrs,
			s.Underline(st.TextDecoration&htmlcss.DecorationUnderline != 0),
			s.Strikethrough(st.TextDecoration&htmlcss.DecorationLineThrough != 0))
	}
	if st.HasFontFamily() && st.FontFamily != "" {
		attrs = append(attrs, s.Font(st.FontFamily))
	}
	return s.Of(attrs...)
}

func collapseSpaces(text string) string {
	var b strings.Builder
	space := false
	for _, r := range text {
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
	return b.String()
}

func collectSpans(n *htmlcss.Node, width float32, box, base []s.Attr, pre bool, out *[]ui.Span) {
	if n == nil {
		return
	}
	if n.IsText() {
		text := n.Text
		if !pre {
			text = collapseSpaces(text)
		}
		if text == "" {
			return
		}
		*out = append(*out, ui.Span{Text: text, Style: spanTextAttrs(n.Style, box, base)})
		return
	}
	if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
		return
	}
	if n.Tag == "br" {
		*out = append(*out, ui.Span{Text: "\n", Style: spanTextAttrs(n.Style, box, base)})
		return
	}
	if n.Tag == "img" {
		if alt := n.Attr("alt"); alt != "" {
			*out = append(*out, ui.Span{Text: alt, Style: spanTextAttrs(n.Style, box, base)})
		}
		return
	}
	nextBox := box
	if own := inlineBoxAttrs(n.Style, width); len(own) > 0 {
		nextBox = make([]s.Attr, 0, len(box)+len(own))
		nextBox = append(nextBox, box...)
		nextBox = append(nextBox, own...)
	}
	if n.Tag == "pre" {
		pre = true
	}
	for _, c := range n.Children {
		collectSpans(c, width, nextBox, base, pre, out)
	}
}

// normalizeSpans collapses whitespace across runs and trims the paragraph's
// outer spaces, keeping a run's own style.
func normalizeSpans(spans []ui.Span) []ui.Span {
	out := make([]ui.Span, 0, len(spans))
	prevSpace := false
	started := false
	for _, sp := range spans {
		var b strings.Builder
		for _, r := range sp.Text {
			if r == ' ' || r == '\t' || r == '\r' || r == '\f' {
				if !started || prevSpace {
					continue
				}
				b.WriteByte(' ')
				prevSpace = true
				continue
			}
			if r == '\n' {
				b.WriteRune(r)
				prevSpace = false
				started = true
				continue
			}
			b.WriteRune(r)
			prevSpace = false
			started = true
		}
		if b.Len() > 0 {
			sp.Text = b.String()
			out = append(out, sp)
		}
	}
	// Trim trailing spaces at the paragraph end.
	for len(out) > 0 {
		last := &out[len(out)-1]
		trimmed := strings.TrimRight(last.Text, " ")
		if trimmed != "" {
			last.Text = trimmed
			break
		}
		out = out[:len(out)-1]
	}
	return out
}

func (a *App) emitInlineParagraph(nodes []*htmlcss.Node, parentStyle htmlcss.Style, width float32, pre bool) {
	var spans []ui.Span
	for _, n := range nodes {
		collectSpans(n, width, nil, nil, pre, &spans)
	}
	if !pre {
		spans = normalizeSpans(spans)
	}
	if len(spans) == 0 {
		return
	}
	attrs := []s.Attr{s.Width(s.Fill)}
	attrs = append(attrs, cssTextAlignAttr(parentStyle.TextAlign)...)
	ui.RichText(func() {
		ui.Spans(spans)
	}).Style(s.Of(attrs...))
}

func isBlockLevel(n *htmlcss.Node) bool {
	if n == nil || n.IsText() {
		return false
	}
	switch n.Style.Display {
	case htmlcss.DisplayBlock, htmlcss.DisplayFlex:
		return true
	}
	return false
}

func (a *App) emitHTMLChildren(children []*htmlcss.Node, width float32, parentStyle htmlcss.Style, flex, pre bool, imgs htmlImageSet) {
	if flex {
		widths := htmlFlexRowWidthsFor(children, width, parentStyle, imgs, a.bodyFontSize())
		for i, ch := range children {
			if ch == nil {
				continue
			}
			if ch.IsText() {
				if !pre && strings.TrimSpace(ch.Text) == "" {
					continue
				}
				var spans []ui.Span
				collectSpans(ch, width, nil, nil, pre, &spans)
				if !pre {
					spans = normalizeSpans(spans)
				}
				if len(spans) > 0 {
					ui.RichText(func() { ui.Spans(spans) })
				}
				continue
			}
			if htmlcss.IsSkippedTag(ch.Tag) || ch.Style.Display == htmlcss.DisplayNone {
				continue
			}
			a.emitHTMLBox(ch, width, true, widths[i], true, imgs)
		}
		return
	}
	var inline []*htmlcss.Node
	flush := func() {
		if len(inline) > 0 {
			a.emitInlineRun(inline, parentStyle, width, pre, imgs)
			inline = nil
		}
	}
	for _, ch := range children {
		if ch == nil {
			continue
		}
		if ch.IsText() {
			inline = append(inline, ch)
			continue
		}
		if htmlcss.IsSkippedTag(ch.Tag) || ch.Style.Display == htmlcss.DisplayNone {
			continue
		}
		if isBlockLevel(ch) {
			flush()
			a.emitHTMLBox(ch, width, false, 0, false, imgs)
			continue
		}
		inline = append(inline, ch)
	}
	flush()
}

func (a *App) emitHTMLBox(n *htmlcss.Node, width float32, inFlex bool, allocated float32, hasAllocated bool, imgs htmlImageSet) {
	if n == nil || htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
		return
	}
	if n.Tag == "img" {
		imgWidth := width
		if hasAllocated {
			imgWidth = allocated
		}
		a.emitHTMLImage(n, imgWidth, imgs)
		return
	}
	if n.Tag == "hr" {
		attrs := []s.Attr{s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border)}
		if !inFlex {
			attrs = append(attrs, s.Margin(8, 0))
		}
		ui.Box().Style(s.Of(attrs...))
		return
	}
	block := n.Style.Display == htmlcss.DisplayBlock || n.Style.Display == htmlcss.DisplayFlex || n.Style.Display == 0
	attrs := boxAttrs(n.Style, block, inFlex, width, allocated, hasAllocated)
	row := false
	if n.Style.Display == htmlcss.DisplayFlex {
		row = n.Style.FlexDirection == 0 || n.Style.FlexDirection == htmlcss.FlexRow ||
			n.Style.FlexDirection == htmlcss.FlexRowReverse
	}
	pre := n.Tag == "pre"
	contentWidth := htmlNodeContentWidth(n, width, allocated, hasAllocated)
	build := func() {
		a.emitHTMLChildren(n.Children, contentWidth, n.Style, n.Style.Display == htmlcss.DisplayFlex, pre, imgs)
	}
	if row {
		ui.Row().Style(attrs).Children(build)
	} else {
		ui.Column().Style(attrs).Children(build)
	}
}

func htmlTextWidth(n *htmlcss.Node) float32 {
	return htmlTextWidthFor(n, documentFontSize)
}

func htmlTextWidthFor(n *htmlcss.Node, baseFontSize float32) float32 {
	if n == nil {
		return 0
	}
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	if n.IsText() {
		size := n.Style.FontSize.Value
		if size <= 0 {
			size = baseFontSize
		}
		var w float32
		for _, r := range n.Text {
			if r <= 0x7f {
				w += size * 0.55
			} else {
				w += size
			}
		}
		return w
	}
	var w float32
	for _, c := range n.Children {
		w += htmlTextWidthFor(c, baseFontSize)
	}
	return w
}

func htmlHasBlockChild(n *htmlcss.Node) bool {
	for _, c := range n.Children {
		if c == nil || c.IsText() {
			continue
		}
		if htmlcss.IsSkippedTag(c.Tag) || c.Style.Display == htmlcss.DisplayNone {
			continue
		}
		if isBlockLevel(c) {
			return true
		}
		if htmlHasBlockChild(c) {
			return true
		}
	}
	return false
}

// htmlEdgePx resolves one horizontal or vertical spacing edge in DIPs,
// treating auto/unset/invalid values as zero for width calculations.
func htmlEdgePx(l htmlcss.Length, width float32) float32 {
	if !l.IsSet() || l.IsAuto() {
		return 0
	}
	if px, ok := htmlcss.ResolvePx(l, width); ok && px > 0 {
		return px
	}
	return 0
}

// htmlBorderPx is the drawn border width on one side of a box.
func htmlBorderPx(st htmlcss.Style, width float32) float32 {
	if !st.HasBorder() || st.Border.Style == htmlcss.BorderNone || st.Border.Style == htmlcss.BorderUnset {
		return 0
	}
	if px, ok := htmlcss.ResolvePx(st.Border.Width, width); ok && px > 0 {
		return px
	}
	return 0
}

// htmlNodeContentWidth is the content-box width available to n's children
// when n sits in a containing block width wide. MyGo widths are border-box
// widths, so explicit CSS widths include padding and border; auto block
// widths fill the containing block minus horizontal margins. A flex child's
// allocated share is already its border-box width and overrides any original
// CSS width so percentages inside it resolve against the share. In every
// case padding and border are removed so children resolve against the space
// they actually have.
func htmlNodeContentWidth(n *htmlcss.Node, width, allocated float32, hasAllocated bool) float32 {
	base := width
	if base <= 0 {
		base = 600
	}
	if n == nil {
		return base
	}
	marginL := htmlEdgePx(n.Style.Margin[3], base)
	marginR := htmlEdgePx(n.Style.Margin[1], base)
	padL := htmlEdgePx(n.Style.Padding[3], base)
	padR := htmlEdgePx(n.Style.Padding[1], base)
	border := htmlBorderPx(n.Style, base)
	boxW := base - marginL - marginR
	if hasAllocated {
		boxW = allocated
	} else if n.Style.HasWidth() && n.Style.Width.IsSet() && !n.Style.Width.IsAuto() {
		if w, ok := htmlcss.ResolvePx(n.Style.Width, base); ok && w > 0 {
			boxW = w
		}
	}
	content := boxW - padL - padR - 2*border
	if content < 0 {
		return 0
	}
	return content
}

// htmlFlexChildVisible reports whether a flex child produces a painted item.
// Whitespace text between elements is skipped by the emitter and must not
// consume a gap slot either.
func htmlFlexChildVisible(ch *htmlcss.Node) bool {
	if ch == nil {
		return false
	}
	if ch.IsText() {
		return strings.TrimSpace(ch.Text) != ""
	}
	return !htmlcss.IsSkippedTag(ch.Tag) && ch.Style.Display != htmlcss.DisplayNone
}

// htmlFlexRowWidths distributes a flex row's content width across its
// children. Gap spacing is subtracted first; explicit widths and natural
// image widths form fixed bases, auto children split the remaining space
// equally, and overflowing fixed bases shrink proportionally. A child's
// returned width is its border-box share (margins and gaps are accounted for
// separately), so painted boxes and measured heights agree and never exceed
// the row.
func htmlFlexRowWidths(children []*htmlcss.Node, contentWidth float32, container htmlcss.Style, imgs htmlImageSet) []float32 {
	return htmlFlexRowWidthsFor(children, contentWidth, container, imgs, documentFontSize)
}

func htmlFlexRowWidthsFor(children []*htmlcss.Node, contentWidth float32, container htmlcss.Style, imgs htmlImageSet, baseFontSize float32) []float32 {
	if contentWidth <= 0 {
		contentWidth = 600
	}
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	widths := make([]float32, len(children))
	visible := 0
	for _, ch := range children {
		if htmlFlexChildVisible(ch) {
			visible++
		}
	}
	var gap float32
	if container.HasGap() {
		if px, ok := htmlcss.ResolvePx(container.Gap, contentWidth); ok && px > 0 {
			gap = px
		}
	}
	available := contentWidth
	if visible > 1 {
		available -= gap * float32(visible-1)
	}
	if available < 0 {
		available = 0
	}

	type flexItem struct {
		base float32
		auto bool
	}
	items := make([]flexItem, len(children))
	var textSum, marginSum, fixedSum float32
	autoCount := 0
	for i, ch := range children {
		if !htmlFlexChildVisible(ch) {
			continue
		}
		if ch.IsText() {
			w := htmlTextWidthFor(ch, baseFontSize)
			items[i].base = w
			widths[i] = w
			textSum += w
			continue
		}
		marginSum += htmlEdgePx(ch.Style.Margin[3], contentWidth) + htmlEdgePx(ch.Style.Margin[1], contentWidth)
		if ch.Style.HasWidth() && ch.Style.Width.IsSet() && !ch.Style.Width.IsAuto() {
			if w, ok := htmlcss.ResolvePx(ch.Style.Width, contentWidth); ok && w > 0 {
				items[i].base = w
				fixedSum += w
				continue
			}
		}
		if ch.Tag == "img" {
			if e, ok := imgs[ch]; ok && e.status == imageReady && e.bitmap != nil {
				if bw, _ := e.bitmap.Size(); bw > 0 {
					items[i].base = float32(bw)
					fixedSum += float32(bw)
					continue
				}
			}
		}
		items[i].auto = true
		autoCount++
	}
	budget := available - textSum - marginSum
	if budget < 0 {
		budget = 0
	}
	var scale float32 = 1
	var autoWidth float32
	if autoCount > 0 {
		if fixedSum < budget {
			autoWidth = (budget - fixedSum) / float32(autoCount)
		} else if fixedSum > 0 {
			scale = budget / fixedSum
		}
	} else if fixedSum > budget && fixedSum > 0 {
		scale = budget / fixedSum
	}
	for i, ch := range children {
		if ch == nil || ch.IsText() || htmlcss.IsSkippedTag(ch.Tag) || ch.Style.Display == htmlcss.DisplayNone {
			continue
		}
		if items[i].auto {
			widths[i] = autoWidth
		} else {
			widths[i] = items[i].base * scale
		}
		if widths[i] < 0 {
			widths[i] = 0
		}
	}
	return widths
}

func htmlNodeHeight(n *htmlcss.Node, width float32, imgs htmlImageSet) float32 {
	return htmlNodeHeightFor(n, width, imgs, documentFontSize)
}

func htmlNodeHeightFor(n *htmlcss.Node, width float32, imgs htmlImageSet, baseFontSize float32) float32 {
	return htmlNodeHeightAllocatedBase(n, width, 0, false, imgs, baseFontSize)
}

func htmlNodeHeightAllocated(n *htmlcss.Node, width, allocated float32, hasAllocated bool, imgs htmlImageSet) float32 {
	return htmlNodeHeightAllocatedBase(n, width, allocated, hasAllocated, imgs, documentFontSize)
}

func htmlNodeHeightAllocatedBase(n *htmlcss.Node, width, allocated float32, hasAllocated bool, imgs htmlImageSet, baseFontSize float32) float32 {
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	if n == nil || htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
		return 0
	}
	if n.IsText() {
		return 0
	}
	if n.Tag == "img" {
		imgWidth := width
		if hasAllocated {
			imgWidth = allocated
		}
		h := htmlImageHeight(n, imgWidth, imgs)
		if n.Style.HasMargin() {
			if px, ok := htmlcss.ResolvePx(n.Style.Margin[0], width); ok && px > 0 {
				h += px
			}
			if px, ok := htmlcss.ResolvePx(n.Style.Margin[2], width); ok && px > 0 {
				h += px
			}
		}
		return h
	}
	if n.Tag == "hr" {
		return 17
	}
	baseWidth := width
	if baseWidth <= 0 {
		baseWidth = 600
	}
	var extra float32
	if n.Style.HasPadding() {
		extra += htmlEdgePx(n.Style.Padding[0], baseWidth) + htmlEdgePx(n.Style.Padding[2], baseWidth)
	}
	if n.Style.HasMargin() {
		extra += htmlEdgePx(n.Style.Margin[0], baseWidth) + htmlEdgePx(n.Style.Margin[2], baseWidth)
	}
	if bw := htmlBorderPx(n.Style, baseWidth); bw > 0 {
		extra += 2 * bw
	}
	contentWidth := htmlNodeContentWidth(n, baseWidth, allocated, hasAllocated)
	if contentWidth < 1 {
		contentWidth = 1
	}
	var content float32
	if n.Style.Display == htmlcss.DisplayFlex && (n.Style.FlexDirection == 0 || n.Style.FlexDirection == htmlcss.FlexRow || n.Style.FlexDirection == htmlcss.FlexRowReverse) {
		widths := htmlFlexRowWidthsFor(n.Children, contentWidth, n.Style, imgs, baseFontSize)
		for i, c := range n.Children {
			if c == nil || c.IsText() {
				continue
			}
			if h := htmlNodeHeightAllocatedBase(c, contentWidth, widths[i], true, imgs, baseFontSize); h > content {
				content = h
			}
		}
		if content == 0 {
			content = htmlTextHeightBase(n, contentWidth, imgs, baseFontSize)
		}
	} else if htmlHasBlockChild(n) {
		for _, c := range n.Children {
			if c == nil || c.IsText() {
				continue
			}
			if isBlockLevel(c) || htmlHasBlockChild(c) {
				content += htmlNodeHeightAllocatedBase(c, contentWidth, 0, false, imgs, baseFontSize)
			}
		}
		content += htmlInlineContentHeightBase(n, contentWidth, imgs, baseFontSize)
	} else {
		content = htmlTextHeightBase(n, contentWidth, imgs, baseFontSize)
	}
	if n.Style.Height.IsSet() && !n.Style.Height.IsAuto() {
		if h, ok := htmlcss.ResolvePx(n.Style.Height, baseWidth); ok && h > 0 {
			content = h
		}
	}
	if content <= 0 {
		content = baseFontSize
	}
	return content + extra
}

// htmlInlineContentHeight estimates only the inline text directly inside n,
// skipping block children whose heights are already added separately. This
// avoids double-counting a block's text through its parent.
func htmlInlineContentHeight(n *htmlcss.Node, width float32, imgs htmlImageSet) float32 {
	return htmlInlineContentHeightBase(n, width, imgs, documentFontSize)
}

func htmlInlineContentHeightBase(n *htmlcss.Node, width float32, imgs htmlImageSet, baseFontSize float32) float32 {
	if n == nil {
		return 0
	}
	if width <= 0 {
		width = 600
	}
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	var textW float32
	maxSize := n.Style.FontSize.Value
	if maxSize <= 0 {
		maxSize = baseFontSize
	}
	var maxImgH float32
	hasText := false
	var add func(*htmlcss.Node)
	add = func(c *htmlcss.Node) {
		if c == nil || htmlcss.IsSkippedTag(c.Tag) || c.Style.Display == htmlcss.DisplayNone {
			return
		}
		if c.IsText() {
			if strings.TrimSpace(c.Text) == "" {
				return
			}
			hasText = true
			textW += htmlTextWidthFor(c, baseFontSize)
			if c.Style.FontSize.Value > maxSize {
				maxSize = c.Style.FontSize.Value
			}
			return
		}
		if isBlockLevel(c) {
			return
		}
		if c.Tag == "img" {
			if h := htmlImageHeight(c, width, imgs); h > maxImgH {
				maxImgH = h
			}
			return
		}
		if c.Style.FontSize.Value > maxSize {
			maxSize = c.Style.FontSize.Value
		}
		if c.Tag == "br" {
			hasText = true
			textW += 1
			return
		}
		for _, ch := range c.Children {
			add(ch)
		}
	}
	for _, c := range n.Children {
		add(c)
	}
	if !hasText && maxImgH > 0 {
		return maxImgH
	}
	if textW <= 0 && maxImgH <= 0 {
		return 0
	}
	line := maxSize * 1.45
	lines := int(textW/width) + 1
	if float32(lines-1)*width >= textW {
		lines--
	}
	if lines < 1 {
		lines = 1
	}
	h := float32(lines) * line
	if maxImgH > h {
		h = maxImgH
	}
	return h
}

func htmlTextHeight(n *htmlcss.Node, width float32, imgs htmlImageSet) float32 {
	return htmlTextHeightBase(n, width, imgs, documentFontSize)
}

func htmlTextHeightBase(n *htmlcss.Node, width float32, imgs htmlImageSet, baseFontSize float32) float32 {
	if n == nil {
		return 0
	}
	if width <= 0 {
		width = 600
	}
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	var textW float32
	maxSize := baseFontSize
	var maxImgH float32
	hasText := false
	var walk func(*htmlcss.Node)
	walk = func(x *htmlcss.Node) {
		if x == nil || htmlcss.IsSkippedTag(x.Tag) || x.Style.Display == htmlcss.DisplayNone {
			return
		}
		if x.IsText() {
			if strings.TrimSpace(x.Text) != "" {
				hasText = true
			}
			textW += htmlTextWidthFor(x, baseFontSize)
			if x.Style.FontSize.Value > maxSize {
				maxSize = x.Style.FontSize.Value
			}
			return
		}
		if x.Tag == "img" {
			if h := htmlImageHeight(x, width, imgs); h > maxImgH {
				maxImgH = h
			}
			return
		}
		if x.Style.FontSize.Value > maxSize {
			maxSize = x.Style.FontSize.Value
		}
		if x.Tag == "br" {
			hasText = true
			textW += 1
			return
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	for _, c := range n.Children {
		walk(c)
	}
	if !hasText && maxImgH > 0 {
		return maxImgH
	}
	line := maxSize * 1.45
	if textW <= 0 {
		return line
	}
	lines := int(textW/width) + 1
	if float32(lines-1)*width >= textW {
		lines--
	}
	if lines < 1 {
		lines = 1
	}
	h := float32(lines) * line
	if maxImgH > h {
		h = maxImgH
	}
	return h
}

func htmlInlineWidth(n *htmlcss.Node, family string, widthBase, baseSize float32) float32 {
	var w float32
	if baseSize <= 0 {
		baseSize = documentFontSize
	}
	var walk func(*htmlcss.Node)
	walk = func(x *htmlcss.Node) {
		if x == nil || htmlcss.IsSkippedTag(x.Tag) || x.Style.Display == htmlcss.DisplayNone {
			return
		}
		if x.IsText() {
			size := baseSize
			if x.Style.HasFontSize() && x.Style.FontSize.IsSet() && x.Style.FontSize.Value > 0 {
				size = x.Style.FontSize.Value
			}
			w += scriptTextWidth(collapseSpaces(x.Text), family, size)
			return
		}
		if x.Style.HasPadding() {
			for _, i := range []int{1, 3} {
				if px, ok := htmlcss.ResolvePx(x.Style.Padding[i], widthBase); ok && px > 0 {
					w += px
				}
			}
		}
		if x.Style.HasMargin() {
			for _, i := range []int{1, 3} {
				if px, ok := htmlcss.ResolvePx(x.Style.Margin[i], widthBase); ok && px > 0 {
					w += px
				}
			}
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return w
}

func htmlInlineBase(hi projection.HTMLInline) (attrs []s.Attr, fontSize float32) {
	return htmlInlineBaseSize(hi, documentFontSize)
}

func htmlInlineBaseSize(hi projection.HTMLInline, body float32) (attrs []s.Attr, fontSize float32) {
	if body <= 0 {
		body = documentFontSize
	}
	fontSize = body
	if hi.HeadingLevel > 0 {
		fontSize = headingSizeFor(body, hi.HeadingLevel)
		attrs = append(attrs, s.FontSize(fontSize))
	}
	if hi.Context&projection.Bold != 0 {
		attrs = append(attrs, s.FontWeight(s.Bold))
	}
	if hi.Context&projection.Italic != 0 {
		attrs = append(attrs, s.Italic(true))
	}
	if hi.Context&projection.Underline != 0 {
		attrs = append(attrs, s.Underline(true))
	}
	if hi.Context&projection.Strikethrough != 0 {
		attrs = append(attrs, s.Strikethrough(true))
	}
	return attrs, fontSize
}

// htmlInlineRoot returns the descriptor's top-level inline element.
func htmlInlineRoot(root *htmlcss.Node) *htmlcss.Node {
	if root == nil {
		return nil
	}
	for _, c := range root.Children {
		if c != nil && !c.IsText() {
			return c
		}
	}
	return nil
}

func (a *App) htmlInlineReplacement(hi projection.HTMLInline) editor.Replacement {
	widthBase := a.htmlContentWidth()
	baseAttrs, baseSize := htmlInlineBaseSize(hi, a.bodyFontSize())
	var spans []ui.Span
	for _, c := range hi.Root.Children {
		collectSpans(c, widthBase, nil, baseAttrs, false, &spans)
	}
	spans = normalizeSpans(spans)
	// ui.Span supports text, background, padding, margin and radius, not
	// borders. The root inline element's border can still be drawn natively on
	// the replacement's wrapper; reserve its horizontal width so the inline
	// object's measured width stays exact. Nested inline borders, width,
	// height and flex remain deferred (ADR 0032 amendment).
	root := htmlInlineRoot(hi.Root)
	var rootAttrs []s.Attr
	var borderExtra float32
	if root != nil && root.Style.HasBorder() &&
		root.Style.Border.Style != htmlcss.BorderNone &&
		root.Style.Border.Style != htmlcss.BorderUnset {
		if bw, ok := htmlcss.ResolvePx(root.Style.Border.Width, widthBase); ok && bw > 0 {
			rootAttrs = append(rootAttrs, cssBorder(root.Style, widthBase)...)
			rootAttrs = append(rootAttrs, cssRadius(root.Style, widthBase)...)
			borderExtra = 2 * bw
		}
	}
	family := ""
	if a.ctx != nil {
		family = ui.Untrack(func() string { return a.ctx.Theme().Font })
	}
	width := htmlInlineWidth(hi.Root, family, widthBase, baseSize) + borderExtra
	if width <= 0 {
		width = 8
	}
	label := "HTML inline"
	if hi.Tag != "" {
		label = "HTML inline " + hi.Tag
	}
	wrapperAttrs := []s.Attr{s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Start)}
	wrapperAttrs = append(wrapperAttrs, rootAttrs...)
	return editor.Replacement{
		Start: hi.Start, End: hi.End, Width: width, Label: label,
		Content: func(e ui.Element, _ editor.Replacement) {
			e.Style(s.Of(wrapperAttrs...)).Children(func() {
				ui.RichText(func() { ui.Spans(spans) })
			})
		},
	}
}

func htmlBlockHeight(root *htmlcss.Node, width float32, imgs htmlImageSet) float32 {
	return htmlBlockHeightFor(root, width, imgs, documentFontSize)
}

func htmlBlockHeightFor(root *htmlcss.Node, width float32, imgs htmlImageSet, baseFontSize float32) float32 {
	if root == nil {
		return 20
	}
	if width <= 0 {
		width = 600
	}
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	h := htmlNodeHeightFor(root, width, imgs, baseFontSize)
	if h <= 0 {
		for _, c := range root.Children {
			h += htmlNodeHeightFor(c, width, imgs, baseFontSize)
		}
	}
	if h < 20 {
		h = 20
	}
	return h
}
