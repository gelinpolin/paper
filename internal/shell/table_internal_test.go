package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// A save must include the active cell field's latest text even when no frame
// has run the signal-to-buffer effect yet.
func TestSaveFlushesActiveCell(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := New(doc)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	// Set the cell editor's buffer directly: no frame runs the effect that
	// writes it to the main buffer before Save.
	a.cellState.Buffer.Set("12")
	a.Save()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); !strings.Contains(got, "| 12 | 2 |") {
		t.Fatalf("Save omitted the active cell's last text:\n%s", got)
	}
}

// An active cell uses the same inline projection as the document: markers
// are hidden outside the caret and bold/italic/code runs are styled.
func TestActiveCellShowsInlineProjection(t *testing.T) {
	const src = "| **粗体** | `代码` |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	if err := tr.Click("粗体"); err != nil {
		t.Fatalf("click rendered cell: %v", err)
	}
	tr.Frame()
	if a.cellState == nil {
		t.Fatal("no active cell editor")
	}
	if got := a.cellState.Buffer.String(); got != "**粗体**" {
		t.Fatalf("cell editor buffer %q", got)
	}
	if rs := a.cellState.Replacements(); len(rs) != 2 {
		t.Fatalf("active bold cell replacements %+v", rs)
	}
	var strong, code bool
	for _, line := range a.cellRuns {
		for _, r := range line {
			if r.Style&projection.Bold != 0 {
				strong = true
			}
			if r.Style&projection.Code != 0 {
				code = true
			}
		}
	}
	if !strong {
		t.Fatalf("no strong run in active cell: %+v", a.cellRuns)
	}
	// Select the second cell and check code runs too.
	if err := tr.Click("代码"); err != nil {
		t.Fatalf("click code cell: %v", err)
	}
	tr.Frame()
	if a.cellState == nil || a.cellState.Buffer.String() != "`代码`" {
		t.Fatalf("cell editor after switch %+v", a.cellState)
	}
	if rs := a.cellState.Replacements(); len(rs) != 2 {
		t.Fatalf("active code cell replacements %+v", rs)
	}
	code = false
	for _, line := range a.cellRuns {
		for _, r := range line {
			if r.Style&projection.Code != 0 {
				code = true
			}
		}
	}
	if !code {
		t.Fatalf("no code run in active cell: %+v", a.cellRuns)
	}
}

// A struck cell renders its source as strikethrough while it is active and
// inactive, through the same token/theme pipeline as the document.
func TestActiveCellStrikethroughProjectionAndTheme(t *testing.T) {
	const src = "| ~~删除~~ | x |\n| --- | --- |\n| 1 | 2 |\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	if err := tr.Click("删除"); err != nil {
		t.Fatalf("click struck cell: %v", err)
	}
	tr.Frame()
	if a.cellState == nil {
		t.Fatal("no active cell editor")
	}
	if got := a.cellState.Buffer.String(); got != "~~删除~~" {
		t.Fatalf("cell editor buffer %q", got)
	}
	if rs := a.cellState.Replacements(); len(rs) != 2 {
		t.Fatalf("active strikethrough cell replacements %+v", rs)
	}
	var strike bool
	for _, line := range a.cellRuns {
		for _, r := range line {
			if r.Style&projection.Strikethrough != 0 {
				strike = true
			}
		}
	}
	if !strike {
		t.Fatalf("no strikethrough run in active cell: %+v", a.cellRuns)
	}
	if theme := a.cellState.Theme; theme == nil || !theme.Tokens[editor.TokenVariable].Strikethrough {
		t.Fatal("active cell editor theme has no strikethrough")
	}
}

func TestCellProjectionKeepsBlockLikeLinesInline(t *testing.T) {
	for _, text := range []string{
		"a\n# b", "a\n- item", "a\n> quote", "a\n1. item", "a\n---", "a\n```",
		"a\n| b | c |",
	} {
		rs, _ := cellProjection(text, []projection.Selection{{Anchor: len(text), Head: len(text)}})
		if len(rs) != 0 {
			t.Errorf("cellProjection(%q) hid %+v; every line must stay inline", text, rs)
		}
	}
	rs, _ := cellProjection("a\n**b**", []projection.Selection{{Anchor: len("a\n**b**"), Head: len("a\n**b**")}})
	if len(rs) != 2 {
		t.Fatalf("inline markers after <br> not hidden: %+v", rs)
	}
}

func TestCellSourceSpellingRoundTrip(t *testing.T) {
	for _, source := range []string{
		"a<br/>b", "a<BR>b", "a<br />b", "a<br>b", "`a<br/>b`", "`a<br>b`",
		`a \| b`, `a \\| b`, `a \\\| b`,
	} {
		local := decodeCellText(source)
		if got := editing.SanitizeCellText(local); got != source {
			t.Errorf("source %q round-tripped as %q (local %q)", source, got, local)
		}
	}
	if got := decodeCellText("a<br>b"); got != "a\nb" {
		t.Errorf("canonical <br> did not decode to a local break: %q", got)
	}
	if got := decodeCellText("`a<br>b`"); got != "`a<br>b`" {
		t.Errorf("code span <br> changed: %q", got)
	}
}

func TestActiveCellKeepsSourceSpelling(t *testing.T) {
	for _, tc := range []struct {
		cell string
		want string
	}{
		{"a<br/>b", "a<br/>b"},
		{"a<BR>b", "a<BR>b"},
		{"`a<br/>b`", "`a<br/>b`"},
		{`a \| b`, `a \| b`},
		{`a \\| b`, `a \\| b`},
		{`a \\\| b`, `a \\\| b`},
	} {
		src := "| a | c |\n| --- | --- |\n| " + tc.cell + " | 2 |\n"
		a := New(document.New("t.md", src))
		tr := ui.NewTester(a.Mount, 900, 700)
		a.Apply()
		tr.Frame()
		a.activateCursor(tableCursor{table: 0, row: 1, col: 0})
		tr.Frame()
		if a.cellState == nil {
			t.Fatal("no active cell")
		}
		if got := a.cellState.Buffer.String(); got != tc.cell {
			t.Fatalf("local cell %q, want %q", got, tc.cell)
		}
		a.cellState.Select(a.cellState.Buffer.Len(), a.cellState.Buffer.Len())
		a.cellState.Insert("z")
		a.syncCellEditor(a.cellState)
		want := "| a | c |\n| --- | --- |\n| " + tc.want + "z | 2 |\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Errorf("editing after %q changed source spelling:\ngot  %q\nwant %q", tc.cell, got, want)
		}
		tr.Close()
	}
}

