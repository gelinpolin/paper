package markdown

import "github.com/egoist/mygo/ui/markdown/parser"

// hardBreak records a hard line break. The parser reports the break at the
// newline for the two-space form, where it has already trimmed the spaces from
// the text before it, and at the backslash for the backslash form. The marker
// is the syntax that makes the break, never the newline: hiding the newline
// would remove the line the source itself writes.
func (d *Doc) hardBreak(in parser.Inline, b *parser.Block) Node {
	marker, ok := d.hardBreakMarker(in)
	if !ok {
		return Node{}
	}
	line := d.LineOf(in.Start)
	// The parser can end the break after the next line's container prefix, as
	// it does inside a quote. The break's own range ends after its line ending;
	// the next line's marker belongs to the quote or list, not to this node.
	end := d.hardBreakEnd(marker.End)
	return Node{
		Kind:       HardBreak,
		Start:      min(in.Start, marker.Start),
		End:        end,
		Markers:    []Range{marker},
		Line:       line,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	}
}

// hardBreakEnd is the byte after the line ending that follows a break marker.
// It consumes a CR, LF or CRLF ending itself, so the next line's container
// prefix is never part of the break.
func (d *Doc) hardBreakEnd(at int) int {
	at = max(0, min(at, len(d.src)))
	if at < len(d.src) && d.src[at] == '\r' {
		at++
	}
	if at < len(d.src) && d.src[at] == '\n' {
		at++
	}
	return at
}

// hardBreakMarker returns the bytes to hide for a hard break: the backslash of
// the backslash form, or the run of at least two spaces of the trailing-space
// form. CR and CRLF line endings need no special case: the run is read back
// from the break's start to the line's first byte.
func (d *Doc) hardBreakMarker(in parser.Inline) (Range, bool) {
	start := max(0, min(in.Start, len(d.src)))
	if start < len(d.src) && d.src[start] == '\\' {
		return Range{Start: start, End: min(start+1, len(d.src))}, true
	}
	lineStart := d.LineStart(d.LineOf(start))
	spaces := start
	for spaces > lineStart && d.src[spaces-1] == ' ' {
		spaces--
	}
	if start-spaces >= 2 {
		return Range{Start: spaces, End: start}, true
	}
	return Range{}, false
}
