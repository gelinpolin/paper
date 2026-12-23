package shell_test

import (
	"fmt"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// outlineShortcut presses Typora's Outline chord: Command+Control+1 on
// macOS, Ctrl+Shift+1 elsewhere.
func outlineShortcut(tr *ui.Tester) {
	if runtime.GOOS == "darwin" {
		tr.Key(ui.Cmd|ui.Ctrl, ui.Key1)
		return
	}
	tr.Key(ui.Cmd|ui.Shift, ui.Key1)
}

// outlineApp opens a document with the outline shown: the sidebar starts
// hidden, as Typora's does, so every test here switches it on explicitly.
func outlineApp(t *testing.T, src string) (*shell.App, *ui.Tester) {
	t.Helper()
	a := shell.New(document.New("outline.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	a.ToggleOutline()
	tr.Frame()
	settleMotion(tr)
	return a, tr
}

// replacementSnapshot is the part of a replacement a scroll must not change:
// the editor's content callbacks are excluded because they are not comparable.
type replacementSnapshot struct {
	start, end int
	text       string
}

func replacementSnapshots(st *editor.State) []replacementSnapshot {
	rs := st.Replacements()
	out := make([]replacementSnapshot, 0, len(rs))
	for _, r := range rs {
		out = append(out, replacementSnapshot{start: r.Start, end: r.End, text: r.Text})
	}
	return out
}

// The outline lists ATX and setext headings as plain labels, one row per
// heading and each level further in than the last. The editor's own copy of
// the text is a text field, so a match here is a row of the outline.
func TestOutlineLabels(t *testing.T) {
	const src = "# 一级标题 H1\n\n" +
		"## **二级** heading\n\n" +
		"Setext 标题\n===\n\n" +
		"### *斜体* and `code`\n"
	_, tr := outlineApp(t, src)

	for _, want := range []string{"一级标题 H1", "二级 heading", "Setext 标题", "斜体 and code"} {
		if !tr.HasText(want) {
			t.Fatalf("the outline has no row %q: %q", want, tr.Texts())
		}
	}
	for _, gone := range []string{"**二级**", "===", "`code`", "Setext 标题\n"} {
		if tr.HasText(gone) {
			t.Fatalf("the outline kept the syntax %q: %q", gone, tr.Texts())
		}
	}

	h1, ok := tr.Find("一级标题 H1")
	if !ok {
		t.Fatal("no first heading")
	}
	h2, ok := tr.Find("二级 heading")
	if !ok {
		t.Fatal("no second heading")
	}
	setext, ok := tr.Find("Setext 标题")
	if !ok {
		t.Fatal("no setext heading")
	}
	h3, ok := tr.Find("斜体 and code")
	if !ok {
		t.Fatal("no third heading")
	}
	if !(h1.X < h2.X && h2.X < h3.X) {
		t.Fatalf("levels are not indented further each time: %v %v %v", h1.X, h2.X, h3.X)
	}
	if !(h1.Y < h2.Y && h2.Y < setext.Y && setext.Y < h3.Y) {
		t.Fatalf("rows are not in source order: %v %v %v %v", h1.Y, h2.Y, setext.Y, h3.Y)
	}
}

// A document with no heading says so, and adding one replaces the note in the
// same frame.
func TestOutlineEmptyState(t *testing.T) {
	a, tr := outlineApp(t, "just text\n")
	if !tr.HasText("No headings") {
		t.Fatalf("no empty note: %q", tr.Texts())
	}
	a.Document().Replace(0, 0, "# Now\n\n")
	tr.Frame()
	if tr.HasText("No headings") {
		t.Fatalf("the empty note survived the new heading: %q", tr.Texts())
	}
	if !tr.HasText("Now") {
		t.Fatalf("the new heading is missing: %q", tr.Texts())
	}
}

// outlineDoc builds a document tall enough that a heading far down needs a
// scroll, with a heading named Deep near the end.
func outlineDoc() (string, int) {
	var b strings.Builder
	b.WriteString("# Top\n\n## Second\n\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "paragraph %d\n\n", i)
	}
	b.WriteString("## Deep\n\ntail\n")
	src := b.String()
	return src, strings.Index(src, "Deep")
}

// A click on an outline row scrolls its heading to the top of the editor and
// highlights the row. The caret, the selection, the source and the projection
// stay as they were, and the keyboard stays in the editor.
func TestOutlineClickScrollsAndKeepsSelection(t *testing.T) {
	src, off := outlineDoc()
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	tr.Frame()
	if y := st.ScrollY(); y != 0 {
		t.Fatalf("the editor starts scrolled to %v", y)
	}
	beforeSel := st.Selection()
	beforeSrc := a.Document().Buffer().String()
	beforeReplacements := replacementSnapshots(st)

	beforeModified := a.Document().Modified()

	if err := tr.Click("Deep"); err != nil {
		t.Fatalf("click Deep: %v", err)
	}
	tr.Frame()
	settleMotion(tr)

	if y := st.ScrollY(); y <= 0 {
		t.Fatalf("the click did not scroll: ScrollY=%v", y)
	}
	r, ok := st.Rect(off)
	if !ok {
		t.Fatal("no rect for the Deep heading after the click")
	}
	if math.Abs(float64(r.Y)) > 0.5 {
		t.Fatalf("the heading sits at y=%.1f, want the editor's top", r.Y)
	}
	if sel := st.Selection(); sel != beforeSel {
		t.Fatalf("the click moved the selection to %+v, want %+v", sel, beforeSel)
	}
	if got := a.Document().Buffer().String(); got != beforeSrc {
		t.Fatalf("the click changed the source to %q", got)
	}
	if got := replacementSnapshots(st); !reflect.DeepEqual(got, beforeReplacements) {
		t.Fatalf("the click changed the projection: %+v, want %+v", got, beforeReplacements)
	}
	if a.Document().Modified() != beforeModified {
		t.Fatal("the click marked the document modified")
	}
	info, ok := tr.AccessByRole(ui.RoleTreeItem, "Deep")
	if !ok || !info.Selected {
		t.Fatalf("the clicked row is not selected: %+v (found %v)", info, ok)
	}
	if top, _ := tr.AccessByRole(ui.RoleTreeItem, "Top"); top.Selected {
		t.Fatal("an unclicked row is selected too")
	}
	if !st.Focused() {
		t.Fatal("clicking the outline took the keyboard from the editor")
	}

	// Typing continues in the editor at the unchanged caret.
	tr.Type("x")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "x"+src; got != want {
		t.Fatalf("typing after the click wrote %q, want %q", got, want)
	}
}

// Clicking the row already chosen, after the user scrolled away by hand,
// scrolls back to its heading: ui.Sidebar skips an equal selection, so the
// outline's press follow-up scrolls directly instead of relying on the
// selected signal's effect.
func TestOutlineSameRowClickScrollsAgain(t *testing.T) {
	src, _ := outlineDoc()
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	tr.Frame()
	if err := tr.Click("Deep"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	settleMotion(tr)
	if st.ScrollY() <= 0 {
		t.Fatal("the first click did not scroll")
	}

	st.SetScrollY(0)
	tr.Frame()
	if st.ScrollY() != 0 {
		t.Fatalf("the editor did not go back to the top: %v", st.ScrollY())
	}
	if err := tr.Click("Deep"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	settleMotion(tr)
	if st.ScrollY() <= 0 {
		t.Fatal("the second click did not scroll back to the chosen row")
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "Deep"); !ok {
		t.Fatal("the chosen row disappeared after the repeat click")
	}
	if !st.Focused() {
		t.Fatal("a repeat click on the chosen row left the keyboard in the sidebar")
	}
	tr.Type("x")
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "x"+src {
		t.Fatalf("typing after a repeat click wrote %q, want %q", got[:20], "x"+src[:19])
	}
}

// The switch is visible in the status bar and on Cmd+Shift+O, the sidebar is
// hidden at first, and its state survives frames and edits for the session.
func TestOutlineToggle(t *testing.T) {
	const src = "# One\n\nbody\n"
	a := shell.New(document.New("outline.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	if a.OutlineVisible() || tr.HasText("One") {
		t.Fatalf("the outline shows before it was asked to: visible=%v %q", a.OutlineVisible(), tr.Texts())
	}
	button, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok {
		t.Fatal("the status bar has no outline switch")
	}
	if button.Checked {
		t.Fatal("the switch is pressed while the outline is hidden")
	}

	outlineShortcut(tr)
	tr.Frame()
	settleMotion(tr)
	if !a.OutlineVisible() || !tr.HasText("One") {
		t.Fatalf("Cmd+Shift+O did not show the outline: visible=%v %q", a.OutlineVisible(), tr.Texts())
	}
	if b, _ := tr.AccessByRole(ui.RoleButton, "Sidebar"); !b.Checked {
		t.Fatal("the switch is not pressed while the outline shows")
	}

	// It stays shown over frames and an edit, still one state for the session.
	tr.Frame()
	tr.Frame()
	a.Document().Replace(0, 0, "intro\n\n")
	tr.Frame()
	if !a.OutlineVisible() {
		t.Fatal("the outline hid itself after an edit")
	}

	outlineShortcut(tr)
	tr.Frame()
	settleMotion(tr)
	if a.OutlineVisible() || tr.HasText("One") {
		t.Fatalf("Cmd+Shift+O did not hide the outline: visible=%v %q", a.OutlineVisible(), tr.Texts())
	}

	// The status bar's control toggles it too, without taking the keyboard.
	button, _ = tr.AccessByRole(ui.RoleButton, "Sidebar")
	tr.ClickAt(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
	tr.Frame()
	if !a.OutlineVisible() {
		t.Fatal("the status switch did not show the outline")
	}
	if !a.State().Focused() {
		t.Fatal("the status switch took the keyboard from the editor")
	}
	button, _ = tr.AccessByRole(ui.RoleButton, "Sidebar")
	tr.ClickAt(ui.Point{X: button.Bounds.X + button.Bounds.W/2, Y: button.Bounds.Y + button.Bounds.H/2})
	tr.Frame()
	settleMotion(tr)
	if a.OutlineVisible() {
		t.Fatal("the status switch did not hide the outline")
	}
}

// Edits update the rows on the frame they land: text, additions, ATX to
// setext, CJK, and removal.
func TestOutlineUpdatesAfterEdits(t *testing.T) {
	a, tr := outlineApp(t, "# One\n\nbody\n")
	if !tr.HasText("One") {
		t.Fatalf("no initial row: %q", tr.Texts())
	}

	// Change the heading text.
	a.Document().Replace(2, 5, "Uno")
	tr.Frame()
	if !tr.HasText("Uno") || tr.HasText("One") {
		t.Fatalf("the row did not follow the text change: %q", tr.Texts())
	}

	// Add a heading above it.
	a.Document().Replace(0, 0, "## New\n\n")
	tr.Frame()
	if !tr.HasText("New") {
		t.Fatalf("the added heading is missing: %q", tr.Texts())
	}
	newRow, _ := tr.Find("New")
	unoRow, _ := tr.Find("Uno")
	if !(newRow.Y < unoRow.Y) {
		t.Fatalf("the added row is not above the old one: %v %v", newRow.Y, unoRow.Y)
	}

	// ATX to setext, in CJK.
	a.Document().Replace(0, len(a.Document().Src()), "Setext 标题\n===\n")
	tr.Frame()
	if !tr.HasText("Setext 标题") || tr.HasText("Uno") {
		t.Fatalf("the setext heading is not the one row: %q", tr.Texts())
	}

	// Setext to ATX, in CJK.
	a.Document().Replace(0, len(a.Document().Src()), "### 中文标题\n\nbody\n")
	tr.Frame()
	if !tr.HasText("中文标题") || tr.HasText("Setext 标题") {
		t.Fatalf("the ATX heading is not the one row: %q", tr.Texts())
	}
	deep, _ := tr.Find("中文标题")

	// A level change moves the same row further out.
	a.Document().Replace(0, len(a.Document().Src()), "# 中文标题\n\nbody\n")
	tr.Frame()
	top, ok := tr.Find("中文标题")
	if !ok {
		t.Fatalf("the row went missing on a level change: %q", tr.Texts())
	}
	if !(top.X < deep.X) {
		t.Fatalf("a level-1 row starts at x=%.1f, not left of the level-3 x=%.1f", top.X, deep.X)
	}

	// Remove every heading.
	a.Document().Replace(0, len(a.Document().Src()), "body\n")
	tr.Frame()
	if !tr.HasText("No headings") || tr.HasText("中文标题") {
		t.Fatalf("the removed heading survived: %q", tr.Texts())
	}
}

// The outline is derived state: opening and clicking it never writes the
// source, and the document still saves the bytes it was opened with.
func TestOutlineNeverWritesSource(t *testing.T) {
	const src = "# One\n\n## Two\n\ntext\n"
	a, tr := outlineApp(t, src)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("opening the outline changed the source to %q", got)
	}
	if a.Document().Modified() {
		t.Fatal("opening the outline marked the document modified")
	}
	if err := tr.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("clicking the outline changed the source to %q", got)
	}
	if a.Document().Modified() {
		t.Fatal("clicking the outline marked the document modified")
	}
}

// TestOutlineScreenshot keeps the headless render as visual evidence when
// asked for by PAPER_SCREENSHOT=1, so an ordinary test run writes nothing.
func TestOutlineScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/m2-outline.png")
	}
	const src = "# Paper\n\n" +
		"A native, source-first Markdown editor.\n\n" +
		"## Outline / 大纲\n\n" +
		"The sidebar lists every heading. **Derived** from the source, never written to it.\n\n" +
		"- Click a row to scroll to its heading.\n" +
		"- The row stays highlighted; the caret stays where it was.\n\n" +
		"### 二级标题\n\n" +
		"Setext 标题\n===\n\n" +
		"#### 更深一层\n\n" +
		"> Sources are the only authority.\n"
	a, tr := outlineApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	// A clicked row shows the highlight the reference screenshot describes.
	if err := tr.Click("Outline / 大纲"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Frame()
	settleMotion(tr)

	dir := filepath.Join("..", "..", "docs", "images")
	path := filepath.Join(dir, "m2-outline.png")
	f, err := os.CreateTemp(dir, ".m2-outline-*.png")
	if err != nil {
		t.Fatal(err)
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	if err := png.Encode(f, tr.Image()); err != nil {
		f.Close()
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
}

// With the sidebar focused, the arrows, Home, End and the first letters go on
// browsing it: the scroll effect does not take the keyboard back for a choice
// made by the keyboard.
func TestOutlineKeyboardBrowsingKeepsSidebarFocus(t *testing.T) {
	const src = "# Top\n\n## Second\n\n### Third\n"
	a, tr := outlineApp(t, src)
	if err := tr.Focus("Top"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if a.State().Focused() {
		t.Fatal("the editor has the focus instead of the sidebar")
	}

	check := func(label string) {
		t.Helper()
		info, ok := tr.AccessByRole(ui.RoleTreeItem, label)
		if !ok || !info.Selected {
			t.Fatalf("keyboard browsing did not choose %q: %+v (found %v)", label, info, ok)
		}
		if a.State().Focused() {
			t.Fatalf("choosing %q with the keyboard focused the editor", label)
		}
	}
	// Nothing is chosen yet, so the first Down enters the list.
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	check("Top")
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	check("Second")
	tr.Key(0, ui.KeyEnd)
	tr.Frame()
	check("Third")
	tr.Key(0, ui.KeyHome)
	tr.Frame()
	check("Top")
	tr.Key(0, ui.KeyS)
	tr.Frame()
	check("Second")

	// A pointer press is the one choice that gives the keyboard back.
	if err := tr.Click("Top"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !a.State().Focused() {
		t.Fatal("a pointer choice did not return the keyboard to the editor")
	}
}

// A heading with no text still gets a visible row, and the row scrolls like
// any other.
func TestOutlineEmptyHeadingLabel(t *testing.T) {
	a, tr := outlineApp(t, "##\n\nbody\n")
	if !tr.HasText("(empty heading)") {
		t.Fatalf("no fallback label for an empty heading: %q", tr.Texts())
	}
	if err := tr.Click("(empty heading)"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !a.State().Focused() {
		t.Fatal("clicking the empty heading row did not return the keyboard to the editor")
	}
	info, ok := tr.AccessByRole(ui.RoleTreeItem, "(empty heading)")
	if !ok || !info.Selected {
		t.Fatalf("the empty heading row is not selected: %+v (found %v)", info, ok)
	}
}

// Hiding the outline drops its chosen row, so opening it again and clicking
// the same heading is a fresh choice that scrolls there.
func TestOutlineSameRowAfterToggle(t *testing.T) {
	src, _ := outlineDoc()
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	tr.Frame()
	if err := tr.Click("Deep"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	settleMotion(tr)
	if st.ScrollY() <= 0 {
		t.Fatal("the first click did not scroll")
	}

	st.SetScrollY(0)
	tr.Frame()
	a.ToggleOutline()
	tr.Frame()
	settleMotion(tr)
	a.ToggleOutline()
	tr.Frame()
	settleMotion(tr)
	if info, _ := tr.AccessByRole(ui.RoleTreeItem, "Deep"); info.Selected {
		t.Fatal("hiding the outline kept its chosen row")
	}
	if err := tr.Click("Deep"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	settleMotion(tr)
	if st.ScrollY() <= 0 {
		t.Fatal("clicking the same heading after the toggle did not scroll")
	}
}

// The pane is 220 DIPs with a border on its right, the editor takes the rest
// of the window, and the status row is under the editor column alone.
func TestOutlineLayout(t *testing.T) {
	a, tr := outlineApp(t, "# One\n\n## Two\n\nbody\n")
	_ = a
	tree, ok := tr.AccessByRole(ui.RoleTree, "Outline")
	if !ok {
		t.Fatal("no named outline tree")
	}
	if tree.Bounds.W != 220 {
		t.Fatalf("the outline is %.1f DIPs wide, want 220", tree.Bounds.W)
	}
	field, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok {
		t.Fatal("no editor field")
	}
	if field.Bounds.X != tree.Bounds.X+tree.Bounds.W {
		t.Fatalf("the editor starts at x=%.1f, want the pane's right edge %.1f", field.Bounds.X, tree.Bounds.X+tree.Bounds.W)
	}
	if field.Bounds.W != 900-tree.Bounds.W {
		t.Fatalf("the editor is %.1f wide, want the remaining %.1f", field.Bounds.W, 900-tree.Bounds.W)
	}
	name, ok := tr.Find("outline.md")
	if !ok {
		t.Fatal("no filename in the status row")
	}
	toggle, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok {
		t.Fatal("no outline switch")
	}
	if name.X < field.Bounds.X || toggle.Bounds.X < field.Bounds.X {
		t.Fatalf("the status row is not under the editor column: name %.1f toggle %.1f editor %.1f", name.X, toggle.Bounds.X, field.Bounds.X)
	}
	if name.Y < field.Bounds.Y+field.Bounds.H || toggle.Bounds.Y < field.Bounds.Y+field.Bounds.H {
		t.Fatalf("the status row is not below the editor: name %.1f toggle %.1f editor bottom %.1f", name.Y, toggle.Bounds.Y, field.Bounds.Y+field.Bounds.H)
	}

	// The right edge is a border, not the surface on either side, all the way
	// down the pane.
	img := tr.Image()
	surface, editorBG := img.RGBAAt(2, 650), img.RGBAAt(500, 650)
	border := img.RGBAAt(219, 650)
	if border == surface || border == editorBG {
		t.Fatalf("x=219 is not a border: %v (sidebar %v, editor %v)", border, surface, editorBG)
	}
	for y := 20; y < 680; y += 20 {
		if got := img.RGBAAt(219, y); got != border {
			t.Fatalf("the right border breaks at y=%d: %v, want %v", y, got, border)
		}
	}
}

// The status row stays one line and keeps the Outline switch inside the window
// when it narrows, even with a long path and a long hint.
func TestOutlineStatusRowSurvivesNarrowWindow(t *testing.T) {
	path := "a/very/long/directory/for/the/status/row/outline.md"
	a := shell.New(document.New(path, "# One\n\nbody\n"))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	a.ToggleOutline()
	tr.Frame()
	a.SetStatus("a command result long enough to compete for the status row")
	tr.Frame()

	for _, size := range []struct{ w, h float32 }{{600, 500}, {360, 320}} {
		tr.Resize(size.w, size.h)
		tr.Frame()
		tr.Frame()
		name, ok := tr.Find(path)
		if !ok {
			t.Fatalf("%v: no filename in the status row", size)
		}
		pos, ok := tr.Find("Ln 1, Col 1")
		if !ok {
			t.Fatalf("%v: no caret position in the status row", size)
		}
		toggle, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
		if !ok || toggle.Bounds.W == 0 {
			t.Fatalf("%v: the outline switch is gone", size)
		}
		if toggle.Bounds.X+toggle.Bounds.W > size.w+0.5 || toggle.Bounds.Y+toggle.Bounds.H > size.h+0.5 {
			t.Fatalf("%v: the outline switch is outside the window: %+v", size, toggle.Bounds)
		}
		if name.H > 20 || pos.H > 20 {
			t.Fatalf("%v: the status row wrapped: name %+v pos %+v", size, name, pos)
		}
		if math.Abs(float64(name.Y+name.H/2-(pos.Y+pos.H/2))) > 1 {
			t.Fatalf("%v: the status texts are on different lines: name %+v pos %+v", size, name, pos)
		}
	}
}

// The rows show the heading's content, not its syntax: the parser's marker
// ranges are removed and real text that looks like syntax stays.
func TestOutlineRowsKeepContent(t *testing.T) {
	const src = "## `<b>`\n\n## a < b > c\n\n## a_b [x](u_v_w)\n\n## 2 * 3 * 4\n\n## my_var and your_var\n\n## A &amp; B\n"
	_, tr := outlineApp(t, src)
	for _, want := range []string{"<b>", "a < b > c", "a_b x", "2 * 3 * 4", "my_var and your_var", "A & B"} {
		if !tr.HasText(want) {
			t.Fatalf("no row %q: %q", want, tr.Texts())
		}
	}
	for _, gone := range []string{"a < b > c\n", "a_b [x](u_v_w)", "A &amp; B"} {
		for _, got := range tr.Texts() {
			if got == gone {
				t.Fatalf("a row kept the syntax %q", gone)
			}
		}
	}
}

// A bare URL, www address or mail address is a link with no markers: the
// source bytes are its visible label, so the row keeps them.
func TestOutlineBareLinksKeepSource(t *testing.T) {
	const src = "## https://ex.com\n\n## See https://ex.com\n\n## www.ex.com\n\n## me@example.com\n\n## https://ex.com and https://y.org\n\n## <https://ex.com>\n"
	_, tr := outlineApp(t, src)
	for _, want := range []string{
		"https://ex.com",
		"See https://ex.com",
		"www.ex.com",
		"me@example.com",
		"https://ex.com and https://y.org",
	} {
		if !tr.HasText(want) {
			t.Fatalf("no row %q: %q", want, tr.Texts())
		}
	}
}

// Hiding the outline while the sidebar has the keyboard from browsing returns
// the keyboard to the editor, so typing still reaches the document.
func TestOutlineHideReturnsKeyboard(t *testing.T) {
	const src = "# Top\n\n## Second\n\nbody\n"
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if err := tr.Focus("Top"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	if st.Focused() {
		t.Fatal("browsing the outline took the keyboard to the editor")
	}

	outlineShortcut(tr)
	tr.Frame()
	if a.OutlineVisible() {
		t.Fatal("Cmd+Shift+O did not hide the outline")
	}
	if !st.Focused() {
		t.Fatal("hiding the outline stranded the keyboard")
	}
	tr.Type("x")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), src+"x"; got != want {
		t.Fatalf("typing after hiding wrote %q, want %q", got, want)
	}
}
