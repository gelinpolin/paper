package export

import (
	"strings"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

// htmlInlinePair links a paired inline HTML open/close tag inside one
// Markdown block. Both tag nodes map to the same pair.
type htmlInlinePair struct {
	name                 string
	openStart, openEnd   int
	closeStart, closeEnd int
}

type htmlPendingTag struct {
	name       string
	start, end int
}

func excludedInlinePairTag(name string) bool {
	switch name {
	case "sup", "sub", "u", "ins", "br", "img", "script", "style":
		return true
	}
	return false
}

// ensureHTMLPairs pairs inline HTML tags within each Markdown block once per
// renderer. Tags with markers (hideable syntax) participate; source-only tags
// keep their literal source.
func (r *renderer) ensureHTMLPairs() {
	if r.htmlPairsBuilt {
		return
	}
	r.htmlPairsBuilt = true
	r.htmlPairs = make(map[int]*htmlInlinePair)
	stacks := make(map[[2]int][]htmlPendingTag)
	for _, n := range r.doc.Nodes() {
		if n.Kind != markdown.InlineHTML || len(n.Markers) == 0 {
			continue
		}
		info := htmlcss.ParseTag(n.Text)
		if !info.OK || info.SelfClosing || excludedInlinePairTag(info.Name) {
			continue
		}
		key := [2]int{n.BlockStart, n.BlockEnd}
		st := stacks[key]
		if !info.Closing {
			st = append(st, htmlPendingTag{name: info.Name, start: n.Start, end: n.End})
			stacks[key] = st
			continue
		}
		idx := -1
		for i := len(st) - 1; i >= 0; i-- {
			if st[i].name == info.Name {
				idx = i
				break
			}
		}
		if idx < 0 {
			continue
		}
		op := st[idx]
		stacks[key] = st[:idx]
		if op.start >= n.End || op.end > n.Start {
			continue
		}
		pair := &htmlInlinePair{
			name:       info.Name,
			openStart:  op.start,
			openEnd:    op.end,
			closeStart: n.Start,
			closeEnd:   n.End,
		}
		r.htmlPairs[op.start] = pair
		r.htmlPairs[n.Start] = pair
	}
}

func firstHTMLElement(root *htmlcss.Node) *htmlcss.Node {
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

func semanticInlineHTMLTag(elem *htmlcss.Node) bool {
	if elem == nil {
		return false
	}
	switch strings.ToLower(elem.Tag) {
	case "strong", "b", "em", "i", "cite", "var", "dfn", "del", "s", "strike",
		"mark", "code", "kbd", "samp", "tt":
		return true
	case "a":
		if href := elem.Attr("href"); href != "" {
			_, ok := safeURL(href)
			return ok
		}
	}
	return false
}

func (p *pdfEngine) markdownHTMLBaseStyle(style pdfTextStyle, link string, basePt float64) htmlTextStyle {
	out := htmlTextStyle{sizePt: basePt, color: htmlDefaultCol(pdfColorBody), link: link}
	if style&styleBold != 0 {
		out.style |= styleBold
	}
	if style&styleItalic != 0 {
		out.style |= styleItalic
	}
	if style&styleUnderline != 0 {
		out.style |= styleUnderline
	}
	if style&styleStrike != 0 {
		out.style |= styleStrike
	}
	if style&(styleCode|styleMono) != 0 {
		out.style |= styleMono
	}
	switch {
	case style&styleLink != 0:
		out.color = htmlDefaultCol(pdfColorLink)
	case style&styleCode != 0:
		out.color = htmlDefaultCol(pdfColorCode)
	case style&styleMuted != 0:
		out.color = htmlDefaultCol(pdfColorMuted)
	}
	return out
}

// inlineHTMLRun handles one raw inline HTML tag inside Markdown text. Paired
// elements with CSS or HTML semantics render through the HTML/CSS layout
// engine as an atomic inline box; plain paired tags are hidden so their inner
// Markdown renders normally; source-only tags remain literal text.
func (p *pdfEngine) inlineHTMLRun(r *renderer, n markdown.Node, style pdfTextStyle, link string, basePt float64, end int, out *[]pdfRun) int {
	raw := r.src[n.Start:n.End]
	tag := htmlcss.ParseTag(raw)
	if tag.OK {
		if tag.Name == "br" && !tag.Closing {
			p.appendRun(out, "\n", style, link)
			return n.End
		}
		if tag.Name == "img" && !tag.Closing {
			p.inlineHTMLImageRun(r, n, style, link, basePt, out)
			return n.End
		}
		if (tag.Name == "u" || tag.Name == "ins") && p.isPairedUnderlineTag(r, n, tag.Closing) {
			return n.End
		}
	}
	r.ensureHTMLPairs()
	if pair := r.htmlPairs[n.Start]; pair != nil {
		if n.Start == pair.openStart {
			if pair.closeEnd > n.End && pair.closeEnd <= len(r.src) && pair.closeEnd <= end {
				if atom := p.htmlInlinePairAtom(r, pair, style, link, basePt); atom != nil {
					*out = append(*out, pdfRun{Style: style, Link: link, Atom: atom})
					return pair.closeEnd
				}
			}
			return n.End
		}
		return n.End
	}
	if len(n.Markers) > 0 {
		return n.End
	}
	p.appendRaw(out, raw, style, link)
	return n.End
}

func (p *pdfEngine) htmlInlinePairAtom(r *renderer, pair *htmlInlinePair, style pdfTextStyle, link string, basePt float64) *htmlAtomDraw {
	if pair == nil || pair.openStart < 0 || pair.closeEnd > len(r.src) || pair.closeEnd <= pair.openEnd {
		return nil
	}
	if pair.openEnd > pair.closeStart {
		return nil
	}
	// Keep the element's own open/close tags, but translate Markdown inside
	// it (emphasis, code, links, images, nested HTML) so styled inline HTML
	// does not show literal Markdown markers in the PDF.
	openRaw := r.src[pair.openStart:pair.openEnd]
	raw := openRaw + p.inlineHTMLFragment(r, pair.openEnd, pair.closeStart) + r.src[pair.closeStart:pair.closeEnd]
	root := htmlcss.ParseFragment(raw)
	elem := firstHTMLElement(root)
	if elem == nil {
		return nil
	}
	explicit := false
	if info := htmlcss.ParseTag(openRaw); info.OK && info.Attrs["style"] != "" {
		explicit = true
	}
	if !explicit && len(htmlcss.MatchRules(root, p.htmlRules)) > 0 {
		explicit = true
	}
	if !explicit && !semanticInlineHTMLTag(elem) {
		return nil
	}
	baseFontPx := float32(basePt * 96.0 / 72.0)
	htmlcss.ComputeInline(root, p.htmlRules, baseFontPx)
	base := p.markdownHTMLBaseStyle(style, link, basePt)
	st := &htmlLayoutState{p: p, out: &htmlLayout{}, base: base, baseFontPx: float64(baseFontPx)}
	ctx := htmlStyleCtx{base: base, baseFontPx: float64(baseFontPx), align: htmlcss.TextAlignLeft, link: link}
	return st.buildHTMLInlineAtom(elem, ctx, 0)
}

// inlineHTMLFragment converts a Markdown inline source range to an HTML
// fragment for an inline HTML element. Markdown inline constructs map to
// their HTML equivalents, comments are dropped, and nested raw HTML tags stay
// as written so htmlcss can compute the complete nested style tree.
func (p *pdfEngine) inlineHTMLFragment(r *renderer, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end > len(r.src) {
		end = len(r.src)
	}
	if end <= start {
		return ""
	}
	var b strings.Builder
	pos := start
	for _, n := range r.inlineRange(start, end) {
		if n.Start < pos {
			continue
		}
		if n.Start > pos {
			writeText(&b, r.src[pos:n.Start])
			pos = n.Start
		}
		if n.Start < pos {
			continue
		}
		next := n.End
		switch n.Kind {
		case markdown.Strong, markdown.Emphasis, markdown.Strikethrough:
			tag := "strong"
			if n.Kind == markdown.Emphasis {
				tag = "em"
			} else if n.Kind == markdown.Strikethrough {
				tag = "del"
			}
			if is, ie, ok := innerBetween(n); ok {
				b.WriteString("<" + tag + ">")
				b.WriteString(p.inlineHTMLFragment(r, is, ie))
				b.WriteString("</" + tag + ">")
			} else {
				writeText(&b, r.src[n.Start:n.End])
			}
		case markdown.Underline:
			b.WriteString("<u>")
			writeText(&b, r.src[n.Start:n.End])
			b.WriteString("</u>")
		case markdown.Code:
			b.WriteString(r.codeSpan(n))
		case markdown.Link:
			labelStart, labelEnd := n.Start, n.End
			delimited := false
			if len(n.Markers) >= 2 {
				open, close := n.Markers[0], n.Markers[1]
				if open.Start >= n.Start && close.End <= n.End && open.End <= close.Start {
					labelStart, labelEnd = open.End, close.Start
					delimited = true
				}
			}
			b.WriteString("<a")
			if href, ok := safeURL(n.Dest); ok && href != "" {
				b.WriteString(" href=\"")
				b.WriteString(escapeAttr(href))
				b.WriteString("\"")
			}
			b.WriteString(">")
			if delimited {
				b.WriteString(p.inlineHTMLFragment(r, labelStart, labelEnd))
			} else if labelEnd > labelStart {
				writeText(&b, r.src[labelStart:labelEnd])
			}
			b.WriteString("</a>")
		case markdown.Image:
			if r.rawHTMLImage(n) {
				b.WriteString(r.src[n.Start:n.End])
			} else {
				b.WriteString(r.renderImage(n))
			}
		case markdown.Entity:
			b.WriteString(escapeText(n.Text))
		case markdown.HardBreak:
			b.WriteString("<br>")
		case markdown.Script:
			tag := "sup"
			if !n.Super {
				tag = "sub"
			}
			b.WriteString("<" + tag + ">")
			b.WriteString(escapeText(n.Text))
			b.WriteString("</" + tag + ">")
		case markdown.Math:
			_, html := r.inlineNode(n)
			b.WriteString(html)
		case markdown.HTMLComment:
			// Comments are metadata and are not drawn.
		case markdown.InlineHTML:
			if pair, ok := r.pairs[n.Start]; ok && pair.openEnd == n.End {
				b.WriteString("<" + pair.name + ">")
				writeText(&b, r.src[pair.innerStart:pair.innerEnd])
				b.WriteString("</" + pair.name + ">")
				next = pair.closeEnd
			} else {
				b.WriteString(r.src[n.Start:n.End])
			}
		default:
			writeText(&b, r.src[n.Start:n.End])
		}
		if next > pos {
			pos = next
		}
		if pos >= end {
			break
		}
	}
	if pos < end {
		writeText(&b, r.src[pos:end])
	}
	return b.String()
}

func (p *pdfEngine) inlineHTMLImageRun(r *renderer, n markdown.Node, style pdfTextStyle, link string, basePt float64, out *[]pdfRun) bool {
	raw := r.src[n.Start:n.End]
	root := htmlcss.ParseFragment(raw)
	elem := firstHTMLElement(root)
	if elem == nil || elem.Tag != "img" {
		return false
	}
	baseFontPx := float32(basePt * 96.0 / 72.0)
	htmlcss.ComputeInline(root, p.htmlRules, baseFontPx)
	base := p.markdownHTMLBaseStyle(style, link, basePt)
	st := &htmlLayoutState{p: p, out: &htmlLayout{}, base: base, baseFontPx: float64(baseFontPx)}
	ctx := htmlStyleCtx{base: base, baseFontPx: float64(baseFontPx), link: link}
	if atom := st.buildHTMLImageAtom(elem, ctx, 0); atom != nil {
		if atom.link == "" && link != "" {
			atom.link = link
		}
		*out = append(*out, pdfRun{Style: style, Link: link, Atom: atom})
		return true
	}
	alt := strings.TrimSpace(elem.Attr("alt"))
	if alt == "" {
		alt = "image"
	}
	p.appendRun(out, "[image: "+alt+"]", style|styleMuted, link)
	return true
}

// inlineMarkdownImageRun embeds a local or data: Markdown inline image as an
// inline atom; it returns false when the image cannot be loaded so the caller
// can keep the textual [image: alt] placeholder.
func (p *pdfEngine) inlineMarkdownImageRun(n markdown.Node, style pdfTextStyle, link string, basePt float64, out *[]pdfRun) bool {
	data, nw, nh := p.loadHTMLImage(n.Dest)
	if len(data) == 0 || nw <= 0 || nh <= 0 {
		return false
	}
	atom := p.buildMarkdownImageAtom(data, nw, nh, link, 0)
	if atom == nil {
		return false
	}
	*out = append(*out, pdfRun{Style: style, Link: link, Atom: atom})
	return true
}

func (p *pdfEngine) buildMarkdownImageAtom(data []byte, nw, nh int, link string, maxW float64) *htmlAtomDraw {
	if len(data) == 0 || nw <= 0 || nh <= 0 {
		return nil
	}
	w := float64(nw) * htmlCssPxMM
	h := float64(nh) * htmlCssPxMM
	maxH := p.contentBottom - p.marginTop - 2
	if maxH > 0 && h > maxH {
		scale := maxH / h
		h = maxH
		w *= scale
	}
	if maxW <= 0 {
		maxW = p.contentW
	}
	if maxW > 0 && w > maxW {
		scale := maxW / w
		w = maxW
		h *= scale
	}
	if w <= 0 || h <= 0 {
		return nil
	}
	atom := &htmlAtomDraw{
		width: w, height: h, baseline: h,
		hasImage: true, image: data,
		imgW: w, imgH: h,
		link: link,
	}
	atom.refit = func(mw float64) *htmlAtomDraw {
		return p.buildMarkdownImageAtom(data, nw, nh, link, mw)
	}
	return atom
}
