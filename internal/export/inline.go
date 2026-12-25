package export

import (
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gelinpolin/paper/internal/markdown"
)

// inlineNodes returns the parsed inline nodes that fall entirely inside
// start..end. The renderer's node slice is sorted by Start ascending and End
// descending, so outer constructs are seen before the children they contain.
func (r *renderer) inlineRange(start, end int) []markdown.Node {
	if end <= start {
		return nil
	}
	i := sort.Search(len(r.inlineNodes), func(i int) bool {
		return r.inlineNodes[i].Start >= start
	})
	var out []markdown.Node
	for ; i < len(r.inlineNodes) && r.inlineNodes[i].Start < end; i++ {
		n := r.inlineNodes[i]
		if n.Start >= start && n.End <= end && n.End > n.Start {
			out = append(out, n)
		}
	}
	return out
}

// renderInline converts a source range to inline HTML using the editor's
// parsed inline nodes. Raw source bytes between nodes are escaped text with
// backslash escapes resolved.
func (r *renderer) renderInline(start, end int) string {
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
		next, html := r.inlineNode(n)
		b.WriteString(html)
		if next > pos {
			pos = next
		} else {
			pos = n.End
		}
	}
	if pos < end {
		writeText(&b, r.src[pos:end])
	}
	return b.String()
}

// inlineNode renders one inline node and returns the source offset after it.
func (r *renderer) inlineNode(n markdown.Node) (int, string) {
	switch n.Kind {
	case markdown.Strong:
		return n.End, r.styledInline("strong", n)
	case markdown.Emphasis:
		return n.End, r.styledInline("em", n)
	case markdown.Strikethrough:
		return n.End, r.styledInline("del", n)
	case markdown.Code:
		return n.End, r.codeSpan(n)
	case markdown.Link:
		return n.End, r.renderLink(n)
	case markdown.Image:
		if r.rawHTMLImage(n) {
			return n.End, r.renderRawHTMLImage(n)
		}
		return n.End, r.renderImage(n)
	case markdown.Entity:
		return n.End, escapeText(n.Text)
	case markdown.HardBreak:
		return n.End, "<br>\n"
	case markdown.Math:
		if svg, ok := r.renderMathSVG(n.Code, n.Display, false); ok {
			return n.End, svg
		}
		class := "math math-inline math-error"
		if n.Display {
			class = "math math-display math-error"
		}
		return n.End, "<code class=\"" + class + "\">" + escapeText(n.Code) + "</code>"
	case markdown.Script:
		tag := "sup"
		if !n.Super {
			tag = "sub"
		}
		return n.End, "<" + tag + ">" + escapeText(n.Text) + "</" + tag + ">"
	case markdown.Underline:
		var b strings.Builder
		b.WriteString("<u>")
		writeText(&b, r.src[n.Start:n.End])
		b.WriteString("</u>")
		return n.End, b.String()
	case markdown.InlineHTML:
		if p, ok := r.exportHTMLPair(n); ok {
			return p.closeEnd, r.renderHTMLInlinePair(p)
		}
		if p, ok := r.pairs[n.Start]; ok && p.openEnd == n.Start+len(n.Text) {
			var b strings.Builder
			b.WriteString("<" + p.name + ">")
			writeText(&b, r.src[p.innerStart:p.innerEnd])
			b.WriteString("</" + p.name + ">")
			return p.closeEnd, b.String()
		}
		// Unpaired or source-only raw HTML is escaped as readable text.
		return n.End, escapeText(r.src[n.Start:n.End])
	case markdown.FootnoteRef:
		num := r.footnoteNumber(n.Label)
		id := r.footnoteRefID(num)
		text := strconv.Itoa(num)
		return n.End, "<sup class=\"footnote-ref\"><a href=\"#fn-" + text +
			"\" id=\"" + id + "\" data-footnote-ref>" + text + "</a></sup>"
	case markdown.HTMLComment:
		// Comments are metadata; the editor hides them and the export drops
		// them too, so their contents cannot reach the document.
		return n.End, ""
	}
	return n.End, escapeText(r.src[n.Start:n.End])
}

