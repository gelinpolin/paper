package shell_test

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// nameCheckBox asserts the check box named label is read with the state want:
// one accessible control per task, not one per replacement cell.
func nameCheckBox(t *testing.T, tr *ui.Tester, label string, want bool) {
	t.Helper()
	info, ok := tr.AccessByRole(ui.RoleCheckBox, label)
	if !ok {
		t.Fatalf("no check box named %q", label)
	}
	if info.Checked != want {
		t.Fatalf("check box %q is checked=%v, want %v", label, info.Checked, want)
	}
	if info.Focusable {
		t.Fatalf("check box %q takes keyboard focus; the editor's typing must keep it", label)
	}
}

// A click on a task's check box edits the Markdown source as one undo step,
// outside source mode: the caret stays where it was, the marker stays hidden,
// and Cmd+Z puts the box back and redraws it.
func TestTaskCheckboxClickTogglesSource(t *testing.T) {
	const src = "- [ ] task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	nameCheckBox(t, tr, taskName(false), false)

	toggle := func(label, want string, checked bool) {
		t.Helper()
		if err := tr.Click(label); err != nil {
			t.Fatalf("click %q: %v", label, err)
		}
		tr.Frame()
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("after clicking %q the source is %q, want %q", label, got, want)
		}
		if sel := st.Selection(); sel != (editor.Selection{Anchor: len(src), Head: len(src)}) {
			t.Fatalf("clicking %q moved the caret to %+v", label, sel)
		}
		if !st.Focused() {
			t.Fatalf("clicking %q took the keyboard from the editor", label)
		}
		// The box is still a replacement: the click did not reveal the
		// source marker.
		shown := false
		for _, r := range st.Replacements() {
			if r.Start == 2 && r.End == 6 && r.Interactive {
				shown = true
			}
		}
		if !shown {
			t.Fatalf("clicking %q revealed the task marker: %+v", label, st.Replacements())
		}
		nameCheckBox(t, tr, taskName(checked), checked)
	}

	toggle(taskName(false), "- [x] task\n", true)
	if !a.Document().Modified() {
		t.Fatal("a checkbox toggle left the document unmodified")
	}
	if _, ok := tr.Find(taskName(false)); ok {
		t.Fatal("the box still has its unchecked label")
	}
	toggle(taskName(true), "- [ ] task\n", false)

	// One click is one undo step, and one frame after the keyboard's undo the
	// box is redrawn: no stale tick or label survives.
	if err := tr.Click(taskName(false)); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one Cmd+Z left %q, want %q", got, src)
	}
	nameCheckBox(t, tr, taskName(false), false)
	if _, ok := tr.AccessByRole(ui.RoleCheckBox, taskName(true)); ok {
		t.Fatal("the checked control survived the undo")
	}
}

// taskName is the accessible name every task in this file has: the action and
// the task's own text.
func taskName(checked bool) string {
	if checked {
		return "Done: task"
	}
	return "Not done: task"
}

// An uppercase [X] box counts as checked and toggles back to a space.
func TestTaskCheckboxUppercase(t *testing.T) {
	const src = "- [X] task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	nameCheckBox(t, tr, taskName(true), true)
	if err := tr.Click(taskName(true)); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "- [ ] task\n"; got != want {
		t.Fatalf("an uppercase box toggled to %q, want %q", got, want)
	}
}

// The whole 20 DIP cell toggles: a press in the gap after the 14 DIP box is
// not dead and does not put the caret in the marker.
func TestTaskCheckboxMarginPress(t *testing.T) {
	const src = "- [ ] task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	box, ok := tr.Find(taskName(false))
	if !ok {
		t.Fatal("no check box named Not done")
	}
	// The box is flush left in its 20 DIP cell, so x+W+2 is in the right
	// margin, before the text.
	tr.ClickAt(ui.Point{X: box.X + box.W + 2, Y: box.Y + box.H/2})
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "- [x] task\n"; got != want {
		t.Fatalf("a margin press wrote %q, want %q", got, want)
	}
	if sel := st.Selection(); sel != (editor.Selection{Anchor: len(src), Head: len(src)}) {
		t.Fatalf("a margin press moved the caret to %+v", sel)
	}
}

// The box is flush left in its 20 DIP cell and centred on the text's line, so
// the cell's gap is the only space before the text.
func TestTaskCheckboxAlignment(t *testing.T) {
	const src = "- [ ] task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	box, ok := tr.Find(taskName(false))
	if !ok {
		t.Fatal("no check box named Not done")
	}
	text, ok := st.Rect(6) // the "t" of "task"
	if !ok {
		t.Fatal("no rect for the task text")
	}
	if box.W != 14 || box.H != 14 {
		t.Fatalf("the box is %.1fx%.1f, want 14x14", box.W, box.H)
	}
	if got := box.X + 20; got != text.X {
		t.Fatalf("the text starts at x=%.1f, want the cell's end %.1f", text.X, got)
	}
	if got := box.Y + box.H/2; math.Abs(float64(got-(text.Y+text.H/2))) > 0.5 {
		t.Fatalf("the box centre y=%.1f is not on the text's centre %.1f", got, text.Y+text.H/2)
	}
}

