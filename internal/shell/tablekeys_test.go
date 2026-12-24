package shell

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

const tableKeysSrc = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"

func shiftClickTableCell(t *testing.T, tr *ui.Tester, label string) {
	t.Helper()
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click(label); err != nil {
		t.Fatalf("shift click %q: %v", label, err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
}

func tableKeysApp(t *testing.T, src string) (*App, *ui.Tester) {
	t.Helper()
	a, tr := mountedTableApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	return a, tr
}

func requireTableSelectionValid(t *testing.T, a *App) *tableSelection {
	t.Helper()
	if a.tableSel == nil {
		t.Fatal("table selection is nil")
	}
	if !a.tableSelectionValid() {
		t.Fatalf("table selection is not live: %+v (cell=%v sourceMode=%v docVersion=%d selectionVersion=%d)",
			a.tableSel, a.cell, a.sourceMode, a.Document().Version(), a.tableSel.version)
	}
	return a.tableSel
}

func requireTableFocus(t *testing.T, a *App, row, col int) {
	t.Helper()
	s := requireTableSelectionValid(t, a)
	want := tableCursor{table: 0, row: row, col: col}
	if s.focus != want {
		t.Fatalf("table focus = %+v, want %+v", s.focus, want)
	}
}

func requireTableAnchor(t *testing.T, a *App, row, col int) {
	t.Helper()
	s := requireTableSelectionValid(t, a)
	want := tableCursor{table: 0, row: row, col: col}
	if s.anchor != want {
		t.Fatalf("table anchor = %+v, want %+v", s.anchor, want)
	}
}

func requireTableBounds(t *testing.T, a *App, r0, c0, r1, c1 int) {
	t.Helper()
	s := requireTableSelectionValid(t, a)
	got0, got1, got2, got3 := s.bounds()
	if got0 != r0 || got1 != c0 || got2 != r1 || got3 != c1 {
		t.Fatalf("table bounds = %d,%d..%d,%d, want %d,%d..%d,%d",
			got0, got1, got2, got3, r0, c0, r1, c1)
	}
}

func requireTableSourceUntouched(t *testing.T, a *App, src string, version uint64) {
	t.Helper()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q, want %q", got, src)
	}
	if got := a.Document().Version(); got != version {
		t.Fatalf("source version changed from %d to %d", version, got)
	}
	if a.Document().Modified() {
		t.Fatal("table keyboard navigation marked the document modified")
	}
}

func TestTableKeyboardArrowNavigation(t *testing.T) {
	a, tr := tableKeysApp(t, tableKeysSrc)
	src := a.Document().Buffer().String()
	version := a.Document().Version()
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	shiftClickTableCell(t, tr, "2")
	requireTableFocus(t, a, 1, 1)
	requireTableAnchor(t, a, 1, 1)

	tr.Key(0, ui.KeyRight)
	requireTableFocus(t, a, 1, 2)
	requireTableAnchor(t, a, 1, 2)
	requireTableBounds(t, a, 1, 2, 1, 2)

	tr.Key(0, ui.KeyDown)
	requireTableFocus(t, a, 2, 2)
	tr.Key(0, ui.KeyLeft)
	requireTableFocus(t, a, 2, 1)
	tr.Key(0, ui.KeyUp)
	requireTableFocus(t, a, 1, 1)
	if a.cell != nil {
		t.Fatal("arrow navigation opened a cell editor")
	}
	requireTableSourceUntouched(t, a, src, version)
}

func TestTableKeyboardShiftExtendAndClamp(t *testing.T) {
	a, tr := tableKeysApp(t, tableKeysSrc)
	src := a.Document().Buffer().String()
	version := a.Document().Version()
	shiftClickTableCell(t, tr, "2")
	requireTableFocus(t, a, 1, 1)

	tr.Key(ui.Shift, ui.KeyRight)
	requireTableAnchor(t, a, 1, 1)
	requireTableFocus(t, a, 1, 2)
	requireTableBounds(t, a, 1, 1, 1, 2)

	tr.Key(ui.Shift, ui.KeyDown)
	requireTableAnchor(t, a, 1, 1)
	requireTableFocus(t, a, 2, 2)
	requireTableBounds(t, a, 1, 1, 2, 2)

	// Shift navigation clamps at the table edges instead of leaving it.
	for i := 0; i < 5; i++ {
		tr.Key(ui.Shift, ui.KeyRight)
		tr.Key(ui.Shift, ui.KeyDown)
	}
	requireTableAnchor(t, a, 1, 1)
	requireTableFocus(t, a, 2, 2)
	requireTableBounds(t, a, 1, 1, 2, 2)

	for i := 0; i < 6; i++ {
		tr.Key(ui.Shift, ui.KeyLeft)
		tr.Key(ui.Shift, ui.KeyUp)
	}
	requireTableAnchor(t, a, 1, 1)
	requireTableFocus(t, a, 0, 0)
	requireTableBounds(t, a, 0, 0, 1, 1)

	// Without Shift the range collapses to the moved focus cell.
	tr.Key(0, ui.KeyRight)
	requireTableAnchor(t, a, 0, 1)
	requireTableFocus(t, a, 0, 1)
	requireTableBounds(t, a, 0, 1, 0, 1)
	for i := 0; i < 4; i++ {
		tr.Key(0, ui.KeyLeft)
		tr.Key(0, ui.KeyUp)
	}
	requireTableAnchor(t, a, 0, 0)
	requireTableFocus(t, a, 0, 0)
	requireTableSourceUntouched(t, a, src, version)
}

func TestTableKeyboardTabHomeEndAndSelectAll(t *testing.T) {
	a, tr := tableKeysApp(t, tableKeysSrc)
	src := a.Document().Buffer().String()
	version := a.Document().Version()
	shiftClickTableCell(t, tr, "2")
	requireTableFocus(t, a, 1, 1)

	tr.Key(0, ui.KeyTab)
	requireTableFocus(t, a, 1, 2)
	requireTableAnchor(t, a, 1, 2)
	// Tab is bounded to the row: at the last column it stays there.
	tr.Key(0, ui.KeyTab)
	requireTableFocus(t, a, 1, 2)
	tr.Key(ui.Shift, ui.KeyTab)
	requireTableFocus(t, a, 1, 1)

	tr.Key(0, ui.KeyHome)
	requireTableFocus(t, a, 1, 0)
	tr.Key(0, ui.KeyEnd)
	requireTableFocus(t, a, 1, 2)
	tr.Key(ui.Shift, ui.KeyHome)
	requireTableAnchor(t, a, 1, 2)
	requireTableFocus(t, a, 1, 0)
	requireTableBounds(t, a, 1, 0, 1, 2)
	tr.Key(0, ui.KeyHome)
	requireTableFocus(t, a, 1, 0)
	requireTableAnchor(t, a, 1, 0)

	tr.Key(ui.Cmd, ui.KeyA)
	requireTableAnchor(t, a, 0, 0)
	requireTableFocus(t, a, 2, 2)
	requireTableBounds(t, a, 0, 0, 2, 2)

	// The platform Select All command takes the same table-scoped route.
	tr.Key(0, ui.KeyUp)
	requireTableFocus(t, a, 1, 2)
	if !a.onInput(editor.InputEvent{Kind: editor.InputCommand, Text: "selectAll"}) {
		t.Fatal("InputCommand selectAll was not consumed by the table selection")
	}
	requireTableBounds(t, a, 0, 0, 2, 2)
	requireTableSourceUntouched(t, a, src, version)
}

func TestTableKeyboardEnterOpensCellAndEscapeClears(t *testing.T) {
	a, tr := tableKeysApp(t, tableKeysSrc)
	src := a.Document().Buffer().String()
	version := a.Document().Version()
	shiftClickTableCell(t, tr, "2")
	tr.Key(ui.Shift, ui.KeyDown)
	requireTableFocus(t, a, 2, 1)

	tr.Key(0, ui.KeyEnter)
	if a.tableSel != nil {
		t.Fatalf("Enter left the table selection: %+v", a.tableSel)
	}
	if a.cell == nil || *a.cell != (tableCursor{table: 0, row: 2, col: 1}) {
		t.Fatalf("Enter active cell = %+v, want row 2 col 1", a.cell)
	}
	if got := len(a.State().Blocks()); got != 1 {
		t.Fatalf("Enter dropped the rendered grid: %d blocks", got)
	}
	requireTableSourceUntouched(t, a, src, version)

	// Escape from the active cell leaves a one-cell grid selection at it, so
	// keyboard navigation continues; a second Escape clears the selection.
	tr.Key(0, ui.KeyEscape)
	if a.cell != nil {
		t.Fatalf("Escape left a cell active: %+v", a.cell)
	}
	requireTableFocus(t, a, 2, 1)
	requireTableAnchor(t, a, 2, 1)
	if !a.State().Focused() {
		t.Fatal("Escape from a cell did not return the keyboard to the editor")
	}
	if got := a.Status(); !strings.Contains(got, "Table selection") {
		t.Fatalf("Escape from a cell did not show the table selection hint: %q", got)
	}
	tr.Key(0, ui.KeyLeft)
	requireTableFocus(t, a, 2, 0)
	requireTableSourceUntouched(t, a, src, version)

	tr.Key(0, ui.KeyEscape)
	if a.tableSel != nil {
		t.Fatalf("Escape did not clear the table selection: %+v", a.tableSel)
	}
	if !a.State().Focused() {
		t.Fatal("Escape from a table selection did not focus the editor")
	}
	requireTableSourceUntouched(t, a, src, version)
}

func TestTableKeyboardCopyDeleteAndUndo(t *testing.T) {
	a, tr := tableKeysApp(t, tableKeysSrc)
	// Start from an active cell: Escape leaves a one-cell grid selection.
	if err := tr.Click("2"); err != nil {
		t.Fatalf("click cell 2: %v", err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	requireTableFocus(t, a, 1, 1)
	tr.Key(ui.Shift, ui.KeyDown)
	requireTableBounds(t, a, 1, 1, 2, 1)
	version := a.Document().Version()
	tr.Key(ui.Cmd, ui.KeyC)
	if got, want := tr.Clipboard(), "2\n5"; got != want {
		t.Fatalf("keyboard selection copy = %q, want %q", got, want)
	}
	if a.Document().Version() != version || a.Document().Buffer().String() != tableKeysSrc {
		t.Fatal("copying a keyboard selection changed the source")
	}
	tr.Key(0, ui.KeyDelete)
	want := "| a | b | c |\n| --- | --- | --- |\n| 1 |  | 3 |\n| 4 |  | 6 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("keyboard selection delete:\ngot  %q\nwant %q", got, want)
	}
	if a.tableSel != nil {
		t.Fatalf("delete left a table selection: %+v", a.tableSel)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != tableKeysSrc {
		t.Fatalf("undo after keyboard selection delete left %q, want %q", got, tableKeysSrc)
	}
}

func TestTableKeyboardStaleSelectionAndDocumentArrows(t *testing.T) {
	t.Run("stale selection drops and document arrow falls through", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nafter\n"
		a, tr := tableKeysApp(t, src)
		caret := strings.Index(src, "after") + 1
		a.State().Select(caret, caret)
		a.Apply()
		tr.Frame()
		before := a.State().Selection()
		a.tableSel = staleSelection(a)
		tr.Key(0, ui.KeyRight)
		if a.tableSel != nil {
			t.Fatalf("stale table selection survived an arrow key: %+v", a.tableSel)
		}
		if got := a.State().Selection(); got == before {
			t.Fatalf("document arrow key did not fall through after stale selection: %+v", got)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("stale-selection arrow changed source: %q", got)
		}
	})

	t.Run("moving the document selection drops a keyboard-started selection", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
		a, tr := tableKeysApp(t, src)
		if err := tr.Click("1"); err != nil {
			t.Fatalf("click 1: %v", err)
		}
		tr.Frame()
		tr.Key(0, ui.KeyEscape)
		requireTableFocus(t, a, 1, 0)
		caret := strings.Index(src, "end") + 3
		a.State().Select(caret, caret)
		a.Apply()
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("table selection survived a document selection change: %+v", a.tableSel)
		}
	})

	t.Run("no table selection leaves document arrows and select-all alone", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
		a, tr := tableKeysApp(t, src)
		caret := strings.Index(src, "end") + 3
		a.State().Select(caret, caret)
		a.Apply()
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("unexpected table selection: %+v", a.tableSel)
		}
		tr.Key(0, ui.KeyLeft)
		if a.tableSel != nil {
			t.Fatalf("document arrow created a table selection: %+v", a.tableSel)
		}
		if got := a.State().Selection(); got.Anchor != caret-1 || got.Head != caret-1 {
			t.Fatalf("document Left moved selection to %+v, want collapsed at %d", got, caret-1)
		}
		tr.Key(ui.Cmd, ui.KeyA)
		if a.tableSel != nil {
			t.Fatalf("document select-all created a table selection: %+v", a.tableSel)
		}
		if got := a.State().Selection(); got.Start() == got.End() {
			t.Fatalf("document select-all left an empty selection: %+v", got)
		}
	})
}

