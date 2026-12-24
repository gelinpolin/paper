package shell_test

import (
	"fmt"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/shell"
)

const interactiveTable = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"

func TestTableClickKeepsGridAndEditsOneCell(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	if got := len(a.State().Blocks()); got != 1 {
		t.Fatalf("clicking the table replaced the grid with source: %d blocks", got)
	}
	if got := a.Document().Buffer().String(); got != interactiveTable {
		t.Fatalf("clicking changed the source: %q", got)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("cell field did not take the focus: %+v", tr.Access().Nodes)
	}
	tr.Type("X")
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1X | 2 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("source after typing:\ngot  %q\nwant %q", got, want)
	}
	if got := len(a.State().Blocks()); got != 1 || !a.State().Blocks()[0].Interactive {
		t.Fatalf("typing in a cell dropped the interactive grid: %+v", a.State().Blocks())
	}
}

func TestTableTabMovesCellsAndAppendsRow(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyTab)
	if !tr.Focused("Row 2, column 2") {
		t.Fatalf("Tab did not move to the next cell")
	}
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1 | 2 |\n|  |  |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("Tab on the last cell did not append a row:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 3, column 1") {
		t.Logf("texts=%v", tr.Texts())
		t.Logf("access=%+v", tr.Access().Nodes)
		t.Fatalf("Tab onto the new row did not focus its first cell")
	}
	tr.Type("3")
	tr.Frame()
	want = "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 3 |  |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("typing in the appended row:\ngot  %q\nwant %q", got, want)
	}
	tr.Key(ui.Shift, ui.KeyTab)
	if !tr.Focused("Row 2, column 2") {
		t.Fatalf("Shift+Tab did not move back one cell")
	}
}

func TestTableEnterMovesDownAndAddsRow(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("a"); err != nil {
		t.Fatalf("click header: %v", err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyEnter)
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("Enter did not move to the cell below")
	}
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1 | 2 |\n|  |  |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("Enter on the last row did not add a row:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 3, column 1") {
		t.Logf("texts=%v", tr.Texts())
		t.Fatalf("Enter did not focus the new cell")
	}
}

func TestTableContextMenuInsertsAndAligns(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	r, ok := tr.Find("2")
	if !ok {
		t.Fatal("no cell 2")
	}
	tr.RightClickAt(r.Center())
	if menu := tr.Menu(); !strings.Contains(strings.Join(menu, "|"), "Insert row above") {
		t.Fatalf("table context menu %v", menu)
	}
	if err := tr.ChooseMenuItem("Insert row below"); err != nil {
		t.Fatalf("insert row below: %v", err)
	}
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1 | 2 |\n|  |  |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("context insert row below:\ngot  %q\nwant %q", got, want)
	}
	if got := len(a.State().Blocks()); got != 1 {
		t.Fatalf("context edit left the grid: %d blocks", got)
	}
	r, ok = tr.Find("1")
	if !ok {
		t.Fatal("no cell 1")
	}
	tr.RightClickAt(r.Center())
	if err := tr.ChooseMenuItem("Alignment", "Right"); err != nil {
		t.Fatalf("align right: %v", err)
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); !strings.Contains(got, "| ---: | --- |") {
		t.Fatalf("alignment source %q", got)
	}
}

func TestTableToolbarButtons(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if !tr.HasText("+ Row") || !tr.HasText("+ Column") {
		t.Fatalf("table toolbar missing: %v", tr.Texts())
	}
	if err := tr.Click("Add row"); err != nil {
		t.Fatalf("add row: %v", err)
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 1 | 2 |\n|  |  |\n\nend\n"; got != want {
		t.Fatalf("toolbar add row:\ngot  %q\nwant %q", got, want)
	}
	if err := tr.Click("Add column"); err != nil {
		t.Fatalf("add column: %v", err)
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); !strings.HasPrefix(got, "| a | b |  |\n| --- | --- | --- |") {
		t.Fatalf("toolbar add column source %q", got)
	}
}

func TestTableCellSanitizesPipeAndCJK(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.Type("中")
	tr.Type("|")
	tr.Type("文")
	tr.Frame()
	got := a.Document().Buffer().String()
	if !strings.Contains(got, `| 1中\|文 | 2 |`) {
		t.Fatalf("cell source %q", got)
	}
	if ts := markdown.Parse(got).Tables(); len(ts) != 1 || ts[0].Columns() != 2 {
		t.Fatalf("table column count after pipe: %+v\n%s", ts, got)
	}
}