// styledInline wraps the inner bytes of a parsed emphasis-like node. The
// markers the editor parsed bound the content; if a malformed node somehow
// lacks a pair, the literal source is escaped instead of recursing.
func (r *renderer) styledInline(tag string, n markdown.Node) string {
	innerStart, innerEnd, ok := innerBetween(n)
	if !ok {
		return escapeText(r.src[n.Start:n.End])
	}
	return "<" + tag + ">" + r.renderInline(innerStart, innerEnd) + "</" + tag + ">"
}

// innerBetween returns the source range between the opening and closing
// markers of a paired node.
func innerBetween(n markdown.Node) (int, int, bool) {
	if len(n.Markers) < 2 {
		return 0, 0, false
	}
	open, close := n.Markers[0], n.Markers[1]
	if open.Start < n.Start || close.End > n.End || open.End > close.Start {
		return 0, 0, false
	}
	if !(open.Start <= open.End && close.Start <= close.End) {
		return 0, 0, false
	}
	return open.End, close.Start, true
}

// codeSpan renders a code span with CommonMark's newline-to-space and
// single-space trimming rules.
func (r *renderer) codeSpan(n markdown.Node) string {
	innerStart, innerEnd, ok := innerBetween(n)
	if !ok {
		return "<code>" + escapeText(strings.Trim(r.src[n.Start:n.End], "`")) + "</code>"
	}
	code := r.src[innerStart:innerEnd]
	code = strings.ReplaceAll(code, "\n", " ")
	if len(code) >= 2 && code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "" {
		code = code[1 : len(code)-1]
	}
	return "<code>" + escapeText(code) + "</code>"
}

// renderLink renders an inline link or autolink. The label keeps its parsed
// inline markup; the destination is emitted only when safeURL accepts it.
func (r *renderer) renderLink(n markdown.Node) string {
	labelStart, labelEnd := n.Start, n.End
	delimited := false
	if len(n.Markers) >= 2 {
		open, close := n.Markers[0], n.Markers[1]
		if open.Start >= n.Start && close.End <= n.End && open.End <= close.Start {
			labelStart, labelEnd = open.End, close.Start
			delimited = true
		}
	}
	// A bare URL or email address is a link without delimiters: its source
	// bytes are the label and must not be re-entered as the same link node.
	var label string
	if delimited {
		label = r.renderInline(labelStart, labelEnd)
	} else {
		var lb strings.Builder
		writeText(&lb, r.src[labelStart:labelEnd])
		label = lb.String()
	}
	if label == "" && labelStart < labelEnd {
		label = escapeText(r.src[labelStart:labelEnd])
	}

	title := ""
	if len(n.Markers) >= 2 {
		close := n.Markers[1]
		if close.Start >= n.Start && close.End <= n.End {
			title = parseLinkTitle(r.src[close.Start:close.End])
		}
	}

	var b strings.Builder
	b.WriteString("<a")
	if href, ok := safeURL(n.Dest); ok {
		b.WriteString(" href=\"")
		b.WriteString(escapeAttr(href))
		b.WriteString("\"")
	}
	if title != "" {
		b.WriteString(" title=\"")
		b.WriteString(escapeAttr(title))
		b.WriteString("\"")
	}
	b.WriteString(">")
	b.WriteString(label)
	b.WriteString("</a>")
	return b.String()
}

// rawHTMLImage reports whether an Image node came from a raw HTML <img> tag
// rather than Markdown image syntax. HTML export renders it with the safe URL
// policy and computed inline style/alignment; PDF parses it through htmlcss
// inline HTML fragments.
func (r *renderer) rawHTMLImage(n markdown.Node) bool {
	if n.Kind != markdown.Image || n.Start < 0 || n.End > len(r.src) || n.End <= n.Start {
		return false
	}
	return strings.HasPrefix(strings.TrimSpace(r.src[n.Start:n.End]), "<")
}

