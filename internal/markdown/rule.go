package markdown

import "github.com/egoist/mygo/ui/markdown/parser"

// thematicBreak records a thematic break's line. The whole line hides, its
// newline included, so the projection can draw a rule in its place and the
// editor can bring the source back when the caret enters it.
func (d *Doc) thematicBreak(b *parser.Block) {
	line := d.LineOf(b.Start)
	start, end := d.LineStart(line), d.LineEnd(line)
	d.nodes = append(d.nodes, Node{
		Kind:       ThematicBreak,
		Start:      start,
		End:        end,
		Markers:    []Range{{Start: start, End: min(end+1, len(d.src))}},
		Line:       line,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	})
}