func TestCellSpansRenderLineBreaksAndInlineStyles(t *testing.T) {
	spans := cellSpansWithDefs("**粗体<br>第二行**<br><br>`a<br>b` &amp;", "")
	if got, want := spansDisplayText(spans), "粗体\n第二行\n\na<br>b &"; got != want {
		t.Fatalf("cell spans text %q, want %q", got, want)
	}
	var bold, code bool
	var breaks int
	for _, sp := range spans {
		if sp.Text == "\n" {
			breaks++
			continue
		}
		r := style.Resolve(sp.Style)
		if r.FontWeight() == style.Bold && (strings.Contains(sp.Text, "粗体") || strings.Contains(sp.Text, "第二行")) {
			bold = true
		}
		if r.Font() == "monospace" && strings.Contains(sp.Text, "a<br>b") {
			code = true
		}
	}
	if !bold || !code || breaks != 3 {
		t.Fatalf("bold=%v code=%v breaks=%d spans=%+v", bold, code, breaks, spans)
	}
	if got := spansDisplayText(cellSpansWithDefs("a<br/>b", "")); got != "a<br/>b" {
		t.Fatalf("non-canonical <br/> should stay source, got %q", got)
	}
}

func TestCellProjectionHidesEscapedPipeBackslash(t *testing.T) {
	text := `a \| b`
	rs, _ := cellProjection(text, []projection.Selection{{Anchor: len(text), Head: len(text)}})
	if len(rs) != 1 || rs[0].Start != 2 || rs[0].End != 3 {
		t.Fatalf("escaped pipe display replacements %+v", rs)
	}
}

func TestCellSpansRenderInlineStyles(t *testing.T) {
	spans := cellSpans("**粗体** *斜体* ~~删除线~~ ~~**同时粗删**~~ ~~*同时斜删*~~ `code` &amp;")
	var text strings.Builder
	var bold, italic, strike, code, boldStrike, italicStrike bool
	for _, sp := range spans {
		text.WriteString(sp.Text)
		r := style.Resolve(sp.Style)
		isBold := r.FontWeight() == style.Bold
		isItalic := r.Italic()
		isStrike := r.Strikethrough()
		if isBold {
			bold = true
		}
		if isItalic {
			italic = true
		}
		if isStrike {
			strike = true
		}
		if isBold && isStrike {
			boldStrike = true
		}
		if isItalic && isStrike {
			italicStrike = true
		}
		if r.Font() == "monospace" {
			code = true
		}
	}
	if got := text.String(); got != "粗体 斜体 删除线 同时粗删 同时斜删 code &" {
		t.Fatalf("cell spans text %q", got)
	}
	if !bold || !italic || !strike || !code || !boldStrike || !italicStrike {
		t.Fatalf("inline faces missing: bold=%v italic=%v strike=%v code=%v boldStrike=%v italicStrike=%v spans=%+v",
			bold, italic, strike, code, boldStrike, italicStrike, spans)
	}
}

// Resizing while a table cell holds the keyboard keeps the cell active and
// defers the image width refit until the cell is left.
func TestResizeLeavesActiveCellAndDefersImageWidth(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "wide.png"), testPNG(t, 1000, 200), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "![wide](wide.png)\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	height := func() float32 {
		for _, b := range a.State().Blocks() {
			if b.Line == 0 {
				return b.Height
			}
		}
		return 0
	}
	before := height()
	if before <= 0 {
		t.Fatalf("no image block before resize: %+v", a.State().Blocks())
	}
	a.beginCell(tableCursor{table: 0, row: 1, col: 0})
	tr.Frame()
	tr.Frame()
	if a.cell == nil {
		t.Fatal("cell did not become active")
	}
	tr.Resize(360, 700)
	tr.Frame()
	tr.Frame()
	if a.cell == nil {
		t.Fatal("resize ended the active cell")
	}
	if during := height(); during != before {
		t.Fatalf("image block height changed while a cell is active: %v -> %v", before, during)
	}
	a.endCell(false)
	tr.Frame()
	tr.Frame()
	if a.cell != nil {
		t.Fatal("endCell left the cell active")
	}
	if after := height(); after >= before {
		t.Fatalf("image block did not shrink after leaving the cell: %v -> %v", before, after)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resize changed source to %q", got)
	}
}

func TestTallTableScrollsInsideBlock(t *testing.T) {
	var b strings.Builder
	b.WriteString("| h1 | h2 |\n| --- | --- |\n")
	for i := 1; i <= 30; i++ {
		fmt.Fprintf(&b, "| %d | v%d |\n", i, i)
	}
	b.WriteString("\nend\n")
	src := b.String()
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("blocks = %d, want 1", len(blocks))
	}
	tbl := a.parsed.Tables()[0]
	if !a.tableExpandedAt(tbl.First) {
		t.Fatal("tall table should start expanded")
	}
	if want := float32(len(tbl.Rows)*tableRowHeight) + tableToolbarHeight; blocks[0].Height != want {
		t.Fatalf("expanded tall table block height %v, want %v", blocks[0].Height, want)
	}
	a.State().ScrollTo(0)
	tr.Frame()
	tr.Frame()
	if err := tr.Click("Collapse table"); err != nil {
		t.Fatalf("collapse tall table: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if a.tableExpandedAt(tbl.First) {
		t.Fatal("collapse button did not collapse the tall table")
	}
	if want := float32(tableMaxGridHeight + tableToolbarHeight); a.State().Blocks()[0].Height != want {
		t.Fatalf("collapsed tall table block height %v, want %v", a.State().Blocks()[0].Height, want)
	}
	head, ok := tr.Find("h1")
	if !ok {
		t.Fatal("header cell not found")
	}
	toolbar, ok := tr.Find("+ Row")
	if !ok {
		t.Fatal("toolbar not found")
	}
	tr.Scroll(ui.Point{X: head.X + 10, Y: head.Y + 13}, 0, 2000)
	tr.Frame()
	tr.Frame()
	tb2, ok := tr.Find("+ Row")
	if !ok || tb2 != toolbar {
		t.Fatalf("inner scroll moved the table toolbar: %+v -> %+v", toolbar, tb2)
	}
	if err := tr.Click("v30"); err != nil {
		t.Fatalf("clicking last cell after inner scroll: %v (texts=%v)", err, tr.Texts())
	}
	tr.Frame()
	if !tr.Focused("Row 31, column 2") {
		t.Fatalf("last cell did not take focus after inner scroll: %v", tr.Texts())
	}
}