// A task's box moves with edits before it: the control still edits the right
// source byte after the line has shifted.
func TestTaskCheckboxFollowsEdits(t *testing.T) {
	const src = "- [ ] task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	// Shift the task line by inserting a paragraph before it.
	st.Buffer.Edit(editor.Edit{Start: 0, End: 0, Text: "intro\n\n"})
	a.Apply()
	tr.Frame()
	if err := tr.Click(taskName(false)); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "intro\n\n- [x] task\n"; got != want {
		t.Fatalf("after the shift the click wrote %q, want %q", got, want)
	}
}

// An ordered task keeps its number and toggles only the box.
func TestTaskCheckboxOrdered(t *testing.T) {
	const src = "1. [ ] task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if err := tr.Click(taskName(false)); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "1. [x] task\n"; got != want {
		t.Fatalf("ordered task toggled to %q, want %q", got, want)
	}
}

// A CRLF task keeps its line endings: only the byte between the brackets
// changes.
func TestTaskCheckboxCRLF(t *testing.T) {
	const src = "- [ ] task\r\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if err := tr.Click(taskName(false)); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got, want := string(a.Document().Bytes()), "- [x] task\r\n"; got != want {
		t.Fatalf("CRLF task toggled to %q, want %q", got, want)
	}
}

// quoteBorder checks that the quote's border is one continuous run of the same
// pixels from the first to the last of the given text offsets, and that their
// text starts at the same x: bars share one left edge and text one indent.
func quoteBorder(t *testing.T, tr *ui.Tester, st *editor.State, offsets ...int) {
	t.Helper()
	rects := make([]ui.Rect, 0, len(offsets))
	for _, off := range offsets {
		r, ok := st.Rect(off)
		if !ok {
			t.Fatalf("no rect for offset %d", off)
		}
		rects = append(rects, r)
	}
	for _, r := range rects[1:] {
		if r.X != rects[0].X {
			t.Fatalf("text x differs: %.1f and %.1f", rects[0].X, r.X)
		}
	}
	x := int(math.Round(float64(rects[0].X))) - 19 + 2
	y0 := int(math.Round(float64(rects[0].Y)))
	last := rects[len(rects)-1]
	y1 := int(math.Round(float64(last.Y + last.H)))
	img := tr.Image()
	if x < 0 || y0 < 0 || y1 <= y0 || y1 > img.Rect.Dy() || x >= img.Rect.Dx() {
		t.Fatalf("bar span x=%d y=%d..%d outside the %v image", x, y0, y1, img.Rect)
	}
	border := img.RGBAAt(x, (y0+y1)/2)
	if border == img.RGBAAt(2, 2) {
		t.Fatalf("x=%d is the window background, not the quote border", x)
	}
	for y := y0; y < y1; y++ {
		if got := img.RGBAAt(x, y); got != border {
			t.Fatalf("the quote border breaks at y=%d: %v, want %v", y, got, border)
		}
	}
}

// The border runs through adjacent quote rows, the blank ">" line included,
// with no row gap.
func TestQuoteBorderIsContinuous(t *testing.T) {
	const src = "> one\n>\n> three\n\nbody\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	quoteBorder(t, tr, st, 2, strings.Index(src, "three"))
}

// A quote inside a list item keeps one bar x and one text indent on its
// continuation line, whether the source indents it by two or three spaces.
func TestQuoteInListBorderAligns(t *testing.T) {
	for _, src := range []string{
		"- > quote\n  > more\n",
		"- > quote\n   > more\n",
		"1. > quote\n   > more\n",
	} {
		t.Run(strings.ReplaceAll(src, "\n", "|"), func(t *testing.T) {
			a, tr := blockApp(t, src)
			st := a.State()
			st.Select(len(src), len(src))
			a.Apply()
			tr.Frame()
			tr.Frame()
			quoteBorder(t, tr, st, strings.Index(src, "quote"), strings.Index(src, "more"))
			if !strings.HasPrefix(src, "- ") {
				return // an ordered marker's width is its own text
			}
			// The continuation line's pad is inkless: the bullet's width is
			// held without a second bullet showing, while the item's first
			// line still draws its bullet.
			first, _ := st.Rect(strings.Index(src, "quote"))
			second, _ := st.Rect(strings.Index(src, "more"))
			img := tr.Image()
			left := int(math.Round(float64(st.TextX())))
			bg := img.RGBAAt(2, 2)
			bullet := false
			// Start past the indent guide the editor draws at the line start.
			for x := left + 4; x < left+18; x++ {
				if img.RGBAAt(x, int(first.Y+first.H/2)) != bg {
					bullet = true
					break
				}
			}
			if !bullet {
				t.Fatalf("the item's bullet is missing between x=%d and %d", left, left+18)
			}
			for x := left + 4; x < left+18; x++ {
				if got := img.RGBAAt(x, int(second.Y+second.H/2)); got != bg {
					t.Fatalf("the continuation pad paints a second bullet at x=%d: %v", x, got)
				}
			}
		})
	}
}

