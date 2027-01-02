package shell

import (
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// cellImageHint is an explicit width or height from a raw HTML <img>
// attribute or inline style. A percentage is resolved against the cell's
// content width when the image shows.
type cellImageHint struct {
	set     bool
	percent bool
	value   float32
}

// cellImageRef is one Markdown or raw HTML image inside an inactive table
// cell: its local cell byte range and the metadata the renderer needs. The
// source range is what the inline text projection leaves out in favour of the
// native image.
type cellImageRef struct {
	Start, End    int
	Alt           string
	Src           string
	Title         string
	Link          string
	Width, Height cellImageHint
}

// cellPiece is one item of an inactive cell's rendered content in source
// order: a styled run of text, a line break, or an image.
type cellPiece struct {
	Start, End int
	Text       string
	Style      s.Attr
	Image      *cellImageRef
	// plain is true when Text is exactly the local source bytes Start..End,
	// so an image range inside it can be cut out without shifting anything.
	plain bool
}

var (
	cellImagePlaceholder = s.Of(s.Padding(1, 4), s.Radius(4),
		s.Direction(s.Horizontal), s.Align(s.Center),
		s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border))
	cellImagePlaceholderText = s.Of(s.FontSize(documentFontSize-2), s.TextColor(s.Palette.TextMuted))
)

// cellMayHaveImage is a cheap pre-check so ordinary text cells keep their
// existing projection path untouched.
func cellMayHaveImage(raw string) bool {
	return strings.Contains(raw, "![") || strings.Contains(strings.ToLower(raw), "<img")
}

// cellPiecesWithImages decodes a cell's source and returns its rendered
// pieces with Markdown and raw HTML images as native image pieces, plus how
// many images it found. It never changes the source.
func cellPiecesWithImages(raw, defs string) ([]cellPiece, int) {
	return cellPiecesWithImagesBase(raw, defs, documentFontSize)
}

func cellPiecesWithImagesBase(raw, defs string, baseFontSize float32) ([]cellPiece, int) {
	return cellPiecesWithImagesColor(raw, defs, baseFontSize, linkColor())
}

func cellPiecesWithImagesColor(raw, defs string, baseFontSize float32, link s.Color) ([]cellPiece, int) {
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	local := decodeCellText(raw)
	images := cellImageRefsBase(local, defs, baseFontSize)
	if len(images) == 0 {
		return nil, 0
	}
	rs, lines, scripts := cellProjectionWithDefsBase(local, defs, nil, baseFontSize)
	starts := cellLineStarts(local)
	var pieces []cellPiece
	for i, runs := range lines {
		if i >= len(starts) {
			break
		}
		if i > 0 {
			pieces = append(pieces, cellPiece{Text: "\n"})
		}
		pieces = appendCellLinePiecesColor(pieces, local, starts[i], cellLineEnd(local, starts, i), runs, rs, scripts, baseFontSize, link)
	}
	return mergeCellImages(pieces, images), len(images)
}

// cellImageRefs finds the inline Markdown images (including reference forms
// resolved through defs), Markdown link-wrapped images and standalone raw
// HTML <img> tags in local cell text. Offsets are local cell byte offsets.
func cellImageRefs(text, defs string) []cellImageRef {
	return cellImageRefsBase(text, defs, documentFontSize)
}

func cellImageRefsBase(text, defs string, baseFontSize float32) []cellImageRef {
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	synth, starts, synthStarts := cellSynthetic(text)
	parseSrc := synth
	if defs != "" {
		parseSrc += "\n\n" + defs
	}
	doc := markdown.ParseFragment(parseSrc)
	var refs []cellImageRef
	var sourceOnly []string
	for _, n := range doc.Nodes() {
		if n.Start < 0 || n.End > len(synth) || n.End <= n.Start {
			continue
		}
		switch n.Kind {
		case markdown.InlineHTML:
			info := htmlcss.ParseTag(n.Text)
			if !info.OK {
				continue
			}
			if info.Closing {
				popCellHTMLSourceOnly(&sourceOnly, info.Name)
				continue
			}
			if cellHTMLSourceOnlyTag(info.Name) {
				if !info.SelfClosing {
					sourceOnly = append(sourceOnly, info.Name)
				}
				continue
			}
			if info.Name != "img" || len(sourceOnly) > 0 {
				continue
			}
			if src, ok := cellHTMLImageRef(text, n.Start, n.End, info, doc, starts, synthStarts, baseFontSize); ok {
				refs = append(refs, src)
			}
		case markdown.Image:
			if n.ImageBlock {
				continue
			}
			ls, le, ok := cellSynthRange(n.Start, n.End, text, starts, synthStarts)
			if !ok {
				continue
			}
			w, h := cellImageNodeHintsBase(n, baseFontSize)
			refs = append(refs, cellImageRef{
				Start: ls, End: le,
				Alt: n.Alt, Src: n.Dest, Title: n.Title,
				Link:  cellImageLink(doc, n.Start, n.End),
				Width: w, Height: h,
			})
		}
	}
	if len(refs) < 2 {
		return refs
	}
	// A node inside a larger construct (for example an HTML img recorded
	// inside a Markdown image description) yields to the outer image.
	sortCellImageRefs(refs)
	out := refs[:1]
	for _, r := range refs[1:] {
		last := out[len(out)-1]
		if r.Start >= last.End {
			out = append(out, r)
		}
	}
	return out
}

