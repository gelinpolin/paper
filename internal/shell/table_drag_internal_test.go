package shell

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

func tableDragApp(t *testing.T, src string, w, h float32) (*App, *ui.Tester) {
	t.Helper()
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, w, h)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	return a, tr
}

func roleCenter(t *testing.T, tr *ui.Tester, role ui.AccessRole, label string) ui.Point {
	t.Helper()
	info, ok := tr.AccessByRole(role, label)
	if !ok {
		t.Fatalf("missing %v %q: %v", role, label, tr.Texts())
	}
	return ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
}

// Dragging a body row's gutter handle reorders whole source rows as one undo
// step, keeping the header and delimiter fixed.
// Dragging a column in a padded, mixed-pipe table preserves every space and
// pipe byte outside the moved cell contents.
func TestTableColumnDragPreservesPaddedSpacing(t *testing.T) {
	const src = "|  名称  | 说明    |\n| :---: | :--- |\n|  1  | 两个 字 |\n1 | 2\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	layout := a.tableLayoutFor(a.parsed.Tables()[0])
	w0 := layout.widths[0]
	from := roleCenter(t, tr, ui.RoleButton, "Move column 1")
	tr.Drag(from, ui.Point{X: from.X + w0*1.1, Y: from.Y})
	tr.Frame()
	tr.Frame()
	want := "|  说明  | 名称    |\n| :--- | :---: |\n|  两个 字  | 1 |\n2 | 1\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("padded column drag:\ngot  %q\nwant %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo padded column drag restored %q, want %q", got, src)
	}
}

func TestTableRowDragReorderAndUndo(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n| 3 | 4 |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	from := roleCenter(t, tr, ui.RoleButton, "Move row 2")
	tr.Drag(from, ui.Point{X: from.X, Y: from.Y + tableRowHeight*1.2})
	tr.Frame()
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 3 | 4 |\n| 1 | 2 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("row drag:\ngot  %q\nwant %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo row drag restored %q, want %q", got, src)
	}
	// The ordinary cell click still opens a cell after a handle drag.
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell after row drag: %v", err)
	}
	tr.Frame()
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("cell did not open after row drag: %v", tr.Texts())
	}
	// A handle drag while a cell is active still reorders and ends the cell.
	from = roleCenter(t, tr, ui.RoleButton, "Move row 2")
	tr.Drag(from, ui.Point{X: from.X, Y: from.Y + tableRowHeight*1.2})
	tr.Frame()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("row drag with active cell:\ngot  %q\nwant %q", got, want)
	}
	if a.cell != nil {
		t.Fatalf("row drag left a cell active: %+v", a.cell)
	}
}

// Row reorder drags resolve the target from the rendered variable-height
// rows instead of assuming a fixed row height.
func TestTableRowDragUsesRenderedRowHeights(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | short |\n| 2<br>line | tall |\n| 3 | c |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	one, ok := tr.Find("1")
	if !ok {
		t.Fatal("row 2 cell not found")
	}
	info, ok := tr.AccessByRole(ui.RoleButton, "Move row 3")
	if !ok {
		t.Fatalf("row 3 handle missing: %v", tr.Texts())
	}
	if info.Bounds.H <= one.H {
		t.Fatalf("tall row handle height %v, want above single-row height %v", info.Bounds.H, one.H)
	}
	from := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	to := ui.Point{X: from.X, Y: one.Y + one.H/2}
	tr.Drag(from, to)
	tr.Frame()
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 2<br>line | tall |\n| 1 | short |\n| 3 | c |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("variable-height row drag:\ngot  %q\nwant %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo row drag restored %q, want %q", got, src)
	}
}

// Dragging a header column grip reorders cells, delimiter alignment and the
// column's custom width together, as one source edit and one undo step.
func TestTableColumnDragReorderAndUndo(t *testing.T) {
	const src = "| a | b | c |\n| --- | :---: | ---: |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	layout := a.tableLayoutFor(a.parsed.Tables()[0])
	w0 := layout.widths[0]
	from := roleCenter(t, tr, ui.RoleButton, "Move column 1")
	tr.Drag(from, ui.Point{X: from.X + w0*1.1, Y: from.Y})
	tr.Frame()
	tr.Frame()
	want := "| b | a | c |\n| :---: | --- | ---: |\n| 2 | 1 | 3 |\n| 5 | 4 | 6 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("column drag:\ngot  %q\nwant %q", got, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo column drag restored %q, want %q", got, src)
	}
}

