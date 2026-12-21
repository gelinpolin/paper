package editing_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

func TestMoveTableRow(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, ok := editing.MoveTableRow(d, tab, 1, 2)
	if !ok {
		t.Fatal("move row 1 to 2 refused")
	}
	want := "| a | b |\n| --- | :---: |\n| 3 | 4 |\n| 1 | 2 |\n\nafter\n"
	if got := apply(d.Src(), edits); got != want {
		t.Fatalf("moved row:\n%s\nwant:\n%s", got, want)
	}
	if ts := markdown.Parse(apply(d.Src(), edits)).Tables(); len(ts) != 1 || ts[0].Rows[1][0] != "3" || ts[0].Rows[2][0] != "1" {
		t.Fatalf("reparsed rows %+v", ts)
	}

	d, tab = tableOf(t, baseTable)
	edits, ok = editing.MoveTableRow(d, tab, 2, 1)
	if !ok {
		t.Fatal("move row 2 to 1 refused")
	}
	if got := apply(d.Src(), edits); got != want {
		t.Fatalf("moved row up:\n%s\nwant:\n%s", got, want)
	}

	// A table ending at EOF without a newline keeps its last line unterminated.
	const noNL = "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 3 | 4 |"
	d, tab = tableOf(t, noNL)
	edits, ok = editing.MoveTableRow(d, tab, 1, 2)
	if !ok {
		t.Fatal("move row at EOF refused")
	}
	got := apply(noNL, edits)
	if want := "| a | b |\n| --- | --- |\n| 3 | 4 |\n| 1 | 2 |"; got != want {
		t.Fatalf("EOF row move = %q, want %q", got, want)
	}
	if pt := parseTableSource(t, got, 3, 2); pt.Rows[1][0] != "3" || pt.Rows[1][1] != "4" || pt.Rows[2][0] != "1" || pt.Rows[2][1] != "2" {
		t.Fatalf("EOF moved rows parsed %+v", pt.Rows)
	}

	for _, bad := range [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, 3}, {-1, 1}} {
		if _, ok := editing.MoveTableRow(d, tab, bad[0], bad[1]); ok {
			t.Errorf("MoveTableRow(%d,%d) should be refused", bad[0], bad[1])
		}
	}
}

func TestMoveTableColumn(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, ok := editing.MoveTableColumn(d, tab, 1, 0)
	if !ok {
		t.Fatal("move column refused")
	}
	want := "| b | a |\n| :---: | --- |\n| 2 | 1 |\n| 4 | 3 |\n\nafter\n"
	if got := apply(d.Src(), edits); got != want {
		t.Fatalf("moved column:\n%s\nwant:\n%s", got, want)
	}
	if ts := markdown.Parse(apply(d.Src(), edits)).Tables(); len(ts) != 1 || ts[0].Align[0] != markdown.AlignCenter || ts[0].Align[1] != markdown.AlignNone {
		t.Fatalf("reparsed table %+v", ts)
	}

	const three = "| a | b | c |\n| :--- | :---: | ---: |\n| 1 | 2 | 3 |\n\n"
	d, tab = tableOf(t, three)
	edits, ok = editing.MoveTableColumn(d, tab, 0, 2)
	if !ok {
		t.Fatal("move column 0 to 2 refused")
	}
	got := apply(three, edits)
	if want := "| b | c | a |\n| :---: | ---: | :--- |\n| 2 | 3 | 1 |\n\n"; got != want {
		t.Fatalf("three-column move:\n%s\nwant:\n%s", got, want)
	}
	if pt := parseTableSource(t, got, 2, 3); pt.Rows[1][0] != "2" || pt.Rows[1][1] != "3" || pt.Rows[1][2] != "1" ||
		pt.Align[0] != markdown.AlignCenter || pt.Align[1] != markdown.AlignRight || pt.Align[2] != markdown.AlignLeft {
		t.Fatalf("three-column move parsed %+v", pt)
	}

	const quoted = "> | a | b |\n> | --- | --- |\n> | 1 | 2 |\n"
	d, tab = tableOf(t, quoted)
	edits, ok = editing.MoveTableColumn(d, tab, 0, 1)
	if !ok {
		t.Fatal("move quoted column refused")
	}
	got = apply(quoted, edits)
	if want := "> | b | a |\n> | --- | --- |\n> | 2 | 1 |\n"; got != want {
		t.Fatalf("quoted move:\n%s\nwant:\n%s", got, want)
	}
	if pt := parseTableSource(t, got, 2, 2); pt.Rows[1][0] != "2" || pt.Rows[1][1] != "1" {
		t.Fatalf("quoted move parsed %+v", pt.Rows)
	}

	const bare = "a | b\n--- | ---\n1 | 2\n"
	d, tab = tableOf(t, bare)
	edits, ok = editing.MoveTableColumn(d, tab, 0, 1)
	if !ok {
		t.Fatal("move bare column refused")
	}
	got = apply(bare, edits)
	if want := "b | a\n--- | ---\n2 | 1\n"; got != want {
		t.Fatalf("bare move = %q, want %q", got, want)
	}
	if pt := parseTableSource(t, got, 2, 2); pt.Rows[1][0] != "2" || pt.Rows[1][1] != "1" {
		t.Fatalf("bare move parsed %+v", pt.Rows)
	}

	for _, bad := range [][2]int{{0, 0}, {-1, 0}, {0, 2}, {1, 2}} {
		if _, ok := editing.MoveTableColumn(d, tab, bad[0], bad[1]); ok {
			t.Errorf("MoveTableColumn(%d,%d) should be refused", bad[0], bad[1])
		}
	}
}

