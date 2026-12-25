package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// quoteBlock is one quote of the parse while its line prefixes are scanned.
// node is its index in Doc.nodes, which is filled after every block is known.
type quoteBlock struct {
	node       int
	start, end int
	depth      int // quote ancestors holding it
}

// quote records a block quote. Its markers are the ">" prefixes of the lines
// it covers, one per line and nesting level, including the optional space
// after each ">"; they are filled by quoteMarkers once the whole parse is
// known, so a line another construct hides whole gets no prefix.
func (d *Doc) quote(p *parser.Document, i int, b *parser.Block) {
	depth := 0
	for parent := b.Parent; parent >= 0; parent = p.Block(parent).Parent {
		if p.Block(parent).Kind == parser.Quote {
			depth++
		}
	}
	index := len(d.nodes)
	n := Node{
		Kind:       Quote,
		Start:      b.Start,
		End:        b.End,
		Line:       d.LineOf(b.Start),
		BlockStart: b.Start,
		BlockEnd:   b.End,
	}
	if b.Alert != parser.NoAlert {
		n.Alert = alertKind(b.Alert)
		d.alertMarker(&n, b)
	}
	d.nodes = append(d.nodes, n)
	d.quotes = append(d.quotes, quoteBlock{node: index, start: b.Start, end: b.End, depth: depth})
}

// alertKind names a parser alert kind in lowercase, the spelling the
// projection and export use for classes and theme choices.
func alertKind(a parser.Alert) string {
	switch a {
	case parser.AlertNote:
		return "note"
	case parser.AlertTip:
		return "tip"
	case parser.AlertImportant:
		return "important"
	case parser.AlertWarning:
		return "warning"
	case parser.AlertCaution:
		return "caution"
	}
	return ""
}

// AlertTitle returns the GitHub title for an alert kind, as its callout shows
// it: Note, Tip, Important, Warning or Caution.
func AlertTitle(kind string) string {
	switch kind {
	case "note":
		return "Note"
	case "tip":
		return "Tip"
	case "important":
		return "Important"
	case "warning":
		return "Warning"
	case "caution":
		return "Caution"
	}
	return ""
}

// alertMarker locates the line holding an alert's "[!KIND]" marker. The marker
// can follow blank quote lines, so the whole quote range is scanned for the
// first line whose content, after its quote prefixes, is the marker alone.
func (d *Doc) alertMarker(n *Node, b *parser.Block) {
	if b.Start < 0 || b.End > len(d.src) || b.Start >= b.End {
		return
	}
	first := d.LineOf(b.Start)
	last := d.LineOf(max(b.Start, b.End-1))
	want := b.Alert.String()
	for line := first; line <= last && line < len(d.lines); line++ {
		lineStart, textEnd := d.LineStart(line), d.LineTextEnd(line)
		if lineStart < 0 || textEnd > len(d.src) || lineStart > textEnd {
			continue
		}
		text := d.src[lineStart:textEnd]
		at := 0
		if prefixes := quotePrefixes(text); len(prefixes) > 0 {
			at = prefixes[len(prefixes)-1].End
		}
		for at < len(text) && (text[at] == ' ' || text[at] == '\t') {
			at++
		}
		if at >= len(text) || text[at] != '[' {
			continue
		}
		end := at
		for end < len(text) && text[end] != ']' {
			end++
		}
		if end >= len(text) {
			continue
		}
		token := text[at : end+1]
		if !strings.EqualFold(token, "[!"+want+"]") {
			continue
		}
		n.AlertLine = line
		n.AlertTextStart, n.AlertTextEnd = lineStart+at, lineStart+end+1
		n.AlertStart = lineStart
		n.AlertEnd = min(d.LineEnd(line)+1, len(d.src))
		return
	}
}