// cellHTMLImageRef reads a standalone raw <img ...> tag's attributes into an
// image ref. A tag without a non-empty src stays source, matching block HTML
// image rules.
func cellHTMLImageRef(text string, start, end int, info htmlcss.TagInfo, doc *markdown.Doc, starts, synthStarts []int, baseFontSize float32) (cellImageRef, bool) {
	src := strings.TrimSpace(info.Attrs["src"])
	if src == "" {
		return cellImageRef{}, false
	}
	ls, le, ok := cellSynthRange(start, end, text, starts, synthStarts)
	if !ok {
		return cellImageRef{}, false
	}
	w, h := cellHTMLImageHints(info.Attrs, baseFontSize)
	return cellImageRef{
		Start: ls, End: le,
		Alt: info.Attrs["alt"], Src: src, Title: info.Attrs["title"],
		Link:  cellImageLink(doc, start, end),
		Width: w, Height: h,
	}, true
}

// cellImageNodeHints reads the same width/height hints from a parsed raw HTML
// <img> Image node (its decoded attributes/style), so inline HTML images in
// cells keep their sizing now that the parser records them as Image nodes.
func cellImageNodeHints(n markdown.Node) (w, h cellImageHint) {
	return cellImageNodeHintsBase(n, documentFontSize)
}

func cellImageNodeHintsBase(n markdown.Node, baseFontSize float32) (w, h cellImageHint) {
	if n.Width == "" && n.Height == "" && n.Style == "" {
		return w, h
	}
	attrs := make(map[string]string, 3)
	if n.Width != "" {
		attrs["width"] = n.Width
	}
	if n.Height != "" {
		attrs["height"] = n.Height
	}
	if n.Style != "" {
		attrs["style"] = n.Style
	}
	return cellHTMLImageHints(attrs, baseFontSize)
}

// cellHTMLImageHints reads width/height from the tag's attributes and then
// its inline style, which overrides the attributes as CSS does. Unsupported
// or invalid values clear the earlier hint rather than guessing.
func cellHTMLImageHints(attrs map[string]string, baseFontSize float32) (w, h cellImageHint) {
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	w = parseCellHTMLDimension(attrs["width"], false)
	h = parseCellHTMLDimension(attrs["height"], true)
	if style := attrs["style"]; style != "" {
		node := &htmlcss.Node{Tag: "img", Attrs: attrs}
		root := &htmlcss.Node{Tag: "#root", Children: []*htmlcss.Node{node}}
		htmlcss.ComputeInline(root, nil, baseFontSize)
		if node.Style.HasWidth() {
			w = cellHTMLStyleDimension(node.Style.Width, false)
		}
		if node.Style.HasHeight() {
			h = cellHTMLStyleDimension(node.Style.Height, true)
		}
	}
	return w, h
}

func parseCellHTMLDimension(value string, height bool) cellImageHint {
	value = strings.TrimSpace(value)
	if value == "" {
		return cellImageHint{}
	}
	percent := strings.HasSuffix(value, "%")
	if percent {
		value = strings.TrimSpace(strings.TrimSuffix(value, "%"))
	} else if strings.HasSuffix(strings.ToLower(value), "px") {
		value = strings.TrimSpace(value[:len(value)-2])
	}
	v, err := strconv.ParseFloat(value, 32)
	if err != nil || v <= 0 {
		return cellImageHint{}
	}
	if height && percent {
		// A percentage height has no definite cell height to resolve against.
		return cellImageHint{}
	}
	return cellImageHint{set: true, percent: percent, value: float32(v)}
}