// Column moves permute cell content into positional slots: every space, tab,
// pipe, empty-cell padding and delimiter token layout stays at its position,
// so moving back restores the source byte-for-byte.
func TestMoveTableColumnPreservesSourceSpacing(t *testing.T) {
	cases := []struct {
		name     string
		src      string
		from, to int
		want     string
	}{
		{
			name: "padded CJK and alignment",
			src:  "|  名称  | 说明    | 备注 |\n| :---: | :--- | ---: |\n|  1  | 两个 字 | abc   |\n|  4 |  5  | 6 |\n",
			from: 0, to: 2,
			want: "|  说明  | 备注    | 名称 |\n| :--- | ---: | :---: |\n|  两个 字  | abc | 1   |\n|  5 |  6  | 4 |\n",
		},
		{
			name: "separator dash counts and padding",
			src:  "| a | b | c |\n|  ----  | :-: | ---: |\n| 1 | 2 | 3 |\n",
			from: 1, to: 0,
			want: "| b | a | c |\n|  :-:  | ---- | ---: |\n| 2 | 1 | 3 |\n",
		},
		{
			name: "mixed outer pipe styles per row",
			src:  "| a | b | c |\n| --- | --- | --- |\n1 | 2 | 3\n| 4 | 5 | 6 |\n",
			from: 0, to: 2,
			want: "| b | c | a |\n| --- | --- | --- |\n2 | 3 | 1\n| 5 | 6 | 4 |\n",
		},
		{
			name: "wide empty cells retain positional padding",
			src:  "| a |    | c |\n| --- | --- | --- |\n| 1 |   | 3 |\n",
			from: 1, to: 0,
			want: "|  |  a  | c |\n| --- | --- | --- |\n|  | 1  | 3 |\n",
		},
		{
			name: "escaped pipes stay inside their moved cell",
			src:  "| a \\| b | c |\n| --- | --- |\n| x \\| y | z |\n",
			from: 0, to: 1,
			want: "| c | a \\| b |\n| --- | --- |\n| z | x \\| y |\n",
		},
		{
			name: "quoted table padded cells",
			src:  "> |  a |   b  |\n> |  --- | ---  |\n> |  1 |   2 |\n",
			from: 0, to: 1,
			want: "> |  b |   a  |\n> |  --- | ---  |\n> |  2 |   1 |\n",
		},
		{
			name: "list-contained table keeps marker prefix",
			src:  "- |  a | b |\n  | --- | --- |\n  | 1 | 2 |\n",
			from: 0, to: 1,
			want: "- |  b | a |\n  | --- | --- |\n  | 2 | 1 |\n",
		},
		{
			name: "tabs and spaces padding",
			src:  "|\ta  |\tb |\n|\t---|\t---|\n|\t1  |\t2 |\n",
			from: 0, to: 1,
			want: "|\tb  |\ta |\n|\t---|\t---|\n|\t2  |\t1 |\n",
		},
		{
			name: "CRLF table at EOF without newline",
			src:  "|  a  |  b |\r\n| --- | --- |\r\n| 1  | 2 |",
			from: 0, to: 1,
			want: "|  b  |  a |\r\n| --- | --- |\r\n| 2  | 1 |",
		},
		{
			name: "CR-only endings stay untouched",
			src:  "| a | b |\r| --- | --- |\r| 1 | 2 |\r",
			from: 0, to: 1,
			want: "| b | a |\r| --- | --- |\r| 2 | 1 |\r",
		},
		{
			name: "short row keeps its padding when no slot is added",
			src:  "| a | b | c |\n| --- | --- | --- |\n| 1 | 2  \n",
			from: 0, to: 1,
			want: "| b | a | c |\n| --- | --- | --- |\n| 2 | 1  \n",
		},
		{
			name: "ordered list marker prefix",
			src:  "1. |  a |  b |\n   | --- | --- |\n   | 1 | 2 |\n",
			from: 0, to: 1,
			want: "1. |  b |  a |\n   | --- | --- |\n   | 2 | 1 |\n",
		},
		{
			name: "nested quote and list marker prefix",
			src:  "> - |  a | b |\n>   | --- | --- |\n>   | 1 | 2 |\n",
			from: 0, to: 1,
			want: "> - |  b | a |\n>   | --- | --- |\n>   | 2 | 1 |\n",
		},
		{
			name: "extra body cells after table width stay in place",
			src:  "| a | b |\n| --- | --- |\n| 1 | 2 | extra |\n",
			from: 0, to: 1,
			want: "| b | a |\n| --- | --- |\n| 2 | 1 | extra |\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.MoveTableColumn(d, tab, tc.from, tc.to)
			if !ok {
				t.Fatal("move refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("move %d->%d:\ngot  %q\nwant %q", tc.from, tc.to, got, tc.want)
			}
			parsed := markdown.Parse(got).Tables()
			if len(parsed) != 1 || len(parsed[0].Rows) != len(tab.Rows) || parsed[0].Columns() != tab.Columns() {
				t.Fatalf("table structure changed: %+v, want rows=%d cols=%d", parsed, len(tab.Rows), tab.Columns())
			}
			d2 := markdown.Parse(got)
			edits2, ok2 := editing.MoveTableColumn(d2, d2.Tables()[0], tc.to, tc.from)
			if !ok2 {
				t.Fatal("move back refused")
			}
			if back := apply(d2.Src(), edits2); back != tc.src {
				t.Fatalf("move back was not byte-identical:\ngot  %q\nwant %q", back, tc.src)
			}
		})
	}
}