// A tall table can be fully expanded per table: the toolbar button and
// context-menu item switch between the clamped scrolling grid and full height
// without touching the Markdown source, and an expanded table leaves vertical
// wheel scrolling to the document.
func TestTableExpandCollapseOption(t *testing.T) {
	var b strings.Builder
	b.WriteString("| h1 | h2 |\n| --- | --- |\n")
	for i := 1; i <= 12; i++ {
		fmt.Fprintf(&b, "| %d | v%d |\n", i, i)
	}
	b.WriteString("\nend\n")
	src := b.String()
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()

	tbl := markdown.Parse(src).Tables()[0]
	expanded := float32(len(tbl.Rows)*tableRowHeight) + tableToolbarHeight
	if got := tableBlockHeight(tbl, true); got != expanded {
		t.Fatalf("expanded height estimate %v, want %v", got, expanded)
	}
	clamped := float32(tableMaxGridHeight + tableToolbarHeight)
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Height != expanded {
		t.Fatalf("default expanded block = %+v, want height %v", blocks, expanded)
	}
	if !a.tableExpandedAt(tbl.First) {
		t.Fatal("table did not start expanded")
	}
	if err := tr.Click("Collapse table"); err != nil {
		t.Fatalf("click collapse: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if a.tableExpandedAt(tbl.First) {
		t.Fatal("collapse button did not mark the table collapsed")
	}
	if got := a.State().Blocks()[0].Height; got != clamped {
		t.Fatalf("collapsed block height %v, want %v", got, clamped)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("collapsing changed source: %q", got)
	}
	if err := tr.Click("Expand table"); err != nil {
		t.Fatalf("click expand: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if !a.tableExpandedAt(tbl.First) {
		t.Fatal("expand button did not restore the expanded state")
	}
	expandedHeight := a.State().Blocks()[0].Height
	if expandedHeight <= clamped {
		t.Fatalf("expanded block height %v did not grow past clamped %v", expandedHeight, clamped)
	}
	// The last row is directly visible and clickable without inner scrolling.
	if err := tr.Click("v12"); err != nil {
		t.Fatalf("click last cell while expanded: %v", err)
	}
	tr.Frame()
	if !tr.Focused("Row 13, column 2") {
		t.Fatalf("last cell did not focus while expanded: %v", tr.Texts())
	}
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Frame()

	// Vertical wheel over an expanded table is not consumed by the grid.
	a.hoverCell = tableCursor{table: 0, row: 1, col: 0}
	a.hoverCellSet = true
	if a.tableScrollWheel(0, 120, false) {
		t.Fatal("vertical wheel was consumed by an expanded table")
	}
	if got := a.tableScrollFor(tbl.First).Y(); got != 0 {
		t.Fatalf("expanded table inner vertical scroll = %v, want 0", got)
	}

	// The context menu exposes the collapse option while expanded.
	v1, ok := tr.Find("v1")
	if !ok {
		t.Fatal("v1 cell not found")
	}
	tr.RightClickAt(ui.Point{X: v1.X + v1.W/2, Y: v1.Y + v1.H/2})
	tr.Frame()
	if menu := strings.Join(tr.Menu(), "|"); !strings.Contains(menu, "Collapse table") {
		t.Fatalf("table menu missing Collapse table: %s", menu)
	}
	if err := tr.ChooseMenuItem("Collapse table"); err != nil {
		t.Fatalf("menu collapse: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if a.tableExpandedAt(tbl.First) || a.State().Blocks()[0].Height != clamped {
		t.Fatalf("menu collapse failed: expanded=%v block=%+v", a.tableExpandedAt(tbl.First), a.State().Blocks())
	}
	v1, ok = tr.Find("v1")
	if !ok {
		t.Fatal("v1 cell not found after collapse")
	}
	tr.RightClickAt(ui.Point{X: v1.X + v1.W/2, Y: v1.Y + v1.H/2})
	tr.Frame()
	if menu := strings.Join(tr.Menu(), "|"); !strings.Contains(menu, "Expand table") {
		t.Fatalf("table menu missing Expand table: %s", menu)
	}
	if err := tr.ChooseMenuItem("Expand table"); err != nil {
		t.Fatalf("menu expand: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if !a.tableExpandedAt(tbl.First) || a.State().Blocks()[0].Height <= clamped {
		t.Fatalf("menu expand failed: expanded=%v block=%+v", a.tableExpandedAt(tbl.First), a.State().Blocks())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("menu toggles changed source: %q", got)
	}
}

// Expanding a wide table keeps horizontal inner scrolling available while
// dropping only the vertical clamp.
func TestTableExpandKeepsHorizontalScroll(t *testing.T) {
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
	if !a.tableExpandedAt(tbl.First) {
		t.Fatal("wide table did not start expanded")
	}
	// Collapse then expand: both states keep the horizontal inner scroll.
	if err := tr.Click("Collapse table"); err != nil {
		t.Fatalf("click collapse: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if a.tableExpandedAt(tbl.First) {
		t.Fatal("wide table did not collapse")
	}
	if err := tr.Click("Expand table"); err != nil {
		t.Fatalf("click expand: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if !a.tableExpandedAt(tbl.First) {
		t.Fatal("wide table did not expand")
	}
	scroll := a.tableScrollFor(tbl.First)
	if scroll.MaxX() <= 0 {
		t.Fatalf("expanded wide table lost horizontal scroll: maxX=%v", scroll.MaxX())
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
		t.Fatalf("horizontal wheel did not scroll expanded table: %v", got)
	}
	if a.tableScrollWheel(0, 120, false) {
		t.Fatal("vertical wheel was consumed by expanded wide table")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("expanding wide table changed source: %q", got)
	}
}

// A <sup>/<sub> pair in a table cell projects inner text with its tags hidden
// for the active field, and inactive cells carry the shifted/smaller run style.
func TestTableCellSupSubProjectionAndStyles(t *testing.T) {
	const text = "H<sub>2</sub>O and x<sup>2</sup>"
	rs, _, scripts := cellProjectionWithDefs(text, "", nil)
	if len(scripts) != 2 || scripts[0].Super || !scripts[1].Super {
		t.Fatalf("cell scripts = %+v", scripts)
	}
	shown := 0
	for _, r := range rs {
		if r.Text == "2" {
			shown++
		}
	}
	if shown != 2 {
		t.Fatalf("cell projections showing inner 2 = %d, want 2: %+v", shown, rs)
	}
	spans := cellSpansWithDefs(text, "")
	shifted := 0
	for _, sp := range spans {
		if sp.Text != "2" {
			continue
		}
		if got := style.Resolve(sp.Style); got.BaselineShift() != 0 && got.FontSize() == documentFontSize*scriptSizeScale {
			shifted++
		}
	}
	if shifted != 2 {
		t.Fatalf("shifted script spans = %d, want 2: %+v", shifted, spans)
	}
}

func TestParseTableClipboardRaggedAndLineEndings(t *testing.T) {
	cases := []struct {
		name string
		text string
		want [][]string
	}{
		{"empty", "", nil},
		{"lf only", "\n", nil},
		{"cr only", "\r", nil},
		{"crlf only", "\r\n", nil},
		{"trailing tab keeps explicit empty", "X\t", [][]string{{"X", ""}}},
		{"only tab", "\t", [][]string{{"", ""}}},
		{"two blank rows", "\n\n", [][]string{{""}, {""}}},
		{"text then empty row", "X\n\n", [][]string{{"X"}, {""}}},
		{"ragged rows", "X\nY\tZ", [][]string{{"X"}, {"Y", "Z"}}},
		{"crlf rows", "X\tY\r\nZ\tW\r\n", [][]string{{"X", "Y"}, {"Z", "W"}}},
		{"cr rows", "X\tY\rZ\tW\r", [][]string{{"X", "Y"}, {"Z", "W"}}},
		{"lf rows", "X\tY\nZ\tW\n", [][]string{{"X", "Y"}, {"Z", "W"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseTableClipboard(tc.text)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parseTableClipboard(%q) = %#v, want %#v", tc.text, got, tc.want)
			}
		})
	}
}

// Without a UI context the clipboard is unavailable: a table paste must
// consume the event and report the failure instead of silently returning or
// falling through to the hidden document editor.
func TestPasteTableSelectionWithoutContextKeepsState(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nkeep\n"
	a := New(document.New("t.md", src))
	a.ensureParsed()
	if a.ctx != nil {
		t.Fatal("test app unexpectedly has a UI context")
	}
	sel := &tableSelection{
		table:   0,
		anchor:  tableCursor{table: 0, row: 1, col: 0},
		focus:   tableCursor{table: 0, row: 1, col: 1},
		version: a.doc.Version(),
	}
	a.tableSel = sel
	keepStart := strings.Index(src, "keep")
	a.State().Select(keepStart, keepStart+len("keep"))
	before := a.State().Selection()
	const wantStatus = "Paste failed: clipboard unavailable"
	check := func(label string) {
		t.Helper()
		if got := a.Status(); got != wantStatus {
			t.Fatalf("%s status %q, want %q", label, got, wantStatus)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("%s changed the source: %q", label, got)
		}
		if a.tableSel != sel {
			t.Fatalf("%s changed the table selection: %+v", label, a.tableSel)
		}
		if got := a.State().Selection(); got != before {
			t.Fatalf("%s changed the editor selection: %+v, want %+v", label, got, before)
		}
	}
	if !a.pasteTableSelection() {
		t.Fatal("pasteTableSelection did not consume the paste without a context")
	}
	check("pasteTableSelection")
	a.SetStatus("")
	if !a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyV}) {
		t.Fatal("Cmd+V was not consumed for a table selection without a context")
	}
	check("Cmd+V")
}

// A selection whose rows are all empty or lack source cells still counts as a
// handled table selection: clearing consumes the event and removes the
// highlight without editing the source. Stale or invalid selections are also
// cleared and consumed.
func TestClearTableSelectionEmptyCellsIsHandled(t *testing.T) {
	t.Run("empty cells", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n|  |  |\n\nkeep\n"
		a := New(document.New("t.md", src))
		a.Apply()
		a.tableSel = &tableSelection{
			table:   0,
			anchor:  tableCursor{table: 0, row: 1, col: 0},
			focus:   tableCursor{table: 0, row: 1, col: 1},
			version: a.doc.Version(),
		}
		if !a.clearTableSelection() {
			t.Fatal("clearing empty cells was not handled")
		}
		if a.tableSel != nil || a.cellInSelection(0, 1, 0) {
			t.Fatalf("empty-cell selection was not cleared: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("clearing empty cells changed the source: %q", got)
		}
	})
	t.Run("missing source cell", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 |\n\nkeep\n"
		a := New(document.New("t.md", src))
		a.Apply()
		a.tableSel = &tableSelection{
			table:   0,
			anchor:  tableCursor{table: 0, row: 1, col: 1},
			focus:   tableCursor{table: 0, row: 1, col: 1},
			version: a.doc.Version(),
		}
		if !a.clearTableSelection() {
			t.Fatal("clearing a missing source cell was not handled")
		}
		if a.tableSel != nil || a.cellInSelection(0, 1, 1) {
			t.Fatalf("missing-cell selection was not cleared: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("clearing a missing source cell changed the source: %q", got)
		}
	})
	t.Run("stale version", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nkeep\n"
		a := New(document.New("t.md", src))
		a.Apply()
		a.tableSel = &tableSelection{
			table:   0,
			anchor:  tableCursor{table: 0, row: 1, col: 0},
			focus:   tableCursor{table: 0, row: 1, col: 1},
			version: a.doc.Version() + 1,
		}
		if !a.clearTableSelection() {
			t.Fatal("clearing a stale selection was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection was not cleared: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("clearing a stale selection changed the source: %q", got)
		}
	})
	t.Run("invalid table index", func(t *testing.T) {
		const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nkeep\n"
		a := New(document.New("t.md", src))
		a.Apply()
		a.tableSel = &tableSelection{
			table:   5,
			anchor:  tableCursor{table: 5, row: 1, col: 0},
			focus:   tableCursor{table: 5, row: 1, col: 0},
			version: a.doc.Version(),
		}
		if !a.clearTableSelection() {
			t.Fatal("clearing an invalid table selection was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("invalid selection was not cleared: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("clearing an invalid selection changed the source: %q", got)
		}
	})
}

func TestDeleteKeyOnEmptySelectionDoesNotEditDocument(t *testing.T) {
	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"delete", ui.KeyDelete},
		{"backspace", ui.KeyBackspace},
	} {
		t.Run(tc.name, func(t *testing.T) {
			const src = "| a | b |\n| --- | --- |\n|  |  |\n\nkeep\n"
			a := New(document.New("t.md", src))
			a.Apply()
			a.tableSel = &tableSelection{
				table:   0,
				anchor:  tableCursor{table: 0, row: 1, col: 0},
				focus:   tableCursor{table: 0, row: 1, col: 1},
				version: a.doc.Version(),
			}
			start := strings.Index(src, "keep")
			a.State().Select(start, start+len("keep"))
			before := a.State().Selection()
			if !a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Key: tc.key}) {
				t.Fatalf("%s on an empty table selection was not consumed", tc.name)
			}
			if got := a.Document().Buffer().String(); got != src {
				t.Fatalf("%s edited the document: %q", tc.name, got)
			}
			if a.tableSel != nil {
				t.Fatalf("%s left the table selection: %+v", tc.name, a.tableSel)
			}
			if got := a.State().Selection(); got != before {
				t.Fatalf("%s changed the editor selection: %+v, want %+v", tc.name, got, before)
			}
		})
	}
}

func mountedTableApp(t *testing.T, src string) (*App, *ui.Tester) {
	t.Helper()
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	tr.Frame()
	return a, tr
}

func staleSelection(a *App) *tableSelection {
	return &tableSelection{
		table:   0,
		anchor:  tableCursor{table: 0, row: 1, col: 0},
		focus:   tableCursor{table: 0, row: 1, col: 1},
		version: a.doc.Version() + 1,
	}
}

// copyTableSelection/cutTableSelection without a UI context must report a
// visible failure, never panic or fall through, and keep the selection and
// source intact. The route calls consume the live table selection.
func TestCopyAndCutTableSelectionWithoutContext(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\n**keep**\n"
	a := New(document.New("t.md", src))
	a.ensureParsed()
	if a.ctx != nil {
		t.Fatal("test app unexpectedly has a UI context")
	}
	sel := &tableSelection{
		table:   0,
		anchor:  tableCursor{table: 0, row: 1, col: 0},
		focus:   tableCursor{table: 0, row: 1, col: 1},
		version: a.doc.Version(),
	}
	a.tableSel = sel
	keepStart := strings.Index(src, "**keep**")
	a.State().Select(keepStart, keepStart+len("**keep**"))
	before := a.State().Selection()
	const wantStatus = "Copy failed: clipboard unavailable"
	check := func(label string, handled bool) {
		t.Helper()
		if !handled {
			t.Fatalf("%s did not consume the live table selection", label)
		}
		if got := a.Status(); got != wantStatus {
			t.Fatalf("%s status %q, want %q", label, got, wantStatus)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("%s changed the source: %q", label, got)
		}
		if a.tableSel != sel {
			t.Fatalf("%s changed the table selection: %+v", label, a.tableSel)
		}
		if got := a.State().Selection(); got != before {
			t.Fatalf("%s changed the editor selection: %+v, want %+v", label, got, before)
		}
	}
	check("copyTableSelection", a.copyTableSelection())
	a.SetStatus("")
	check("cutTableSelection", a.cutTableSelection())
	a.SetStatus("")
	check("Cmd+C", a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyC}))
	a.SetStatus("")
	check("Cmd+X", a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyX}))
	a.SetStatus("")
	check("InputCommand copy", a.onInput(editor.InputEvent{Kind: editor.InputCommand, Text: "copy"}))
	a.SetStatus("")
	check("InputCommand cut", a.onInput(editor.InputEvent{Kind: editor.InputCommand, Text: "cut"}))
}