func cellHTMLStyleDimension(l htmlcss.Length, height bool) cellImageHint {
	if !l.IsSet() || l.IsAuto() || l.Value <= 0 {
		return cellImageHint{}
	}
	switch l.Unit {
	case htmlcss.UnitPx:
		return cellImageHint{set: true, value: l.Value}
	case htmlcss.UnitPercent:
		if height {
			return cellImageHint{}
		}
		return cellImageHint{set: true, percent: true, value: l.Value}
	}
	return cellImageHint{}
}

// cellHTMLSourceOnlyTag mirrors the HTML container tags whose whole subtree
// the preview keeps as source; an img inside one stays source too.
func cellHTMLSourceOnlyTag(name string) bool {
	switch name {
	case "applet", "audio", "button", "canvas", "datalist", "frameset", "iframe",
		"map", "math", "meter", "noscript", "object", "optgroup", "option",
		"output", "picture", "progress", "script", "select", "slot", "style",
		"svg", "template", "textarea", "title", "video":
		return true
	}
	return false
}

func popCellHTMLSourceOnly(stack *[]string, name string) {
	if n := len(*stack); n > 0 && (*stack)[n-1] == name {
		*stack = (*stack)[:n-1]
	}
}

// cellImageLink returns the innermost Markdown or raw HTML link holding an
// image at the synthetic parse offsets.
func cellImageLink(doc *markdown.Doc, start, end int) string {
	link := ""
	best := -1
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Link || n.Start > start || n.End < end {
			continue
		}
		if w := n.End - n.Start; best < 0 || w < best {
			best, link = w, n.Dest
		}
	}
	if link != "" {
		return link
	}
	if dest, ok := doc.LinkAt(start); ok {
		return dest
	}
	return ""
}

func cellSynthRange(start, end int, text string, starts, synthStarts []int) (int, int, bool) {
	ls, le := cellToLocal(start, text, starts, synthStarts), cellToLocal(end, text, starts, synthStarts)
	if ls < 0 || le > len(text) || le <= ls {
		return 0, 0, false
	}
	if strings.IndexByte(text[ls:le], '\n') >= 0 {
		return 0, 0, false
	}
	if cellToSynth(ls, text, starts, synthStarts) != start || cellToSynth(le, text, starts, synthStarts) != end {
		return 0, 0, false
	}
	return ls, le, true
}

func sortCellImageRefs(refs []cellImageRef) {
	sort.SliceStable(refs, func(i, j int) bool {
		if refs[i].Start != refs[j].Start {
			return refs[i].Start < refs[j].Start
		}
		return refs[i].End > refs[j].End
	})
}

// appendCellLinePieces mirrors appendCellLineSpans while remembering each
// run's local source range so image ranges can be cut out and placed.
func appendCellLinePieces(dst []cellPiece, text string, lineStart, lineEnd int, runs []projection.Run, rs []editor.Replacement, scripts []projection.Script) []cellPiece {
	return appendCellLinePiecesBase(dst, text, lineStart, lineEnd, runs, rs, scripts, documentFontSize)
}

func appendCellLinePiecesBase(dst []cellPiece, text string, lineStart, lineEnd int, runs []projection.Run, rs []editor.Replacement, scripts []projection.Script, baseFontSize float32) []cellPiece {
	return appendCellLinePiecesColor(dst, text, lineStart, lineEnd, runs, rs, scripts, baseFontSize, linkColor())
}

func appendCellLinePiecesColor(dst []cellPiece, text string, lineStart, lineEnd int, runs []projection.Run, rs []editor.Replacement, scripts []projection.Script, baseFontSize float32, link s.Color) []cellPiece {
	if lineEnd <= lineStart {
		return dst
	}
	if baseFontSize <= 0 {
		baseFontSize = documentFontSize
	}
	styleAt := func(pos int) s.Attr {
		rel := pos - lineStart
		for _, run := range runs {
			if run.Start <= rel && rel < run.End {
				return cellRunStyleColor(run.Style, link)
			}
		}
		return s.Attr{}
	}
	addPlain := func(from, to int, style s.Attr) {
		if to > from {
			dst = append(dst, cellPiece{Start: from, End: to, Text: text[from:to], Style: style, plain: true})
		}
	}
	emitPlain := func(from, to int) {
		for from < to {
			rel := from - lineStart
			limit := to - lineStart
			next, style := limit, projection.Style(0)
			for _, run := range runs {
				if run.End <= rel {
					continue
				}
				if run.Start >= limit {
					break
				}
				if run.Start > rel {
					next = min(next, run.Start)
					break
				}
				style = run.Style
				next = min(next, run.End)
				break
			}
			if next <= rel {
				next = limit
			}
			at := min(lineStart+next, to)
			addPlain(from, at, cellRunStyleColor(style, link))
			from = at
		}
	}
	at := lineStart
	for _, r := range rs {
		if r.End <= lineStart || r.Start >= lineEnd {
			continue
		}
		start := max(r.Start, lineStart)
		end := min(max(r.End, start), lineEnd)
		if start < at {
			continue
		}
		if start > at {
			emitPlain(at, start)
		}
		if r.Text != "" {
			st := styleAt(start)
			if idx := scriptAt(scripts, r.Start, r.End); idx >= 0 {
				size := baseFontSize * scriptSizeScale
				if scripts[idx].Super {
					st = s.Of(st, s.FontSize(size), s.BaselineShift(baseFontSize*scriptSuperShift))
				} else {
					st = s.Of(st, s.FontSize(size), s.BaselineShift(baseFontSize*scriptSubShift))
				}
			}
			dst = append(dst, cellPiece{Start: start, End: end, Text: r.Text, Style: st})
		}
		at = max(at, end)
		if at >= lineEnd {
			break
		}
	}
	if at < lineEnd {
		emitPlain(at, lineEnd)
	}
	return dst
}