// A short row extended by a moved column stays valid and keeps standard
// spacing around the newly created separator.
func TestMoveTableColumnShortRowExtension(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2\n"
	d, tab := tableOf(t, src)
	edits, ok := editing.MoveTableColumn(d, tab, 2, 0)
	if !ok {
		t.Fatal("move refused")
	}
	got := apply(d.Src(), edits)
	want := "| c | a | b |\n| --- | --- | --- |\n|  | 1 | 2 \n"
	if got != want {
		t.Fatalf("short-row extension:\ngot  %q\nwant %q", got, want)
	}
	ts := markdown.Parse(got).Tables()
	if len(ts) != 1 || len(ts[0].Rows) != 2 || ts[0].Columns() != 3 || ts[0].Rows[1][0] != "" || ts[0].Rows[1][1] != "1" || ts[0].Rows[1][2] != "2" {
		t.Fatalf("extended short row parsed incorrectly: %+v", ts)
	}
}

// Row moves reorder raw line text while preserving positional line endings
// (LF, CRLF, CR, mixed) and an unterminated EOF line.
func TestMoveTableRowPreservesSpacingAndLineEndings(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		row, to int
		want    string
	}{
		{
			name: "padded LF cells",
			src:  "|  a  |   b |\n| --- | --- |\n|  1  |  2  |\n| 3 | 4 |\n",
			row:  1, to: 2,
			want: "|  a  |   b |\n| --- | --- |\n| 3 | 4 |\n|  1  |  2  |\n",
		},
		{
			name: "CRLF table at EOF without final newline",
			src:  "|  a  |  b |\r\n| --- | --- |\r\n|  1  |  2  |\r\n| 3 | 4 |",
			row:  1, to: 2,
			want: "|  a  |  b |\r\n| --- | --- |\r\n| 3 | 4 |\r\n|  1  |  2  |",
		},
		{
			name: "CR-only endings move up",
			src:  "|  a  | b |\r| --- | --- |\r|  1  | 2 |\r| 3 | 4 |\r",
			row:  2, to: 1,
			want: "|  a  | b |\r| --- | --- |\r| 3 | 4 |\r|  1  | 2 |\r",
		},
		{
			name: "mixed LF and CRLF endings stay positional",
			src:  "| a | b |\r\n| --- | --- |\n| 1 | 2 |\r\n| 3 | 4 |\n\nend\n",
			row:  1, to: 2,
			want: "| a | b |\r\n| --- | --- |\n| 3 | 4 |\r\n| 1 | 2 |\n\nend\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.MoveTableRow(d, tab, tc.row, tc.to)
			if !ok {
				t.Fatal("row move refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("row move:\ngot  %q\nwant %q", got, tc.want)
			}
			parseTableSource(t, got, len(tab.Rows), tab.Columns())
			d2 := markdown.Parse(got)
			edits2, ok2 := editing.MoveTableRow(d2, d2.Tables()[0], tc.to, tc.row)
			if !ok2 {
				t.Fatal("reverse row move refused")
			}
			if back := apply(d2.Src(), edits2); back != tc.src {
				t.Fatalf("reverse row move not byte-identical:\ngot  %q\nwant %q", back, tc.src)
			}
		})
	}
}

