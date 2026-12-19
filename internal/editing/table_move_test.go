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
	if got, want := apply(noNL, edits), "| a | b |\n| --- | --- |\n| 3 | 4 |\n| 1 | 2 |"; got != want {
		t.Fatalf("EOF row move = %q, want %q", got, want)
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
	if got, want := apply(three, edits), "| b | c | a |\n| :---: | ---: | :--- |\n| 2 | 3 | 1 |\n\n"; got != want {
		t.Fatalf("three-column move:\n%s\nwant:\n%s", got, want)
	}

	const quoted = "> | a | b |\n> | --- | --- |\n> | 1 | 2 |\n"
	d, tab = tableOf(t, quoted)
	edits, ok = editing.MoveTableColumn(d, tab, 0, 1)
	if !ok {
		t.Fatal("move quoted column refused")
	}
	if got, want := apply(quoted, edits), "> | b | a |\n> | --- | --- |\n> | 2 | 1 |\n"; got != want {
		t.Fatalf("quoted move:\n%s\nwant:\n%s", got, want)
	}

	const bare = "a | b\n--- | ---\n1 | 2\n"
	d, tab = tableOf(t, bare)
	edits, ok = editing.MoveTableColumn(d, tab, 0, 1)
	if !ok {
		t.Fatal("move bare column refused")
	}
	if got, want := apply(bare, edits), "b | a\n--- | ---\n2 | 1\n"; got != want {
		t.Fatalf("bare move = %q, want %q", got, want)
	}

	for _, bad := range [][2]int{{0, 0}, {-1, 0}, {0, 2}, {1, 2}} {
		if _, ok := editing.MoveTableColumn(d, tab, bad[0], bad[1]); ok {
			t.Errorf("MoveTableColumn(%d,%d) should be refused", bad[0], bad[1])
		}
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
