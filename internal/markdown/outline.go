package markdown

import "strings"

// OutlineEntry is one heading as the outline lists it: the line it starts on,
// its level, and its label with the Markdown syntax taken off. Everything here
// is derived from the same parse as Nodes; nothing reads or writes the source
// beyond the bytes the parse already found.
type OutlineEntry struct {
	Line  int // the heading's first line, from 0
	Level int // 1 to 6
	Text  string
}

// Outline returns the document's headings in source order: ATX and setext,
// headings inside a container included. Its labels are plain text, not
// Markdown: the hashes, a closing run, a setext underline and the simple
// inline markers around emphasis, code, links and images are taken off.
func (d *Doc) Outline() []OutlineEntry {
	var out []OutlineEntry
	for _, n := range d.nodes {
		if n.Kind != Heading {
			continue
		}
		out = append(out, OutlineEntry{
			Line:  n.Line,
			Level: n.Level,
			Text:  d.headingText(n),
		})
	}
	return out
}

// headingText is the heading's label without its block syntax. For an ATX
// heading the opening #s and any closing run are outside the content; for a
// setext heading the underline is its one marker, and the content may run over
// more than one line.
func (d *Doc) headingText(n Node) string {
	start, end := n.Start, n.End
	if n.Setext {
		if len(n.Markers) > 0 {
			end = n.Markers[len(n.Markers)-1].Start
		} else {
			// No underline marker (not expected): stop at the first line so
			// the label never grows the underline's "=" or "-" run.
			end = d.LineTextEnd(n.Line)
		}
	} else {
		if len(n.Markers) > 0 && n.Markers[0].Start == n.Start {
			start = n.Markers[0].End
		}
		if len(n.Markers) > 1 && n.Markers[1].Start >= start {
			end = n.Markers[1].Start
		}
	}
	start = max(0, min(start, len(d.src)))
	end = max(start, min(end, len(d.src)))
	return plainLabel(d.src[start:end])
}

// plainLabel turns a heading's source into the one line an outline row shows:
// it drops the simple inline markers the preview draws as faces instead of
// text, keeps a link's or image's label, and folds the whitespace such a span
// may hold to single spaces. It is deliberately not a parser: it never decides
// what is or is not a construct, so a heading that is not one never reaches it.
func plainLabel(s string) string {
	// A marker byte that occurs once is literal text (snake_case, a lone *);
	// a pair is syntax, so every occurrence goes. Escaped bytes are not
	// counted, as they show as themselves.
	var count [256]int
	for i := 0; i < len(s); i++ {
		switch c := s[i]; c {
		case '\\':
			i++
		case '*', '_', '~', '`':
			count[c]++
		}
	}
	var drop [256]bool
	for c, n := range count {
		drop[c] = n >= 2
	}

	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s):
			// An escape shows the byte it protects.
			b.WriteByte(s[i+1])
			i += 2
		case c == '!' && i+1 < len(s) && s[i+1] == '[':
			// An image shows its alt text; a '![' with no destination is
			// ordinary text.
			if label, after, ok := linkTail(s, i+1); ok {
				b.WriteString(plainLabel(s[i+2 : label]))
				i = after
				continue
			}
			b.WriteByte(c)
			i++
		case c == '[':
			// A link's label is content, its destination is source-only
			// syntax. A bare '[x]' is ordinary text and stays.
			if label, after, ok := linkTail(s, i); ok {
				b.WriteString(plainLabel(s[i+1 : label]))
				i = after
				continue
			}
			b.WriteByte(c)
			i++
		case c == '<':
			// An inline HTML tag draws no text of its own; what it wraps does.
			if j := strings.IndexByte(s[i:], '>'); j >= 0 {
				i += j + 1
				continue
			}
			b.WriteByte(c)
			i++
		case drop[c]:
			i++
		default:
			b.WriteByte(c)
			i++
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// linkTail returns the index of the ']' closing the label whose '[' is at i,
// and the index after the link's destination, when one follows the label:
// "(destination)" or "[reference]". ok is false for a bare '[x]', whose
// brackets are ordinary text.
func linkTail(s string, i int) (label, after int, ok bool) {
	label = matchEnd(s, i, '[', ']')
	if label < 0 {
		return 0, 0, false
	}
	next := label + 1
	if next >= len(s) || (s[next] != '(' && s[next] != '[') {
		return 0, 0, false
	}
	open, close := byte('('), byte(')')
	if s[next] == '[' {
		open, close = '[', ']'
	}
	end := matchEnd(s, next, open, close)
	if end < 0 {
		return 0, 0, false
	}
	return label, end + 1, true
}

// matchEnd returns the index of the byte closing the one at i, counting
// nested opens of the same pair, or -1 when s ends first. A backslash protects
// the byte after it.
func matchEnd(s string, i int, open, close byte) int {
	if i >= len(s) || s[i] != open {
		return -1
	}
	depth := 0
	for j := i; j < len(s); j++ {
		switch s[j] {
		case '\\':
			j++
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return j
			}
		}
	}
	return -1
}