// Nested quote rows and a quote holding a task line keep the outer bar
// continuous and at one x.
func TestQuoteBorderWithNestedAndTaskRows(t *testing.T) {
	const nested = "> outer\n> > inner\n> outer again\n\nx\n"
	const withTask = "> quote one\n> - [ ] task\n> quote two\n\nx\n"
	for _, src := range []string{nested, withTask} {
		t.Run(strings.ReplaceAll(src, "\n", "|"), func(t *testing.T) {
			a, tr := blockApp(t, src)
			st := a.State()
			st.Select(len(src), len(src))
			a.Apply()
			tr.Frame()
			tr.Frame()
			first, last := "outer", "outer again"
			if strings.Contains(src, "quote two") {
				first, last = "quote one", "quote two"
			}
			quoteBorder(t, tr, st, strings.Index(src, first), strings.Index(src, last))
		})
	}
}

// A press on the quote bar is not a control: it reaches the text and puts the
// caret on the quote's line, revealing the source as any other click does.
func TestQuoteBarPressFallsThroughToText(t *testing.T) {
	const src = "> one\n> two\n\nx\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	text, ok := st.Rect(2) // the "o" of "one", after "> "
	if !ok {
		t.Fatal("no rect for the quote text")
	}
	tr.ClickAt(ui.Point{X: text.X - 10, Y: text.Y + text.H/2})
	tr.Frame()
	if line := st.CursorPos().Line; line != 0 {
		t.Fatalf("the bar press put the caret on line %d, want the quote's line 0", line)
	}
	if rs := st.Replacements(); len(rs) != 0 {
		t.Fatalf("the bar press did not reveal the quote: %+v", rs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the bar press changed the source to %q", got)
	}
}

// A soft-wrapped quote keeps its border on the source line's first row only:
// MyGo 1.0's wrapIndent reads the leading spaces of the displayed text, which
// a replacement's object character is not, so wrapped rows start at the bar's
// column. This pins that limitation until wrapIndent can be driven by a
// replacement; see ADR 0011.
func TestSoftWrappedQuoteBorderPinsMyGoLimit(t *testing.T) {
	src := "> " + strings.Repeat("word ", 80) + "\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	first, ok := st.Rect(2)
	if !ok {
		t.Fatal("no rect for the first quote row")
	}
	// The first offset on a later row starts that wrapped row.
	var rowStart ui.Rect
	found := false
	for off := 2; off < len(src); off++ {
		r, ok := st.Rect(off)
		if ok && r.Y > first.Y {
			rowStart, found = r, true
			break
		}
	}
	if !found {
		t.Fatalf("the quote did not wrap after y=%.1f", first.Y)
	}
	barX := int(math.Round(float64(first.X))) - 19
	if got := int(math.Round(float64(rowStart.X))); got != barX {
		t.Fatalf("the wrapped row starts at x=%d, want the bar column %d (the pinned limit)", got, barX)
	}
	img := tr.Image()
	border := img.RGBAAt(barX+2, int(first.Y+first.H/2))
	if border == img.RGBAAt(2, 2) {
		t.Fatalf("x=%d is not the first row's border", barX+2)
	}
	if wrapped := img.RGBAAt(barX+2, int(rowStart.Y+rowStart.H/2)); wrapped == border {
		t.Fatal("the wrapped row paints the border: MyGo now supports a wrapped quote indent, change this test")
	}
}

// The headless render of quotes and tasks is kept as visual evidence when
// asked for by PAPER_SCREENSHOT=1, so an ordinary test run writes nothing.
func TestTyporaScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/typora-quote-task.png")
	}
	const src = "# Quotes and tasks\n\n" +
		"> A quote with **bold** wording,\n" +
		"> a second line, and\n" +
		">\n" +
		"> > a nested one.\n" +
		">\n" +
		"> - [ ] first task\n" +
		"> - [x] second task\n\n" +
		"- > a list quote\n" +
		"  > continued\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	dir := filepath.Join("..", "..", "docs", "images")
	path := filepath.Join(dir, "typora-quote-task.png")
	f, err := os.CreateTemp(dir, ".typora-quote-task-*.png")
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
