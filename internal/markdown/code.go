package markdown

import "github.com/egoist/mygo/ui/markdown/parser"

// codeBlock records a fenced code block: the two fence lines are what the
// preview hides, and the bytes between them are the code.
func (d *Doc) codeBlock(p *parser.Document, i int, b *parser.Block) {
	if !b.Fenced {
		return
	}
	first := d.LineOf(b.Start)
	last := d.LineOf(max(b.Start, b.End-1))
	openEnd := min(d.LineEnd(first)+1, len(d.src))
	markers := []Range{{Start: d.LineStart(first), End: openEnd}}
	innerStart, innerEnd := openEnd, b.End
	if last > first {
		closeStart := d.LineStart(last)
		closeEnd := min(d.LineEnd(last)+1, len(d.src))
		markers = append(markers, Range{Start: closeStart, End: closeEnd})
		innerEnd = closeStart
	}
	if innerEnd < innerStart {
		innerEnd = innerStart
	}
	d.nodes = append(d.nodes, Node{
		Kind:       CodeBlock,
		Start:      b.Start,
		End:        b.End,
		InnerStart: innerStart,
		InnerEnd:   innerEnd,
		Lang:       b.Language(),
		Markers:    markers,
		Line:       first,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	})
}