func TestTableCellCJKIMEComposition(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.Compose("中文", 2)
	tr.Type("中文")
	tr.Frame()
	if got := a.Document().Buffer().String(); !strings.Contains(got, "| 1中文 | 2 |") {
		t.Fatalf("cell source after CJK IME commit %q", got)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("CJK IME commit left the cell field: %v", tr.Texts())
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != interactiveTable {
		t.Fatalf("one undo after CJK IME commit left %q", got)
	}
}

func TestTableCellUndoAndEscape(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.Type("Z")
	tr.Frame()
	if got := a.Document().Buffer().String(); !strings.Contains(got, "| 1Z | 2 |") {
		t.Fatalf("typed source %q", got)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != interactiveTable {
		t.Fatalf("undo in a cell left %q", got)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("undo left the cell field")
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if !a.State().Focused() {
		t.Fatalf("Escape did not return the keyboard to the editor")
	}
	if got := len(a.State().Blocks()); got != 1 {
		t.Fatalf("Escape removed the grid: %d blocks", got)
	}
}

func TestTableOutsideClickLeavesCellEditing(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	er, ok := tr.Find("Code editor")
	if !ok {
		t.Fatal("no editor box")
	}
	end := strings.Index(interactiveTable, "end")
	r, ok := a.State().Rect(end + 3)
	if !ok {
		t.Fatal("no caret rect for the paragraph after the table")
	}
	tr.ClickAt(ui.Point{X: er.X + r.X + 1, Y: er.Y + r.Y + r.H/2})
	tr.Frame()
	if !a.State().Focused() {
		t.Fatalf("clicking the editor did not take the keyboard back")
	}
	tr.Type("!")
	tr.Frame()
	if got := a.Document().Buffer().String(); !strings.HasSuffix(got, "end!\n") {
		t.Fatalf("typing after leaving the table went to %q", got)
	}
}

func TestTableShiftEnterInsertsLineBreak(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.Key(ui.Shift, ui.KeyEnter)
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 1<br> | 2 |\n\nend\n"; got != want {
		t.Fatalf("Shift+Enter line break:\ngot  %q\nwant %q", got, want)
	}
	tr.Type("x")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 1<br>x | 2 |\n\nend\n"; got != want {
		t.Fatalf("typing after the break went before it:\ngot  %q\nwant %q", got, want)
	}
}

func TestTableAtDocumentStartGridAndTypingEntersCell(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if a.State().Cursor() != 0 {
		t.Fatalf("initial caret %d", a.State().Cursor())
	}
	if got := len(a.State().Blocks()); got != 1 {
		t.Fatalf("a document starting with a table does not show its grid: %d blocks", got)
	}
	tr.Type("X")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| Xa | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"; got != want {
		t.Fatalf("typing at the start of a table:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 1, column 1") {
		t.Fatalf("typing did not enter the first cell")
	}
}

func TestTableArrowKeysEnterFromAdjacentLines(t *testing.T) {
	const src = "before\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n\nafter\n"
	a, tr := blockApp(t, src)
	lineStart := strings.Index(src, "\n\n") + 1
	a.State().Select(lineStart, lineStart)
	a.Apply()
	tr.Frame()
	tr.Key(0, ui.KeyDown)
	if !tr.Focused("Row 1, column 1") {
		t.Fatalf("Down above a table did not enter its first cell")
	}
	if got := len(a.State().Blocks()); got != 1 {
		t.Fatalf("entering by arrow lost the grid: %d blocks", got)
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	// Move the editor caret to the blank line after the table and press Up.
	after := strings.Index(src, "after")
	a.State().Select(after-1, after-1)
	a.Apply()
	tr.Frame()
	tr.Key(0, ui.KeyUp)
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("Up below a table did not enter its last row")
	}
}

func TestTableRendersInlineMarkdownInInactiveCells(t *testing.T) {
	const src = "| **粗体** | a \\| b |\n| --- | --- |\n| 1 | 2 |\n\nafter\n"
	_, tr := blockApp(t, src)
	if !tr.HasText("粗体") || !tr.HasText("a | b") {
		t.Fatalf("inactive cells do not show rendered inline text: %v", tr.Texts())
	}
	if tr.HasText("**粗体**") || tr.HasText(`a \| b`) {
		t.Fatalf("inactive cells still show Markdown syntax: %v", tr.Texts())
	}
}

func TestTableToolbarDeletesRowAndColumn(t *testing.T) {
	const src = "| h1 | h2 |\n| --- | --- |\n| a | b |\n| c | d |\n\nend\n"
	a, tr := blockApp(t, src)
	if err := tr.Click("b"); err != nil {
		t.Fatalf("click b: %v", err)
	}
	tr.Frame()
	if !tr.Focused("Row 2, column 2") {
		t.Fatalf("clicked cell focus: %v", tr.Texts())
	}
	if err := tr.Click("Delete row"); err != nil {
		t.Fatalf("delete row: %v", err)
	}
	tr.Frame()
	want := "| h1 | h2 |\n| --- | --- |\n| c | d |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("toolbar delete row:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 2, column 2") {
		t.Fatalf("delete row did not keep the next cell active")
	}
	if err := tr.Click("Delete column"); err != nil {
		t.Fatalf("delete column: %v", err)
	}
	tr.Frame()
	want = "| h1 |\n| --- |\n| c |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("toolbar delete column:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("delete column did not keep the cell left of it active")
	}
}

// Holding Shift or Ctrl in a cell must not leave the cell: modifier key
// downs reach the editor even while the cell field owns the keyboard.
func TestTableModifierKeysStayInCell(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	for _, mod := range []ui.Modifiers{ui.Shift, ui.Ctrl, ui.Cmd, ui.Alt} {
		tr.Key(mod, ui.KeyUnknown)
		tr.Frame()
		if !tr.Focused("Row 2, column 1") {
			t.Fatalf("holding modifier %v left the cell field", mod)
		}
	}
	tr.Key(ui.Shift, ui.Key1)
	tr.Frame()
	if !tr.Focused("Row 2, column 1") {
		t.Fatal("Shift+1 left the cell field")
	}
	if got := len(a.State().Blocks()); got != 1 || !a.State().Blocks()[0].Interactive {
		t.Fatalf("Shift+1 dropped the interactive grid: %+v", a.State().Blocks())
	}
	tr.Type("!")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 1! | 2 |\n\nend\n"; got != want {
		t.Fatalf("a Shift-produced symbol did not reach the cell:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatal("typing the symbol lost the cell field")
	}
}

func TestTableBoldShortcutEditsCellNotEditor(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.Type("X")
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyB)
	tr.Frame()
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("Cmd+B left the cell field: %v", tr.Texts())
	}
	tr.Type("Y")
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1X**Y** | 2 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("Cmd+B in a cell:\ngot  %q\nwant %q", got, want)
	}
}

func TestTableStrikethroughShortcutEditsCellNotEditor(t *testing.T) {
	// Typora's Strike chord (Alt+Shift+5 on Linux/Windows, Ctrl+Shift+` on macOS).
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.Type("X")
	tr.Frame()
	if runtime.GOOS == "darwin" {
		tr.Key(ui.Ctrl|ui.Shift, ui.KeyBackquote)
	} else {
		tr.Key(ui.Alt|ui.Shift, ui.Key5)
	}
	tr.Frame()
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("Typora Strike shortcut left the cell field: %v", tr.Texts())
	}
	tr.Type("Y")
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1X~~Y~~ | 2 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("Typora Strike shortcut in a cell:\ngot  %q\nwant %q", got, want)
	}
}

func TestTableStaleHoverDoesNotOfferTableMenuOnText(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nbetween\n\n| c | d |\n| --- | --- |\n| 3 | 4 |\n\nend\n"
	a, tr := blockApp(t, src)
	r, ok := tr.Find("1")
	if !ok {
		t.Fatal("no first table cell")
	}
	tr.RightClickAt(r.Center())
	if err := tr.ChooseMenuItem("Delete table"); err != nil {
		t.Fatalf("delete first table: %v", err)
	}
	tr.Frame()
	er, ok := tr.Find("Code editor")
	if !ok {
		t.Fatal("no editor")
	}
	cur := a.Document().Buffer().String()
	off := strings.Index(cur, "between") + 1
	cr, ok := a.State().Rect(off)
	if !ok {
		t.Fatal("no rect for between")
	}
	tr.RightClickAt(ui.Point{X: er.X + cr.X + 1, Y: er.Y + cr.Y + cr.H/2})
	menu := strings.Join(tr.Menu(), "|")
	if strings.Contains(menu, "Delete table") || strings.Contains(menu, "Insert row above") {
		t.Fatalf("stale table menu on plain text: %v", tr.Menu())
	}
}

