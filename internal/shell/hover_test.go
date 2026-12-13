package shell

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

// The hover over a link shows its destination; the editor's word-level
// definition link is off, so plain prose shows nothing.
func TestHoverShowsLinkDestination(t *testing.T) {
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
	tr.Advance(700 * time.Millisecond)
	tr.Frame()
	if !tr.HasText("https://example.com") {
		t.Fatal("the hover does not show the destination")
	}
	if !tr.HasText("Ctrl+click to open") {
		t.Fatal("the hover does not say how to open the link")
	}
}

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
