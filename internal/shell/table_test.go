package shell_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/markdown"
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