func TestTableFocusLeavesToOutlineEndsCell(t *testing.T) {
	const src = "# Head\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a, tr := blockApp(t, src)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	a.ToggleOutline()
	tr.Frame()
	if err := tr.Click("Head"); err != nil {
		t.Fatalf("click outline: %v", err)
	}
	tr.Frame()
	tr.Type("X")
	tr.Frame()
	if tr.Focused("Row 2, column 1") {
		t.Fatalf("typing after the outline kept the cell field: %v", tr.Texts())
	}
	if !a.State().Focused() {
		t.Fatal("the editor did not take the keyboard after the outline click")
	}
	if got := a.Document().Buffer().String(); !strings.Contains(got, "| 1 | 2 |") {
		t.Fatalf("the table source changed after leaving to the outline: %q", got)
	}
}

func TestTableEndBoundaryTypingUsesLastCell(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Type("X")
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1 | 2X |"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("typing at a table's end boundary:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 2, column 2") {
		t.Fatalf("end boundary did not edit the last cell: %v", tr.Texts())
	}
}

func TestTablePasteNewlinesBecomeBreaks(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.SetClipboard("a\nb")
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 1a<br>b | 2 |\n\nend\n"; got != want {
		t.Fatalf("pasting a line break into a cell:\ngot  %q\nwant %q", got, want)
	}
}

func TestTablePipeLessToolbarAddsValidRow(t *testing.T) {
	const src = "a | b\n--- | ---\n1 | 2\n\nend\n"
	a, tr := blockApp(t, src)
	if err := tr.Click("Add row"); err != nil {
		t.Fatalf("add row: %v", err)
	}
	tr.Frame()
	got := a.Document().Buffer().String()
	ts := markdown.Parse(got).Tables()
	if len(ts) != 1 || len(ts[0].Rows) != 3 || ts[0].Columns() != 2 {
		t.Fatalf("pipe-less toolbar add row left an invalid table: %+v\n%q", ts, got)
	}
	if strings.Contains(got, "\n | \n") {
		t.Fatalf("pipe-less add row left a stray row: %q", got)
	}
}