func TestTableKeyboardScrollsFocusIntoView(t *testing.T) {
	t.Run("tall table scrolls vertically", func(t *testing.T) {
		var b strings.Builder
		b.WriteString("| h1 | h2 |\n| --- | --- |\n")
		for i := 1; i <= 30; i++ {
			fmt.Fprintf(&b, "| r%d | v%d |\n", i, i)
		}
		b.WriteString("\nend\n")
		src := b.String()
		a, tr := tableKeysApp(t, src)
		version := a.Document().Version()
		// Tables start expanded; collapse this one so keyboard focus scrolls
		// inside the clamped grid.
		a.State().ScrollTo(0)
		tr.Frame()
		tr.Frame()
		if err := tr.Click("Collapse table"); err != nil {
			t.Fatalf("collapse tall table: %v", err)
		}
		tr.Frame()
		tr.Frame()
		shiftClickTableCell(t, tr, "r1")
		requireTableFocus(t, a, 1, 0)
		tbl := a.parsed.Tables()[0]
		scroll := a.tableScrollFor(tbl.First)
		for i := 0; i < 20; i++ {
			tr.Key(0, ui.KeyDown)
		}
		requireTableFocus(t, a, 21, 0)
		if got := scroll.Y(); got <= 0 {
			t.Fatalf("tall table focus did not scroll vertically: Y=%v MaxY=%v", got, scroll.MaxY())
		}
		requireTableSourceUntouched(t, a, src, version)
	})

	t.Run("wide table scrolls horizontally", func(t *testing.T) {
		var head, delim, body, row strings.Builder
		for c := 1; c <= 12; c++ {
			if c > 1 {
				head.WriteString(" | ")
				delim.WriteString(" | ")
				body.WriteString(" | ")
			}
			fmt.Fprintf(&head, "c%d", c)
			delim.WriteString("---")
			fmt.Fprintf(&body, "v%d", c)
		}
		row.WriteString("| " + head.String() + " |\n")
		row.WriteString("| " + delim.String() + " |\n")
		row.WriteString("| " + body.String() + " |\n\nend\n")
		src := row.String()
		a, tr := tableKeysApp(t, src)
		version := a.Document().Version()
		shiftClickTableCell(t, tr, "v1")
		requireTableFocus(t, a, 1, 0)
		tbl := a.parsed.Tables()[0]
		scroll := a.tableScrollFor(tbl.First)
		if scroll.MaxX() <= 0 {
			t.Fatalf("wide table has no horizontal scroll: MaxX=%v", scroll.MaxX())
		}
		for i := 0; i < 11; i++ {
			tr.Key(0, ui.KeyRight)
		}
		requireTableFocus(t, a, 1, 11)
		if got := scroll.X(); got <= 0 {
			t.Fatalf("wide table focus did not scroll horizontally: X=%v MaxX=%v", got, scroll.MaxX())
		}
		requireTableSourceUntouched(t, a, src, version)
	})
}
