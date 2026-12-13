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
