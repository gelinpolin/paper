package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Table is a GFM table: its source block, its rows of cell text, and whether
// it has a header row. The preview shows it as a grid in place of the source
// until a caret enters it.
type Table struct {
	Start, End  int
	First, Last int
	Header      bool
	Align       []parser.Align
	Rows        [][]string
}

// Tables returns the document's tables, in order.
func (d *Doc) Tables() []Table { return d.tables }

// table records a table's block and cells.
func (d *Doc) table(p *parser.Document, i int, b *parser.Block) {
	first, last := d.LineOf(b.Start), d.LineOf(max(b.Start, b.End-1))
	t := Table{Start: b.Start, End: b.End, First: first, Last: last,
		Header: true, Align: b.Align}
	for r := range p.Children(i) {
		row := p.Block(r)
		if row.Kind != parser.TableRow {
			continue
		}
		var cells []string
		for c := range p.Children(r) {
			cell := p.Block(c)
			cells = append(cells, strings.TrimSpace(d.src[cell.Start:cell.End]))
		}
		if row.Header {
			t.Header = true
		}
		t.Rows = append(t.Rows, cells)
	}
	start, end := d.LineStart(first), min(d.LineEnd(last)+1, len(d.src))
	d.nodes = append(d.nodes, Node{
		Kind:       TableBlock,
		Start:      start,
		End:        end,
		Markers:    []Range{{Start: start, End: end}},
		Line:       first,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	})
	d.tables = append(d.tables, t)
}
