package shell_test

import (
	"image"
	"image/color"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func darkPixelsIn(img *image.RGBA, r image.Rectangle) int {
	b := img.Bounds()
	rr := r.Intersect(b)
	if rr.Empty() {
		return 0
	}
	n := 0
	for y := rr.Min.Y; y < rr.Max.Y; y++ {
		for x := rr.Min.X; x < rr.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if c.A > 200 && c.R < 110 && c.G < 110 && c.B < 110 {
				n++
			}
		}
	}
	return n
}

// A right-aligned raw HTML image flows its following paragraph to the left,
// GitHub-style: the picture is on the right, text pixels sit beside it, and
// the next paragraph resumes full width below.
func TestHTMLImageFloatRightTextLeft(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 100, 100, color.RGBA{220, 40, 40, 255})
	const src = "<img src=\"pic.png\" width=\"100\" alt=\"icon\" align=\"right\">\n\nLeft paragraph text that flows beside the picture and wraps over several lines so glyphs fill the left column next to the image.\n\nAfter paragraph.\n"
	a, tr := imageApp(t, filepath.Join(dir, "README.md"), src)
	blocks := a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Line != 0 {
		t.Fatalf("blocks = %+v", blocks)
	}
	if blocks[0].Label != "icon" {
		t.Fatalf("float block label = %q", blocks[0].Label)
	}
	box, width := redBox(t, tr)
	if box.Dx() < 98 || box.Dx() > 102 || box.Dy() < 98 || box.Dy() > 102 {
		t.Fatalf("float image painted %dx%d, want 100x100", box.Dx(), box.Dy())
	}
	if box.Min.X < width/2 || width-box.Max.X > 40 {
		t.Fatalf("float image is not on the right: box %v in width %d", box, width)
	}
	// Text glyphs lie to the left of the picture within its vertical band.
	leftBand := image.Rect(0, box.Min.Y, box.Min.X-8, box.Max.Y)
	if n := darkPixelsIn(tr.Image(), leftBand); n < 150 {
		t.Fatalf("flowing paragraph has only %d dark pixels left of image box %v", n, box)
	}
	// The following paragraph starts below the floated picture.
	after, ok := a.State().Rect(strings.Index(src, "After paragraph."))
	if !ok {
		t.Fatal("no rect for following paragraph")
	}
	if after.Y < float32(box.Max.Y)-2 {
		t.Fatalf("following paragraph at y=%v overlaps float image bottom %d", after.Y, box.Max.Y)
	}
	// Clicking the flowing text falls through to the hidden source, revealing
	// the image line and paragraph together without changing source bytes.
	tr.ClickAt(ui.Point{X: float32(box.Min.X - 120), Y: float32(box.Min.Y + 30)})
	tr.Frame()
	tr.Frame()
	if len(a.State().Blocks()) != 0 {
		t.Fatalf("clicking floating paragraph did not reveal source: %+v", a.State().Blocks())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("float render/click changed source to %q", got)
	}
}

// A missing float image still shows the paragraph on the left and an alt
// placeholder on the right; moving the caret away restores the float.
func TestHTMLImageFloatRightMissingPlaceholderAndReveal(t *testing.T) {
	dir := t.TempDir()
	const src = "<img src=\"missing.png\" width=\"80\" alt=\"missing icon\" align=\"right\">\n\nParagraph beside a missing picture.\n\nAfter.\n"
	a, tr := imageApp(t, filepath.Join(dir, "README.md"), src)
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("missing float image blocks = %+v", blocks)
	}
	if n := darkPixelsIn(tr.Image(), image.Rect(40, 20, 600, 160)); n < 100 {
		t.Fatalf("paragraph text missing beside placeholder: %d dark pixels", n)
	}
	if !tr.HasText("missing icon") {
		t.Fatalf("alt placeholder text missing: %v", tr.Texts())
	}
	// Touching the paragraph line reveals the raw HTML img line and paragraph.
	a.State().Select(strings.Index(src, "Paragraph")+2, strings.Index(src, "Paragraph")+2)
	a.Apply()
	tr.Frame()
	if len(a.State().Blocks()) != 0 {
		t.Fatalf("revealed float missing image kept a block: %+v", a.State().Blocks())
	}
	// Leaving the region brings the float block back.
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if len(a.State().Blocks()) != 1 {
		t.Fatalf("float block did not return after leaving: %+v", a.State().Blocks())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("float placeholder/reveal changed source to %q", got)
	}
}