// A stale table selection is dropped and the command proceeds through the
// normal document/editor route instead of being swallowed.
func TestStaleTableSelectionCommandsFallThrough(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\n**keep** tail\n"
	markStart := strings.Index(src, "**keep**")
	markEnd := markStart + len("**keep**")
	tailStart := strings.Index(src, "tail")
	tailEnd := tailStart + len("tail")
	withoutTail := src[:tailStart] + src[tailEnd:]
	withPaste := src[:tailStart] + "P" + src[tailEnd:]
	backspaceExpected := src[:tailEnd-1] + src[tailEnd:]
	setup := func(t *testing.T, start, end int) (*App, *ui.Tester) {
		t.Helper()
		a, tr := mountedTableApp(t, src)
		a.State().Select(start, end)
		a.Apply()
		tr.Frame()
		a.tableSel = staleSelection(a)
		return a, tr
	}

	t.Run("Cmd+X declines the key event and clears the stale selection", func(t *testing.T) {
		a, _ := setup(t, tailStart, tailEnd)
		before := a.State().Selection()
		if a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyX}) {
			t.Fatal("Cmd+X on a stale table selection was swallowed")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("declined Cmd+X changed the source: %q", got)
		}
		if got := a.State().Selection(); got != before {
			t.Fatalf("declined Cmd+X changed the selection: %+v, want %+v", got, before)
		}
	})

	t.Run("Cmd+X cuts the document selection", func(t *testing.T) {
		a, tr := setup(t, tailStart, tailEnd)
		tr.SetClipboard("before")
		tr.Key(ui.Cmd, ui.KeyX)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got, want := a.Document().Buffer().String(), withoutTail; got != want {
			t.Fatalf("Cmd+X cut source=%q, want %q", got, want)
		}
		if got, want := tr.Clipboard(), "tail"; got != want {
			t.Fatalf("Cmd+X cut clipboard=%q, want %q", got, want)
		}
	})

	t.Run("Cmd+V declines the key event and clears the stale selection", func(t *testing.T) {
		a, tr := setup(t, tailStart, tailEnd)
		tr.SetClipboard("P")
		if a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyV}) {
			t.Fatal("Cmd+V on a stale table selection was swallowed")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("declined Cmd+V changed the source: %q", got)
		}
	})

	t.Run("Cmd+V pastes into the document", func(t *testing.T) {
		a, tr := setup(t, tailStart, tailEnd)
		tr.SetClipboard("P")
		tr.Key(ui.Cmd, ui.KeyV)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withPaste {
			t.Fatalf("Cmd+V paste source=%q, want %q", got, withPaste)
		}
	})

	t.Run("PastePlain pastes into the document", func(t *testing.T) {
		a, tr := setup(t, tailStart, tailEnd)
		tr.SetClipboard("P")
		tr.Key(ui.Cmd|ui.Shift, ui.KeyV)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withPaste {
			t.Fatalf("PastePlain source=%q, want %q", got, withPaste)
		}
	})

	for _, tc := range []struct {
		name string
		key  ui.Key
	}{
		{"Backspace", ui.KeyBackspace},
		{"Delete", ui.KeyDelete},
	} {
		t.Run(tc.name+" declines the key event and clears the stale selection", func(t *testing.T) {
			a, _ := setup(t, tailStart, tailEnd)
			before := a.State().Selection()
			if a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Key: tc.key}) {
				t.Fatalf("%s on a stale table selection was swallowed", tc.name)
			}
			if a.tableSel != nil {
				t.Fatalf("stale selection left behind: %+v", a.tableSel)
			}
			if got := a.Document().Buffer().String(); got != src {
				t.Fatalf("declined %s changed the source: %q", tc.name, got)
			}
			if got := a.State().Selection(); got != before {
				t.Fatalf("declined %s changed the selection: %+v, want %+v", tc.name, got, before)
			}
		})
	}

	t.Run("Backspace deletes a character", func(t *testing.T) {
		a, tr := setup(t, tailEnd, tailEnd)
		tr.Key(0, ui.KeyBackspace)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != backspaceExpected {
			t.Fatalf("Backspace source=%q, want %q", got, backspaceExpected)
		}
	})

	t.Run("Delete removes the document selection", func(t *testing.T) {
		a, tr := setup(t, tailStart, tailEnd)
		tr.Key(0, ui.KeyDelete)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withoutTail {
			t.Fatalf("Delete source=%q, want %q", got, withoutTail)
		}
	})

	t.Run("Cmd+C copies the filtered document selection", func(t *testing.T) {
		a, tr := setup(t, markStart, markEnd)
		tr.SetClipboard("before")
		tr.Key(ui.Cmd, ui.KeyC)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got, want := tr.Clipboard(), "keep"; got != want {
			t.Fatalf("Cmd+C clipboard=%q, want %q", got, want)
		}
		if got, want := a.Status(), "Copied"; got != want {
			t.Fatalf("Cmd+C status=%q, want %q", got, want)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("Cmd+C changed the source: %q", got)
		}
	})

	t.Run("Cmd+C with no document selection declines", func(t *testing.T) {
		a, _ := mountedTableApp(t, src)
		a.State().Select(0, 0)
		a.Apply()
		a.tableSel = staleSelection(a)
		if a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyC}) {
			t.Fatal("Cmd+C with a stale table selection and empty document selection was swallowed")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
	})
}