// mergeCellImages cuts image source ranges out of every piece (plain source
// runs and styled replacement runs alike) and places one image piece at each
// range's exact source position, in source order.
func mergeCellImages(pieces []cellPiece, images []cellImageRef) []cellPiece {
	out := make([]cellPiece, 0, len(pieces)+len(images))
	emitted := make([]bool, len(images))
	emit := func(i int) {
		if i < 0 || i >= len(images) || emitted[i] {
			return
		}
		emitted[i] = true
		ref := images[i]
		out = append(out, cellPiece{Start: ref.Start, End: ref.End, Image: &images[i]})
	}
	emitBefore := func(pos int, inclusive bool) {
		for i := 0; i < len(images); i++ {
			if emitted[i] {
				continue
			}
			if images[i].Start < pos || (inclusive && images[i].Start == pos) {
				emit(i)
				continue
			}
			break
		}
	}
	overlapsImage := func(p cellPiece) bool {
		for _, img := range images {
			if p.Start < img.End && img.Start < p.End {
				return true
			}
		}
		return false
	}
	lastEnd := 0
	for _, p := range pieces {
		if !p.plain && p.Image == nil && p.Text == "\n" && p.Start == 0 && p.End == 0 {
			emitBefore(lastEnd, true)
			out = append(out, p)
			continue
		}
		if !p.plain {
			emitBefore(p.Start, true)
			if overlapsImage(p) {
				// A styled replacement whose source range belongs to an image
				// is part of that image's source: drop it instead of drawing
				// a fragment of the alt text.
				emitBefore(p.End, false)
				lastEnd = max(lastEnd, p.End)
				continue
			}
			out = append(out, p)
			lastEnd = max(lastEnd, p.End)
			continue
		}
		emitBefore(p.Start, true)
		pos := p.Start
		for i := 0; i < len(images); i++ {
			img := images[i]
			if img.End <= pos {
				continue
			}
			if img.Start >= p.End {
				break
			}
			if img.Start > pos {
				end := min(img.Start, p.End)
				out = append(out, cellPiece{Start: pos, End: end, Text: p.Text[pos-p.Start : end-p.Start], Style: p.Style, plain: true})
				pos = end
				if pos >= p.End {
					break
				}
			}
			emit(i)
			if img.End > pos {
				pos = img.End
			}
			if pos >= p.End {
				break
			}
		}
		if pos < p.End {
			out = append(out, cellPiece{Start: pos, End: p.End, Text: p.Text[pos-p.Start : p.End-p.Start], Style: p.Style, plain: true})
		}
		lastEnd = max(lastEnd, p.End)
	}
	for i := range images {
		emit(i)
	}
	return out
}

// cellPiecesDisplayText is the plain text an image-containing cell shows for
// its accessible name: text runs with each image named by its alt text.
func cellPiecesDisplayText(pieces []cellPiece) string {
	var b strings.Builder
	for _, p := range pieces {
		if p.Image != nil {
			alt := strings.TrimSpace(p.Image.Alt)
			if alt == "" {
				alt = "Image"
			}
			b.WriteString(alt)
			continue
		}
		b.WriteString(p.Text)
	}
	return b.String()
}

// tableCellContentWidth is a cell's content width inside its border box:
// its column width less the cell's horizontal padding and right border.
func tableCellContentWidth(cellWidth float32, header, last bool) float32 {
	padL, padR := float32(9), float32(9)
	if header {
		padL = 18
	}
	border := float32(0)
	if !last {
		border = 1
	}
	if w := cellWidth - padL - padR - border; w > 0 {
		return w
	}
	return 1
}

