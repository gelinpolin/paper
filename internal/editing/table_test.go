package editing_test

import (
	"sort"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

func apply(src string, edits []editor.Edit) string {
	es := append([]editor.Edit(nil), edits...)
	sort.SliceStable(es, func(i, j int) bool { return es[i].Start > es[j].Start })
	for _, e := range es {
		src = src[:e.Start] + e.Text + src[e.End:]
	}
	return src
}

func tableOf(t *testing.T, src string) (*markdown.Doc, markdown.Table) {
	t.Helper()
	d := markdown.Parse(src)
	ts := d.Tables()
	if len(ts) != 1 {
		t.Fatalf("src %q: %d tables", src, len(ts))
	}
	return d, ts[0]
}

const baseTable = "| a | b |\n| --- | :---: |\n| 1 | 2 |\n| 3 | 4 |\n\nafter\n"

func TestTableCellRanges(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	if tab.Columns() != 2 || len(tab.Rows) != 3 {
		t.Fatalf("table %+v", tab)
	}
	for _, tc := range []struct {
		row, col int
		want     string
	}{
		{0, 0, "a"}, {0, 1, "b"},
		{1, 0, "1"}, {1, 1, "2"},
		{2, 0, "3"}, {2, 1, "4"},
	} {
		got, ok := editing.CellText(d.Src(), tab, tc.row, tc.col)
		if !ok || got != tc.want {
			t.Errorf("cell %d,%d = %q (%v), want %q", tc.row, tc.col, got, ok, tc.want)
		}
	}
	if tab.Align[0] != markdown.AlignNone || tab.Align[1] != markdown.AlignCenter {
		t.Fatalf("aligns %v", tab.Align)
	}
}

func TestTableCellRangesCJKAndEscapedPipe(t *testing.T) {
	const src = "| 名称 | 说明 |\n| --- | --- |\n| 苹果 | a \\| b |\n"
	d, tab := tableOf(t, src)
	if got, _ := editing.CellText(d.Src(), tab, 1, 1); got != `a \| b` {
		t.Fatalf("escaped cell %q", got)
	}
	c, ok := tab.Cell(1, 0)
	if !ok || src[c.Start:c.End] != "苹果" {
		t.Fatalf("CJK cell %+v %q", c, src[c.Start:c.End])
	}
}

func TestSanitizeCellText(t *testing.T) {
	cases := map[string]string{
		"a | b":     `a \| b`,
		`a \| b`:    `a \| b`,
		"a\nb":      "a<br>b",
		"a\r\nb":    "a<br>b",
		`a \\| b`:   `a \\| b`,
		`a \\\| b`:  `a \\\| b`,
		"普通文字":      "普通文字",
		"**粗** `x`": "**粗** `x`",
	}
	for in, want := range cases {
		if got := editing.SanitizeCellText(in); got != want {
			t.Errorf("SanitizeCellText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestInsertTableRow(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, idx, ok := editing.InsertTableRow(d, tab, 0, true)
	if !ok || idx != 1 {
		t.Fatalf("index %d ok %v", idx, ok)
	}
	got := apply(d.Src(), edits)
	want := "| a | b |\n| --- | :---: |\n|  |  |\n| 1 | 2 |\n| 3 | 4 |\n\nafter\n"
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if ts := markdown.Parse(got).Tables(); len(ts) != 1 || len(ts[0].Rows) != 4 || ts[0].Rows[1][0] != "" {
		t.Fatalf("reparsed %+v", ts)
	}

	d, tab = tableOf(t, baseTable)
	edits, idx, ok = editing.InsertTableRow(d, tab, 2, true)
	if !ok || idx != 3 {
		t.Fatalf("last below index %d ok %v", idx, ok)
	}
	got = apply(d.Src(), edits)
	if want := "| a | b |\n| --- | :---: |\n| 1 | 2 |\n| 3 | 4 |\n|  |  |\n\nafter\n"; got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	d, tab = tableOf(t, baseTable)
	edits, idx, ok = editing.InsertTableRow(d, tab, 1, false)
	if !ok || idx != 1 {
		t.Fatalf("above first body index %d ok %v", idx, ok)
	}
	if got := apply(d.Src(), edits); got != want {
		t.Fatalf("above got:\n%s", got)
	}
	if _, _, ok := editing.InsertTableRow(d, tab, 0, false); ok {
		t.Fatal("inserted above the header")
	}
}

func TestInsertTableRowNoTrailingNewline(t *testing.T) {
	const src = "| a |\n| --- |\n| 1 |"
	d, tab := tableOf(t, src)
	edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
	if !ok || idx != 2 {
		t.Fatalf("idx %d ok %v", idx, ok)
	}
	if got, want := apply(src, edits), "| a |\n| --- |\n| 1 |\n|  |"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestDeleteTableRow(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, ok := editing.DeleteTableRow(d, tab, 1)
	if !ok {
		t.Fatal("delete refused")
	}
	got := apply(d.Src(), edits)
	want := "| a | b |\n| --- | :---: |\n| 3 | 4 |\n\nafter\n"
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
	if _, ok := editing.DeleteTableRow(d, tab, 0); ok {
		t.Fatal("deleted the header")
	}
	d, tab = tableOf(t, "| a |\n| --- |\n| 1 |\n")
	if _, ok := editing.DeleteTableRow(d, tab, 1); ok {
		t.Fatal("deleted the last body row")
	}
}

func TestInsertTableColumn(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, col, ok := editing.InsertTableColumn(d, tab, 0, true)
	if !ok || col != 1 {
		t.Fatalf("col %d ok %v", col, ok)
	}
	got := apply(d.Src(), edits)
	d2 := markdown.Parse(got)
	ts := d2.Tables()
	if len(ts) != 1 {
		t.Fatalf("broken table:\n%s", got)
	}
	nt := ts[0]
	if nt.Columns() != 3 || len(nt.Rows) != 3 || len(nt.Rows[0]) != 3 {
		t.Fatalf("reparsed %+v\n%s", nt, got)
	}
	for r := range nt.Rows {
		if nt.Rows[r][1] != "" {
			t.Errorf("new cell row %d = %q, want empty", r, nt.Rows[r][1])
		}
	}
	if nt.Rows[0][0] != "a" || nt.Rows[0][2] != "b" || nt.Rows[2][0] != "3" || nt.Rows[2][2] != "4" {
		t.Errorf("cells moved: %+v", nt.Rows)
	}
	if nt.Align[0] != markdown.AlignNone || nt.Align[1] != markdown.AlignNone || nt.Align[2] != markdown.AlignCenter {
		t.Errorf("aligns %v", nt.Align)
	}
	if want := "| a |  | b |\n| --- | --- | :---: |\n| 1 |  | 2 |\n| 3 |  | 4 |\n\nafter\n"; got != want {
		t.Fatalf("source got:\n%s\nwant:\n%s", got, want)
	}
}

func TestInsertTableColumnLeftAndCJK(t *testing.T) {
	const src = "| 名称 | 说明 |\n| --- | ---: |\n| 苹果 | a \\| b |\n"
	d, tab := tableOf(t, src)
	edits, col, ok := editing.InsertTableColumn(d, tab, 0, false)
	if !ok || col != 0 {
		t.Fatalf("col %d ok %v", col, ok)
	}
	got := apply(src, edits)
	ts := markdown.Parse(got).Tables()
	if len(ts) != 1 || ts[0].Columns() != 3 || ts[0].Rows[1][1] != "苹果" || ts[0].Rows[1][2] != `a \| b` {
		t.Fatalf("reparsed %+v\n%s", ts, got)
	}
	if ts[0].Align[2] != markdown.AlignRight {
		t.Fatalf("aligns %v", ts[0].Align)
	}
}

func TestDeleteTableColumn(t *testing.T) {
	for _, tc := range []struct {
		col  int
		want string
	}{
		{0, "| b |\n| :---: |\n| 2 |\n| 4 |\n\nafter\n"},
		{1, "| a |\n| --- |\n| 1 |\n| 3 |\n\nafter\n"},
	} {
		d, tab := tableOf(t, baseTable)
		edits, ok := editing.DeleteTableColumn(d, tab, tc.col)
		if !ok {
			t.Fatalf("col %d refused", tc.col)
		}
		got := apply(d.Src(), edits)
		if got != tc.want {
			t.Errorf("delete col %d:\ngot %q\nwant %q", tc.col, got, tc.want)
		}
		if ts := markdown.Parse(got).Tables(); len(ts) != 1 || ts[0].Columns() != 1 {
			t.Errorf("delete col %d reparse %+v", tc.col, ts)
		}
	}
	d, tab := tableOf(t, "| a |\n| --- |\n| 1 |\n")
	if _, ok := editing.DeleteTableColumn(d, tab, 0); ok {
		t.Fatal("deleted the last column")
	}
}

func TestSetTableColumnAlign(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, ok := editing.SetTableColumnAlign(d, tab, 0, markdown.AlignRight)
	if !ok {
		t.Fatal("align refused")
	}
	got := apply(d.Src(), edits)
	if ts := markdown.Parse(got).Tables(); len(ts) != 1 || ts[0].Align[0] != markdown.AlignRight || ts[0].Align[1] != markdown.AlignCenter {
		t.Fatalf("reparsed aligns %+v\n%s", ts, got)
	}
	if _, ok := editing.SetTableColumnAlign(d, tab, 1, markdown.AlignCenter); ok {
		t.Fatal("set same alignment changed something")
	}
}

func TestDeleteTable(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, ok := editing.DeleteTable(d, tab)
	if !ok {
		t.Fatal("delete refused")
	}
	if got, want := apply(d.Src(), edits), "after\n"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestInsertTableRowPipeLessTable(t *testing.T) {
	const src = "a | b\n--- | ---\n1 | 2\n\nend\n"
	d, tab := tableOf(t, src)
	edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
	if !ok || idx != 2 {
		t.Fatalf("idx %d ok %v", idx, ok)
	}
	got := apply(src, edits)
	if got != "a | b\n--- | ---\n1 | 2\n|  |  |\n\nend\n" {
		t.Fatalf("pipe-less insert row:\n%s", got)
	}
	ts := markdown.Parse(got).Tables()
	if len(ts) != 1 || len(ts[0].Rows) != 3 || ts[0].Columns() != 2 {
		t.Fatalf("reparsed pipe-less table %+v\n%s", ts, got)
	}
}
