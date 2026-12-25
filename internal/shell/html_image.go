package shell

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/htmlcss"
)

// imageDisplaySize resolves an image's display size from its natural pixel
// size and computed CSS/HTML dimensions. Percentages and max-width resolve
// against column, the available width. naturalCap bounds a natural-size image
// with no explicit dimensions (block images cap at 640 DIPs); explicit sizes
// clamp only to max-width and the column. An unspecified dimension follows the
// natural aspect ratio, and clamping scales both dimensions proportionally.
func imageDisplaySize(naturalW, naturalH float32, width, height, maxWidth htmlcss.Length, column, naturalCap float32) (float32, float32) {
	if naturalW <= 0 || naturalH <= 0 {
		return 0, 0
	}
	base := column
	if base <= 0 {
		base = imageMaxWidth
	}
	wv, hasW := htmlcss.ResolvePx(width, base)
	hv, hasH := htmlcss.ResolvePx(height, base)
	limit := base
	if m, ok := htmlcss.ResolvePx(maxWidth, base); ok && m > 0 && m < limit {
		limit = m
	}
	var w, h float32
	switch {
	case hasW && hasH:
		w, h = wv, hv
	case hasW:
		w = wv
		if w <= 0 {
			return 0, 0
		}
		h = naturalH * w / naturalW
	case hasH:
		h = hv
		if h <= 0 {
			return 0, 0
		}
		w = naturalW * h / naturalH
	default:
		w, h = naturalW, naturalH
		if naturalCap > 0 && naturalCap < limit {
			limit = naturalCap
		}
	}
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	if limit > 0 && w > limit {
		h *= limit / w
		w = limit
	}
	if w <= 0 || h <= 0 {
		return 0, 0
	}
	return w, h
}

// htmlImageEntry is the loader's answer for one <img> inside an HTML block,
// captured while Apply builds the block so content and height agree.
type htmlImageEntry struct {
	media  imageMedia
	status imageStatus
}

// htmlImageSet maps each <img> node of one HTML block to its loader entry.
type htmlImageSet map[*htmlcss.Node]htmlImageEntry

// htmlImages asks the shared image loader for every visible <img> in an HTML
// block. The call only looks up or enqueues cache entries; it never reads or
// decodes on the UI thread.
func (a *App) htmlImages(root *htmlcss.Node) htmlImageSet {
	set := make(htmlImageSet)
	if root == nil {
		return set
	}
	var walk func(*htmlcss.Node)
	walk = func(n *htmlcss.Node) {
		if n == nil || n.IsText() {
			return
		}
		if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
			return
		}
		if n.Tag == "img" {
			media, status := a.images.media(a.doc.Path(), n.Attr("src"))
			set[n] = htmlImageEntry{media: media, status: status}
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return set
}

// htmlImageDims is the display size of one <img> inside an HTML block. A ready
// bitmap is sized by its computed width/height/max-width and natural aspect
// ratio; while loading or after failure it reports a deterministic fallback
// box (explicit size when given, placeholder height otherwise) so block height
// stays stable and updates when the bitmap lands.
func htmlImageDims(n *htmlcss.Node, entry htmlImageEntry, width float32) (w, h float32, ready bool) {
	if n == nil {
		return 0, 0, false
	}
	base := width
	if base <= 0 {
		base = 600
	}
	if entry.status == imageReady && entry.media.ready() {
		if nw, nh := entry.media.size(); nw > 0 && nh > 0 {
			if dw, dh := imageDisplaySize(nw, nh, n.Style.Width, n.Style.Height, n.Style.MaxWidth, base, 0); dw > 0 && dh > 0 {
				return dw, dh, true
			}
		}
	}
	limit := base
	if m, ok := htmlcss.ResolvePx(n.Style.MaxWidth, base); ok && m > 0 && m < limit {
		limit = m
	}
	if wv, ok := htmlcss.ResolvePx(n.Style.Width, base); ok && wv > 0 {
		if wv > limit {
			wv = limit
		}
		w = wv
	}
	if hv, ok := htmlcss.ResolvePx(n.Style.Height, base); ok && hv > 0 {
		h = hv
	}
	if h <= 0 {
		h = imagePlaceholderHeight
	}
	return w, h, false
}

// htmlImageHeight is the height an <img> contributes to its HTML block's
// measurement.
func htmlImageHeight(n *htmlcss.Node, width float32, imgs htmlImageSet) float32 {
	if n == nil {
		return 0
	}
	_, h, _ := htmlImageDims(n, imgs[n], width)
	return h
}

// imageRowStyle aligns a standalone block image in the editor column. The
// default for both Markdown and raw HTML block images is center; an HTML
// image's align attribute or text-align style selects left or right.
func imageRowStyle(align htmlcss.TextAlign) s.Attr {
	justify := s.Center
	switch align {
	case htmlcss.TextAlignLeft, htmlcss.TextAlignJustify:
		justify = s.Start
	case htmlcss.TextAlignRight:
		justify = s.End
	}
	return s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Position(s.Relative),
		s.Padding(imagePadY, 0), s.Align(s.Center), s.Justify(justify))
}

