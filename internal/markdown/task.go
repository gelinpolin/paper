package markdown

import "github.com/egoist/mygo/ui/markdown/parser"

// task records a task list item's marker, from the item's bullet through the
// check box and the space after it: "- [ ] ", "- [x] " or "- [X] ". The
// projection draws a box in its place; the source bytes stay as written.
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
	if content <= b.Start {
		return
	}
	d.nodes = append(d.nodes, Node{
		Kind:       Task,
		Start:      b.Start,
		End:        b.End,
		Checked:    b.Task == parser.Checked,
		Markers:    []Range{{Start: b.Start, End: content}},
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
