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
	return Node{
		Kind:       HardBreak,
		Start:      min(in.Start, marker.Start),
		End:        in.End,
		Markers:    []Range{marker},
		Line:       d.LineOf(in.Start),
		BlockStart: b.Start,
		BlockEnd:   b.End,
	}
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
