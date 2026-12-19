package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// mathBlock records a display math block. Its full source lines are the block
// range; Code is the parser's TeX lines with container prefixes stripped and
// the trailing generated newline removed. An open block (no closing delimiter)
// keeps every line and reports Open so the projection can leave it as source.
func (d *Doc) mathBlock(p *parser.Document, i int, b *parser.Block) {
	first := d.LineOf(b.Start)
	last := d.LineOf(max(b.Start, b.End-1))
	start := d.LineStart(first)
	end := min(d.LineEnd(last)+1, len(d.src))
	if b.Open {
		end = len(d.src)
	}
	code := strings.TrimRight(p.Lines(i), "\r\n")
	d.nodes = append(d.nodes, Node{
		Kind:       MathBlock,
		Start:      start,
		End:        end,
		Code:       code,
		Open:       b.Open,
		Line:       first,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	})
}

// mathInline records an inline math span, its delimiters included in
// Start..End and its TeX body in Code.
func (d *Doc) mathInline(in parser.Inline) Node {
	return Node{
		Kind:    Math,
		Start:   in.Start,
		End:     in.End,
		Code:    in.Text,
		Display: in.Display,
	}
}