// renderImage renders an image with its relative source preserved. The src
// attribute is omitted for an unsafe URL scheme; alt and title always remain.
func (r *renderer) renderImage(n markdown.Node) string {
	var b strings.Builder
	b.WriteString("<img")
	if src, ok := safeURL(n.Dest); ok && (src != "" || n.Dest == "") {
		b.WriteString(" src=\"")
		b.WriteString(escapeAttr(src))
		b.WriteString("\"")
	}
	b.WriteString(" alt=\"")
	b.WriteString(escapeAttr(n.Alt))
	b.WriteString("\"")
	if n.Title != "" {
		b.WriteString(" title=\"")
		b.WriteString(escapeAttr(n.Title))
		b.WriteString("\"")
	}
	b.WriteString(">")
	return b.String()
}

// parseLinkTitle extracts an optional title from the source of a link's
// closing marker, as in `](`dest "Title")` or `][id]` (empty).
func parseLinkTitle(raw string) string {
	if len(raw) < 2 || raw[0] != ']' {
		return ""
	}
	rest := raw[1:]
	if len(rest) < 2 || rest[0] != '(' || rest[len(rest)-1] != ')' {
		return ""
	}
	inner := strings.TrimSpace(rest[1 : len(rest)-1])
	if inner == "" {
		return ""
	}
	i := 0
	if inner[0] == '<' {
		j := strings.IndexByte(inner[1:], '>')
		if j < 0 {
			return ""
		}
		i = 1 + j + 1
	} else {
		depth := 0
		for i < len(inner) {
			c := inner[i]
			if c == '\\' && i+1 < len(inner) {
				i += 2
				continue
			}
			if c == '(' {
				depth++
			} else if c == ')' {
				if depth == 0 {
					break
				}
				depth--
			}
			if (c == ' ' || c == '\t' || c == '\n') && depth == 0 {
				break
			}
			i++
		}
	}
	tail := strings.TrimSpace(inner[i:])
	if len(tail) < 2 {
		return ""
	}
	var title string
	switch {
	case tail[0] == '"' && tail[len(tail)-1] == '"':
		title = tail[1 : len(tail)-1]
	case tail[0] == '\'' && tail[len(tail)-1] == '\'':
		title = tail[1 : len(tail)-1]
	case tail[0] == '(' && tail[len(tail)-1] == ')':
		title = tail[1 : len(tail)-1]
	default:
		return ""
	}
	return unescapeBackslash(title)
}

// unescapeBackslash resolves the simple backslash escapes CommonMark allows
// in a link title.
func unescapeBackslash(s string) string {
	if !strings.Contains(s, "\\") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]) {
			b.WriteByte(s[i+1])
			i += 2
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// safeURL reports whether raw is a safe destination. Relative URLs, fragments
// and query-only URLs are always allowed; absolute URLs need a safe scheme.
// Unsafe schemes are rejected after removing ASCII control/space characters
// and decoding entities, so obfuscated forms cannot slip through.
func safeURL(raw string) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", true
	}
	var norm strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c <= 0x20 || c == 0x7f {
			continue
		}
		norm.WriteByte(c)
	}
	probe := strings.ToLower(htmlUnescape(norm.String()))
	// Find a scheme before any path, query or fragment delimiter.
	schemeEnd := -1
	for i := 0; i < len(probe); i++ {
		c := probe[i]
		if c == ':' {
			schemeEnd = i
			break
		}
		if c == '/' || c == '?' || c == '#' {
			break
		}
	}
	if schemeEnd > 0 {
		switch probe[:schemeEnd] {
		case "http", "https", "mailto", "tel", "ftp":
			// allowed
		default:
			return "", false
		}
	}
	return s, true
}

// htmlUnescape decodes the small set of HTML character references that can
// appear in a URL destination. It is intentionally local and dependency-free.
func htmlUnescape(s string) string {
	if !strings.Contains(s, "&") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}
		if r, n := decodeEntityAt(s[i:]); n > 0 {
			b.WriteRune(r)
			i += n
			continue
		}
		b.WriteByte('&')
		i++
	}
	return b.String()
}

