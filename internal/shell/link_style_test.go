package shell_test

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func blueLinkPixels(img *image.RGBA, region image.Rectangle) int {
	b := img.Bounds()
	r := region.Intersect(b)
	if r.Empty() {
		return 0
	}
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := img.RGBAAt(x, y)
			if int(c.B) > int(c.R)+55 && int(c.B) > 130 {
				n++
			}
		}
	}
	return n
}

// Links are coloured in rendered prose, including when their markers are
// hidden; table cell links get the same colour in the inactive cell text.
func TestLinkLabelsRenderBlue(t *testing.T) {
	const src = "# Title\n\nBefore [link label](https://example.com) after.\n"
	a := shell.New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()

	field, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok {
		t.Fatalf("editor field missing: %v", tr.Texts())
	}
	labelAt := strings.Index(src, "link label")
	startRect, ok := a.State().Rect(labelAt)
	if !ok {
		t.Fatal("no rect for link label start")
	}
	endRect, ok := a.State().Rect(labelAt + len("link label"))
	if !ok {
		t.Fatal("no rect for link label end")
	}
	windowRect := image.Rect(
		int(field.Bounds.X+startRect.X)-2, int(field.Bounds.Y+startRect.Y)-2,
		int(field.Bounds.X+endRect.X+endRect.W)+2, int(field.Bounds.Y+endRect.Y+endRect.H)+2,
	)
	if n := blueLinkPixels(tr.Image(), windowRect); n < 20 {
		t.Fatalf("link label has %d blue pixels, want >= 20 at %v", n, windowRect)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("colour rendering changed source to %q", got)
	}

	const tableSrc = "| h |\n| --- |\n| [cell link](https://example.com) |\n"
	ta := shell.New(document.New("t.md", tableSrc))
	ttr := ui.NewTester(ta.Mount, 900, 700)
	defer ttr.Close()
	ta.Apply()
	ta.State().Select(len(tableSrc), len(tableSrc))
	ta.Apply()
	ttr.Frame()
	ttr.Frame()
	whole := ttr.Image().Bounds()
	if n := blueLinkPixels(ttr.Image(), whole); n < 15 {
		t.Fatalf("table cell link has %d blue pixels, want >= 15", n)
	}
	if got := ta.Document().Buffer().String(); got != tableSrc {
		t.Fatalf("table link colouring changed source to %q", got)
	}

	// Raw HTML anchor labels use the same colour.
	const htmlSrc = "Text <a href=\"https://example.com\">anchor</a> end.\n"
	ha := shell.New(document.New("t.md", htmlSrc))
	htr := ui.NewTester(ha.Mount, 900, 700)
	defer htr.Close()
	ha.Apply()
	ha.State().Select(len(htmlSrc), len(htmlSrc))
	ha.Apply()
	htr.Frame()
	htr.Frame()
	if n := blueLinkPixels(htr.Image(), htr.Image().Bounds()); n < 15 {
		t.Fatalf("raw HTML anchor has %d blue pixels, want >= 15", n)
	}
}

var _ = color.RGBA{}
