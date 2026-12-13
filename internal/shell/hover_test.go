package shell

import (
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
