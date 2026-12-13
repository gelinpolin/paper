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

// A click on a task's check box edits the Markdown source as one undo step,
// outside source mode: the caret stays where it was, the marker stays hidden,
// and one undo puts the box back.
func TestTaskCheckboxClickTogglesSource(t *testing.T) {
	const src = "- [ ] task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()

	toggle := func(label, want string) {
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
	}

	toggle("Not done", "- [x] task\n")
	if !a.Document().Modified() {
		t.Fatal("a checkbox toggle left the document unmodified")
	}
	if _, ok := tr.Find("Done"); !ok {
		t.Fatal("the box is not named Done after checking it")
	}
	if _, ok := tr.Find("Not done"); ok {
		t.Fatal("the box still has its unchecked label")
	}
	toggle("Done", "- [ ] task\n")

	// One click is one undo step: one undo restores the source.
	if err := tr.Click("Not done"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if !st.Run(editor.Undo) {
		t.Fatal("the toggle was not an undo step")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo left %q, want %q", got, src)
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
	if err := tr.Click("Not done"); err != nil {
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
	if err := tr.Click("Not done"); err != nil {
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
	if err := tr.Click("Not done"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got, want := string(a.Document().Bytes()), "- [x] task\r\n"; got != want {
		t.Fatalf("CRLF task toggled to %q, want %q", got, want)
	}
}

// The quote's left border is a continuous run of the same pixels across
// adjacent rows, the blank ">" line included, with no row gap.
func TestQuoteBorderIsContinuous(t *testing.T) {
	const src = "> one\n>\n> three\n\nbody\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()

	first, ok := st.Rect(2) // the "o" of "one", after "> "
	if !ok {
		t.Fatal("no rect for the first quote line")
	}
	thirdAt := strings.Index(src, "three") + 2
	last, ok := st.Rect(thirdAt)
	if !ok {
		t.Fatal("no rect for the last quote line")
	}
	x := int(math.Round(float64(first.X))) - 19 + 2
	y0 := int(math.Round(float64(first.Y)))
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

// The headless render of quotes and tasks is kept as visual evidence when
// asked for by PAPER_SCREENSHOT=1, so an ordinary test run writes nothing.
func TestTyporaScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") == "" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/typora-quote-task.png")
	}
	const src = "# Quotes and tasks\n\n" +
		"> A quote with **bold** wording,\n" +
		"> a second line, and\n" +
		">\n" +
		"> > a nested one.\n" +
		">\n" +
		"> - [ ] first task\n" +
		"> - [x] second task\n"
	a, tr := blockApp(t, src)
	st := a.State()
	st.Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	path := filepath.Join("..", "..", "docs", "images", "typora-quote-task.png")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, tr.Image()); err != nil {
		t.Fatal(err)
	}
}
