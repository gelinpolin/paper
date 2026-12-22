package shell_test

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// sameCaret asserts that byte offsets in two documents show at the same place:
// the text between them has the same layout even though one source spells
// syntax the other does not.
func sameCaret(t *testing.T, a *shell.App, aOff int, b *shell.App, bOff int, what string) {
	t.Helper()
	ra, ok := a.State().Rect(aOff)
	if !ok {
		t.Fatalf("%s: no rect at tagged offset %d", what, aOff)
	}
	rb, ok := b.State().Rect(bOff)
	if !ok {
		t.Fatalf("%s: no rect at plain offset %d", what, bOff)
	}
	if ra.X != rb.X || ra.Y != rb.Y {
		t.Fatalf("%s: tagged shows at (%.1f, %.1f), plain at (%.1f, %.1f)",
			what, ra.X, ra.Y, rb.X, rb.Y)
	}
}

// Inline HTML tags take no width when hidden: every visible word of a tagged
// line lays out exactly where the same words lay out without the tags. That is
// what the user sees as "Ctrl + Alt + B".
func TestInlineHTMLRendersAsText(t *testing.T) {
	const tagged = "<kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>B</kbd>\n"
	const plain = "Ctrl + Alt + B\n"
	a, tra := blockApp(t, tagged)
	b, trb := blockApp(t, plain)
	a.State().Select(len(tagged), len(tagged))
	a.Apply()
	b.State().Select(len(plain), len(plain))
	b.Apply()
	tra.Frame()
	trb.Frame()
	if rs := a.State().Replacements(); len(rs) != 6 {
		t.Fatalf("%d replacements, want the six tags: %+v", len(rs), rs)
	} else {
		for _, r := range rs {
			if r.Text != "" {
				t.Fatalf("a hidden tag shows text: %+v", r)
			}
		}
	}
	for _, word := range []string{"Ctrl", "Alt", "B"} {
		sameCaret(t, a, strings.Index(tagged, word), b, strings.Index(plain, word), word)
	}
	sameCaret(t, a, len(tagged), b, len(plain), "line end")
}

// A hidden tag is one step for the editor's own caret motion, like every other
// replacement: the tag does not become a second cursor stop per byte.
func TestCaretStepsOverHiddenHTML(t *testing.T) {
	a := newApp(t, "a <kbd>b</kbd> c")
	st := a.State()
	st.Select(1, 1)
	for _, want := range []int{7, 14, 15} {
		if ok := st.Run(editor.MoveRight); !ok {
			t.Fatalf("MoveRight at %d did nothing", st.Cursor())
		}
		if got := st.Cursor(); got != want {
			t.Fatalf("MoveRight went to %d, want %d", got, want)
		}
	}
	st.Select(1, 1)
	st.Run(editor.SelectRight)
	if sel := st.Selection(); sel != (editor.Selection{Anchor: 1, Head: 7}) {
		t.Fatalf("SelectRight over the tag selected %+v", sel)
	}
}

// A comment is invisible: the line lays out as if the comment were not there.
func TestHTMLCommentRendersNothing(t *testing.T) {
	const tagged = "a <!-- hidden --> b\n"
	const plain = "a  b\n"
	a, tra := blockApp(t, tagged)
	b, trb := blockApp(t, plain)
	a.Apply()
	b.Apply()
	tra.Frame()
	trb.Frame()
	rs := a.State().Replacements()
	if len(rs) != 1 || rs[0].Start != 2 || rs[0].End != 17 || rs[0].Text != "" {
		t.Fatalf("comment replacements %+v", rs)
	}
	bOff := strings.LastIndex(plain, "b")
	sameCaret(t, a, strings.LastIndex(tagged, "b"), b, bOff, "text after the comment")
	sameCaret(t, a, len(tagged), b, len(plain), "line end")
}

// Renderable raw HTML blocks become native blocks with their source hidden;
// a caret inside one block reveals only that block's source.
func TestRawHTMLBlocksRenderAndStaySource(t *testing.T) {
	const src = "<div align=\"center\">\n  text\n</div>\n\n" +
		"<p style=\"color: red;\">Hi</p>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if rs := a.State().Replacements(); len(rs) != 2 {
		t.Fatalf("raw HTML block replacements = %+v, want both blocks hidden", rs)
	}
	if blocks := a.State().Blocks(); len(blocks) != 2 {
		t.Fatalf("raw HTML blocks draw = %+v, want two native blocks", blocks)
	} else {
		for _, b := range blocks {
			if b.Label != "HTML" || b.Content == nil || b.Height <= 0 {
				t.Fatalf("block %+v is not a native HTML block", b)
			}
		}
	}
	a.State().Select(1, 1)
	a.Apply()
	tr.Frame()
	if rs := a.State().Replacements(); len(rs) != 1 || rs[0].Start != strings.Index(src, "<p") {
		t.Fatalf("revealing the first block left replacements %+v", rs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the source changed to %q", got)
	}
}