func TestClearTableCells(t *testing.T) {
	d, tab := tableOf(t, baseTable)
	edits, ok := editing.ClearTableCells(d, tab, 1, 0, 2, 1)
	if !ok {
		t.Fatal("clear cells refused")
	}
	want := "| a | b |\n| --- | :---: |\n|  |  |\n|  |  |\n\nafter\n"
	if got := apply(d.Src(), edits); got != want {
		t.Fatalf("cleared cells:\n%s\nwant:\n%s", got, want)
	}
	ts := markdown.Parse(apply(d.Src(), edits)).Tables()
	if len(ts) != 1 || len(ts[0].Rows) != 3 || ts[0].Rows[1][0] != "" || ts[0].Rows[1][1] != "" {
		t.Fatalf("reparsed after clear %+v", ts)
	}

	d, tab = tableOf(t, baseTable)
	edits, ok = editing.ClearTableCells(d, tab, 1, 1, 1, 1)
	if !ok {
		t.Fatal("single cell clear refused")
	}
	if got, want := apply(d.Src(), edits), "| a | b |\n| --- | :---: |\n| 1 |  |\n| 3 | 4 |\n\nafter\n"; got != want {
		t.Fatalf("single clear = %q, want %q", got, want)
	}
	if pt := parseTableSource(t, apply(d.Src(), edits), 3, 2); pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" {
		t.Fatalf("single clear parsed %+v", pt.Rows)
	}

	// Clearing padded cells that have no source adds no empty edits.
	d, tab = tableOf(t, "| a |\n| --- |\n| 1 |\n")
	edits, ok = editing.ClearTableCells(d, tab, 1, 0, 1, 0)
	if !ok || len(edits) != 1 || !strings.HasPrefix(apply(d.Src(), edits), "| a |\n| --- |\n|  |\n") {
		t.Fatalf("source cell clear edits %+v ok %v", edits, ok)
	}
	if _, ok := editing.ClearTableCells(d, tab, 1, 1, 1, 1); ok {
		t.Fatal("clear of padded-only cells should be refused")
	}
}

