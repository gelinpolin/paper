package editing_test

import (
	"sort"
	"strings"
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

func parseTableSource(t *testing.T, src string, rows, cols int) markdown.Table {
	t.Helper()
	ts := markdown.Parse(src).Tables()
	if len(ts) != 1 {
		t.Fatalf("src %q: %d tables, want 1", src, len(ts))
	}
	if len(ts[0].Rows) != rows || ts[0].Columns() != cols {
		t.Fatalf("src %q: rows=%d cols=%d, want rows=%d cols=%d", src, len(ts[0].Rows), ts[0].Columns(), rows, cols)
	}
	return ts[0]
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
		"x\\":       "x\\ ",
		"x\\\\":     "x\\\\ ",
		"中文\\":      "中文\\ ",
		"x\\|":      "x\\|",
		"x\\\\|":    "x\\\\|",
	}
	for in, want := range cases {
		if got := editing.SanitizeCellText(in); got != want {
			t.Errorf("SanitizeCellText(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPasteTableCellsPreservesUntouchedCellsAndSanitizes(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"**X**"}, {"行1\n行2"}})
	if !ok || len(edits) == 0 {
		t.Fatalf("paste refused: %v", ok)
	}
	got := apply(d.Src(), edits)
	want := "| a | b |\n| --- | :---: |\n| **X** | 2 |\n| 行1<br>行2 | 4 |\n\nafter\n"
	if got != want {
		t.Fatalf("paste source:\ngot  %q\nwant %q", got, want)
	}
	ts := markdown.Parse(got).Tables()
	if len(ts) != 1 || len(ts[0].Rows) != 3 || ts[0].Columns() != 2 || ts[0].Align[1] != markdown.AlignCenter {
		t.Fatalf("pasted table changed shape/alignment: %+v", ts)
	}
	d, tab = tableOf(t, baseTable)
	edits, ok = editing.PasteTableCells(d, tab, 1, 1, [][]string{{"a|b"}})
	if !ok {
		t.Fatal("pipe paste refused")
	}
	got = apply(d.Src(), edits)
	if want := "| a | b |\n| --- | :---: |\n| 1 | a\\|b |\n| 3 | 4 |\n\nafter\n"; got != want {
		t.Fatalf("pipe escape source:\ngot  %q\nwant %q", got, want)
	}
	pt := parseTableSource(t, got, 3, 2)
	if pt.Rows[1][1] != `a\|b` || pt.Align[1] != markdown.AlignCenter {
		t.Fatalf("pipe escape table parsed %+v", pt)
	}
}

func TestPasteTableCellsEmptyCell(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n|  |  |\n"
	d, tab := tableOf(t, src)
	edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X"}})
	if !ok {
		t.Fatal("paste into empty cell refused")
	}
	got := apply(d.Src(), edits)
	want := "| a | b |\n| --- | --- |\n| X |  |\n"
	if got != want {
		t.Fatalf("empty-cell paste:\ngot  %q\nwant %q", got, want)
	}
	pt := parseTableSource(t, got, 2, 2)
	if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "" {
		t.Fatalf("empty-cell paste parsed %+v", pt)
	}
}

func TestPasteTableCellsExtendsQuotedTable(t *testing.T) {
	const src = "> | a | b |\n> | --- | --- |\n> | 1 | 2 |\n\nafter\n"
	d, tab := tableOf(t, src)
	edits, ok := editing.PasteTableCells(d, tab, 1, 1, [][]string{{"X", "Y"}, {"Z", "W"}})
	if !ok {
		t.Fatal("quoted paste refused")
	}
	got := apply(d.Src(), edits)
	want := "> | a | b |  |\n> | --- | --- | --- |\n> | 1 | X | Y |\n> |  | Z | W |\n\nafter\n"
	if got != want {
		t.Fatalf("quoted extension:\ngot  %q\nwant %q", got, want)
	}
	ts := markdown.Parse(got).Tables()
	if len(ts) != 1 || len(ts[0].Rows) != 3 || ts[0].Columns() != 3 || ts[0].Rows[2][1] != "Z" || ts[0].Rows[2][2] != "W" {
		t.Fatalf("quoted extended table: %+v", ts)
	}
}

func TestPasteTableCellsRefusesInvalidTargets(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	for _, tc := range []struct {
		row, col int
		grid     [][]string
	}{
		{-1, 0, [][]string{{"x"}}},
		{0, -1, [][]string{{"x"}}},
		{9, 0, [][]string{{"x"}}},
		{0, 9, [][]string{{"x"}}},
		{0, 0, nil},
		{0, 0, [][]string{{}}},
	} {
		if _, ok := editing.PasteTableCells(d, tab, tc.row, tc.col, tc.grid); ok {
			t.Errorf("PasteTableCells(%d,%d,%v) accepted", tc.row, tc.col, tc.grid)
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
	got := apply(src, edits)
	if want := "| a |\n| --- |\n| 1 |\n|  |"; got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	pt := parseTableSource(t, got, 3, 1)
	if pt.Rows[1][0] != "1" || pt.Rows[2][0] != "" {
		t.Fatalf("inserted EOF row parsed %+v", pt)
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
	pt := parseTableSource(t, got, 2, 2)
	if pt.Rows[1][0] != "3" || pt.Rows[1][1] != "4" {
		t.Fatalf("deleted row parsed %+v", pt)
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
	if ts := markdown.Parse(apply(d.Src(), edits)).Tables(); len(ts) != 0 {
		t.Fatalf("deleted table still parses: %+v", ts)
	}
}

func TestDeleteTableRowEOFNoTrailingNewline(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
		kind string
	}{
		{
			name: "CRLF",
			src:  "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n| 3 | 4 |",
			want: "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |",
			kind: "crlf",
		},
		{
			name: "CR-only",
			src:  "| a | b |\r| --- | --- |\r| 1 | 2 |\r| 3 | 4 |",
			want: "| a | b |\r| --- | --- |\r| 1 | 2 |",
			kind: "cr",
		},
		{
			name: "LF",
			src:  "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 3 | 4 |",
			want: "| a | b |\n| --- | --- |\n| 1 | 2 |",
			kind: "lf",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.DeleteTableRow(d, tab, 2)
			if !ok {
				t.Fatal("delete row refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("EOF delete row:\ngot  %q\nwant %q", got, tc.want)
			}
			if strings.HasSuffix(got, "\r") || strings.HasSuffix(got, "\n") {
				t.Fatalf("result kept a trailing line ending: %q", got)
			}
			switch tc.kind {
			case "crlf":
				if bare := strings.ReplaceAll(got, "\r\n", ""); strings.ContainsAny(bare, "\r\n") {
					t.Fatalf("CRLF result has a stray line-ending byte: %q", got)
				}
			case "cr":
				if strings.Contains(got, "\n") || strings.Contains(got, "\r\r") {
					t.Fatalf("CR result has a stray line ending: %q", got)
				}
			case "lf":
				if strings.Contains(got, "\r") {
					t.Fatalf("LF result has CR: %q", got)
				}
			}
			pt := parseTableSource(t, got, 2, 2)
			if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" ||
				pt.Rows[1][0] != "1" || pt.Rows[1][1] != "2" {
				t.Fatalf("remaining table parsed %+v", pt.Rows)
			}
		})
	}
}

func TestDeleteTableEOFNoTrailingNewline(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
		kind string
	}{
		{
			name: "CRLF with preceding content",
			src:  "intro\r\n| a | b |\r\n| --- | --- |\r\n| 1 | 2 |",
			want: "intro",
			kind: "crlf",
		},
		{
			name: "CR-only with preceding content",
			src:  "intro\r| a | b |\r| --- | --- |\r| 1 | 2 |",
			want: "intro",
			kind: "cr",
		},
		{
			name: "CRLF preceded by blank line",
			src:  "intro\r\n\r\n| a | b |\r\n| --- | --- |\r\n| 1 | 2 |",
			want: "intro\r\n",
			kind: "crlf",
		},
		{
			name: "CR-only preceded by blank line",
			src:  "intro\r\r| a | b |\r| --- | --- |\r| 1 | 2 |",
			want: "intro\r",
			kind: "cr",
		},
		{
			name: "CRLF table at document start",
			src:  "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |",
			want: "",
			kind: "crlf",
		},
		{
			name: "CR-only table at document start",
			src:  "| a | b |\r| --- | --- |\r| 1 | 2 |",
			want: "",
			kind: "cr",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.DeleteTable(d, tab)
			if !ok {
				t.Fatal("delete table refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("EOF delete table:\ngot  %q\nwant %q", got, tc.want)
			}
			if ts := markdown.Parse(got).Tables(); len(ts) != 0 {
				t.Fatalf("deleted EOF table still parses: %+v", ts)
			}
			switch tc.kind {
			case "crlf":
				if bare := strings.ReplaceAll(got, "\r\n", ""); strings.ContainsAny(bare, "\r\n") {
					t.Fatalf("CRLF result has a stray line-ending byte: %q", got)
				}
			case "cr":
				if strings.Contains(got, "\n") || strings.Contains(got, "\r\r") {
					t.Fatalf("CR result has a stray line ending: %q", got)
				}
			}
			if strings.HasPrefix(tc.src, "intro") && !strings.HasPrefix(got, "intro") {
				t.Fatalf("preceding content was damaged: %q", got)
			}
		})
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

func TestPasteTableCellsShortRows(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		row, col int
		grid     [][]string
		want     string
		rows     int
		cols     int
		gotRow   int
		gotCells []string
	}{
		{
			name: "materialize displayed missing column",
			src:  "| a | b |\n| --- | --- |\n| 1 |\n",
			row:  1, col: 1, grid: [][]string{{"X"}},
			want: "| a | b |\n| --- | --- |\n| 1 | X |\n",
			rows: 2, cols: 2, gotRow: 1, gotCells: []string{"1", "X"},
		},
		{
			name: "paste into existing column keeps short row short",
			src:  "| a | b |\n| --- | --- |\n| 1 |\n",
			row:  1, col: 0, grid: [][]string{{"X"}},
			want: "| a | b |\n| --- | --- |\n| X |\n",
			rows: 2, cols: 2, gotRow: 1, gotCells: []string{"X", ""},
		},
		{
			name: "materialize intermediate missing cells",
			src:  "| a | b | c |\n| --- | --- | --- |\n| 1 |\n",
			row:  1, col: 2, grid: [][]string{{"X"}},
			want: "| a | b | c |\n| --- | --- | --- |\n| 1 |  | X |\n",
			rows: 2, cols: 3, gotRow: 1, gotCells: []string{"1", "", "X"},
		},
		{
			name: "materialize multiple trailing cells",
			src:  "| a | b | c |\n| --- | --- | --- |\n| 1 |\n",
			row:  1, col: 1, grid: [][]string{{"Y", "Z"}},
			want: "| a | b | c |\n| --- | --- | --- |\n| 1 | Y | Z |\n",
			rows: 2, cols: 3, gotRow: 1, gotCells: []string{"1", "Y", "Z"},
		},
		{
			name: "no outer pipes short row",
			src:  "a | b | c\n--- | --- | ---\n1 | 2\n",
			row:  1, col: 2, grid: [][]string{{"X"}},
			want: "a | b | c\n--- | --- | ---\n1 | 2 | X\n",
			rows: 2, cols: 3, gotRow: 1, gotCells: []string{"1", "2", "X"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.PasteTableCells(d, tab, tc.row, tc.col, tc.grid)
			if !ok || len(edits) == 0 {
				t.Fatalf("paste refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("short-row paste:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, tc.rows, tc.cols)
			for c, want := range tc.gotCells {
				if pt.Rows[tc.gotRow][c] != want {
					t.Fatalf("parsed row %d = %q, want %q", tc.gotRow, pt.Rows[tc.gotRow], tc.gotCells)
				}
			}
		})
	}
}

func TestPasteTableCellsColumnExtensionAlignsValues(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 |\n"
	d, tab := tableOf(t, src)
	edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X", "Y", "Z"}})
	if !ok {
		t.Fatal("paste refused")
	}
	got := apply(d.Src(), edits)
	want := "| a | b |  |\n| --- | --- | --- |\n| X | Y | Z |\n"
	if got != want {
		t.Fatalf("column extension:\ngot  %q\nwant %q", got, want)
	}
	pt := parseTableSource(t, got, 2, 3)
	if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[0][2] != "" {
		t.Fatalf("header after extension = %q", pt.Rows[0])
	}
	if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "Y" || pt.Rows[1][2] != "Z" {
		t.Fatalf("extended data row = %q", pt.Rows[1])
	}
	for c, a := range pt.Align {
		if a != markdown.AlignNone {
			t.Fatalf("align[%d] = %v, want none", c, a)
		}
	}
}

func TestPasteTableCellsRaggedGrid(t *testing.T) {
	t.Run("missing trailing elements keep source cells", func(t *testing.T) {
		const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X"}, {"Y", "Z"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "| a | b | c |\n| --- | --- | --- |\n| X | 2 | 3 |\n| Y | Z | 6 |\n"
		if got != want {
			t.Fatalf("ragged paste:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 3)
		if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "2" || pt.Rows[1][2] != "3" ||
			pt.Rows[2][0] != "Y" || pt.Rows[2][1] != "Z" || pt.Rows[2][2] != "6" {
			t.Fatalf("ragged rows parsed %+v", pt.Rows)
		}
	})
	t.Run("width extends while missing row elements stay untouched", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X"}, {"Y", "Z", "W"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "| a | b |  |\n| --- | --- | --- |\n| X | 2 |  |\n| Y | Z | W |\n"
		if got != want {
			t.Fatalf("ragged extension:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 3)
		if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "2" || pt.Rows[1][2] != "" ||
			pt.Rows[2][0] != "Y" || pt.Rows[2][1] != "Z" || pt.Rows[2][2] != "W" {
			t.Fatalf("ragged extension rows parsed %+v", pt.Rows)
		}
	})
	t.Run("pipe-less table appends full rows with empty final cell", func(t *testing.T) {
		const src = "a | b\n--- | ---\n1 | 2\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 1, [][]string{{"X", "Y"}, {"Z"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "a | b |  |\n--- | --- | ---\n1 | X | Y\n|  | Z |  |\n"
		if got != want {
			t.Fatalf("pipe-less new rows:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[0][2] != "" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "X" || pt.Rows[1][2] != "Y" ||
			pt.Rows[2][0] != "" || pt.Rows[2][1] != "Z" || pt.Rows[2][2] != "" {
			t.Fatalf("pipe-less new rows parsed %+v", pt.Rows)
		}
	})
	t.Run("explicit empty clears only provided cell", func(t *testing.T) {
		const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X", ""}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "| a | b | c |\n| --- | --- | --- |\n| X |  | 3 |\n"
		if got != want {
			t.Fatalf("explicit empty paste:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "" || pt.Rows[1][2] != "3" {
			t.Fatalf("cleared row parsed %q", pt.Rows[1])
		}
	})
	t.Run("explicit empty clears existing cell preserving padding", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n|  1  |  2  |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 1, [][]string{{""}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\n| --- | --- |\n|  1  |    |\n"
		if got != want {
			t.Fatalf("padded clear:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" {
			t.Fatalf("padded clear row parsed %q", pt.Rows[1])
		}
	})
}

func TestPasteTableCellsExtraSourceCellsPreserved(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 | extra |\n"
	for _, tc := range []struct {
		grid [][]string
		want string
		row  []string
	}{
		{[][]string{{"X", "Y"}}, "| a | b |\n| --- | --- |\n| X | Y | extra |\n", []string{"X", "Y"}},
		{[][]string{{"X"}}, "| a | b |\n| --- | --- |\n| X | 2 | extra |\n", []string{"X", "2"}},
	} {
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, tc.grid)
		if !ok {
			t.Fatalf("paste %v refused", tc.grid)
		}
		got := apply(d.Src(), edits)
		if got != tc.want {
			t.Fatalf("extra source cell paste:\ngot  %q\nwant %q", got, tc.want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if len(pt.Rows[1]) != 2 || pt.Rows[1][0] != tc.row[0] || pt.Rows[1][1] != tc.row[1] {
			t.Fatalf("extra source cell row parsed %q", pt.Rows[1])
		}
	}
}

func TestPasteTableCellsPreservesDelimiterAndHeaderSpelling(t *testing.T) {
	t.Run("outer pipes and alignment spelling", func(t *testing.T) {
		const src = "|  a  | b |\n|  :--  | ---: |\n| 1 | 2 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 1, [][]string{{"X", "Y"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "|  a  | b |  |\n|  :--  | ---: | --- |\n| 1 | X | Y |\n"
		if got != want {
			t.Fatalf("delimiter spelling:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[0][2] != "" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "X" || pt.Rows[1][2] != "Y" {
			t.Fatalf("parsed rows %+v", pt.Rows)
		}
		if pt.Align[0] != markdown.AlignLeft || pt.Align[1] != markdown.AlignRight || pt.Align[2] != markdown.AlignNone {
			t.Fatalf("parsed aligns %v", pt.Align)
		}
	})
	t.Run("no outer pipes delimiter stays compact", func(t *testing.T) {
		const src = "a | b\n---- | :---:\n1 | 2\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X", "Y", "Z"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "a | b |  |\n---- | :---: | ---\nX | Y | Z\n"
		if got != want {
			t.Fatalf("pipe-less delimiter extension:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[0][2] != "" {
			t.Fatalf("pipe-less header parsed %q", pt.Rows[0])
		}
		if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "Y" || pt.Rows[1][2] != "Z" {
			t.Fatalf("pipe-less data row parsed %q", pt.Rows[1])
		}
		if pt.Align[0] != markdown.AlignNone || pt.Align[1] != markdown.AlignCenter || pt.Align[2] != markdown.AlignNone {
			t.Fatalf("pipe-less aligns %v", pt.Align)
		}
	})
	t.Run("compact pipes keep existing cell bytes and padding", func(t *testing.T) {
		const src = "|a|b|\n|---|---|\n|1|2|\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X", "Y", "Z"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "|a|b|  |\n|---|---| --- |\n|X|Y| Z |\n"
		if got != want {
			t.Fatalf("compact extension:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[0][2] != "" ||
			pt.Rows[1][0] != "X" || pt.Rows[1][1] != "Y" || pt.Rows[1][2] != "Z" {
			t.Fatalf("compact rows parsed %+v", pt.Rows)
		}
		for c, a := range pt.Align {
			if a != markdown.AlignNone {
				t.Fatalf("compact align[%d] = %v", c, a)
			}
		}
	})
	t.Run("escaped pipe and CJK cells stay untouched", func(t *testing.T) {
		const src = "| 名称 | 说明 |\n| --- | --- |\n| 苹果 | a \\| b |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"梨"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "| 名称 | 说明 |\n| --- | --- |\n| 梨 | a \\| b |\n"
		if got != want {
			t.Fatalf("escaped pipe paste:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if pt.Rows[1][0] != "梨" || pt.Rows[1][1] != `a \| b` {
			t.Fatalf("escaped pipe row parsed %q", pt.Rows[1])
		}
	})
}

func TestPasteTableCellsQuotedAndListShortRows(t *testing.T) {
	t.Run("quoted short row extension and new row", func(t *testing.T) {
		const src = "> | a | b |\n> | --- | :---: |\n> | 1 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 1, [][]string{{"X", "Y"}, {"Z", "W"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "> | a | b |  |\n> | --- | :---: | --- |\n> | 1 | X | Y |\n> |  | Z | W |\n"
		if got != want {
			t.Fatalf("quoted short-row paste:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[0][2] != "" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "X" || pt.Rows[1][2] != "Y" ||
			pt.Rows[2][0] != "" || pt.Rows[2][1] != "Z" || pt.Rows[2][2] != "W" {
			t.Fatalf("quoted rows parsed %+v", pt.Rows)
		}
		if pt.Align[1] != markdown.AlignCenter || pt.Align[2] != markdown.AlignNone {
			t.Fatalf("quoted aligns %v", pt.Align)
		}
	})
	t.Run("list-prefixed short row keeps continuation prefix", func(t *testing.T) {
		const src = "- | a | b |\n  | --- | --- |\n  | 1 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X", "Y"}, {"Z", "W"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "- | a | b |\n  | --- | --- |\n  | X | Y |\n  | Z | W |\n"
		if got != want {
			t.Fatalf("list short-row paste:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 2)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" ||
			pt.Rows[1][0] != "X" || pt.Rows[1][1] != "Y" ||
			pt.Rows[2][0] != "Z" || pt.Rows[2][1] != "W" {
			t.Fatalf("list rows parsed %+v", pt.Rows)
		}
	})
	t.Run("list-prefixed extension keeps header and delimiter prefixes", func(t *testing.T) {
		const src = "- | a | b |\n  | --- | --- |\n  | 1 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.PasteTableCells(d, tab, 1, 1, [][]string{{"X", "Y"}})
		if !ok {
			t.Fatal("paste refused")
		}
		got := apply(d.Src(), edits)
		want := "- | a | b |  |\n  | --- | --- | --- |\n  | 1 | X | Y |\n"
		if got != want {
			t.Fatalf("list extension:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[0][2] != "" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "X" || pt.Rows[1][2] != "Y" {
			t.Fatalf("list extension rows parsed %+v", pt.Rows)
		}
	})
}

func TestPasteTableCellsLineEndings(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		want     string
		wantCRLF bool
		wantCR   bool
		eofOpen  bool
	}{
		{
			name:     "CRLF keeps blank line and after",
			src:      "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n\r\nafter\r\n",
			want:     "| a | b |\r\n| --- | --- |\r\n| X | Y |\r\n| Z | W |\r\n\r\nafter\r\n",
			wantCRLF: true,
		},
		{
			name:   "CR-only endings",
			src:    "| a | b |\r| --- | --- |\r| 1 | 2 |\r\rafter\r",
			want:   "| a | b |\r| --- | --- |\r| X | Y |\r| Z | W |\r\rafter\r",
			wantCR: true,
		},
		{
			name:    "LF EOF no trailing newline",
			src:     "| a | b |\n| --- | --- |\n| 1 | 2 |",
			want:    "| a | b |\n| --- | --- |\n| X | Y |\n| Z | W |",
			eofOpen: true,
		},
		{
			name:     "CRLF EOF no trailing newline",
			src:      "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |",
			want:     "| a | b |\r\n| --- | --- |\r\n| X | Y |\r\n| Z | W |",
			wantCRLF: true,
			eofOpen:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X", "Y"}, {"Z", "W"}})
			if !ok {
				t.Fatal("paste refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("line-ending paste:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 3, 2)
			if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "Y" || pt.Rows[2][0] != "Z" || pt.Rows[2][1] != "W" {
				t.Fatalf("rows parsed %+v", pt.Rows)
			}
			if tc.wantCRLF && strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
				t.Fatalf("source has a bare LF: %q", got)
			}
			if tc.wantCR && strings.Contains(got, "\n") {
				t.Fatalf("CR source contains LF: %q", got)
			}
			if tc.eofOpen && strings.HasSuffix(got, "\n") {
				t.Fatalf("EOF line gained a trailing newline: %q", got)
			}
		})
	}
}

func TestInsertTableRowLineEndings(t *testing.T) {
	t.Run("CRLF below body row", func(t *testing.T) {
		const src = "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n\r\nafter\r\n"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n|  |  |\r\n\r\nafter\r\n"
		if got != want {
			t.Fatalf("CRLF insert row:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 2)
		if pt.Rows[2][0] != "" || pt.Rows[2][1] != "" {
			t.Fatalf("new row parsed %+v", pt.Rows[2])
		}
		if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
			t.Fatalf("source has a bare LF: %q", got)
		}
	})
	t.Run("CRLF above body row", func(t *testing.T) {
		const src = "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n\r\nafter\r\n"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, false)
		if !ok || idx != 1 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\r\n| --- | --- |\r\n|  |  |\r\n| 1 | 2 |\r\n\r\nafter\r\n"
		if got != want {
			t.Fatalf("CRLF insert above:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 2)
		if pt.Rows[1][0] != "" || pt.Rows[1][1] != "" || pt.Rows[2][0] != "1" || pt.Rows[2][1] != "2" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
	})
	t.Run("CR-only below body row", func(t *testing.T) {
		const src = "| a | b |\r| --- | --- |\r| 1 | 2 |\r\rafter\r"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\r| --- | --- |\r| 1 | 2 |\r|  |  |\r\rafter\r"
		if got != want {
			t.Fatalf("CR insert row:\ngot  %q\nwant %q", got, want)
		}
		parseTableSource(t, got, 3, 2)
		if strings.Contains(got, "\n") {
			t.Fatalf("CR source contains LF: %q", got)
		}
	})
	t.Run("CRLF EOF no trailing newline", func(t *testing.T) {
		const src = "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n|  |  |"
		if got != want {
			t.Fatalf("CRLF EOF insert row:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 2)
		if pt.Rows[2][0] != "" || pt.Rows[2][1] != "" {
			t.Fatalf("EOF row parsed %+v", pt.Rows[2])
		}
		if strings.HasSuffix(got, "\n") {
			t.Fatalf("EOF row gained trailing newline: %q", got)
		}
	})
}

func TestInsertTableColumnLineEndings(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
		cr   bool
	}{
		{
			name: "CRLF preserved",
			src:  "| a | b |\r\n| --- | :---: |\r\n| 1 | 2 |\r\n\r\nafter\r\n",
			want: "| a |  | b |\r\n| --- | --- | :---: |\r\n| 1 |  | 2 |\r\n\r\nafter\r\n",
		},
		{
			name: "CR-only preserved",
			src:  "| a | b |\r| --- | :---: |\r| 1 | 2 |\r\rafter\r",
			want: "| a |  | b |\r| --- | --- | :---: |\r| 1 |  | 2 |\r\rafter\r",
			cr:   true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, col, ok := editing.InsertTableColumn(d, tab, 0, true)
			if !ok || col != 1 {
				t.Fatalf("col %d ok %v", col, ok)
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("line-ending insert column:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 2, 3)
			if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "" || pt.Rows[0][2] != "b" ||
				pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" || pt.Rows[1][2] != "2" {
				t.Fatalf("rows parsed %+v", pt.Rows)
			}
			if pt.Align[0] != markdown.AlignNone || pt.Align[1] != markdown.AlignNone || pt.Align[2] != markdown.AlignCenter {
				t.Fatalf("aligns parsed %v", pt.Align)
			}
			if tc.cr {
				if strings.Contains(got, "\n") {
					t.Fatalf("CR source contains LF: %q", got)
				}
			} else if strings.Contains(strings.ReplaceAll(got, "\r\n", ""), "\n") {
				t.Fatalf("source has a bare LF: %q", got)
			}
		})
	}
}

func TestPasteTableCellsClearsCompactPipelessCells(t *testing.T) {
	const src = "a|b\n---|---\n1|2\n"
	cases := []struct {
		name     string
		row, col int
		want     string
		header   []string
		body     []string
	}{
		{"header first", 0, 0, "||b\n---|---\n1|2\n", []string{"", "b"}, []string{"1", "2"}},
		{"header last", 0, 1, "a||\n---|---\n1|2\n", []string{"a", ""}, []string{"1", "2"}},
		{"body first", 1, 0, "a|b\n---|---\n||2\n", []string{"a", "b"}, []string{"", "2"}},
		{"body last", 1, 1, "a|b\n---|---\n1||\n", []string{"a", "b"}, []string{"1", ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, src)
			edits, ok := editing.PasteTableCells(d, tab, tc.row, tc.col, [][]string{{""}})
			if !ok {
				t.Fatal("paste refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("clear via paste:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 2, 2)
			if len(pt.Cells) != 2 || len(pt.Cells[0]) != 2 || len(pt.Cells[1]) != 2 {
				t.Fatalf("cells shape %+v", pt.Cells)
			}
			for c, want := range tc.header {
				if pt.Rows[0][c] != want {
					t.Fatalf("header = %q, want %q", pt.Rows[0], tc.header)
				}
			}
			for c, want := range tc.body {
				if pt.Rows[1][c] != want {
					t.Fatalf("body = %q, want %q", pt.Rows[1], tc.body)
				}
			}
		})
	}
}

func TestPasteTableCellsTrailingBackslash(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		row, col int
		value    string
		want     string
		gotRow   []string
	}{
		{
			name: "padded first cell",
			src:  "| a | b |\n| --- | --- |\n| 1 | 2 |\n",
			row:  1, col: 0, value: "x\\",
			want:   "| a | b |\n| --- | --- |\n| x\\ | 2 |\n",
			gotRow: []string{"x\\", "2"},
		},
		{
			name: "padded last cell",
			src:  "| a | b |\n| --- | --- |\n| 1 | 2 |\n",
			row:  1, col: 1, value: "x\\",
			want:   "| a | b |\n| --- | --- |\n| 1 | x\\ |\n",
			gotRow: []string{"1", "x\\"},
		},
		{
			name: "compact first cell",
			src:  "|a|b|\n|---|---|\n|1|2|\n",
			row:  1, col: 0, value: "x\\",
			want:   "|a|b|\n|---|---|\n|x\\ |2|\n",
			gotRow: []string{"x\\", "2"},
		},
		{
			name: "compact last cell",
			src:  "|a|b|\n|---|---|\n|1|2|\n",
			row:  1, col: 1, value: "x\\",
			want:   "|a|b|\n|---|---|\n|1|x\\ |\n",
			gotRow: []string{"1", "x\\"},
		},
		{
			name: "compact multiple backslashes",
			src:  "|a|b|\n|---|---|\n|1|2|\n",
			row:  1, col: 0, value: "x\\\\",
			want:   "|a|b|\n|---|---|\n|x\\\\ |2|\n",
			gotRow: []string{"x\\\\", "2"},
		},
		{
			name: "pipeless compact first cell",
			src:  "a|b\n---|---\n1|2\n",
			row:  1, col: 0, value: "x\\",
			want:   "a|b\n---|---\nx\\ |2\n",
			gotRow: []string{"x\\", "2"},
		},
		{
			name: "pipeless compact last cell",
			src:  "a|b\n---|---\n1|2\n",
			row:  1, col: 1, value: "x\\",
			want:   "a|b\n---|---\n1|x\\\n",
			gotRow: []string{"1", "x\\"},
		},
		{
			name: "CJK first cell",
			src:  "| 名称 | 说明 |\n| --- | --- |\n| 苹果 | 说明 |\n",
			row:  1, col: 0, value: "中文\\",
			want:   "| 名称 | 说明 |\n| --- | --- |\n| 中文\\ | 说明 |\n",
			gotRow: []string{"中文\\", "说明"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.PasteTableCells(d, tab, tc.row, tc.col, [][]string{{tc.value}})
			if !ok {
				t.Fatal("paste refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("backslash paste:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 2, 2)
			for c, want := range tc.gotRow {
				if pt.Rows[tc.row][c] != want {
					t.Fatalf("row parsed %q, want %q", pt.Rows[tc.row], tc.gotRow)
				}
			}
		})
	}
}

func TestClearTableCellsCompactPipeless(t *testing.T) {
	const src = "a|b\n---|---\n1|2\n"
	cases := []struct {
		name                   string
		row0, col0, row1, col1 int
		want                   string
		header, body           []string
	}{
		{"header first", 0, 0, 0, 0, "||b\n---|---\n1|2\n", []string{"", "b"}, []string{"1", "2"}},
		{"header last", 0, 1, 0, 1, "a||\n---|---\n1|2\n", []string{"a", ""}, []string{"1", "2"}},
		{"body first", 1, 0, 1, 0, "a|b\n---|---\n||2\n", []string{"a", "b"}, []string{"", "2"}},
		{"body last", 1, 1, 1, 1, "a|b\n---|---\n1||\n", []string{"a", "b"}, []string{"1", ""}},
		{"body all", 1, 0, 1, 1, "a|b\n---|---\n|||\n", []string{"a", "b"}, []string{"", ""}},
		{"table all", 0, 0, 1, 1, "|||\n---|---\n|||\n", []string{"", ""}, []string{"", ""}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, src)
			edits, ok := editing.ClearTableCells(d, tab, tc.row0, tc.col0, tc.row1, tc.col1)
			if !ok {
				t.Fatal("clear refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("compact clear:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 2, 2)
			if len(pt.Cells) != 2 || len(pt.Cells[0]) != 2 || len(pt.Cells[1]) != 2 {
				t.Fatalf("cells shape %+v", pt.Cells)
			}
			for c, want := range tc.header {
				if pt.Rows[0][c] != want {
					t.Fatalf("header parsed %q, want %q", pt.Rows[0], tc.header)
				}
			}
			for c, want := range tc.body {
				if pt.Rows[1][c] != want {
					t.Fatalf("body parsed %q, want %q", pt.Rows[1], tc.body)
				}
			}
		})
	}
}

func TestClearTableCellsNoEditReturnsFalse(t *testing.T) {
	cases := []struct {
		src            string
		r0, c0, r1, c1 int
	}{
		{"|  |  |\n| --- | --- |\n|  |  |\n", 0, 0, 1, 1},
		{"||b\n---|---\n1|2\n", 0, 0, 0, 0},
	}
	for _, tc := range cases {
		d, tab := tableOf(t, tc.src)
		if edits, ok := editing.ClearTableCells(d, tab, tc.r0, tc.c0, tc.r1, tc.c1); ok || len(edits) != 0 {
			t.Fatalf("clear %q = %v edits=%v, want refusal", tc.src, ok, edits)
		}
	}
}

func TestPasteTableCellsMixedLineEndings(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\r\n| 1 | 2 |\r\rafter\n"
	d, tab := tableOf(t, src)
	edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"X", "Y"}, {"Z", "W"}, {"U", "V"}})
	if !ok {
		t.Fatal("paste refused")
	}
	got := apply(d.Src(), edits)
	want := "| a | b |\n| --- | --- |\r\n| X | Y |\r| Z | W |\r| U | V |\r\rafter\n"
	if got != want {
		t.Fatalf("mixed-ending paste:\ngot  %q\nwant %q", got, want)
	}
	pt := parseTableSource(t, got, 4, 2)
	if pt.Rows[1][0] != "X" || pt.Rows[1][1] != "Y" ||
		pt.Rows[2][0] != "Z" || pt.Rows[2][1] != "W" ||
		pt.Rows[3][0] != "U" || pt.Rows[3][1] != "V" {
		t.Fatalf("mixed-ending rows parsed %+v", pt.Rows)
	}
}

func TestInsertTableRowMixedAndEOFAboveLineEndings(t *testing.T) {
	const mixed = "| a | b |\n| --- | --- |\r\n| 1 | 2 |\r\rafter\n"
	t.Run("mixed below body row", func(t *testing.T) {
		d, tab := tableOf(t, mixed)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\n| --- | --- |\r\n| 1 | 2 |\r|  |  |\r\rafter\n"
		if got != want {
			t.Fatalf("mixed insert below:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 2)
		if pt.Rows[2][0] != "" || pt.Rows[2][1] != "" {
			t.Fatalf("new mixed row parsed %+v", pt.Rows[2])
		}
	})
	t.Run("mixed above body row", func(t *testing.T) {
		d, tab := tableOf(t, mixed)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, false)
		if !ok || idx != 1 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\n| --- | --- |\r\n|  |  |\r| 1 | 2 |\r\rafter\n"
		if got != want {
			t.Fatalf("mixed insert above:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 2)
		if pt.Rows[1][0] != "" || pt.Rows[1][1] != "" || pt.Rows[2][0] != "1" || pt.Rows[2][1] != "2" {
			t.Fatalf("mixed rows parsed %+v", pt.Rows)
		}
	})
	t.Run("EOF LF above last body row", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 3 | 4 |"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 2, false)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\n| --- | --- |\n| 1 | 2 |\n|  |  |\n| 3 | 4 |"
		if got != want {
			t.Fatalf("EOF LF insert above:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 4, 2)
		if pt.Rows[2][0] != "" || pt.Rows[2][1] != "" || pt.Rows[3][0] != "3" || pt.Rows[3][1] != "4" {
			t.Fatalf("EOF LF rows parsed %+v", pt.Rows)
		}
		if strings.HasSuffix(got, "\n") {
			t.Fatalf("EOF row gained newline: %q", got)
		}
	})
	t.Run("EOF CRLF above last body row", func(t *testing.T) {
		const src = "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n| 3 | 4 |"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 2, false)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "| a | b |\r\n| --- | --- |\r\n| 1 | 2 |\r\n|  |  |\r\n| 3 | 4 |"
		if got != want {
			t.Fatalf("EOF CRLF insert above:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 4, 2)
		if pt.Rows[2][0] != "" || pt.Rows[2][1] != "" || pt.Rows[3][0] != "3" || pt.Rows[3][1] != "4" {
			t.Fatalf("EOF CRLF rows parsed %+v", pt.Rows)
		}
		if strings.HasSuffix(got, "\n") {
			t.Fatalf("EOF CRLF row gained newline: %q", got)
		}
	})
}

func TestInsertTableColumnMixedLineEndings(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\r\n| 1 | 2 |\r\rafter\n"
	d, tab := tableOf(t, src)
	edits, col, ok := editing.InsertTableColumn(d, tab, 0, true)
	if !ok || col != 1 {
		t.Fatalf("col %d ok %v", col, ok)
	}
	got := apply(d.Src(), edits)
	want := "| a |  | b |\n| --- | --- | --- |\r\n| 1 |  | 2 |\r\rafter\n"
	if got != want {
		t.Fatalf("mixed insert column:\ngot  %q\nwant %q", got, want)
	}
	pt := parseTableSource(t, got, 2, 3)
	if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "" || pt.Rows[0][2] != "b" ||
		pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" || pt.Rows[1][2] != "2" {
		t.Fatalf("mixed column rows parsed %+v", pt.Rows)
	}
}

func TestInsertTableRowAndColumnPreserveContainerPrefix(t *testing.T) {
	t.Run("list prefix insert row", func(t *testing.T) {
		const src = "- | a | b |\n  | --- | --- |\n  | 1 | 2 |\n"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "- | a | b |\n  | --- | --- |\n  | 1 | 2 |\n  |  |  |\n"
		if got != want {
			t.Fatalf("list insert row:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 3, 2)
		if pt.Rows[0][0] != "a" || pt.Rows[2][0] != "" || pt.Rows[2][1] != "" {
			t.Fatalf("list insert row parsed %+v", pt.Rows)
		}
	})
	t.Run("list prefix insert column and alignment", func(t *testing.T) {
		const src = "- | a | b |\n  | --- | --- |\n  | 1 | 2 |\n"
		d, tab := tableOf(t, src)
		edits, col, ok := editing.InsertTableColumn(d, tab, 0, true)
		if !ok || col != 1 {
			t.Fatalf("col %d ok %v", col, ok)
		}
		got := apply(d.Src(), edits)
		want := "- | a |  | b |\n  | --- | --- | --- |\n  | 1 |  | 2 |\n"
		if got != want {
			t.Fatalf("list insert column:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "" || pt.Rows[0][2] != "b" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" || pt.Rows[1][2] != "2" {
			t.Fatalf("list insert column parsed %+v", pt.Rows)
		}
		edits, ok = editing.SetTableColumnAlign(d, tab, 0, markdown.AlignRight)
		if !ok {
			t.Fatal("set align refused")
		}
		got = apply(d.Src(), edits)
		if !strings.Contains(got, "\n  | ---: | --- |\n") {
			t.Fatalf("list delimiter lost prefix: %q", got)
		}
		pt = parseTableSource(t, got, 2, 2)
		if pt.Align[0] != markdown.AlignRight || pt.Align[1] != markdown.AlignNone {
			t.Fatalf("list align parsed %v", pt.Align)
		}
	})
	t.Run("list prefix delete column", func(t *testing.T) {
		const src = "- | a | b |\n  | --- | --- |\n  | 1 | 2 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.DeleteTableColumn(d, tab, 1)
		if !ok {
			t.Fatal("delete column refused")
		}
		got := apply(d.Src(), edits)
		want := "- | a |\n  | --- |\n  | 1 |\n"
		if got != want {
			t.Fatalf("list delete column:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 1)
		if pt.Rows[0][0] != "a" || pt.Rows[1][0] != "1" {
			t.Fatalf("list delete column parsed %+v", pt.Rows)
		}
	})
	t.Run("quote prefix insert row and column", func(t *testing.T) {
		const src = "> | a | b |\n> | --- | --- |\n> | 1 | 2 |\n"
		d, tab := tableOf(t, src)
		edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
		if !ok || idx != 2 {
			t.Fatalf("idx %d ok %v", idx, ok)
		}
		got := apply(d.Src(), edits)
		want := "> | a | b |\n> | --- | --- |\n> | 1 | 2 |\n> |  |  |\n"
		if got != want {
			t.Fatalf("quote insert row:\ngot  %q\nwant %q", got, want)
		}
		parseTableSource(t, got, 3, 2)

		d, tab = tableOf(t, src)
		edits, col, ok := editing.InsertTableColumn(d, tab, 0, true)
		if !ok || col != 1 {
			t.Fatalf("col %d ok %v", col, ok)
		}
		got = apply(d.Src(), edits)
		want = "> | a |  | b |\n> | --- | --- | --- |\n> | 1 |  | 2 |\n"
		if got != want {
			t.Fatalf("quote insert column:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "" || pt.Rows[0][2] != "b" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" || pt.Rows[1][2] != "2" {
			t.Fatalf("quote insert column parsed %+v", pt.Rows)
		}
	})
}

func TestInsertTableColumnPipeless(t *testing.T) {
	const src = "a | b\n--- | ---\n1 | 2\n"
	cases := []struct {
		name   string
		col    int
		right  bool
		want   string
		header []string
		body   []string
	}{
		{
			name: "left edge", col: 0, right: false,
			want:   "|  |a | b\n--- |--- | ---\n|  |1 | 2\n",
			header: []string{"", "a", "b"},
			body:   []string{"", "1", "2"},
		},
		{
			name: "middle", col: 0, right: true,
			want:   "a |  | b\n--- | --- | ---\n1 |  | 2\n",
			header: []string{"a", "", "b"},
			body:   []string{"1", "", "2"},
		},
		{
			name: "right edge", col: 1, right: true,
			want:   "a | b|  |\n--- | ---| ---\n1 | 2|  |\n",
			header: []string{"a", "b", ""},
			body:   []string{"1", "2", ""},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, src)
			edits, newCol, ok := editing.InsertTableColumn(d, tab, tc.col, tc.right)
			if !ok {
				t.Fatal("insert column refused")
			}
			wantCol := tc.col
			if tc.right {
				wantCol++
			}
			if newCol != wantCol {
				t.Fatalf("new column = %d, want %d", newCol, wantCol)
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("pipeless insert column:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 2, 3)
			if len(pt.Cells) != 2 || len(pt.Cells[0]) != 3 || len(pt.Cells[1]) != 3 {
				t.Fatalf("cells shape %+v", pt.Cells)
			}
			for c, want := range tc.header {
				if pt.Rows[0][c] != want {
					t.Fatalf("header parsed %q, want %q", pt.Rows[0], tc.header)
				}
			}
			for c, want := range tc.body {
				if pt.Rows[1][c] != want {
					t.Fatalf("body parsed %q, want %q", pt.Rows[1], tc.body)
				}
			}
			for c, a := range pt.Align {
				if a != markdown.AlignNone {
					t.Fatalf("align[%d] = %v, want none", c, a)
				}
			}
		})
	}
}

func TestTaskListTablePrefixPreserved(t *testing.T) {
	taskSrc := func(marker string) string {
		return "- [" + marker + "] | a | b |\n  | --- | --- |\n  | 1 | 2 |\n\nafter\n"
	}
	for _, tc := range []struct {
		name, marker string
	}{
		{"unchecked", " "},
		{"checked x", "x"},
		{"checked X", "X"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := "- [" + tc.marker + "] "
			src := taskSrc(tc.marker)

			base, baseTab := tableOf(t, src)
			pt := parseTableSource(t, base.Src(), 2, 2)
			if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "b" || pt.Rows[1][0] != "1" || pt.Rows[1][1] != "2" {
				t.Fatalf("baseline task table parsed %+v", pt.Rows)
			}
			_ = baseTab

			t.Run("paste header cell", func(t *testing.T) {
				d, tab := tableOf(t, src)
				edits, ok := editing.PasteTableCells(d, tab, 0, 0, [][]string{{"H"}})
				if !ok {
					t.Fatal("paste refused")
				}
				got := apply(d.Src(), edits)
				want := prefix + "| H | b |\n  | --- | --- |\n  | 1 | 2 |\n\nafter\n"
				if got != want {
					t.Fatalf("task header paste:\ngot  %q\nwant %q", got, want)
				}
				pt := parseTableSource(t, got, 2, 2)
				if pt.Rows[0][0] != "H" || pt.Rows[0][1] != "b" || pt.Rows[1][0] != "1" || pt.Rows[1][1] != "2" {
					t.Fatalf("task header paste parsed %+v", pt.Rows)
				}
			})

			t.Run("paste appends row with continuation prefix", func(t *testing.T) {
				d, tab := tableOf(t, src)
				edits, ok := editing.PasteTableCells(d, tab, 1, 0, [][]string{{"3", "4"}, {"5", "6"}})
				if !ok {
					t.Fatal("paste refused")
				}
				got := apply(d.Src(), edits)
				want := prefix + "| a | b |\n  | --- | --- |\n  | 3 | 4 |\n  | 5 | 6 |\n\nafter\n"
				if got != want {
					t.Fatalf("task row paste:\ngot  %q\nwant %q", got, want)
				}
				pt := parseTableSource(t, got, 3, 2)
				if pt.Rows[1][0] != "3" || pt.Rows[1][1] != "4" || pt.Rows[2][0] != "5" || pt.Rows[2][1] != "6" {
					t.Fatalf("task row paste parsed %+v", pt.Rows)
				}
			})

			t.Run("clear header and body cells", func(t *testing.T) {
				d, tab := tableOf(t, src)
				edits, ok := editing.ClearTableCells(d, tab, 0, 0, 0, 0)
				if !ok {
					t.Fatal("clear header refused")
				}
				got := apply(d.Src(), edits)
				want := prefix + "|  | b |\n  | --- | --- |\n  | 1 | 2 |\n\nafter\n"
				if got != want {
					t.Fatalf("task header clear:\ngot  %q\nwant %q", got, want)
				}
				pt := parseTableSource(t, got, 2, 2)
				if pt.Rows[0][0] != "" || pt.Rows[0][1] != "b" {
					t.Fatalf("task header clear parsed %+v", pt.Rows)
				}

				d, tab = tableOf(t, src)
				edits, ok = editing.ClearTableCells(d, tab, 1, 0, 1, 0)
				if !ok {
					t.Fatal("clear body refused")
				}
				got = apply(d.Src(), edits)
				want = prefix + "| a | b |\n  | --- | --- |\n  |  | 2 |\n\nafter\n"
				if got != want {
					t.Fatalf("task body clear:\ngot  %q\nwant %q", got, want)
				}
				pt = parseTableSource(t, got, 2, 2)
				if pt.Rows[1][0] != "" || pt.Rows[1][1] != "2" {
					t.Fatalf("task body clear parsed %+v", pt.Rows)
				}
			})

			t.Run("move column and reverse", func(t *testing.T) {
				d, tab := tableOf(t, src)
				edits, ok := editing.MoveTableColumn(d, tab, 0, 1)
				if !ok {
					t.Fatal("move refused")
				}
				got := apply(d.Src(), edits)
				want := prefix + "| b | a |\n  | --- | --- |\n  | 2 | 1 |\n\nafter\n"
				if got != want {
					t.Fatalf("task column move:\ngot  %q\nwant %q", got, want)
				}
				pt := parseTableSource(t, got, 2, 2)
				if pt.Rows[0][0] != "b" || pt.Rows[0][1] != "a" || pt.Rows[1][0] != "2" || pt.Rows[1][1] != "1" {
					t.Fatalf("task column move parsed %+v", pt.Rows)
				}
				d2 := markdown.Parse(got)
				edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 1, 0)
				if !ok {
					t.Fatal("reverse move refused")
				}
				if back := apply(d2.Src(), edits2); back != src {
					t.Fatalf("task reverse move not byte-identical:\ngot  %q\nwant %q", back, src)
				}
			})

			t.Run("insert row keeps continuation prefix", func(t *testing.T) {
				d, tab := tableOf(t, src)
				edits, idx, ok := editing.InsertTableRow(d, tab, 1, true)
				if !ok || idx != 2 {
					t.Fatalf("idx %d ok %v", idx, ok)
				}
				got := apply(d.Src(), edits)
				want := prefix + "| a | b |\n  | --- | --- |\n  | 1 | 2 |\n  |  |  |\n\nafter\n"
				if got != want {
					t.Fatalf("task insert row:\ngot  %q\nwant %q", got, want)
				}
				pt := parseTableSource(t, got, 3, 2)
				if pt.Rows[2][0] != "" || pt.Rows[2][1] != "" {
					t.Fatalf("task insert row parsed %+v", pt.Rows)
				}
			})

			t.Run("insert column keeps header and continuation prefixes", func(t *testing.T) {
				d, tab := tableOf(t, src)
				edits, col, ok := editing.InsertTableColumn(d, tab, 0, true)
				if !ok || col != 1 {
					t.Fatalf("col %d ok %v", col, ok)
				}
				got := apply(d.Src(), edits)
				want := prefix + "| a |  | b |\n  | --- | --- | --- |\n  | 1 |  | 2 |\n\nafter\n"
				if got != want {
					t.Fatalf("task insert column:\ngot  %q\nwant %q", got, want)
				}
				pt := parseTableSource(t, got, 2, 3)
				if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "" || pt.Rows[0][2] != "b" ||
					pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" || pt.Rows[1][2] != "2" {
					t.Fatalf("task insert column parsed %+v", pt.Rows)
				}
				for c, a := range pt.Align {
					if a != markdown.AlignNone {
						t.Fatalf("task insert column align[%d] = %v", c, a)
					}
				}
			})
		})
	}
}

func TestPasteTableCellsAppendsTrailingBackslashRows(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		grid    [][]string
		want    string
		wantRow []string
	}{
		{
			name:    "outer pipes new row last cell",
			src:     "| a | b |\n| --- | --- |\n| 1 | 2 |\n",
			grid:    [][]string{{"X", "Y"}, {"Z", "x\\"}},
			want:    "| a | b |\n| --- | --- |\n| X | Y |\n| Z | x\\ |\n",
			wantRow: []string{"Z", "x\\"},
		},
		{
			name:    "pipeless new row last cell",
			src:     "a | b\n--- | ---\n1 | 2\n",
			grid:    [][]string{{"X", "Y"}, {"Z", "x\\"}},
			want:    "a | b\n--- | ---\nX | Y\nZ | x\\\n",
			wantRow: []string{"Z", "x\\"},
		},
		{
			name:    "pipeless new row backslash before empty last cell",
			src:     "a | b\n--- | ---\n1 | 2\n",
			grid:    [][]string{{"X", "Y"}, {"x\\", ""}},
			want:    "a | b\n--- | ---\nX | Y\n| x\\ |  |\n",
			wantRow: []string{"x\\", ""},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.PasteTableCells(d, tab, 1, 0, tc.grid)
			if !ok {
				t.Fatal("paste refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("append backslash row:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 3, 2)
			for c, want := range tc.wantRow {
				if pt.Rows[2][c] != want {
					t.Fatalf("new row parsed %q, want %q", pt.Rows[2], tc.wantRow)
				}
			}
		})
	}
}
