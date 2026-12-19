package shell_test

import (
	"image/color"
	"math"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestBlockImagePercentEncodedPath(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pics/a b.png", 40, 20, color.RGBA{20, 200, 20, 255})
	const src = "![green](pics/a%20b.png)\n"
	a, _ := imageApp(t, filepath.Join(dir, "note.md"), src)
	block := imageBlockOf(t, a.State(), 0)
	if block.Height != 20+2*8 {
		t.Fatalf("percent-encoded image block height %v, want %d", block.Height, 20+2*8)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// A wide picture scales down to a narrow window and keeps its aspect ratio;
// widening the window restores its previous size.
func TestBlockImageFitsNarrowWindow(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "wide.png", 1000, 200, color.RGBA{220, 30, 30, 255})
	const src = "![wide](wide.png)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	wide := imageBlockOf(t, st, 0).Height
	if wide != 128+2*8 {
		t.Fatalf("wide window block height %v, want %d", wide, 128+2*8)
	}
	tr.Resize(360, 700)
	tr.Frame()
	tr.Frame()
	narrow := imageBlockOf(t, st, 0).Height
	if narrow >= wide {
		t.Fatalf("narrow block height %v did not shrink from %v", narrow, wide)
	}
	if narrow <= 2*8 {
		t.Fatalf("narrow block height %v lost the picture", narrow)
	}
	frame := tr.Image()
	box, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.R > 180 && c.G < 90 && c.B < 90 && c.A == 255
	})
	if !ok {
		t.Fatal("narrow picture was not painted")
	}
	if box.Max.X > frame.Bounds().Dx() || box.Min.X < 0 {
		t.Fatalf("picture escapes the narrow frame: %v in width %d", box, frame.Bounds().Dx())
	}
	ratio := float64(box.Dy()) / float64(box.Dx())
	if math.Abs(ratio-0.2) > 0.03 {
		t.Fatalf("narrow picture aspect %v, want 0.2", ratio)
	}
	tr.Resize(900, 700)
	tr.Frame()
	tr.Frame()
	if got := imageBlockOf(t, st, 0).Height; got != wide {
		t.Fatalf("restored window block height %v, want %v", got, wide)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("resizing changed source to %q", got)
	}
}

// A linked picture opens its link when pressed, without revealing its source
// or moving the caret; its source stays intact.
func TestLinkedBlockImageOpensLink(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 30, 10, color.RGBA{20, 40, 220, 255})
	const src = "[![badge](pic.png)](https://example.com)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	block := imageBlockOf(t, st, 0)
	if !block.Interactive {
		t.Fatal("linked image block is not interactive")
	}
	beforeSel := st.Selection()
	frame := tr.Image()
	box, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.B > 180 && c.R < 90 && c.G < 90 && c.A == 255
	})
	if !ok {
		t.Fatal("linked picture was not drawn")
	}
	tr.ClickAt(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
	tr.Frame()
	got := tr.OpenedURLs()
	if len(got) != 1 || got[0] != "https://example.com" {
		t.Fatalf("opened URLs %q, want the image link", got)
	}
	if sel := st.Selection(); sel != beforeSel {
		t.Fatalf("linked image click moved selection to %+v, want %+v", sel, beforeSel)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("linked image click changed source to %q", got)
	}
	if len(st.Blocks()) != 1 {
		t.Fatalf("linked image click revealed source: blocks %+v", st.Blocks())
	}
}

func TestBlockImageReloadsOverwrittenFile(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 30, 10, color.RGBA{20, 220, 20, 255})
	const src = "![pic](pic.png)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	if got := imageBlockOf(t, st, 0).Height; got != 10+2*8 {
		t.Fatalf("initial height %v", got)
	}
	writePNG(t, dir, "pic.png", 50, 20, color.RGBA{220, 20, 20, 255})
	a.Apply()
	tr.Frame()
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	if got := imageBlockOf(t, st, 0).Height; got != 20+2*8 {
		t.Fatalf("overwritten picture height %v, want %d", got, 20+2*8)
	}
	frame := tr.Image()
	if _, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.R > 180 && c.G < 90 && c.B < 90 && c.A == 255
	}); !ok {
		t.Fatal("overwritten red picture was not painted")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reload changed source to %q", got)
	}
}

func TestBlockImageTitleTooltip(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 30, 10, color.RGBA{20, 40, 220, 255})
	const src = "![badge](pic.png \"Picture title\")\n"
	_, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	frame := tr.Image()
	box, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.B > 180 && c.R < 90 && c.G < 90 && c.A == 255
	})
	if !ok {
		t.Fatal("titled picture was not drawn")
	}
	tr.MoveTo(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
	tr.Advance(time.Second)
	if _, ok := tr.Find("Picture title"); !ok {
		t.Fatalf("title tooltip did not appear: %q", tr.Texts())
	}
}

func TestBlockImageInsideQuoteAndList(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 24, 12, color.RGBA{200, 120, 20, 255})
	const src = "> ![quoted](pic.png)\n\n- ![listed](pic.png)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	if len(st.Blocks()) != 2 {
		t.Fatalf("blocks %+v, want both container images", st.Blocks())
	}
	if got := imageBlockOf(t, st, 0).Height; got != 12+2*8 {
		t.Fatalf("quoted image height %v", got)
	}
	if got := imageBlockOf(t, st, 2).Height; got != 12+2*8 {
		t.Fatalf("listed image height %v", got)
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

func TestRawHTMLImageBlockRenders(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pics/a b.png", 40, 20, color.RGBA{20, 200, 20, 255})
	const src = "<img src=\"pics/a%20b.png\" alt=\"Green\" title=\"Pic title\">\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	if blocks := st.Blocks(); len(blocks) != 1 {
		t.Fatalf("blocks %+v, want one HTML image block", blocks)
	}
	if got := imageBlockOf(t, st, 0).Height; got != 20+2*8 {
		t.Fatalf("HTML image height %v, want %d", got, 20+2*8)
	}
	frame := tr.Image()
	box, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.G > 180 && c.R < 90 && c.B < 90 && c.A == 255
	})
	if !ok {
		t.Fatal("HTML image was not painted")
	}
	tr.MoveTo(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
	tr.Advance(time.Second)
	if _, ok := tr.Find("Pic title"); !ok {
		t.Fatalf("HTML image title tooltip missing: %q", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("HTML image changed source to %q", got)
	}
	// A caret on the line reveals the exact HTML source.
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("caret on HTML image line kept a block: %+v", blocks)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing HTML image changed source to %q", got)
	}
}