func TestStaleTableSelectionPlatformCommandsFallThrough(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\n**keep** tail\n"
	markStart := strings.Index(src, "**keep**")
	markEnd := markStart + len("**keep**")
	tailStart := strings.Index(src, "tail")
	tailEnd := tailStart + len("tail")
	withoutTail := src[:tailStart] + src[tailEnd:]
	withPaste := src[:tailStart] + "P" + src[tailEnd:]
	setup := func(t *testing.T, start, end int) (*App, *ui.Tester) {
		t.Helper()
		a, tr := mountedTableApp(t, src)
		a.State().Select(start, end)
		a.Apply()
		tr.Frame()
		a.tableSel = staleSelection(a)
		return a, tr
	}

	t.Run("InputCommand copy copies the filtered document selection", func(t *testing.T) {
		a, tr := setup(t, markStart, markEnd)
		tr.SetClipboard("before")
		if !tr.Command("copy") {
			t.Fatal("platform copy on a stale table selection was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got, want := tr.Clipboard(), "keep"; got != want {
			t.Fatalf("platform copy clipboard=%q, want %q", got, want)
		}
		if got, want := a.Status(), "Copied"; got != want {
			t.Fatalf("platform copy status=%q, want %q", got, want)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("platform copy changed the source: %q", got)
		}
	})

	t.Run("InputCommand cut cuts the document selection", func(t *testing.T) {
		a, tr := setup(t, tailStart, tailEnd)
		tr.SetClipboard("before")
		if !tr.Command("cut") {
			t.Fatal("platform cut on a stale table selection was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withoutTail {
			t.Fatalf("platform cut source=%q, want %q", got, withoutTail)
		}
		if got, want := tr.Clipboard(), "tail"; got != want {
			t.Fatalf("platform cut clipboard=%q, want %q", got, want)
		}
	})

	t.Run("InputCommand delete removes the document selection", func(t *testing.T) {
		a, tr := setup(t, tailStart, tailEnd)
		if !tr.Command("delete") {
			t.Fatal("platform delete on a stale table selection was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withoutTail {
			t.Fatalf("platform delete source=%q, want %q", got, withoutTail)
		}
	})

	for _, cmd := range []string{"paste", "pasteAndMatchStyle"} {
		t.Run("InputCommand "+cmd+" pastes into the document", func(t *testing.T) {
			a, tr := setup(t, tailStart, tailEnd)
			tr.SetClipboard("P")
			if !tr.Command(cmd) {
				t.Fatalf("platform %s on a stale table selection was not handled", cmd)
			}
			if a.tableSel != nil {
				t.Fatalf("stale selection left behind: %+v", a.tableSel)
			}
			if got := a.Document().Buffer().String(); got != withPaste {
				t.Fatalf("platform %s source=%q, want %q", cmd, got, withPaste)
			}
		})
	}

	for _, cmd := range []string{"cut", "delete", "paste", "pasteAndMatchStyle"} {
		t.Run("onInput InputCommand "+cmd+" declines a stale selection", func(t *testing.T) {
			a, tr := setup(t, tailStart, tailEnd)
			tr.SetClipboard("P")
			if a.onInput(editor.InputEvent{Kind: editor.InputCommand, Text: cmd}) {
				t.Fatalf("InputCommand %s on a stale table selection was swallowed", cmd)
			}
			if a.tableSel != nil {
				t.Fatalf("stale selection left behind: %+v", a.tableSel)
			}
			if got := a.Document().Buffer().String(); got != src {
				t.Fatalf("declined InputCommand %s changed the source: %q", cmd, got)
			}
		})
	}

	t.Run("onInput InputCommand copy declines a stale selection with no document selection", func(t *testing.T) {
		a, _ := mountedTableApp(t, src)
		a.State().Select(0, 0)
		a.Apply()
		a.tableSel = staleSelection(a)
		if a.onInput(editor.InputEvent{Kind: editor.InputCommand, Text: "copy"}) {
			t.Fatal("InputCommand copy on a stale table selection was swallowed")
		}
		if a.tableSel != nil {
			t.Fatalf("stale selection left behind: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("declined InputCommand copy changed the source: %q", got)
		}
	})
}

// Editing the document while a table selection exists bumps the source
// version; the next Apply drops the now stale selection and highlight.
func TestEditingDocumentWhileTableSelectedDropsStaleSelection(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nkeep\n"
	a, tr := mountedTableApp(t, src)
	caret := strings.Index(src, "keep") + len("keep")
	a.State().Select(caret, caret)
	a.Apply()
	tr.Frame()
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("shift click 1: %v", err)
	}
	if err := tr.Click("2"); err != nil {
		t.Fatalf("shift click 2: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	if a.tableSel == nil || !a.tableSelectionValid() {
		t.Fatalf("table selection not created: %+v", a.tableSel)
	}
	version := a.doc.Version()
	tr.Type("X")
	tr.Frame()
	if a.doc.Version() == version {
		t.Fatal("typing in the document did not change the source version")
	}
	if a.tableSel != nil || a.cellInSelection(0, 1, 0) {
		t.Fatalf("stale table selection survived the document edit: %+v", a.tableSel)
	}
	want := src[:caret] + "X" + src[caret:]
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("document edit source=%q, want %q", got, want)
	}
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("next command did not act on the document: %q", got)
	}
}

// Empty or newline-only clipboard paste is a no-op that keeps the table
// selection reference and rectangle intact without touching the source or
// status.
func TestPasteTableSelectionEmptyClipboardKeepsSelection(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nkeep\n"
	a, tr := mountedTableApp(t, src)
	sel := &tableSelection{
		table:   0,
		anchor:  tableCursor{table: 0, row: 1, col: 0},
		focus:   tableCursor{table: 0, row: 1, col: 1},
		version: a.doc.Version(),
	}
	a.tableSel = sel
	r0, c0, r1, c1 := sel.bounds()
	caret := strings.Index(src, "keep") + len("keep")
	a.State().Select(caret, caret)
	before := a.State().Selection()
	a.SetStatus("ready")
	// Apply resets hoverCellSet; an empty clipboard paste must not call Apply.
	a.hoverCellSet = true
	for _, clip := range []string{"", "\n", "\r", "\r\n"} {
		tr.SetClipboard(clip)
		if !a.pasteTableSelection() {
			t.Fatalf("paste of %q was not consumed", clip)
		}
		if a.tableSel != sel {
			t.Fatalf("paste of %q changed the table selection: %+v", clip, a.tableSel)
		}
		r0b, c0b, r1b, c1b := a.tableSel.bounds()
		if r0b != r0 || c0b != c0 || r1b != r1 || c1b != c1 {
			t.Fatalf("paste of %q changed the selection rectangle to %d,%d..%d,%d", clip, r0b, c0b, r1b, c1b)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("paste of %q changed the source: %q", clip, got)
		}
		if got := a.Status(); got != "ready" {
			t.Fatalf("paste of %q changed the status to %q", clip, got)
		}
		if !a.hoverCellSet {
			t.Fatalf("paste of %q ran Apply", clip)
		}
		if got := a.State().Selection(); got != before {
			t.Fatalf("paste of %q changed the editor selection: %+v", clip, got)
		}
	}
	tr.SetClipboard("")
	if !a.onInput(editor.InputEvent{Kind: editor.InputKeyDown, Mods: ui.Cmd, Key: ui.KeyV}) {
		t.Fatal("Cmd+V empty-clipboard paste was not consumed")
	}
	if a.tableSel != sel {
		t.Fatalf("Cmd+V empty-clipboard paste changed the table selection: %+v", a.tableSel)
	}
	if !a.hoverCellSet {
		t.Fatal("Cmd+V empty-clipboard paste ran Apply")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("Cmd+V empty-clipboard paste changed the source: %q", got)
	}
}

const sourceModeTableSrc = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\n**keep** tail\n"

// Switching to Source Code Mode drops a live table selection and clears its
// highlight without touching the source; leaving the mode restores the
// live-preview grid and a fresh selection works normally.
func TestToggleSourceModeClearsTableSelectionAndRestoresPreview(t *testing.T) {
	a, tr := mountedTableApp(t, sourceModeTableSrc)
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("shift click 1: %v", err)
	}
	if err := tr.Click("2"); err != nil {
		t.Fatalf("shift click 2: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	if a.tableSel == nil || !a.tableSelectionValid() {
		t.Fatalf("live-preview table selection was not created: %+v", a.tableSel)
	}
	a.ToggleSourceMode()
	tr.Frame()
	if !a.sourceMode {
		t.Fatal("ToggleSourceMode did not enter source mode")
	}
	if a.tableSel != nil || a.cellInSelection(0, 1, 0) {
		t.Fatalf("source mode kept a stale table selection: %+v", a.tableSel)
	}
	if got := a.Document().Buffer().String(); got != sourceModeTableSrc {
		t.Fatalf("entering source mode changed the source: %q", got)
	}
	if len(a.State().Replacements()) != 0 || len(a.State().Blocks()) != 0 {
		t.Fatalf("source mode kept derived decorations: repl=%d blocks=%d",
			len(a.State().Replacements()), len(a.State().Blocks()))
	}
	a.ToggleSourceMode()
	tr.Frame()
	tr.Frame()
	if a.sourceMode {
		t.Fatal("ToggleSourceMode did not leave source mode")
	}
	if a.tableSel != nil {
		t.Fatalf("leaving source mode revived a table selection: %+v", a.tableSel)
	}
	if got := a.Document().Buffer().String(); got != sourceModeTableSrc {
		t.Fatalf("leaving source mode changed the source: %q", got)
	}
	if len(a.State().Replacements()) == 0 || len(a.State().Blocks()) == 0 {
		t.Fatal("leaving source mode did not restore the live preview")
	}
	tr.HoldModifiers(ui.Shift)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("shift click 1 after source mode: %v", err)
	}
	if err := tr.Click("2"); err != nil {
		t.Fatalf("shift click 2 after source mode: %v", err)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	if a.tableSel == nil || !a.tableSelectionValid() {
		t.Fatalf("live-preview table selection after source mode failed: %+v", a.tableSel)
	}
	tr.Key(ui.Cmd, ui.KeyC)
	tr.Frame()
	if got, want := tr.Clipboard(), "1\t2"; got != want {
		t.Fatalf("table copy after leaving source mode = %q, want %q", got, want)
	}
}

// sourceModeRouteApp mounts src, enters Source Code Mode, selects source text
// and injects a version-matching table selection. Because Source Code Mode
// invalidates table selections, every route must drop it and act on the
// visible source editor instead.
func sourceModeRouteApp(t *testing.T, start, end int) (*App, *ui.Tester) {
	t.Helper()
	a, tr := mountedTableApp(t, sourceModeTableSrc)
	a.ToggleSourceMode()
	tr.Frame()
	if !a.sourceMode {
		t.Fatal("did not enter source mode")
	}
	a.State().Select(start, end)
	a.Apply()
	tr.Frame()
	a.tableSel = &tableSelection{
		table:   0,
		anchor:  tableCursor{table: 0, row: 1, col: 0},
		focus:   tableCursor{table: 0, row: 1, col: 1},
		version: a.doc.Version(),
	}
	return a, tr
}

func TestSourceModeRoutesActOnSourceNotTableSelection(t *testing.T) {
	const src = sourceModeTableSrc
	markStart := strings.Index(src, "**keep**")
	markEnd := markStart + len("**keep**")
	tailStart := strings.Index(src, "tail")
	tailEnd := tailStart + len("tail")
	withoutMark := src[:markStart] + src[markEnd:]
	withoutTail := src[:tailStart] + src[tailEnd:]
	withMarkPaste := src[:markStart] + "P" + src[markEnd:]
	withTailPaste := src[:tailStart] + "P" + src[tailEnd:]
	backspaceTail := src[:tailEnd-1] + src[tailEnd:]

	t.Run("Cmd+C copies raw source text not TSV", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, markStart, markEnd)
		if a.tableSel == nil {
			t.Fatal("test setup lost the injected table selection")
		}
		tr.SetClipboard("before")
		tr.Key(ui.Cmd, ui.KeyC)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got, want := tr.Clipboard(), "**keep**"; got != want {
			t.Fatalf("Cmd+C source clipboard=%q, want %q", got, want)
		}
		if got, want := a.Status(), "Copied"; got != want {
			t.Fatalf("Cmd+C source status=%q, want %q", got, want)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("Cmd+C source changed: %q", got)
		}
	})

	t.Run("Cmd+X cuts the source selection", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, tailStart, tailEnd)
		tr.SetClipboard("before")
		tr.Key(ui.Cmd, ui.KeyX)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got, want := tr.Clipboard(), "tail"; got != want {
			t.Fatalf("Cmd+X source clipboard=%q, want %q", got, want)
		}
		if got := a.Document().Buffer().String(); got != withoutTail {
			t.Fatalf("Cmd+X source=%q, want %q", got, withoutTail)
		}
	})

	t.Run("Cmd+V pastes into the source editor", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, tailStart, tailEnd)
		tr.SetClipboard("P")
		tr.Key(ui.Cmd, ui.KeyV)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withTailPaste {
			t.Fatalf("Cmd+V source=%q, want %q", got, withTailPaste)
		}
	})

	t.Run("PastePlain pastes into the source editor", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, tailStart, tailEnd)
		tr.SetClipboard("P")
		tr.Key(ui.Cmd|ui.Shift, ui.KeyV)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withTailPaste {
			t.Fatalf("PastePlain source=%q, want %q", got, withTailPaste)
		}
	})

	t.Run("Delete removes the source selection", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, tailStart, tailEnd)
		tr.Key(0, ui.KeyDelete)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withoutTail {
			t.Fatalf("Delete source=%q, want %q", got, withoutTail)
		}
	})

	t.Run("Backspace deletes a source character", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, tailEnd, tailEnd)
		tr.Key(0, ui.KeyBackspace)
		tr.Frame()
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != backspaceTail {
			t.Fatalf("Backspace source=%q, want %q", got, backspaceTail)
		}
	})

	t.Run("InputCommand copy copies raw source text not TSV", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, markStart, markEnd)
		tr.SetClipboard("before")
		if !tr.Command("copy") {
			t.Fatal("platform copy in source mode was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got, want := tr.Clipboard(), "**keep**"; got != want {
			t.Fatalf("platform copy source clipboard=%q, want %q", got, want)
		}
		if got, want := a.Status(), "Copied"; got != want {
			t.Fatalf("platform copy source status=%q, want %q", got, want)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("platform copy source changed: %q", got)
		}
	})

	t.Run("InputCommand cut cuts the source selection", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, tailStart, tailEnd)
		tr.SetClipboard("before")
		if !tr.Command("cut") {
			t.Fatal("platform cut in source mode was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got, want := tr.Clipboard(), "tail"; got != want {
			t.Fatalf("platform cut source clipboard=%q, want %q", got, want)
		}
		if got := a.Document().Buffer().String(); got != withoutTail {
			t.Fatalf("platform cut source=%q, want %q", got, withoutTail)
		}
	})

	t.Run("InputCommand delete removes the source selection", func(t *testing.T) {
		a, tr := sourceModeRouteApp(t, tailStart, tailEnd)
		if !tr.Command("delete") {
			t.Fatal("platform delete in source mode was not handled")
		}
		if a.tableSel != nil {
			t.Fatalf("source mode kept table selection: %+v", a.tableSel)
		}
		if got := a.Document().Buffer().String(); got != withoutTail {
			t.Fatalf("platform delete source=%q, want %q", got, withoutTail)
		}
	})

	for _, cmd := range []string{"paste", "pasteAndMatchStyle"} {
		t.Run("InputCommand "+cmd+" pastes into the source editor", func(t *testing.T) {
			a, tr := sourceModeRouteApp(t, tailStart, tailEnd)
			tr.SetClipboard("P")
			if !tr.Command(cmd) {
				t.Fatalf("platform %s in source mode was not handled", cmd)
			}
			if a.tableSel != nil {
				t.Fatalf("source mode kept table selection: %+v", a.tableSel)
			}
			if got := a.Document().Buffer().String(); got != withTailPaste {
				t.Fatalf("platform %s source=%q, want %q", cmd, got, withTailPaste)
			}
		})
	}

	for _, tc := range []struct {
		action string
		clip   string
		want   string
	}{
		{"Copy", "before", src},
		{"Cut", "before", withoutMark},
		{"Paste", "P", withMarkPaste},
	} {
		t.Run("context menu "+tc.action+" acts on the source selection", func(t *testing.T) {
			a, tr := sourceModeRouteApp(t, markStart, markEnd)
			tr.SetClipboard(tc.clip)
			er, ok := tr.Find("Code editor")
			if !ok {
				t.Fatal("no editor in source mode")
			}
			r, ok := a.State().Rect(tailStart + 1)
			if !ok {
				t.Fatal("no rect for source text")
			}
			tr.RightClickAt(ui.Point{X: er.X + r.X + 1, Y: er.Y + r.Y + r.H/2})
			menu := strings.Join(tr.Menu(), "|")
			if strings.Contains(menu, "Delete table") || strings.Contains(menu, "Insert row above") {
				t.Fatalf("source mode menu offered table commands: %v", tr.Menu())
			}
			for _, item := range []string{"Cut", "Copy", "Paste"} {
				if !strings.Contains(menu, item) {
					t.Fatalf("source mode menu missing %q: %v", item, tr.Menu())
				}
			}
			if err := tr.ChooseMenuItem(tc.action); err != nil {
				t.Fatalf("menu %s in source mode: %v", tc.action, err)
			}
			tr.Frame()
			if a.tableSel != nil {
				t.Fatalf("source mode kept table selection: %+v", a.tableSel)
			}
			if got := a.Document().Buffer().String(); got != tc.want {
				t.Fatalf("menu %s source=%q, want %q", tc.action, got, tc.want)
			}
			if tc.action == "Copy" || tc.action == "Cut" {
				if got, want := tr.Clipboard(), "**keep**"; got != want {
					t.Fatalf("menu %s clipboard=%q, want %q", tc.action, got, want)
				}
			}
		})
	}
}
