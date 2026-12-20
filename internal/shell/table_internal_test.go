package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/editing"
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
	if want := float32(tableMaxGridHeight + tableToolbarHeight); blocks[0].Height != want {
		t.Fatalf("tall table block height %v, want %v", blocks[0].Height, want)
	}
	head, ok := tr.Find("h1")
	if !ok {
		t.Fatal("header cell not found")
	}
	toolbar, ok := tr.Find("+ Row")
	if !ok {
		t.Fatal("toolbar not found")
	}
	tr.Scroll(ui.Point{X: head.X + 10, Y: head.Y + 13}, 0, 600)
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
		if got := style.Resolve(sp.Style); got.BaselineShift() != 0 && got.FontSize() == 10 {
			shifted++
		}
	}
	if shifted != 2 {
		t.Fatalf("shifted script spans = %d, want 2: %+v", shifted, spans)
	}
}