// emitHTMLImage draws one <img> inside a natively rendered HTML block through
// the shared image loader, or its alt-text fallback while loading and when the
// destination is missing, unsupported or remote.
func (a *App) emitHTMLImage(n *htmlcss.Node, width float32, imgs htmlImageSet) {
	if n == nil {
		return
	}
	entry := imgs[n]
	w, h, ready := htmlImageDims(n, entry, width)
	alt := strings.TrimSpace(n.Attr("alt"))
	if alt == "" {
		alt = "Image"
	}
	if ready && entry.media.ready() {
		box := ui.Box().Style(s.Of(s.Width(w), s.Height(h)))
		if title := strings.TrimSpace(n.Attr("title")); title != "" {
			box = box.Tooltip(title)
		}
		box.Children(func() {
			entry.media.element().Fit(ui.FillBox).Label(alt).Style(s.Of(s.Width(w), s.Height(h)))
		})
		return
	}
	attrs := []s.Attr{
		s.Padding(0, 8), s.Align(s.Center), s.Justify(s.Center),
		s.Background(s.Palette.Surface), s.BorderWidth(1),
		s.BorderColor(s.Palette.Border), s.Radius(6),
	}
	if w > 0 {
		attrs = append(attrs, s.Width(w))
	}
	if h > 0 {
		attrs = append(attrs, s.Height(h))
	}
	ui.Box().Style(s.Of(attrs...)).Children(func() {
		ui.Text(alt).Style(imagePlaceholderText)
	})
}

// htmlInlinePart is one piece of an inline HTML run: either an image node or
// one styled text span.
type htmlInlinePart struct {
	img  *htmlcss.Node
	span ui.Span
}

// collectInlineParts is collectSpans with image nodes kept as parts so mixed
// text/image inline HTML can be laid out natively.
func collectInlineParts(n *htmlcss.Node, width float32, box, base []s.Attr, pre bool, out *[]htmlInlinePart) {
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
		*out = append(*out, htmlInlinePart{span: ui.Span{Text: text, Style: spanTextAttrs(n.Style, box, base)}})
		return
	}
	if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
		return
	}
	if n.Tag == "br" {
		*out = append(*out, htmlInlinePart{span: ui.Span{Text: "\n", Style: spanTextAttrs(n.Style, box, base)}})
		return
	}
	if n.Tag == "img" {
		*out = append(*out, htmlInlinePart{img: n})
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
		collectInlineParts(c, width, nextBox, base, pre, out)
	}
}

// inlineHasImage reports whether an inline run contains an <img> at any depth.
func inlineHasImage(nodes []*htmlcss.Node) bool {
	for _, n := range nodes {
		if n == nil || n.IsText() {
			continue
		}
		if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
			continue
		}
		if n.Tag == "img" {
			return true
		}
		if !isBlockLevel(n) && inlineHasImage(n.Children) {
			return true
		}
	}
	return false
}

// inlineRunAlign picks the alignment of an inline run with images: an
// image-only run follows the image's own (or inherited) alignment, while mixed
// text follows the parent's alignment.
func inlineRunAlign(parts []htmlInlinePart, parentStyle htmlcss.Style) htmlcss.TextAlign {
	hasText := false
	var imgAlign htmlcss.TextAlign
	for _, p := range parts {
		if p.img != nil {
			if imgAlign == 0 {
				imgAlign = p.img.Style.TextAlign
			}
			continue
		}
		if strings.TrimSpace(p.span.Text) != "" {
			hasText = true
		}
	}
	if !hasText && imgAlign != 0 {
		return imgAlign
	}
	if parentStyle.TextAlign != 0 {
		return parentStyle.TextAlign
	}
	if !hasText {
		return imgAlign
	}
	return 0
}

// emitInlineRun renders one inline run of an HTML block. Runs without images
// keep the existing RichText path; runs with images use a native horizontal
// row so the picture is a real widget.
func (a *App) emitInlineRun(nodes []*htmlcss.Node, parentStyle htmlcss.Style, width float32, pre bool, imgs htmlImageSet) {
	if !inlineHasImage(nodes) {
		a.emitInlineParagraph(nodes, parentStyle, width, pre)
		return
	}
	var parts []htmlInlinePart
	for _, n := range nodes {
		collectInlineParts(n, width, nil, nil, pre, &parts)
	}
	if len(parts) == 0 {
		return
	}
	align := inlineRunAlign(parts, parentStyle)
	rowAttrs := []s.Attr{s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center)}
	switch align {
	case htmlcss.TextAlignCenter:
		rowAttrs = append(rowAttrs, s.Justify(s.Center))
	case htmlcss.TextAlignRight:
		rowAttrs = append(rowAttrs, s.Justify(s.End))
	default:
		rowAttrs = append(rowAttrs, s.Justify(s.Start))
	}
	ui.Row().Style(s.Of(rowAttrs...)).Children(func() {
		var spans []ui.Span
		flush := func() {
			if len(spans) == 0 {
				return
			}
			if !pre {
				spans = normalizeSpans(spans)
			}
			if len(spans) > 0 {
				ui.RichText(func() { ui.Spans(spans) })
			}
			spans = nil
		}
		for _, p := range parts {
			if p.img != nil {
				flush()
				a.emitHTMLImage(p.img, width, imgs)
				continue
			}
			spans = append(spans, p.span)
		}
		flush()
	})
}
