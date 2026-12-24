package shell

import (
	"image"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

// Moving the pointer onto a link names it in the status bar; moving off it
// clears the name, so plain text never looks like a link.
func TestHoverNamesTheLinkInStatus(t *testing.T) {
	const src = "A [link](https://example.com) here."
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	rect, ok := a.State().Rect(strings.Index(src, "link"))
	if !ok {
		t.Fatal("no rect for the link")
	}
	tr.MoveTo(ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2})
	tr.Frame()
	if !tr.HasText("https://example.com") {
		t.Fatal("the status bar does not name the link")
	}

	plain, ok := a.State().Rect(strings.Index(src, "here"))
	if !ok {
		t.Fatal("no rect for the plain word")
	}
	tr.MoveTo(ui.Point{X: plain.X + plain.W/2, Y: plain.Y + plain.H/2})
	tr.Frame()
	if tr.HasText("https://example.com") {
		t.Fatal("the status bar still names the link over plain text")
	}
}

// Holding Ctrl over a link fills the link's bytes, so the whole link is
// highlighted rather than one word, and letting go or leaving it clears them.
func TestCtrlHoverHighlightsTheLink(t *testing.T) {
	const src = "A [link](https://example.com) here."
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	idx := strings.Index(src, "[link]") // the link's first byte
	rect, ok := a.State().Rect(idx)
	if !ok {
		t.Fatal("no rect for the link")
	}
	p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}

	tr.HoldModifiers(ui.Ctrl)
	tr.MoveTo(p)
	tr.Frame()
	got := a.State().TextBackgrounds
	wantEnd := idx + len("[link](https://example.com)")
	if len(got) != 1 || got[0].Start != idx || got[0].End != wantEnd {
		t.Fatalf("highlight %+v", got)
	}

	tr.HoldModifiers(0)
	tr.MoveTo(p)
	tr.Frame()
	if got := a.State().TextBackgrounds; len(got) != 0 {
		t.Fatalf("highlight without Ctrl %+v", got)
	}
}

// Holding Ctrl over a real link (Markdown or paired raw HTML anchor) shows
// the hand pointer; plain prose keeps the I-beam and releasing Ctrl returns
// it. Source bytes never change.
func TestCtrlHoverShowsLinkPointerCursor(t *testing.T) {
	const src = "A [link](https://example.com), <a href=\"https://e.test\">anchor</a>, 中文 [中文链接](https://e.test/zh) here.\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	atOffset := func(i int) ui.Point {
		t.Helper()
		rect, ok := a.State().Rect(i)
		if !ok {
			t.Fatalf("no rect at offset %d", i)
		}
		return ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	}
	at := func(text string) ui.Point {
		t.Helper()
		i := strings.Index(src, text)
		if i < 0 {
			t.Fatalf("missing %q", text)
		}
		return atOffset(i)
	}
	link, plain, anchor := at("link"), at("here"), at("anchor")
	cjk := atOffset(strings.Index(src, "中文链接") + len("中"))

	tr.MoveTo(link)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorText {
		t.Fatalf("pointer over link without Ctrl: %v, want I-beam", got)
	}
	tr.HoldModifiers(ui.Ctrl)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorPointer {
		t.Fatalf("pointer over link with Ctrl: %v, want hand", got)
	}
	tr.MoveTo(plain)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorText {
		t.Fatalf("pointer over plain text with Ctrl: %v, want I-beam", got)
	}
	tr.MoveTo(anchor)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorPointer {
		t.Fatalf("pointer over raw HTML anchor with Ctrl: %v, want hand", got)
	}
	tr.MoveTo(cjk)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorPointer {
		t.Fatalf("pointer over CJK link with Ctrl: %v, want hand", got)
	}
	tr.MoveTo(link)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorPointer {
		t.Fatalf("moved back over link with Ctrl: %v, want hand", got)
	}
	tr.HoldModifiers(0)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorText {
		t.Fatalf("pointer over link after releasing Ctrl: %v, want I-beam", got)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed while hovering: %q", got)
	}
}

// The highlight is painted, not just held in the state: the link's pixels
// change while Ctrl is held over it, and change back after.
func TestCtrlHoverPaints(t *testing.T) {
	const src = "A [link](https://example.com) here."
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	idx := strings.Index(src, "[link]")
	rect, ok := a.State().Rect(idx)
	if !ok {
		t.Fatal("no rect for the link")
	}
	p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	before := tr.Image()

	tr.HoldModifiers(ui.Ctrl)
	tr.MoveTo(p)
	tr.Frame()
	after := tr.Image()

	if !differs(before, after, rect) {
		t.Fatal("holding Ctrl over a link painted nothing")
	}

	tr.HoldModifiers(0)
	tr.MoveTo(p)
	tr.Frame()
	back := tr.Image()
	if differs(before, back, rect) {
		t.Fatal("letting go of Ctrl left the link painted")
	}
}

// differs reports whether the pixels of r differ between two frames.
func differs(a, b *image.RGBA, r ui.Rect) bool {
	for y := int(r.Y); y < int(r.Y+r.H); y++ {
		for x := int(r.X); x < int(r.X+r.W); x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				return true
			}
		}
	}
	return false
}