func TestTableActiveCellContextMenuActsOnCell(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	r, ok := tr.Find("Row 2, column 1")
	if !ok {
		t.Fatal("no active cell editor")
	}
	tr.RightClickAt(r.Center())
	menu := strings.Join(tr.Menu(), "|")
	if strings.Contains(menu, "Go to Definition") || strings.Contains(menu, "Folding") {
		t.Fatalf("active cell opened the document menu: %v", tr.Menu())
	}
	if !strings.Contains(menu, "Paste") || !strings.Contains(menu, "Delete table") {
		t.Fatalf("active cell menu is missing cell commands: %v", tr.Menu())
	}
	tr.SetClipboard("XY")
	if err := tr.ChooseMenuItem("Paste"); err != nil {
		t.Fatalf("paste from cell menu: %v", err)
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 1XY | 2 |\n\nend\n"; got != want {
		t.Fatalf("cell menu paste touched the document selection:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("cell menu paste left the active cell: %v", tr.Texts())
	}
}

func TestTablePlatformEditCommandsSyncCell(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	tr.SetClipboard("XY")
	if !tr.Command("paste") {
		t.Fatal("paste command not handled")
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 1XY | 2 |\n\nend\n"; got != want {
		t.Fatalf("platform paste did not sync the cell:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("platform paste left the cell: %v", tr.Texts())
	}
	if !tr.Command("selectAll") || !tr.Command("cut") {
		t.Fatal("selectAll/cut command not handled")
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n|  | 2 |\n\nend\n"; got != want {
		t.Fatalf("platform cut did not sync the cell:\ngot  %q\nwant %q", got, want)
	}
	if got := tr.Clipboard(); got != "1XY" {
		t.Fatalf("cut clipboard %q", got)
	}
	if !tr.Command("paste") {
		t.Fatal("paste after cut not handled")
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "| a | b |\n| --- | --- |\n| 1XY | 2 |\n\nend\n" {
		t.Fatalf("paste after cut: %q", got)
	}
	if !tr.Command("selectAll") || !tr.Command("delete") {
		t.Fatal("selectAll/delete command not handled")
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n|  | 2 |\n\nend\n"; got != want {
		t.Fatalf("platform delete did not sync the cell:\ngot  %q\nwant %q", got, want)
	}
}

func TestDocumentContextMenuStillCopiesSelection(t *testing.T) {
	const src = "hello world\n\nend\n"
	a, tr := blockApp(t, src)
	a.State().Select(0, 5)
	a.Apply()
	tr.Frame()
	er, ok := tr.Find("Code editor")
	if !ok {
		t.Fatal("no editor")
	}
	r, ok := a.State().Rect(7)
	if !ok {
		t.Fatal("no rect")
	}
	tr.RightClickAt(ui.Point{X: er.X + r.X + 1, Y: er.Y + r.Y + r.H/2})
	menu := strings.Join(tr.Menu(), "|")
	if strings.Contains(menu, "Delete table") || !strings.Contains(menu, "Copy") {
		t.Fatalf("document context menu regressed: %v", tr.Menu())
	}
	if err := tr.ChooseMenuItem("Copy"); err != nil {
		t.Fatalf("copy from document menu: %v", err)
	}
	tr.Frame()
	if got := tr.Clipboard(); got != "hello" {
		t.Fatalf("document menu copy got %q", got)
	}
}

func TestTableRightClickOutsideActiveCellUsesDocumentMenu(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click: %v", err)
	}
	tr.Frame()
	er, ok := tr.Find("Code editor")
	if !ok {
		t.Fatal("no editor")
	}
	cur := a.Document().Buffer().String()
	off := strings.Index(cur, "end") + 1
	r, ok := a.State().Rect(off)
	if !ok {
		t.Fatal("no rect for end")
	}
	tr.RightClickAt(ui.Point{X: er.X + r.X + 1, Y: er.Y + r.Y + r.H/2})
	menu := strings.Join(tr.Menu(), "|")
	if strings.Contains(menu, "Delete table") || !strings.Contains(menu, "Folding") {
		t.Fatalf("right-click outside the cell did not show the document menu: %v", tr.Menu())
	}
	if tr.Focused("Row 2, column 1") {
		t.Fatalf("right-click outside the cell kept the cell active: %v", tr.Texts())
	}
	if !a.State().Focused() {
		t.Fatal("right-click outside the cell left keyboard focus nowhere")
	}
}

func TestTableRightClickAnotherCellKeepsTableMenu(t *testing.T) {
	a, tr := blockApp(t, interactiveTable)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click first cell: %v", err)
	}
	tr.Frame()
	r, ok := tr.Find("2")
	if !ok {
		t.Fatal("no second cell")
	}
	tr.RightClickAt(r.Center())
	menu := strings.Join(tr.Menu(), "|")
	if !strings.Contains(menu, "Delete table") {
		t.Fatalf("right-clicking another cell lost the table menu: %v", tr.Menu())
	}
	if tr.Focused("Row 2, column 1") {
		t.Fatalf("right-clicking another cell kept the first cell active: %v", tr.Texts())
	}
	if !a.State().Focused() {
		t.Fatal("right-clicking another cell left keyboard focus nowhere")
	}
}

func TestTableMoveCommandsAndUndo(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 3 | 4 |\n\nend\n"
	a, tr := blockApp(t, src)
	r, ok := tr.Find("1")
	if !ok {
		t.Fatal("no cell 1")
	}
	tr.RightClickAt(r.Center())
	if err := tr.ChooseMenuItem("Move", "Row down"); err != nil {
		t.Fatalf("move row down: %v", err)
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| a | b |\n| --- | --- |\n| 3 | 4 |\n| 1 | 2 |\n\nend\n"; got != want {
		t.Fatalf("row down:\ngot  %q\nwant %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo row move restored %q, want %q", got, src)
	}

	// Move the caret outside the table before clicking a rendered cell.
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	// Moving a column keeps the active cell on its content.
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	r, ok = tr.Find("Row 2, column 1")
	if !ok {
		t.Fatal("active cell field missing")
	}
	tr.RightClickAt(r.Center())
	if err := tr.ChooseMenuItem("Move", "Column right"); err != nil {
		t.Fatalf("move column right: %v", err)
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "| b | a |\n| --- | --- |\n| 2 | 1 |\n| 4 | 3 |\n\nend\n"; got != want {
		t.Fatalf("column right:\ngot  %q\nwant %q", got, want)
	}
	if !tr.Focused("Row 2, column 2") {
		t.Fatalf("active cell did not follow its moved column: %v", tr.Texts())
	}
}

// Column moves from the UI (context menu and drag) use the raw-preserving
// column move: extra padding, delimiter spacing, mixed row pipe styles and
// line endings stay byte-exact while content and alignment move.
func TestTableColumnMovePreservesPaddedSpacing(t *testing.T) {
	const src = "|  名称  | 说明    | 备注 |\n| :---: | :--- | ---: |\n|  1  | 两个 字 | abc   |\n|  4 |  5  | 6 |\n\nend\n"
	a, tr := blockApp(t, src)
	r, ok := tr.Find("名称")
	if !ok {
		t.Fatalf("header cell 名称 not found: %v", tr.Texts())
	}
	tr.RightClickAt(r.Center())
	if err := tr.ChooseMenuItem("Move", "Column right"); err != nil {
		t.Fatalf("move column right: %v", err)
	}
	tr.Frame()
	want := "|  说明  | 名称    | 备注 |\n| :--- | :---: | ---: |\n|  两个 字  | 1 | abc   |\n|  5 |  4  | 6 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("padded column move:\ngot  %q\nwant %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo restored %q, want %q", got, src)
	}
}

func TestTableMultiCellSelectionAndDelete(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	if len(a.State().Blocks()) != 1 {
		t.Fatalf("table not rendered: %+v", a.State().Blocks())
	}
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("2"); err != nil {
		t.Fatalf("shift click 2: %v", err)
	}
	if err := tr.Click("5"); err != nil {
		t.Fatalf("shift click 5: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	tr.Key(0, ui.KeyDelete)
	tr.Frame()
	want := "| a | b | c |\n| --- | --- | --- |\n| 1 |  | 3 |\n| 4 |  | 6 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("multi-cell delete:\ngot  %q\nwant %q", got, want)
	}
	if ts := markdown.Parse(want).Tables(); len(ts) != 1 || len(ts[0].Rows) != 3 || ts[0].Columns() != 3 {
		t.Fatalf("table structure changed: %+v", ts)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo restored %q, want %q", got, src)
	}
}

// cellBounds returns the rendered bounds of a table cell by its accessible
// label and role.
func cellBounds(t *testing.T, tr *ui.Tester, role ui.AccessRole, label string) ui.Rect {
	t.Helper()
	info, ok := tr.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q among %v", role, label, tr.Texts())
	}
	return info.Bounds
}

// docRect returns the editor rect of the first occurrence of needle.
func docRect(a *shell.App, needle string) ui.Rect {
	off := strings.Index(a.Document().Buffer().String(), needle)
	if off < 0 {
		return ui.Rect{}
	}
	r, ok := a.State().Rect(off)
	if !ok {
		return ui.Rect{}
	}
	return ui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func pumpFrames(tr *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tr.Frame()
	}
}

// Canonical <br> breaks and soft wrapping make inactive cells multi-line:
// rows and the table block grow, following text stays below the grid, and
// the source bytes do not change. Other <br> spellings inside code spans
// remain literal source.
func TestTableInactiveCellsRenderLineBreaksAndWrapCJK(t *testing.T) {
	long := strings.Repeat("中文单元格自动换行测试", 6)
	src := "| 标题 | 说明 |\n| --- | --- |\n" +
		"| 单行 | short |\n" +
		"| 甲<br><br>乙 | " + long + " |\n" +
		"| \x60a<br>b\x60 | tail |\n\nend\n"
	a, tr := blockApp(t, src)
	one := cellBounds(t, tr, ui.RoleCell, "单行")
	multi := cellBounds(t, tr, ui.RoleCell, "甲\n\n乙")
	wrapped := cellBounds(t, tr, ui.RoleCell, long)
	codeCell := cellBounds(t, tr, ui.RoleCell, "a<br>b")
	tail := cellBounds(t, tr, ui.RoleCell, "tail")
	if multi.H <= one.H+20 {
		t.Fatalf("two-line cell height %v, want well above single line %v", multi.H, one.H)
	}
	if wrapped.H <= one.H+20 {
		t.Fatalf("wrapped CJK cell height %v, want well above single line %v", wrapped.H, one.H)
	}
	if codeCell.H > one.H+4 {
		t.Fatalf("code-span <br> was rendered as a break: height %v vs %v", codeCell.H, one.H)
	}
	if tr.HasText("甲<br><br>乙") || tr.HasText("甲<br>乙") {
		t.Fatalf("inactive cell shows literal <br>: %v", tr.Texts())
	}
	if _, ok := tr.Find("甲\n\n乙"); !ok {
		t.Fatalf("multi-line cell label missing: %v", tr.Texts())
	}
	if !strings.Contains(a.Document().Buffer().String(), "甲<br><br>乙") {
		t.Fatalf("rendering rewrote the source: %q", a.Document().Buffer().String())
	}
	end := docRect(a, "end")
	if end.Y+4 < tail.Y+tail.H {
		t.Fatalf("following paragraph at %+v overlaps the grown table (last row %+v)", end, tail)
	}
	// The clickable cell covers its whole multi-line box and opens the exact
	// source spelling in the active cell editor.
	if err := tr.Click("甲\n\n乙"); err != nil {
		t.Fatalf("click multi-line cell: %v", err)
	}
	pumpFrames(tr, 3)
	if !tr.Focused("Row 3, column 1") {
		t.Fatalf("multi-line cell did not take focus: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("activating a multi-line cell changed source: %q", got)
	}
}

// Shift+Enter in an active cell adds a line; the row, the table block and the
// text below grow live, and Escape returns to the rendered multi-line grid.
func TestTableActiveCellGrowthLiveUpdatesBlock(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a, tr := blockApp(t, src)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	pumpFrames(tr, 3)
	before := cellBounds(t, tr, ui.RoleCell, "2")
	endBefore := docRect(a, "end")
	tr.Key(ui.Shift, ui.KeyEnter)
	tr.Type("second")
	pumpFrames(tr, 4)
	want := "| a | b |\n| --- | --- |\n| 1<br>second | 2 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("active cell break source:\ngot  %q\nwant %q", got, want)
	}
	after := cellBounds(t, tr, ui.RoleCell, "2")
	endAfter := docRect(a, "end")
	if after.H <= before.H+10 {
		t.Fatalf("neighbor cell height %v did not grow from %v for the wrapped/broken active cell", after.H, before.H)
	}
	if endAfter.Y <= endBefore.Y+10 {
		t.Fatalf("paragraph below table did not move down: %v -> %v", endBefore.Y, endAfter.Y)
	}
	if endAfter.Y+4 < after.Y+after.H {
		t.Fatalf("paragraph at %+v overlaps the grown row bottom %v", endAfter, after.Y+after.H)
	}
	tr.Key(ui.Shift, ui.KeyEnter)
	tr.Type("third")
	pumpFrames(tr, 4)
	if got := a.Document().Buffer().String(); got != "| a | b |\n| --- | --- |\n| 1<br>second<br>third | 2 |\n\nend\n" {
		t.Fatalf("second break source %q", got)
	}
	tr.Key(0, ui.KeyEscape)
	pumpFrames(tr, 3)
	if _, ok := tr.Find("1\nsecond\nthird"); !ok {
		t.Fatalf("inactive multi-line cell label after Escape missing: %v", tr.Texts())
	}
}

// Dragging a column border re-fits wrapped row heights live without editing
// the source.
func TestTableColumnResizeReflowsWrappedRows(t *testing.T) {
	long := strings.Repeat("resize reflow 中文 ", 12)
	src := "| a | b |\n| --- | --- |\n| " + long + " | x |\n\nend\n"
	a, tr := blockApp(t, src)
	pumpFrames(tr, 2)
	before := cellBounds(t, tr, ui.RoleCell, "x")
	info, ok := tr.AccessByRole(ui.RoleButton, "Resize column 1")
	if !ok {
		t.Fatalf("resize handle missing: %v", tr.Texts())
	}
	from := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	tr.Drag(from, ui.Point{X: from.X - 280, Y: from.Y})
	pumpFrames(tr, 4)
	after := cellBounds(t, tr, ui.RoleCell, "x")
	if after.H <= before.H+20 {
		t.Fatalf("narrowing column 1 did not grow wrapped row: %v -> %v", before.H, after.H)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resizing rewrote source: %q", got)
	}
	end := docRect(a, "end")
	if end.Y+4 < after.Y+after.H {
		t.Fatalf("paragraph at %+v overlaps reflowed row bottom %v", end, after.Y+after.H)
	}
}

// Tall tables with multi-line rows still clamp to the inner viewport, keep
// the toolbar fixed and reach the far last cell after scrolling.
func TestTableTallMultiLineRowsScroll(t *testing.T) {
	var b strings.Builder
	b.WriteString("| h1 | h2 |\n| --- | --- |\n")
	for i := 1; i <= 30; i++ {
		if i%7 == 0 {
			fmt.Fprintf(&b, "| %d<br>line | v%d |\n", i, i)
		} else {
			fmt.Fprintf(&b, "| %d | v%d |\n", i, i)
		}
	}
	b.WriteString("\nend\n")
	src := b.String()
	a, tr := blockApp(t, src)
	header := cellBounds(t, tr, ui.RoleColumnHeader, "h1")
	toolbar := cellBounds(t, tr, ui.RoleButton, "Add row")
	if len(a.State().Blocks()) != 1 || !a.State().Blocks()[0].Interactive {
		t.Fatalf("tall table block missing: %+v", a.State().Blocks())
	}
	// Tables start expanded; collapse this one to exercise the clamped grid.
	a.State().ScrollTo(0)
	pumpFrames(tr, 2)
	if err := tr.Click("Collapse table"); err != nil {
		t.Fatalf("collapse tall table: %v", err)
	}
	pumpFrames(tr, 3)
	header = cellBounds(t, tr, ui.RoleColumnHeader, "h1")
	toolbar = cellBounds(t, tr, ui.RoleButton, "Add row")
	tr.Scroll(ui.Point{X: header.X + 10, Y: header.Y + 10}, 0, 2000)
	pumpFrames(tr, 3)
	toolbar2 := cellBounds(t, tr, ui.RoleButton, "Add row")
	if toolbar2 != toolbar {
		t.Fatalf("inner scroll moved the toolbar: %+v -> %+v", toolbar, toolbar2)
	}
	if err := tr.Click("v30"); err != nil {
		t.Fatalf("click far cell after scrolling multi-line rows: %v", err)
	}
	pumpFrames(tr, 2)
	if !tr.Focused("Row 31, column 2") {
		t.Fatalf("far cell did not take focus: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("scrolling/clicks rewrote source: %q", got)
	}
}

// A rectangular cell selection copies as TSV and pastes TSV cell-by-cell as
// one source transaction; CJK and Markdown cell content round-trip.
func TestTableMultiCellSelectionCopyPasteTSV(t *testing.T) {
	const src = "| 列一 | 列二 | 列三 |\n| --- | --- | --- |\n| **1** | 二 | 3 |\n| 4 | 五 | 6 |\n\nend\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	pumpFrames(tr, 2)
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("二"); err != nil {
		t.Fatalf("shift click 二: %v", err)
	}
	if err := tr.Click("3"); err != nil {
		t.Fatalf("shift click 3: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyC)
	if got, want := tr.Clipboard(), "二\t3"; got != want {
		t.Fatalf("selection copy %q, want %q", got, want)
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("shift click data cell: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	tr.SetClipboard("甲\t乙\n丙\t丁")
	tr.Key(ui.Cmd, ui.KeyV)
	pumpFrames(tr, 2)
	want := "| 列一 | 列二 | 列三 |\n| --- | --- | --- |\n| 甲 | 乙 | 3 |\n| 丙 | 丁 | 6 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("TSV range paste:\ngot  %q\nwant %q", got, want)
	}
	if ts := markdown.Parse(want).Tables(); len(ts) != 1 || len(ts[0].Rows) != 3 || ts[0].Columns() != 3 {
		t.Fatalf("TSV paste damaged table structure: %+v", ts)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	pumpFrames(tr, 2)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo did not restore TSV paste:\ngot  %q\nwant %q", got, src)
	}
}

// Pasting a single value into a multi-cell selection fills every selected
// cell; pasting a larger grid extends the table with rows and columns while
// keeping untouched cells' source spelling and valid GFM alignment.
func TestTableTSVPasteFillAndExtend(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	pumpFrames(tr, 2)
	tr.HoldModifiers(ui.Shift)
	tr.Click("2")
	tr.Click("6")
	tr.HoldModifiers(0)
	tr.Frame()
	tr.SetClipboard("中")
	tr.Key(ui.Cmd, ui.KeyV)
	pumpFrames(tr, 2)
	filled := "| a | b | c |\n| --- | --- | --- |\n| 1 | 中 | 中 |\n| 4 | 中 | 中 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != filled {
		t.Fatalf("single-value fill:\ngot  %q\nwant %q", got, filled)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	pumpFrames(tr, 2)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo after fill: %q", got)
	}
	// Paste a 3x2 grid at cell 6 (last column, last row): one new column is
	// appended to every existing row and two new rows are inserted.
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("6"); err != nil {
		t.Fatalf("select 6: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	tr.SetClipboard("X\ta|b\nY\t\nZ\tW")
	tr.Key(ui.Cmd, ui.KeyV)
	pumpFrames(tr, 2)
	want := "| a | b | c |  |\n| --- | --- | --- | --- |\n| 1 | 2 | 3 |  |\n| 4 | 5 | X | a\\|b |\n|  |  | Y |  |\n|  |  | Z | W |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("expanding TSV paste:\ngot  %q\nwant %q", got, want)
	}
	ts := markdown.Parse(want).Tables()
	if len(ts) != 1 || len(ts[0].Rows) != 5 || ts[0].Columns() != 4 {
		t.Fatalf("expanded table shape wrong: %+v", ts)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	pumpFrames(tr, 2)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo did not restore expanded paste:\ngot  %q\nwant %q", got, src)
	}
}

// A multi-cell selection has Cut/Copy/Paste in its cell context menu and
// Cmd+X, with clearing/cutting as one undo step; pasting from the menu uses
// the same TSV range paste.
func TestTableSelectionContextMenuCutCopyPaste(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	pumpFrames(tr, 2)
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("2"); err != nil {
		t.Fatalf("shift click 2: %v", err)
	}
	if err := tr.Click("6"); err != nil {
		t.Fatalf("shift click 6: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	cell := cellBounds(t, tr, ui.RoleCell, "2")
	tr.RightClickAt(ui.Point{X: cell.X + cell.W/2, Y: cell.Y + cell.H/2})
	menu := strings.Join(tr.Menu(), "|")
	for _, item := range []string{"Cut", "Copy", "Paste", "Insert row above", "Delete table"} {
		if !strings.Contains(menu, item) {
			t.Fatalf("table selection menu missing %q: %v", item, tr.Menu())
		}
	}
	if err := tr.ChooseMenuItem("Copy"); err != nil {
		t.Fatalf("menu copy: %v", err)
	}
	if got, want := tr.Clipboard(), "2\t3\n5\t6"; got != want {
		t.Fatalf("menu copy %q, want %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyX)
	pumpFrames(tr, 2)
	cut := "| a | b | c |\n| --- | --- | --- |\n| 1 |  |  |\n| 4 |  |  |\n\nend\n"
	if got := a.Document().Buffer().String(); got != cut {
		t.Fatalf("cut cells:\ngot  %q\nwant %q", got, cut)
	}
	if got, want := tr.Clipboard(), "2\t3\n5\t6"; got != want {
		t.Fatalf("cut clipboard %q, want %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	pumpFrames(tr, 2)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo cut: %q", got)
	}
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("select 1: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	one := cellBounds(t, tr, ui.RoleCell, "1")
	tr.RightClickAt(ui.Point{X: one.X + one.W/2, Y: one.Y + one.H/2})
	tr.SetClipboard("A\tB")
	if err := tr.ChooseMenuItem("Paste"); err != nil {
		t.Fatalf("menu paste: %v", err)
	}
	pumpFrames(tr, 2)
	want := "| a | b | c |\n| --- | --- | --- |\n| A | B | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("menu paste:\ngot  %q\nwant %q", got, want)
	}
}

func TestTableDragSelectionAndDelete(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	one, ok := tr.Find("1")
	if !ok {
		t.Fatal("cell 1 not found")
	}
	six, ok := tr.Find("6")
	if !ok {
		t.Fatal("cell 6 not found")
	}
	tr.Drag(one.Center(), six.Center())
	tr.Frame()
	tr.Frame()
	tr.Key(0, ui.KeyDelete)
	tr.Frame()
	want := "| a | b | c |\n| --- | --- | --- |\n|  |  |  |\n|  |  |  |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("drag delete:\ngot  %q\nwant %q", got, want)
	}
}

// tablePasteApp mounts src with the main editor's caret at the document end,
// the setup the existing table clipboard tests use.
func tablePasteApp(t *testing.T, src string) (*shell.App, *ui.Tester) {
	t.Helper()
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	pumpFrames(tr, 2)
	return a, tr
}

func selectTableCells(t *testing.T, tr *ui.Tester, anchor, focus string) {
	t.Helper()
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click(anchor); err != nil {
		t.Fatalf("shift click %q: %v", anchor, err)
	}
	if err := tr.Click(focus); err != nil {
		t.Fatalf("shift click %q: %v", focus, err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
}

func emptyCellRects(t *testing.T, tr *ui.Tester) []ui.Rect {
	t.Helper()
	var rects []ui.Rect
	for _, info := range tr.AccessAll() {
		if info.Role == ui.RoleCell && info.Name == "Empty cell" {
			rects = append(rects, info.Bounds)
		}
	}
	if len(rects) == 0 {
		t.Fatalf("no empty cell among %v", tr.Texts())
	}
	return rects
}

func pasteClipboard(t *testing.T, a *shell.App, tr *ui.Tester, text string) {
	t.Helper()
	tr.SetClipboard(text)
	tr.Key(ui.Cmd, ui.KeyV)
	pumpFrames(tr, 2)
}

// A ragged TSV paste from the clipboard leaves columns the clipboard did not
// provide untouched, while an explicit empty field clears its cell; one undo
// restores the exact source.
func TestTableRaggedAndExplicitEmptyPaste(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	t.Run("missing trailing element keeps source cells", func(t *testing.T) {
		a, tr := tablePasteApp(t, src)
		selectTableCells(t, tr, "1", "6")
		pasteClipboard(t, a, tr, "X\nY\tZ\tW")
		want := "| a | b | c |\n| --- | --- | --- |\n| X | 2 | 3 |\n| Y | Z | W |\n\nend\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("ragged paste:\ngot  %q\nwant %q", got, want)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		pumpFrames(tr, 2)
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("undo ragged paste:\ngot  %q\nwant %q", got, src)
		}
	})
	t.Run("explicit empty clears only provided cell", func(t *testing.T) {
		a, tr := tablePasteApp(t, src)
		selectTableCells(t, tr, "1", "6")
		pasteClipboard(t, a, tr, "X\t\nY\tZ\tW")
		want := "| a | b | c |\n| --- | --- | --- |\n| X |  | 3 |\n| Y | Z | W |\n\nend\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("explicit empty paste:\ngot  %q\nwant %q", got, want)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		pumpFrames(tr, 2)
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("undo explicit empty paste:\ngot  %q\nwant %q", got, src)
		}
	})
}

// CRLF, CR and LF clipboard rows paste to the same TSV grid, and an empty or
// newline-only clipboard consumes the paste without touching the source.
func TestTableClipboardLineEndingsAndEmptyNoOp(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	const want = "| a | b | c |\n| --- | --- | --- |\n| 1 | X | Y |\n| 4 | Z | W |\n\nend\n"
	for _, tc := range []struct {
		name string
		clip string
	}{
		{"crlf", "X\tY\r\nZ\tW\r\n"},
		{"cr", "X\tY\rZ\tW\r"},
		{"lf", "X\tY\nZ\tW\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := tablePasteApp(t, src)
			selectTableCells(t, tr, "2", "6")
			pasteClipboard(t, a, tr, tc.clip)
			if got := a.Document().Buffer().String(); got != want {
				t.Fatalf("%s clipboard paste:\ngot  %q\nwant %q", tc.name, got, want)
			}
		})
	}
	for _, clip := range []string{"", "\n", "\r", "\r\n"} {
		t.Run(fmt.Sprintf("empty %q", clip), func(t *testing.T) {
			a, tr := tablePasteApp(t, src)
			selectTableCells(t, tr, "2", "6")
			tr.SetClipboard(clip)
			if !tr.Command("paste") {
				t.Fatalf("clipboard %q paste was not consumed", clip)
			}
			tr.Key(ui.Cmd, ui.KeyV)
			pumpFrames(tr, 2)
			if got := a.Document().Buffer().String(); got != src {
				t.Fatalf("clipboard %q changed the source:\ngot  %q\nwant %q", clip, got, src)
			}
		})
	}
}

// A single 1x1 clipboard value fills a multi-cell selection; a one-row,
// two-column clipboard grid is not a single value and does not expand.
func TestTableSingleValueFillAndTabDoesNotFill(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	t.Run("crlf single value fills 2x2 selection", func(t *testing.T) {
		a, tr := tablePasteApp(t, src)
		selectTableCells(t, tr, "2", "6")
		pasteClipboard(t, a, tr, "中\r\n")
		want := "| a | b | c |\n| --- | --- | --- |\n| 1 | 中 | 中 |\n| 4 | 中 | 中 |\n\nend\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("single-value fill:\ngot  %q\nwant %q", got, want)
		}
	})
	t.Run("tab grid is not a single value", func(t *testing.T) {
		a, tr := tablePasteApp(t, src)
		selectTableCells(t, tr, "2", "6")
		pasteClipboard(t, a, tr, "中\t")
		want := "| a | b | c |\n| --- | --- | --- |\n| 1 | 中 |  |\n| 4 | 5 | 6 |\n\nend\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("tab grid paste:\ngot  %q\nwant %q", got, want)
		}
	})
}

// A short table row still renders padded empty cells. Selecting a displayed
// empty cell that has no source range and pasting materializes it, and a
// wider paste extends the columns while aligning values under them.
func TestTableShortRowPasteFromMissingCells(t *testing.T) {
	t.Run("paste into displayed missing cell materializes it", func(t *testing.T) {
		const src = "| h1 | h2 | h3 |\n| --- | --- | --- |\n| 1 |\n| 4 | 5 | 6 |\n\nend\n"
		a, tr := tablePasteApp(t, src)
		empties := emptyCellRects(t, tr)
		target := empties[0]
		for _, r := range empties {
			if r.X < target.X {
				target = r
			}
		}
		tr.HoldModifiers(ui.Shift)
		tr.ClickAt(target.Center())
		tr.HoldModifiers(0)
		tr.Frame()
		pasteClipboard(t, a, tr, "X")
		want := "| h1 | h2 | h3 |\n| --- | --- | --- |\n| 1 | X |\n| 4 | 5 | 6 |\n\nend\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("short-row missing-cell paste:\ngot  %q\nwant %q", got, want)
		}
	})
	t.Run("short row extension aligns values", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 |\n| 4 | 5 |\n\nend\n"
		a, tr := tablePasteApp(t, src)
		empties := emptyCellRects(t, tr)
		if len(empties) != 1 {
			t.Fatalf("short row rendered %d empty cells, want 1", len(empties))
		}
		tr.HoldModifiers(ui.Shift)
		tr.ClickAt(empties[0].Center())
		tr.HoldModifiers(0)
		tr.Frame()
		pasteClipboard(t, a, tr, "Y\tZ")
		want := "| a | b |  |\n| --- | --- | --- |\n| 1 | Y | Z |\n| 4 | 5 |  |\n\nend\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("short-row column extension:\ngot  %q\nwant %q", got, want)
		}
	})
}

// Platform cut/delete commands on a table selection act on the selection
// rectangle, leave the main editor's selection and trailing text alone, and
// undo in one step.
func TestTableSelectionPlatformCutDeleteAndUndo(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	const cleared = "| a | b | c |\n| --- | --- | --- |\n| 1 |  |  |\n| 4 |  |  |\n\nend\n"
	endStart := strings.Index(src, "end")
	endEnd := endStart + len("end")
	selectEnd := func(t *testing.T, a *shell.App, tr *ui.Tester) {
		t.Helper()
		a.State().Select(endStart, endEnd)
		a.Apply()
		pumpFrames(tr, 2)
	}
	checkEndSelection := func(t *testing.T, a *shell.App, source string) {
		t.Helper()
		wantStart := strings.Index(source, "end")
		wantEnd := wantStart + len("end")
		if got := a.State().Selection(); got.Anchor != wantStart || got.Head != wantEnd {
			t.Fatalf("main editor selection changed: %+v, want %d..%d in %q", got, wantStart, wantEnd, source)
		}
	}
	a, tr := blockApp(t, src)
	selectEnd(t, a, tr)
	selectTableCells(t, tr, "2", "6")
	if !tr.Command("cut") {
		t.Fatal("platform cut on a table selection was not handled")
	}
	pumpFrames(tr, 2)
	if got, want := tr.Clipboard(), "2\t3\n5\t6"; got != want {
		t.Fatalf("platform cut clipboard %q, want %q", got, want)
	}
	if got := a.Document().Buffer().String(); got != cleared {
		t.Fatalf("platform cut source:\ngot  %q\nwant %q", got, cleared)
	}
	checkEndSelection(t, a, cleared)
	tr.Key(ui.Cmd, ui.KeyZ)
	pumpFrames(tr, 2)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo platform cut:\ngot  %q\nwant %q", got, src)
	}
	selectEnd(t, a, tr)
	selectTableCells(t, tr, "2", "6")
	if !tr.Command("delete") {
		t.Fatal("platform delete on a table selection was not handled")
	}
	pumpFrames(tr, 2)
	if got, want := tr.Clipboard(), "2\t3\n5\t6"; got != want {
		t.Fatalf("platform delete changed the clipboard to %q, want %q", got, want)
	}
	if got := a.Document().Buffer().String(); got != cleared {
		t.Fatalf("platform delete source:\ngot  %q\nwant %q", got, cleared)
	}
	checkEndSelection(t, a, cleared)
	tr.Key(ui.Cmd, ui.KeyZ)
	pumpFrames(tr, 2)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo platform delete:\ngot  %q\nwant %q", got, src)
	}
}