func TestMoveTableColumnCompactEmptyCells(t *testing.T) {
	t.Run("compact pipeless trailing empty moves to leading", func(t *testing.T) {
		const src = "a||\n---|---\n1|2\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.MoveTableColumn(d, tab, 0, 1)
		if !ok {
			t.Fatal("move refused")
		}
		got := apply(d.Src(), edits)
		want := "||a|\n---|---\n2|1\n"
		if got != want {
			t.Fatalf("compact empty move:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if pt.Rows[0][0] != "" || pt.Rows[0][1] != "a" || pt.Rows[1][0] != "2" || pt.Rows[1][1] != "1" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
		if len(pt.Cells) != 2 || len(pt.Cells[0]) != 2 || len(pt.Cells[1]) != 2 {
			t.Fatalf("cells shape %+v", pt.Cells)
		}
		// Byte identity is not expected here: finalizeRawTableRow added the
		// leading pipe needed for the empty first header cell. The reverse
		// move must still preserve the table shape and cell values.
		d2 := markdown.Parse(got)
		edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 1, 0)
		if !ok {
			t.Fatal("reverse move refused")
		}
		backPT := parseTableSource(t, apply(d2.Src(), edits2), 2, 2)
		if backPT.Rows[0][0] != "a" || backPT.Rows[0][1] != "" || backPT.Rows[1][0] != "1" || backPT.Rows[1][1] != "2" {
			t.Fatalf("reverse compact rows parsed %+v", backPT.Rows)
		}
	})

	t.Run("compact outer pipes with empty last roundtrip exact", func(t *testing.T) {
		const src = "|a||\n|---|---|\n||1|\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.MoveTableColumn(d, tab, 0, 1)
		if !ok {
			t.Fatal("move refused")
		}
		got := apply(d.Src(), edits)
		want := "||a|\n|---|---|\n|1||\n"
		if got != want {
			t.Fatalf("compact move:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if pt.Rows[0][0] != "" || pt.Rows[0][1] != "a" || pt.Rows[1][0] != "1" || pt.Rows[1][1] != "" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
		if len(pt.Cells) != 2 || len(pt.Cells[0]) != 2 || len(pt.Cells[1]) != 2 {
			t.Fatalf("cells shape %+v", pt.Cells)
		}
		d2 := markdown.Parse(got)
		edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 1, 0)
		if !ok {
			t.Fatal("reverse move refused")
		}
		if back := apply(d2.Src(), edits2); back != src {
			t.Fatalf("reverse move not byte-identical:\ngot  %q\nwant %q", back, src)
		}
	})

	t.Run("no trailing pipe empty moved to last keeps full row", func(t *testing.T) {
		const src = "| a |  | c\n| --- | --- | --- |\n| 1 |  | 3\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.MoveTableColumn(d, tab, 1, 2)
		if !ok {
			t.Fatal("move refused")
		}
		got := apply(d.Src(), edits)
		want := "| a | c | |\n| --- | --- | --- |\n| 1 | 3 | |\n"
		if got != want {
			t.Fatalf("no-trailing empty move:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "c" || pt.Rows[0][2] != "" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "3" || pt.Rows[1][2] != "" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
		if len(pt.Cells) != 2 || len(pt.Cells[0]) != 3 || len(pt.Cells[1]) != 3 {
			t.Fatalf("cells shape %+v", pt.Cells)
		}
		// Byte identity is not expected here: finalizeRawTableRow added the
		// trailing pipes needed to keep the empty last cells parseable. The
		// reverse move must still recover the same table shape/values.
		d2 := markdown.Parse(got)
		edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 2, 1)
		if !ok {
			t.Fatal("reverse move refused")
		}
		backPT := parseTableSource(t, apply(d2.Src(), edits2), 2, 3)
		if backPT.Rows[0][0] != "a" || backPT.Rows[0][1] != "" || backPT.Rows[0][2] != "c" ||
			backPT.Rows[1][0] != "1" || backPT.Rows[1][1] != "" || backPT.Rows[1][2] != "3" {
			t.Fatalf("reverse no-trailing rows parsed %+v", backPT.Rows)
		}
	})

	t.Run("no trailing pipe body explicit empty moved to last", func(t *testing.T) {
		const src = "| a | b | c |\n| --- | --- | --- |\n| 1 |  | 3\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.MoveTableColumn(d, tab, 1, 2)
		if !ok {
			t.Fatal("move refused")
		}
		got := apply(d.Src(), edits)
		want := "| a | c | b |\n| --- | --- | --- |\n| 1 | 3 | |\n"
		if got != want {
			t.Fatalf("no-trailing body move:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 3)
		if pt.Rows[0][0] != "a" || pt.Rows[0][1] != "c" || pt.Rows[0][2] != "b" ||
			pt.Rows[1][0] != "1" || pt.Rows[1][1] != "3" || pt.Rows[1][2] != "" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
	})
}

func TestMoveTableColumnTrailingBackslash(t *testing.T) {
	t.Run("moves into compact slot with safe space", func(t *testing.T) {
		const src = "|x\\ |y|\n|---|---|\n|1|2|\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.MoveTableColumn(d, tab, 0, 1)
		if !ok {
			t.Fatal("move refused")
		}
		got := apply(d.Src(), edits)
		want := "|y |x\\ |\n|---|---|\n|2|1|\n"
		if got != want {
			t.Fatalf("backslash move:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if pt.Rows[0][0] != "y" || pt.Rows[0][1] != "x\\" || pt.Rows[1][0] != "2" || pt.Rows[1][1] != "1" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
		// The compact target gained a safe padding space before its trailing
		// pipe; reverse movement restores the table shape/values, not bytes.
		d2 := markdown.Parse(got)
		edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 1, 0)
		if !ok {
			t.Fatal("reverse move refused")
		}
		backPT := parseTableSource(t, apply(d2.Src(), edits2), 2, 2)
		if backPT.Rows[0][0] != "x\\" || backPT.Rows[0][1] != "y" || backPT.Rows[1][0] != "1" || backPT.Rows[1][1] != "2" {
			t.Fatalf("reverse backslash rows parsed %+v", backPT.Rows)
		}
	})

	t.Run("padded backslash slots roundtrip exact", func(t *testing.T) {
		const src = "|x\\ |y |\n|---|---|\n|1|2|\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.MoveTableColumn(d, tab, 0, 1)
		if !ok {
			t.Fatal("move refused")
		}
		got := apply(d.Src(), edits)
		want := "|y |x\\ |\n|---|---|\n|2|1|\n"
		if got != want {
			t.Fatalf("padded backslash move:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if pt.Rows[0][0] != "y" || pt.Rows[0][1] != "x\\" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
		d2 := markdown.Parse(got)
		edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 1, 0)
		if !ok {
			t.Fatal("reverse move refused")
		}
		if back := apply(d2.Src(), edits2); back != src {
			t.Fatalf("reverse move not byte-identical:\ngot  %q\nwant %q", back, src)
		}
	})

	t.Run("EOF last cell backslash roundtrip exact", func(t *testing.T) {
		const src = "| a | x\\\n| --- | --- |\n| 1 | 2 |\n"
		d, tab := tableOf(t, src)
		edits, ok := editing.MoveTableColumn(d, tab, 1, 0)
		if !ok {
			t.Fatal("move refused")
		}
		got := apply(d.Src(), edits)
		want := "| x\\ | a\n| --- | --- |\n| 2 | 1 |\n"
		if got != want {
			t.Fatalf("EOF backslash move:\ngot  %q\nwant %q", got, want)
		}
		pt := parseTableSource(t, got, 2, 2)
		if pt.Rows[0][0] != "x\\" || pt.Rows[0][1] != "a" || pt.Rows[1][0] != "2" || pt.Rows[1][1] != "1" {
			t.Fatalf("rows parsed %+v", pt.Rows)
		}
		d2 := markdown.Parse(got)
		edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 0, 1)
		if !ok {
			t.Fatal("reverse move refused")
		}
		if back := apply(d2.Src(), edits2); back != src {
			t.Fatalf("reverse move not byte-identical:\ngot  %q\nwant %q", back, src)
		}
	})
}

func TestClearTableCellsTrailingBackslashNeighbor(t *testing.T) {
	const src = "|x\\ |y|\n|---|---|\n|1|2|\n"
	d, tab := tableOf(t, src)
	edits, ok := editing.ClearTableCells(d, tab, 0, 1, 0, 1)
	if !ok {
		t.Fatal("clear refused")
	}
	got := apply(d.Src(), edits)
	want := "|x\\ ||\n|---|---|\n|1|2|\n"
	if got != want {
		t.Fatalf("clear next to backslash:\ngot  %q\nwant %q", got, want)
	}
	pt := parseTableSource(t, got, 2, 2)
	if pt.Rows[0][0] != "x\\" || pt.Rows[0][1] != "" || pt.Rows[1][0] != "1" || pt.Rows[1][1] != "2" {
		t.Fatalf("rows parsed %+v", pt.Rows)
	}
}

func TestMoveTableColumnCompactShortRowRoundtrip(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "compact short row without trailing pipe",
			src:  "| a | b | c |\n| --- | --- | --- |\n|1|2\n",
			want: "| b | a | c |\n| --- | --- | --- |\n|2|1\n",
		},
		{
			name: "compact short row with trailing pipe",
			src:  "| a | b | c |\n| --- | --- | --- |\n|1|2|\n",
			want: "| b | a | c |\n| --- | --- | --- |\n|2|1|\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d, tab := tableOf(t, tc.src)
			edits, ok := editing.MoveTableColumn(d, tab, 0, 1)
			if !ok {
				t.Fatal("move refused")
			}
			got := apply(d.Src(), edits)
			if got != tc.want {
				t.Fatalf("compact short-row move:\ngot  %q\nwant %q", got, tc.want)
			}
			pt := parseTableSource(t, got, 2, 3)
			if pt.Rows[0][0] != "b" || pt.Rows[0][1] != "a" || pt.Rows[0][2] != "c" ||
				pt.Rows[1][0] != "2" || pt.Rows[1][1] != "1" || pt.Rows[1][2] != "" {
				t.Fatalf("rows parsed %+v", pt.Rows)
			}
			if len(pt.Cells) != 2 || len(pt.Cells[1]) != 3 {
				t.Fatalf("cells shape %+v", pt.Cells)
			}
			d2 := markdown.Parse(got)
			edits2, ok := editing.MoveTableColumn(d2, d2.Tables()[0], 1, 0)
			if !ok {
				t.Fatal("reverse move refused")
			}
			back := apply(d2.Src(), edits2)
			if back != tc.src {
				t.Fatalf("reverse move not byte-identical:\ngot  %q\nwant %q", back, tc.src)
			}
			backPT := parseTableSource(t, back, 2, 3)
			if backPT.Rows[1][0] != "1" || backPT.Rows[1][1] != "2" || backPT.Rows[1][2] != "" {
				t.Fatalf("reverse rows parsed %+v", backPT.Rows)
			}
		})
	}
}
