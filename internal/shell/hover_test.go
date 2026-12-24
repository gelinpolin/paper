package shell

import (
	"image"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/markdown"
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

// Holding Ctrl over a multi-word link underlines the whole visible label
// (spaces included), not just the word under the pointer, and the painted
// underline reaches the far end of the label without changing source bytes.
func TestCtrlHoverUnderlinesWholeLink(t *testing.T) {
	const src = "A [English summary](https://example.com) here.\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	field, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok {
		t.Fatalf("editor field missing: %v", tr.Texts())
	}
	labelAt := strings.Index(src, "English summary")
	secondAt := strings.Index(src, "summary")
	labelEnd := labelAt + len("English summary")
	rStart, ok := a.State().Rect(labelAt)
	if !ok {
		t.Fatal("no rect for label start")
	}
	rSecond, ok := a.State().Rect(secondAt)
	if !ok {
		t.Fatal("no rect for second word")
	}
	rEnd, ok := a.State().Rect(labelEnd)
	if !ok {
		t.Fatal("no rect for label end")
	}

	point := ui.Point{X: field.Bounds.X + rStart.X + 2, Y: field.Bounds.Y + rStart.Y + rStart.H/2}
	tr.MoveTo(point)
	tr.HoldModifiers(ui.Ctrl)
	tr.Frame()
	if got := tr.Cursor(); got != s.CursorPointer {
		t.Fatalf("cursor over link = %v, want hand", got)
	}

	label := markdown.Range{Start: labelAt, End: labelEnd}
	segs := a.linkUnderlineRects(label)
	if len(segs) != 1 {
		t.Fatalf("underline segments = %+v, want one full-label segment", segs)
	}
	if seg := segs[0]; seg.X != rStart.X || seg.W != rEnd.X-rStart.X || seg.Y != rStart.Y+rStart.H-2 || seg.H != 1 {
		t.Fatalf("underline seg = %+v, want X %.2f W %.2f Y %.2f H 1", seg, rStart.X, rEnd.X-rStart.X, rStart.Y+rStart.H-2)
	}
	if seg := segs[0]; seg.W <= rSecond.X-rStart.X {
		t.Fatalf("underline width %.2f stops at the first word (second word starts at +%.2f)", seg.W, rSecond.X-rStart.X)
	}

	underlineY := int(field.Bounds.Y + rStart.Y + rStart.H - 2)
	farX := int(field.Bounds.X + rEnd.X - 2)
	if c := tr.Image().RGBAAt(farX, underlineY); int(c.B) <= int(c.R)+55 || int(c.B) <= 130 {
		t.Fatalf("pixel under far end of link %d,%d = %+v, want blue underline", farX, underlineY, c)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("underline rendering changed source to %q", got)
	}
}

// Whole-label underline geometry works for formatted labels, raw HTML
// anchors and CJK labels, using the caret positions around the visible label.
func TestLinkUnderlineRectsWholeLabelForms(t *testing.T) {
	for _, src := range []string{
		"A [English summary](https://e.test) here.\n",
		"A [**bold** text](https://e.test) here.\n",
		"A <a href=\"https://e.test\">raw anchor text</a> here.\n",
		"A [中文 链接](https://e.test) here.\n",
	} {
		t.Run(src, func(t *testing.T) {
			a := New(document.New("t.md", src))
			tr := ui.NewTester(a.Mount, 900, 700)
			defer tr.Close()
			a.Apply()
			tr.Frame()
			if len(a.linkLabels) == 0 {
				t.Fatalf("no link label runs")
			}
			link, _, ok := a.parsed.LinkRangeAt(a.linkLabels[0].Start)
			if !ok {
				t.Fatal("missing link range")
			}
			label := a.linkLabels[0]
			r0, ok0 := a.State().Rect(label.Start)
			lastLabel := a.linkLabels[len(a.linkLabels)-1]
			r1, ok1 := a.State().Rect(lastLabel.End)
			if !ok0 || !ok1 {
				t.Fatalf("missing rects for labels %+v", a.linkLabels)
			}
			segs := a.hoverLinkUnderlineRects(link)
			if len(segs) != 1 {
				t.Fatalf("segments = %+v, want one", segs)
			}
			seg := segs[0]
			if seg.X != r0.X || seg.W != r1.X-r0.X || seg.Y != r0.Y+r0.H-2 || seg.H != 1 {
				t.Fatalf("segment = %+v, want X %.2f W %.2f Y %.2f H 1", seg, r0.X, r1.X-r0.X, r0.Y+r0.H-2)
			}
			if got := a.Document().Buffer().String(); got != src {
				t.Fatalf("source changed to %q", got)
			}
		})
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