// With a table selection and no active cell, the main editor context menu's
// Copy acts on the selection rectangle even when right-clicking a cell outside
// it, while the table commands stay appended.
func TestTableSelectionMenuOnUnselectedCellCopiesTSV(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	endStart := strings.Index(src, "end")
	endEnd := endStart + len("end")
	a, tr := blockApp(t, src)
	a.State().Select(endStart, endEnd)
	a.Apply()
	pumpFrames(tr, 2)
	selectTableCells(t, tr, "2", "6")
	one := cellBounds(t, tr, ui.RoleCell, "1")
	tr.RightClickAt(ui.Point{X: one.X + one.W/2, Y: one.Y + one.H/2})
	menu := tr.Menu()
	joined := strings.Join(menu, "|")
	if len(menu) < 5 || strings.Join(menu[:4], "|") != "Cut|Copy|Paste|-" {
		t.Fatalf("table selection menu items = %v, want Cut|Copy|Paste|- first", menu)
	}
	if strings.Contains(joined, "-|-") || strings.HasSuffix(joined, "|-") {
		t.Fatalf("table selection menu has duplicate or trailing separators: %v", menu)
	}
	for _, item := range []string{"Cut", "Copy", "Paste", "Insert row above", "Delete table"} {
		if !strings.Contains(joined, item) {
			t.Fatalf("table selection menu on unselected cell missing %q: %v", item, menu)
		}
	}
	if err := tr.ChooseMenuItem("Copy"); err != nil {
		t.Fatalf("menu copy: %v", err)
	}
	if got, want := tr.Clipboard(), "2\t3\n5\t6"; got != want {
		t.Fatalf("menu copy %q, want %q", got, want)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("menu copy changed the source: %q", got)
	}
	if got := a.State().Selection(); got.Anchor != endStart || got.Head != endEnd {
		t.Fatalf("menu copy changed the main editor selection: %+v", got)
	}
}

// With a table selection and no hovered cell, the editor context menu shows
// the selection Cut/Copy/Paste items without a trailing separator.
func TestTableSelectionContextMenuNoHoverHasNoTrailingSeparator(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	a, tr := tablePasteApp(t, src)
	selectTableCells(t, tr, "2", "6")
	er, ok := tr.Find("Code editor")
	if !ok {
		t.Fatal("no editor")
	}
	off := strings.Index(src, "end")
	r, ok := a.State().Rect(off)
	if !ok {
		t.Fatal("no rect for end")
	}
	tr.RightClickAt(ui.Point{X: er.X + r.X + 1, Y: er.Y + r.Y + r.H/2})
	if got, want := strings.Join(tr.Menu(), "|"), "Cut|Copy|Paste"; got != want {
		t.Fatalf("table selection menu without hover = %q, want %q", got, want)
	}
}