// Dragging a header border changes only derived column widths: clamped to
// the minimum/maximum, no source bytes, no undo entry, and the block keeps
// its height.
func TestTableColumnResizeIsDerivedAndBounded(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n| 4 | 5 | 6 |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	tbl := a.parsed.Tables()[0]
	layout := a.tableLayoutFor(tbl)
	before := layout.widths[0]
	height := a.State().Blocks()[0].Height
	from := roleCenter(t, tr, ui.RoleButton, "Resize column 1")
	tr.Drag(from, ui.Point{X: from.X + 60, Y: from.Y})
	tr.Frame()
	tr.Frame()
	if got := layout.widths[0]; !closeEnough(got, before+60) {
		t.Fatalf("resized width %v, want %v", got, before+60)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resize changed source to %q", got)
	}
	if got := a.State().Blocks()[0].Height; got != height {
		t.Fatalf("resize changed block height %v -> %v", height, got)
	}
	from = roleCenter(t, tr, ui.RoleButton, "Resize column 1")
	tr.Drag(from, ui.Point{X: from.X - 5000, Y: from.Y})
	tr.Frame()
	if got := layout.widths[0]; !closeEnough(got, tableMinColumnWidth) {
		t.Fatalf("min clamp width %v, want %v", got, tableMinColumnWidth)
	}
	from = roleCenter(t, tr, ui.RoleButton, "Resize column 1")
	tr.Drag(from, ui.Point{X: from.X + 5000, Y: from.Y})
	tr.Frame()
	if got := layout.widths[0]; !closeEnough(got, tableMaxColumnWidth) {
		t.Fatalf("max clamp width %v, want %v", got, tableMaxColumnWidth)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("clamped resize changed source to %q", got)
	}
}

// A narrow window re-fits default column widths; enough columns to pass the
// minimum width scroll horizontally inside the block, reachable by wheel or
// Shift+wheel, and the far cell can still be clicked.
func TestTableHorizontalScrollAndNarrowFit(t *testing.T) {
	var b strings.Builder
	b.WriteString("|")
	for c := 1; c <= 8; c++ {
		fmt.Fprintf(&b, " h%d |", c)
	}
	b.WriteString("\n|")
	for c := 1; c <= 8; c++ {
		b.WriteString(" --- |")
	}
	b.WriteString("\n|")
	for c := 1; c <= 8; c++ {
		fmt.Fprintf(&b, " v%d |", c)
	}
	b.WriteString("\n")
	src := b.String()
	a, tr := tableDragApp(t, src, 520, 600)
	tbl := a.parsed.Tables()[0]
	layout := a.tableLayoutFor(tbl)
	for i, w := range layout.widths {
		if !closeEnough(w, tableMinColumnWidth) {
			t.Fatalf("column %d default width %v, want narrow-fit minimum %v", i, w, tableMinColumnWidth)
		}
	}
	tr.Frame()
	tr.Frame()
	scroll := a.tableScrollFor(tbl.First)
	if scroll.MaxX() <= 0 {
		t.Fatalf("narrow wide table has no horizontal scroll: maxX=%v", scroll.MaxX())
	}
	h2, ok := tr.Find("h2")
	if !ok {
		t.Fatal("header h2 not found")
	}
	center := ui.Point{X: h2.X + 10, Y: h2.Y + 13}
	tr.Scroll(center, 120, 0)
	tr.Frame()
	tr.Frame()
	if got := scroll.X(); got <= 0 {
		t.Fatalf("horizontal wheel did not scroll: %v", got)
	}
	before := scroll.X()
	tr.HoldModifiers(ui.Shift)
	tr.Scroll(center, 0, -60)
	tr.HoldModifiers(0)
	tr.Frame()
	tr.Frame()
	if got := scroll.X(); got >= before {
		t.Fatalf("Shift+wheel did not scroll back: %v -> %v", before, got)
	}
	tr.Scroll(center, 5000, 0)
	tr.Frame()
	tr.Frame()
	if got, max := scroll.X(), scroll.MaxX(); !closeEnough(got, max) {
		t.Fatalf("horizontal scroll did not clamp at end: %v, max %v", got, max)
	}
	if err := tr.Click("v8"); err != nil {
		t.Fatalf("click far cell after horizontal scroll: %v (texts=%v)", err, tr.Texts())
	}
	tr.Frame()
	if !tr.Focused("Row 2, column 8") {
		t.Fatalf("far cell did not take focus: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("horizontal scroll changed source to %q", got)
	}
}

// Before any custom resize, resizing the window re-fits the default column
// widths; custom widths survive the resize and scroll instead.
func TestTableWindowResizeRefitsUnlessCustom(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	tbl := a.parsed.Tables()[0]
	first := a.tableLayoutFor(tbl).widths[0]
	tr.Resize(360, 700)
	tr.Frame()
	tr.Frame()
	after := a.tableLayoutFor(a.parsed.Tables()[0]).widths[0]
	if !(after < first) || after < tableMinColumnWidth {
		t.Fatalf("narrow resize width %v, want below %v and >= %v", after, first, tableMinColumnWidth)
	}
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell after resize: %v", err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	from := roleCenter(t, tr, ui.RoleButton, "Resize column 1")
	tr.Drag(from, ui.Point{X: from.X + 50, Y: from.Y})
	tr.Frame()
	custom := a.tableLayoutFor(a.parsed.Tables()[0]).widths[0]
	tr.Resize(900, 700)
	tr.Frame()
	tr.Frame()
	kept := a.tableLayoutFor(a.parsed.Tables()[0]).widths[0]
	if !closeEnough(kept, custom) {
		t.Fatalf("custom width %v was reset to %v by resize", custom, kept)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("table resize changed source to %q", got)
	}
}

// Drag handles work for body rows whose index exceeds the column count;
// resizing while a cell is active ends the cell and still updates widths.
func TestTableRowDragTallIndexAndResizeActiveCell(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | x |\n| 2 | y |\n| 3 | z |\n| 4 | w |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	from := roleCenter(t, tr, ui.RoleButton, "Move row 5")
	tr.Drag(from, ui.Point{X: from.X, Y: from.Y - tableRowHeight*3.2})
	tr.Frame()
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 4 | w |\n| 1 | x |\n| 2 | y |\n| 3 | z |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("tall row drag:\ngot  %q\nwant %q", got, want)
	}
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	if !tr.Focused("Row 3, column 1") {
		t.Fatalf("cell did not open: %v", tr.Texts())
	}
	layout := a.tableLayoutFor(a.parsed.Tables()[0])
	before := layout.widths[1]
	from = roleCenter(t, tr, ui.RoleButton, "Resize column 2")
	tr.Drag(from, ui.Point{X: from.X + 40, Y: from.Y})
	tr.Frame()
	tr.Frame()
	if got := a.tableLayoutFor(a.parsed.Tables()[0]).widths[1]; !closeEnough(got, before+40) {
		t.Fatalf("resize with active cell: width %v, want %v", got, before+40)
	}
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("resize with active cell changed source to %q", got)
	}
}

