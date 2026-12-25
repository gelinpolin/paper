package export

import (
	"strconv"
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// pdfTextStyle is a bitmask of inline faces/styles drawn in the PDF.
type pdfTextStyle uint16

const (
	styleBold pdfTextStyle = 1 << iota
	styleItalic
	styleStrike
	styleUnderline
	styleCode
	styleLink
	styleSup
	styleSub
	styleMuted
	styleMono
)

type pdfRun struct {
	Text     string
	Style    pdfTextStyle
	Link     string
	HasColor bool
	Color    pdfColor
	Math     *pdfMathRun
	Atom     *htmlAtomDraw
}

func styleFontPt(base float64, style pdfTextStyle) float64 {
	switch {
	case style&styleCode != 0:
		return base * 0.90
	case style&(styleSup|styleSub) != 0:
		return base * 0.72
	}
	return base
}

// normalizeRawInline resolves Markdown backslash escapes and folds soft line
// breaks and runs of whitespace to single spaces.
func normalizeRawInline(s string) string {
	if s == "" {
		return ""
	}
	s = unescapeBackslash(s)
	var b strings.Builder
	b.Grow(len(s))
	space := false
	for _, r := range s {
		switch r {
		case ' ', '\t', '\n', '\r':
			if !space {
				b.WriteByte(' ')
				space = true
			}
		default:
			b.WriteRune(r)
			space = false
		}
	}
	return b.String()
}

func (p *pdfEngine) appendRun(out *[]pdfRun, text string, style pdfTextStyle, link string) {
	if text == "" {
		return
	}
	text = p.cov.sanitize(text)
	if text == "" {
		return
	}
	if n := len(*out); n > 0 {
		last := &(*out)[n-1]
		if !last.HasColor && last.Math == nil && last.Atom == nil && last.Style == style && last.Link == link && !strings.HasSuffix(last.Text, "\n") && !strings.HasPrefix(text, "\n") {
			last.Text += text
			return
		}
	}
	*out = append(*out, pdfRun{Text: text, Style: style, Link: link})
}

// collectInline converts a source range into styled PDF runs using the same
// inline nodes the editor's HTML export uses. Raw HTML tags are shown as
// literal text except for paired <u>/<ins> underline spans and <br> line
// breaks. Inline math becomes a vector math run at basePt; when it cannot be
// typeset it falls back to inline code text.
func (p *pdfEngine) collectInline(r *renderer, start, end int, style pdfTextStyle, link string, basePt float64, out *[]pdfRun) {
	if start < 0 {
		start = 0
	}
	if end > len(r.src) {
		end = len(r.src)
	}
	if end <= start {
		return
	}
	pos := start
	for _, n := range r.inlineRange(start, end) {
		if n.Start < pos {
			continue
		}
		if n.Start > pos {
			p.appendRaw(out, r.src[pos:n.Start], style, link)
			pos = n.Start
		}
		if n.Start < pos {
			continue
		}
		next := p.inlineNodeRun(r, n, style, link, basePt, end, out)
		if next > pos {
			pos = next
		} else {
			pos = n.End
		}
	}
	if pos < end {
		p.appendRaw(out, r.src[pos:end], style, link)
	}
}

func (p *pdfEngine) appendRaw(out *[]pdfRun, raw string, style pdfTextStyle, link string) {
	text := normalizeRawInline(raw)
	if text == "" {
		return
	}
	p.appendRun(out, text, style, link)
}

func (p *pdfEngine) inlineNodeRun(r *renderer, n markdown.Node, style pdfTextStyle, link string, basePt float64, end int, out *[]pdfRun) int {
	switch n.Kind {
	case markdown.Strong, markdown.Emphasis, markdown.Strikethrough:
		add := styleBold
		if n.Kind == markdown.Emphasis {
			add = styleItalic
		} else if n.Kind == markdown.Strikethrough {
			add = styleStrike
		}
		innerStart, innerEnd, ok := innerBetween(n)
		if !ok {
			p.appendRaw(out, r.src[n.Start:n.End], style, link)
			return n.End
		}
		p.collectInline(r, innerStart, innerEnd, style|add, link, basePt, out)
		return n.End
	case markdown.Underline:
		// An Underline node spans only its inner plain text (the paired tags are
		// separate InlineHTML nodes), so draw it directly: recursing into the
		// same range would re-visit this node and overflow the stack.
		p.appendRun(out, r.src[n.Start:n.End], style|styleUnderline, link)
		return n.End
	case markdown.Code:
		code := ""
		if innerStart, innerEnd, ok := innerBetween(n); ok {
			code = r.src[innerStart:innerEnd]
		} else {
			code = strings.Trim(r.src[n.Start:n.End], "\x60")
		}
		code = strings.ReplaceAll(code, "\n", " ")
		if len(code) >= 2 && code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "" {
			code = code[1 : len(code)-1]
		}
		p.appendRun(out, code, style|styleCode, link)
		return n.End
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
		href := ""
		if safe, ok := safeURL(n.Dest); ok && safe != "" {
			href = safe
		}
		linkStyle := style | styleLink | styleUnderline
		if delimited {
			p.collectInline(r, labelStart, labelEnd, linkStyle, href, basePt, out)
		} else {
			p.appendRaw(out, r.src[labelStart:labelEnd], linkStyle, href)
		}
		return n.End
	case markdown.Image:
		if r.rawHTMLImage(n) {
			p.inlineHTMLImageRun(r, n, style, link, basePt, out)
			return n.End
		}
		if p.inlineMarkdownImageRun(n, style, link, basePt, out) {
			return n.End
		}
		alt := strings.TrimSpace(n.Alt)
		if alt == "" {
			alt = "image"
		}
		p.appendRun(out, "[image: "+alt+"]", style|styleMuted, link)
		return n.End
	case markdown.Entity:
		p.appendRun(out, n.Text, style, link)
		return n.End
	case markdown.HardBreak:
		p.appendRun(out, "\n", style, link)
		return n.End
	case markdown.Math:
		if mr, err := p.inlineMathRun(n.Code, basePt); err == nil && mr != nil {
			*out = append(*out, pdfRun{Style: style, Link: link, Math: mr})
			return n.End
		}
		text := strings.ReplaceAll(n.Code, "\n", " ")
		p.appendRun(out, text, style|styleCode, link)
		return n.End
	case markdown.Script:
		if n.Super {
			p.appendRun(out, n.Text, style|styleSup, link)
		} else {
			p.appendRun(out, n.Text, style|styleSub, link)
		}
		return n.End
	case markdown.FootnoteRef:
		num := r.footnoteNumber(n.Label)
		p.appendRun(out, strconv.Itoa(num), style|styleSup|styleLink, link)
		return n.End
	case markdown.HTMLComment:
		return n.End
	case markdown.InlineHTML:
		return p.inlineHTMLRun(r, n, style, link, basePt, end, out)
	}
	p.appendRaw(out, r.src[n.Start:n.End], style, link)
	return n.End
}

func (p *pdfEngine) isPairedUnderlineTag(r *renderer, n markdown.Node, closing bool) bool {
	for _, pair := range r.pairs {
		if !closing && pair.openEnd == n.Start+len(n.Text) {
			return true
		}
		if closing && pair.closeEnd == n.End && n.Start+len(n.Text) == pair.closeEnd {
			return true
		}
	}
	return false
}

// plainRuns turns a plain string into runs with the given style.
func (p *pdfEngine) plainRuns(text string, style pdfTextStyle) []pdfRun {
	var out []pdfRun
	p.appendRun(&out, text, style, "")
	return out
}

// splitRunsAtNewlines splits runs into segments around explicit newlines
// while preserving styles; used for natural width measurement.
func splitRunsAtNewlines(runs []pdfRun) [][]pdfRun {
	var out [][]pdfRun
	cur := []pdfRun{}
	for _, run := range runs {
		if run.Math != nil || run.Atom != nil {
			cur = append(cur, run)
			continue
		}
		text := run.Text
		for {
			i := strings.IndexByte(text, '\n')
			if i < 0 {
				if text != "" {
					cur = append(cur, pdfRun{Text: text, Style: run.Style, Link: run.Link, HasColor: run.HasColor, Color: run.Color, Math: run.Math, Atom: run.Atom})
				}
				break
			}
			if i > 0 {
				cur = append(cur, pdfRun{Text: text[:i], Style: run.Style, Link: run.Link, HasColor: run.HasColor, Color: run.Color, Math: run.Math, Atom: run.Atom})
			}
			out = append(out, cur)
			cur = nil
			text = text[i+1:]
		}
	}
	if len(cur) > 0 || len(out) == 0 {
		out = append(out, cur)
	}
	return out
}