// decodeEntityAt decodes a numeric or a handful of named HTML entities at
// the start of s, returning the rune and bytes consumed.
func decodeEntityAt(s string) (rune, int) {
	if len(s) < 3 || s[0] != '&' {
		return 0, 0
	}
	semi := strings.IndexByte(s, ';')
	if semi < 2 || semi > 12 {
		return 0, 0
	}
	body := s[1:semi]
	if body[0] == '#' {
		base := 10
		digits := body[1:]
		if len(digits) > 0 && (digits[0] == 'x' || digits[0] == 'X') {
			base = 16
			digits = digits[1:]
		}
		if digits == "" {
			return 0, 0
		}
		var v rune
		for j := 0; j < len(digits); j++ {
			c := digits[j]
			var d int
			switch {
			case c >= '0' && c <= '9':
				d = int(c - '0')
			case base == 16 && c >= 'a' && c <= 'f':
				d = int(c-'a') + 10
			case base == 16 && c >= 'A' && c <= 'F':
				d = int(c-'A') + 10
			default:
				return 0, 0
			}
			v = v*rune(base) + rune(d)
			if v > utf8.MaxRune {
				v = utf8.RuneError
				break
			}
		}
		if v == 0 || !utf8.ValidRune(v) {
			v = utf8.RuneError
		}
		return v, semi + 1
	}
	switch body {
	case "amp":
		return '&', semi + 1
	case "lt":
		return '<', semi + 1
	case "gt":
		return '>', semi + 1
	case "quot":
		return '"', semi + 1
	case "apos":
		return '\'', semi + 1
	case "colon":
		return ':', semi + 1
	case "Tab", "tab", "NewLine", "newline":
		return ' ', semi + 1
	}
	return 0, 0
}

// writeText writes escaped source text, resolving Markdown backslash escapes
// for ASCII punctuation.
func writeText(b *strings.Builder, s string) {
	for i := 0; i < len(s); {
		c := s[i]
		if c == '\\' && i+1 < len(s) && isASCIIPunct(s[i+1]) {
			writeEscapedByte(b, s[i+1])
			i += 2
			continue
		}
		if c == '&' {
			b.WriteString("&amp;")
			i++
			continue
		}
		if c == '<' {
			b.WriteString("&lt;")
			i++
			continue
		}
		if c == '>' {
			b.WriteString("&gt;")
			i++
			continue
		}
		b.WriteByte(c)
		i++
	}
}

func writeEscapedByte(b *strings.Builder, c byte) {
	switch c {
	case '&':
		b.WriteString("&amp;")
	case '<':
		b.WriteString("&lt;")
	case '>':
		b.WriteString("&gt;")
	default:
		b.WriteByte(c)
	}
}

func isASCIIPunct(c byte) bool {
	return c >= '!' && c <= '/' || c >= ':' && c <= '@' || c >= '[' && c <= '`' || c >= '{' && c <= '~'
}

// rawTagInfo reads a simple raw HTML tag's lowercased name and whether it is
// a closing tag. It is only used to recognize the editor's paired <u>/<ins>
// spans; all other raw tags are escaped.
func rawTagInfo(tag string) (name string, closing bool, ok bool) {
	if len(tag) < 3 || tag[0] != '<' {
		return "", false, false
	}
	i := 1
	if tag[i] == '/' {
		closing = true
		i++
	}
	start := i
	for i < len(tag) {
		c := tag[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == ':' {
			i++
			continue
		}
		break
	}
	if i == start || i >= len(tag) {
		return "", false, false
	}
	name = strings.ToLower(tag[start:i])
	if closing {
		for j := i; j < len(tag); j++ {
			if tag[j] == '>' {
				return name, true, true
			}
		}
		return "", false, false
	}
	if i < len(tag) && tag[i] != '>' && tag[i] != '/' && tag[i] != ' ' && tag[i] != '\t' && tag[i] != '\n' && tag[i] != '\r' {
		return "", false, false
	}
	return name, false, true
}