// quoteMarkers fills each quote's markers. A line another node hides whole,
// as a fence line, a table or a thematic break, gets none: its prefix is
// already inside the hidden range.
func (d *Doc) quoteMarkers() {
	if len(d.quotes) == 0 {
		return
	}
	hidden := d.hiddenLines()
	for _, q := range d.quotes {
		first := d.LineOf(q.start)
		last := d.LineOf(max(q.start, q.end-1))
		prefix := q.start - d.LineStart(first)
		for line := first; line <= last && line < len(hidden); line++ {
			if hidden[line] {
				continue
			}
			start, end := d.LineStart(line), d.LineEnd(line)
			prefixes := quotePrefixes(d.src[start:end])
			var marker Range
			found := false
			if q.depth < len(prefixes) {
				marker, found = prefixes[q.depth], true
			}
			// A quote inside a list item starts after the item's marker,
			// which quotePrefixes does not read; the first line's offset is
			// the same on the item's continuation lines.
			if !found && prefix > 0 && start+prefix < end && d.src[start+prefix] == '>' {
				marker, found = markerAt(d.src[start:end], prefix), true
			}
			if !found {
				continue
			}
			if line == first {
				// Settle the first marker on the quote's own start, should
				// the nesting have moved it within the prefix.
				for _, p := range prefixes {
					if start+p.Start == q.start {
						marker = p
						break
					}
				}
			}
			at := d.nodes[q.node]
			markerRange := Range{Start: start + marker.Start, End: start + marker.End}
			at.Markers = append(at.Markers, markerRange)
			// An empty quote's block ends before its own prefix, as the
			// parser reports ">" with Start == End. The node still spans its
			// marker, so a caret at the end of ">" counts as inside the quote
			// and reveals it, and every marker stays within its node.
			if markerRange.End > at.End {
				at.End = markerRange.End
			}
			d.nodes[q.node] = at
		}
	}
	// Extend a quote's range through its nested descendants' markers. An
	// empty outer quote's parser range ends at its own ">" and can stop
	// before an empty inner quote; a caret on that inner quote must reveal
	// the outer prefixes too. Quotes are in source order and descendants
	// start after their parent, so walking backward extends inner ranges
	// before their parents read them.
	type span struct {
		node, start, end int
	}
	var spans []span
	for i, n := range d.nodes {
		if n.Kind == Quote {
			spans = append(spans, span{i, n.Start, n.End})
		}
	}
	for i := len(spans) - 1; i >= 0; i-- {
		end := spans[i].end
		for j := i + 1; j < len(spans) && spans[j].start <= end; j++ {
			if spans[j].end > end {
				end = spans[j].end
			}
		}
		if end > spans[i].end {
			n := d.nodes[spans[i].node]
			n.End = end
			d.nodes[spans[i].node] = n
		}
	}
}

// hiddenLines reports the lines whose bytes a node's marker covers whole,
// their newline included.
func (d *Doc) hiddenLines() []bool {
	hidden := make([]bool, len(d.lines))
	for _, n := range d.nodes {
		if n.Kind == Quote {
			continue
		}
		for _, m := range n.Markers {
			first := d.LineOf(m.Start)
			last := d.LineOf(max(m.Start, m.End-1))
			for line := first; line <= last && line < len(hidden); line++ {
				start := d.LineStart(line)
				end := min(d.LineEnd(line)+1, len(d.src))
				if m.Start <= start && m.End >= end {
					hidden[line] = true
				}
			}
		}
	}
	return hidden
}

// quotePrefixes reads a line's block quote prefixes from its start: up to
// three spaces, then ">", then one optional space or tab, repeated for each
// level. Content that is not another prefix ends the run, so a nested list or
// an indented code block cannot be mistaken for a deeper quote.
func quotePrefixes(line string) []Range {
	var out []Range
	at := 0
	for {
		i := at
		for spaces := 0; spaces < 3 && i < len(line) && (line[i] == ' ' || line[i] == '\t'); spaces++ {
			i++
		}
		if i >= len(line) || line[i] != '>' {
			return out
		}
		end := i + 1
		if end < len(line) && (line[end] == ' ' || line[end] == '\t') {
			end++
		}
		out = append(out, Range{Start: i, End: end})
		at = end
	}
}

// markerAt reads one quote marker at offset at of a line, optional space
// included.
func markerAt(line string, at int) Range {
	end := at + 1
	if end < len(line) && (line[end] == ' ' || line[end] == '\t') {
		end++
	}
	return Range{Start: at, End: end}
}