// The two spaces of a hard break are hidden, so the line ends where its text
// does; the newline that makes the break is still in the source and the next
// line still starts a new row.
func TestHardBreakSpacesHidden(t *testing.T) {
	const tagged = "line one  \nline two\n"
	const plain = "line one\nline two\n"
	a, tra := blockApp(t, tagged)
	b, trb := blockApp(t, plain)
	a.State().Select(len(tagged), len(tagged))
	a.Apply()
	b.State().Select(len(plain), len(plain))
	b.Apply()
	tra.Frame()
	trb.Frame()
	rs := a.State().Replacements()
	if len(rs) != 1 || rs[0].Start != 8 || rs[0].End != 10 || rs[0].Text != "" {
		t.Fatalf("hard break replacements %+v", rs)
	}
	sameCaret(t, a, 10, b, 8, "the end of the first line")
	sameCaret(t, a, 11, b, 9, "the start of the second line")
	if got := a.Document().Buffer().String(); got != tagged {
		t.Fatalf("the source changed to %q", got)
	}
}

// Entities reach the editor as the decoded character, so a line with &amp;
// lays out like the same line with &.
func TestEntityRendersDecoded(t *testing.T) {
	const tagged = "A &amp; B &copy;\n"
	const plain = "A & B ©\n"
	a, tra := blockApp(t, tagged)
	b, trb := blockApp(t, plain)
	a.Apply()
	b.Apply()
	tra.Frame()
	trb.Frame()
	rs := a.State().Replacements()
	if len(rs) != 2 || rs[0].Text != "&" || rs[1].Text != "©" {
		t.Fatalf("entity replacements %+v", rs)
	}
	sameCaret(t, a, strings.Index(tagged, "B"), b, strings.Index(plain, "B"), "text after the first entity")
	sameCaret(t, a, len(tagged), b, len(plain), "line end")
}

// The headless render of inline HTML, comments, raw HTML blocks and a hard
// break is kept as visual evidence when asked for by PAPER_SCREENSHOT=1, so an
// ordinary test run writes nothing.
func TestK2bHTMLScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/k2b-html.png")
	}
	const src = "# Inline HTML, comments and breaks\n\n" +
		"Inline tags render as their text: <kbd>Ctrl</kbd> + <kbd>Alt</kbd> + <kbd>B</kbd>, " +
		"<abbr title=\"HyperText Markup Language\">HTML</abbr>, <sup>上标</sup>, " +
		"<sub>下标</sub> and <mark>高亮</mark>.\n\n" +
		"An image tag stays source because K2b draws no HTML image: " +
		"<img src=\"missing.png\" alt=\"X\">.\n\n" +
		"A comment disappears: before <!-- this comment is hidden --> after.\n\n" +
		"A hard break ends this line  \nand this text starts on the next row.\n\n" +
		"Raw HTML blocks stay source, with no centering and no folding:\n\n" +
		"<details>\n<summary>点我展开</summary>\n\nInside details.\n\n</details>\n\n" +
		"<div align=\"center\">\n  A raw div block.\n</div>\n"
	a := shell.New(document.New("k2b-html.md", src))
	tr := ui.NewTester(a.Mount, 900, 900)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	out := filepath.Join("..", "..", "docs", "images")
	path := filepath.Join(out, "k2b-html.png")
	f, err := os.CreateTemp(out, ".k2b-html-*.png")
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

// A simple <sup>/<sub> span reaches the editor as one measured text object
// covering the whole source span; entering the span restores ordinary inline
// HTML editing, and the buffer bytes never change.
func TestSupSubRenderAsShiftedObjectsAndReveal(t *testing.T) {
	const src = "E = mc<sup>2</sup> and H<sub>2</sub>O\n"
	a, tr := blockApp(t, src)
	a.Apply()
	tr.Frame()
	var objects []editor.Replacement
	for _, r := range a.State().Replacements() {
		if r.Content != nil {
			objects = append(objects, r)
		}
	}
	if len(objects) != 2 {
		t.Fatalf("script objects = %d, want 2: %+v", len(objects), objects)
	}
	supStart, supEnd := strings.Index(src, "<sup>"), strings.Index(src, "</sup>")+len("</sup>")
	subStart, subEnd := strings.Index(src, "<sub>"), strings.Index(src, "</sub>")+len("</sub>")
	if objects[0].Start != supStart || objects[0].End != supEnd || objects[0].Width <= 0 || objects[0].Label != "superscript 2" {
		t.Fatalf("sup object = %+v", objects[0])
	}
	if objects[1].Start != subStart || objects[1].End != subEnd || objects[1].Width <= 0 || objects[1].Label != "subscript 2" {
		t.Fatalf("sub object = %+v", objects[1])
	}
	// The span's tags are hidden alone when the caret enters the inner text;
	// no object replacement remains for that span.
	inside := strings.Index(src, "2</sup>")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	for _, r := range a.State().Replacements() {
		if r.Content != nil && r.Start == supStart && r.End == supEnd {
			t.Fatalf("sup object stayed while the caret was inside: %+v", r)
		}
	}
	// Leaving restores the object; the source stays exact.
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	found := false
	for _, r := range a.State().Replacements() {
		if r.Content != nil && r.Start == supStart && r.End == supEnd {
			found = true
		}
	}
	if !found {
		t.Fatal("sup object did not return after leaving the span")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("script rendering changed source to %q", got)
	}
}
