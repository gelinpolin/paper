package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

const tabular = "| a | b |\n|---|---|\n| 1 | 2 |\n\nafter\n"

func TestTableNode(t *testing.T) {
	d := markdown.Parse(tabular)
	if got := d.Tables(); len(got) != 1 {
		t.Fatalf("tables %+v", got)
	} else if len(got[0].Rows) != 2 || got[0].Rows[0][0] != "a" || got[0].Rows[1][1] != "2" {
		t.Fatalf("rows %+v", got[0].Rows)
	}
	var node *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.TableBlock {
			node = &d.Nodes()[i]
		}
	}
	if node == nil || node.Start != 0 {
		t.Fatalf("table node %+v", node)
	}
}

// The whole table hides while the caret is elsewhere, and its grid shows in
// its place; the caret's line brings the source back.
func TestTableHidesAndReveals(t *testing.T) {
	d := markdown.Parse(tabular)
	out := projection.Build(d, []projection.Selection{{Anchor: 40, Head: 40}}, projection.RevealSpan)
	if len(out.Replacements) != 1 || len(out.Tables) != 1 {
		t.Fatalf("hidden %+v tables %+v", out.Replacements, out.Tables)
	}
	if out.Replacements[0].End != 30 {
		t.Fatalf("the table's lines are not all hidden: %+v", out.Replacements[0])
	}
	in := projection.Build(d, []projection.Selection{{Anchor: 2, Head: 2}}, projection.RevealSpan)
	if len(in.Tables) != 0 {
		t.Fatalf("caret in the table left a grid: %+v", in.Tables)
	}
}

func TestTableCellsAndLocalAlign(t *testing.T) {
	const src = "| **名称** | a \\| b |\n| :--- | ---: |\n| 苹果 | x |\n\n后\n"
	d := markdown.Parse(src)
	tables := d.Tables()
	if len(tables) != 1 {
		t.Fatalf("tables %+v", tables)
	}
	tab := tables[0]
	if tab.Align[0] != markdown.AlignLeft || tab.Align[1] != markdown.AlignRight {
		t.Fatalf("aligns %+v", tab.Align)
	}
	if len(tab.Cells) != 2 || len(tab.Cells[0]) != 2 || len(tab.RowLines) != 2 {
		t.Fatalf("cells %+v lines %+v", tab.Cells, tab.RowLines)
	}
	if got := src[tab.Cells[0][0].Start:tab.Cells[0][0].End]; got != "**名称**" {
		t.Fatalf("header cell %q", got)
	}
	if got := src[tab.Cells[0][1].Start:tab.Cells[0][1].End]; got != `a \| b` {
		t.Fatalf("escaped pipe cell %q", got)
	}
	if got := src[tab.Cells[1][0].Start:tab.Cells[1][0].End]; got != "苹果" {
		t.Fatalf("CJK cell %q", got)
	}
	if _, ok := tab.Cell(9, 9); ok {
		t.Fatal("out-of-range cell found")
	}
}

func TestTableBoundaryKeepsGrid(t *testing.T) {
	d := markdown.Parse(tabular)
	for _, off := range []int{0, 30} {
		out := projection.Build(d, []projection.Selection{{Anchor: off, Head: off}}, projection.RevealSpan)
		if len(out.Tables) != 1 {
			t.Fatalf("caret at table boundary %d dropped the grid: %+v", off, out.Tables)
		}
	}
	if in := projection.Build(d, []projection.Selection{{Anchor: 2, Head: 2}}, projection.RevealSpan); len(in.Tables) != 0 {
		t.Fatalf("caret inside the table kept the grid: %+v", in.Tables)
	}
}