// A wide table's native scrolling still works when custom widths push the
// grid past the editor column.
func TestTableCustomWidthOverflowScrolls(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	tbl := a.parsed.Tables()[0]
	from := roleCenter(t, tr, ui.RoleButton, "Resize column 1")
	tr.Drag(from, ui.Point{X: from.X + 5000, Y: from.Y})
	tr.Frame()
	tr.Frame()
	scroll := a.tableScrollFor(tbl.First)
	if scroll.MaxX() <= 0 {
		t.Fatalf("custom wide column did not create horizontal scroll: maxX=%v width=%v", scroll.MaxX(), a.tableLayoutFor(tbl).widths)
	}
}

// Custom column widths stay attached to their column when that column is
// reordered by dragging, and reset to defaults when a column is added or
// removed.
func TestTableCustomWidthsFollowColumnMove(t *testing.T) {
	const src = "| a | b | c |\n| --- | --- | --- |\n| 1 | 2 | 3 |\n\nend\n"
	a, tr := tableDragApp(t, src, 900, 700)
	tbl := a.parsed.Tables()[0]
	layout := a.tableLayoutFor(tbl)
	layout.custom = true
	layout.widths = []float32{120, 260, 300}
	a.bumpTableLayout()
	tr.Frame()
	tr.Frame()
	from := roleCenter(t, tr, ui.RoleButton, "Move column 1")
	tr.Drag(from, ui.Point{X: from.X + 220, Y: from.Y})
	tr.Frame()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "| b | a | c |\n| --- | --- | --- |\n| 2 | 1 | 3 |\n\nend\n" {
		t.Fatalf("column move with custom width:\n%q", got)
	}
	got := a.tableLayoutFor(a.parsed.Tables()[0]).widths
	want := []float32{260, 120, 300}
	if len(got) != len(want) {
		t.Fatalf("widths len %d, want %d", len(got), len(want))
	}
	for i := range want {
		if !closeEnough(got[i], want[i]) {
			t.Fatalf("widths after column move = %v, want %v", got, want)
		}
	}
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	if err := tr.Click("+ Column"); err != nil {
		t.Fatalf("add column: %v", err)
	}
	tr.Frame()
	tr.Frame()
	added := a.tableLayoutFor(a.parsed.Tables()[0])
	if added.custom {
		t.Fatalf("adding a column kept stale custom widths: %+v", added)
	}
	if len(added.widths) != 4 {
		t.Fatalf("added widths = %v, want 4 entries", added.widths)
	}
}
