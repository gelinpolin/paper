package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Align is how a table's column aligns its cells.
type Align uint8

const (
	AlignNone Align = iota
	AlignLeft
	AlignCenter
	AlignRight
)

// Cell is one table cell's content in the source: its trimmed byte range.
// The spaces and pipes around it stay in the source and are not part of the
// range, so replacing a cell only rewrites what the cell says.
type Cell struct {
	Start, End int
}

// Table is a GFM table: its source block, its rows of cell text, each cell's
// source range, and whether it has a header row. The preview shows it as an
// interactive grid in place of the source.
type Table struct {
	Start, End  int
	First, Last int
	Header      bool
	Align       []Align
	Rows        [][]string
	// Cells holds each row's cells in the same order as Rows. A row shorter
	// than the table's columns carries no range for the cells the parser
	// made up for it.
	Cells [][]Cell
	// RowLines holds the source line of each entry of Rows. The delimiter
	// row between the header and the first body row is not a row of Rows;
	// its line is First+1.
	RowLines []int
}

// Tables returns the document's tables, in order.
func (d *Doc) Tables() []Table { return d.tables }

// Columns returns the table's column count.
func (t Table) Columns() int { return len(t.Align) }

// Cell returns the range of the cell at row and col, with row 0 the header.
func (t Table) Cell(row, col int) (Cell, bool) {
	if row < 0 || row >= len(t.Cells) || col < 0 || col >= len(t.Cells[row]) {
		return Cell{}, false
	}
	c := t.Cells[row][col]
	if c.Start < 0 || c.End < c.Start {
		return Cell{}, false
	}
	return c, true
}

// table records a table's block and cells.
func (d *Doc) table(p *parser.Document, i int, b *parser.Block) {
	first, last := d.LineOf(b.Start), d.LineOf(max(b.Start, b.End-1))
	t := Table{Start: b.Start, End: b.End, First: first, Last: last, Header: true}
	for _, a := range b.Align {
		t.Align = append(t.Align, alignOf(a))
	}
	for r := range p.Children(i) {
		row := p.Block(r)
		if row.Kind != parser.TableRow {
			continue
		}
		var cells []string
		var ranges []Cell
		line := d.LineOf(row.Start)
		lineEnd := d.LineTextEnd(line)
		for c := range p.Children(r) {
			cell := p.Block(c)
			text := ""
			start, end := cell.Start, cell.End
			if end < start {
				end = start
			}
			if start >= lineEnd || start < 0 || end > len(d.src) {
				// The parser pads a short row with empty cells pointing past
				// the line: the row has no source for them.
				ranges = append(ranges, Cell{Start: -1, End: -1})
			} else {
				text = strings.TrimSpace(d.src[start:end])
				ranges = append(ranges, Cell{Start: start, End: end})
			}
			cells = append(cells, text)
		}
		if row.Header {
			t.Header = true
		}
		t.Rows = append(t.Rows, cells)
		t.Cells = append(t.Cells, ranges)
		t.RowLines = append(t.RowLines, line)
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

func alignOf(a parser.Align) Align {
	switch a {
	case parser.AlignLeft:
		return AlignLeft
	case parser.AlignCenter:
		return AlignCenter
	case parser.AlignRight:
		return AlignRight
	}
	return AlignNone
}