// cellImageDisplaySize fits one loaded image in a cell: explicit width/height
// hints win (one dimension preserves the aspect ratio), otherwise the
// bitmap's own pixel size is used and narrowed to maxWidth. It never enlarges
// an image without an explicit hint.
func cellImageDisplaySize(ref cellImageRef, bw, bh int, maxWidth float32) (float32, float32, bool) {
	if bw <= 0 || bh <= 0 || maxWidth <= 0 {
		return 0, 0, false
	}
	iw, ih := float32(bw), float32(bh)
	sw, hasW := ref.Width.resolve(maxWidth)
	sh, hasH := ref.Height.resolve(maxWidth)
	var w, h float32
	switch {
	case hasW && hasH:
		w, h = sw, sh
	case hasW:
		w = sw
		h = w * ih / iw
	case hasH:
		h = sh
		w = h * iw / ih
	default:
		w, h = iw, ih
		if w > maxWidth {
			h = h * maxWidth / w
			w = maxWidth
		}
	}
	if w <= 0 || h <= 0 {
		return 0, 0, false
	}
	if w > maxWidth {
		scale := maxWidth / w
		w *= scale
		h *= scale
	}
	return w, h, true
}

func (h cellImageHint) resolve(maxWidth float32) (float32, bool) {
	if !h.set || h.value <= 0 {
		return 0, false
	}
	if !h.percent {
		return h.value, true
	}
	if maxWidth <= 0 {
		return 0, false
	}
	v := maxWidth * h.value / 100
	return v, v > 0
}

// drawCellImage builds the inline element of one image in an inactive cell:
// the native bitmap when the loader has it, or an alt placeholder while it
// loads or when it cannot be shown. The loader does every file read/decode.
func (a *App) drawCellImage(ref cellImageRef, maxWidth func() float32) ui.Element {
	media, status := a.images.media(a.doc.Path(), ref.Src)
	alt := strings.TrimSpace(ref.Alt)
	if alt == "" {
		alt = a.t("Image")
	}
	if status == imageReady && media.ready() {
		if bw, bh := media.size(); bw > 0 && bh > 0 {
			sized := func() (w, h float32) {
				w, h, ok := cellImageDisplaySize(ref, int(bw+0.5), int(bh+0.5), maxWidth())
				if !ok {
					return 1, 1
				}
				return w, h
			}
			wf := func() float32 { w, _ := sized(); return w }
			hf := func() float32 { _, h := sized(); return h }
			el := ui.Box().Style(s.Of(s.Width(wf), s.Height(hf)))
			if title := strings.TrimSpace(ref.Title); title != "" {
				el = el.Tooltip(title)
			}
			if link := strings.TrimSpace(ref.Link); link != "" {
				el = el.Style(s.Of(s.Width(wf), s.Height(hf), s.Cursor(s.CursorPointer)))
				el = el.OnClick(func() { a.openURL(link) })
			}
			return el.Children(func() {
				media.element().Fit(ui.FillBox).Label(alt).Style(s.Of(s.Width(wf), s.Height(hf)))
			})
		}
	}
	el := ui.Box().Style(cellImagePlaceholder).Label(alt)
	if title := strings.TrimSpace(ref.Title); title != "" {
		el = el.Tooltip(title)
	}
	if link := strings.TrimSpace(ref.Link); link != "" {
		el = el.Style(s.Of(cellImagePlaceholder, s.Cursor(s.CursorPointer))).OnClick(func() { a.openURL(link) })
	}
	body := a.bodyFontSize()
	return el.Children(func() {
		ui.Text(alt).Style(s.Of(cellImagePlaceholderText, s.FontSize(max(body-2, 8))))
	})
}

// drawCellPieces draws an inactive cell whose content includes images as one
// native RichText paragraph: text runs and images flow, wrap and align
// together, and the cell/row/table grow with the measured content.
func (a *App) drawCellPieces(pieces []cellPiece, maxWidth func() float32) ui.Element {
	bodySize := a.bodyFontSize()
	return ui.RichText(func() {
		for _, p := range pieces {
			if p.Image != nil {
				a.drawCellImage(*p.Image, maxWidth)
				continue
			}
			if p.Text == "" {
				continue
			}
			ui.Spans([]ui.Span{{Text: p.Text, Style: p.Style}})
		}
	}).Style(s.FontSize(bodySize), s.Width(s.Fill))
}
