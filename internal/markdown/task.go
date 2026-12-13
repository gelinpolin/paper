package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// task records a task list item's check box marker: from the item's bullet
// through the check box and the space after it for an unordered item, or just
// the box and its space for an ordered one, whose number stays as written.
// The projection draws a box in its place; the source bytes stay as written.
func (d *Doc) task(p *parser.Document, i int, b *parser.Block) {
	if b.Task == parser.NoTask || b.Start >= len(d.src) {
		return
	}
	line := d.LineOf(b.Start)
	lineEnd := d.LineEnd(line)
	content := b.End
	for c := range p.Children(i) {
		if cb := p.Block(c); cb.Start > b.Start {
			content = cb.Start
		}
		break
	}
	if content <= b.Start || content > lineEnd {
		content = lineEnd
	}
	// The box starts at the "[" of the parser's task marker, whether or not
	// the bullet before it is part of what hides.
	rel := strings.IndexByte(d.src[b.Start:content], '[')
	if rel < 0 {
		return
	}
	box := b.Start + rel
	if content <= box+3 {
		return
	}
	// An unordered item's marker includes its bullet; an ordered item keeps
	// its number, which already renders as written, so only the box hides.
	start := b.Start
	if b.Ordered {
		start = box
	}
	if content <= start {
		return
	}
	d.nodes = append(d.nodes, Node{
		Kind:       Task,
		Start:      start,
		End:        b.End,
		Checked:    b.Task == parser.Checked,
		Markers:    []Range{{Start: start, End: content}},
		BoxStart:   box,
		BoxEnd:     content,
		Line:       line,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	})
}

// taskMarker reports whether the bytes at at are a task's check box, "[ ]",
// "[x]" or "[X]", followed by a space, a tab or the end of the line. It tells
// an incomplete task, which the parser does not call a task, from an ordinary
// item whose text happens to start with a bracket.
func taskMarker(src string, at, lineEnd int) bool {
	for lineEnd > at && src[lineEnd-1] == '\r' {
		lineEnd--
	}
	if at+2 >= lineEnd || src[at] != '[' || src[at+2] != ']' {
		return false
	}
	switch src[at+1] {
	case ' ', 'x', 'X':
	default:
		return false
	}
	return at+3 == lineEnd || src[at+3] == ' ' || src[at+3] == '\t'
}
