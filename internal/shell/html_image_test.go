package shell_test

import (
	"image"
	"image/color"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// redBox returns the painted bounds of the pure red test picture and the
// frame width.
func redBox(t *testing.T, tr *ui.Tester) (image.Rectangle, int) {
	t.Helper()
	frame := tr.Image()
	box, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.R > 180 && c.G < 90 && c.B < 90 && c.A == 255
	})
	if !ok {
		t.Fatal("red picture was not painted")
	}
	return box, frame.Bounds().Dx()
}

// The README icon line must render 128x128 on the right, not at its natural
// 1024 px or the old 640 centered cap, and the source stays exact.
func TestHTMLImageBlockREADMEIcon(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "assets/icon.png", 1024, 1024, color.RGBA{220, 40, 40, 255})
	const src = "Intro\n\n<img src=\"assets/icon.png\" width=\"128\" alt=\"Paper 图标\" align=\"right\">\n\nAfter\n"
	a, tr := imageApp(t, filepath.Join(dir, "README.md"), src)
	block := imageBlockOf(t, a.State(), 2)
	if block.Height != 128+2*8 {
		t.Fatalf("README icon block height %v, want %d", block.Height, 128+2*8)
	}
	if block.Label != "Paper 图标" {
		t.Fatalf("README icon label %q", block.Label)
	}
	box, width := redBox(t, tr)
	if box.Dx() < 126 || box.Dx() > 130 || box.Dy() < 126 || box.Dy() > 130 {
		t.Fatalf("README icon painted %dx%d, want 128x128", box.Dx(), box.Dy())
	}
	if box.Min.X < width/2 {
		t.Fatalf("README icon is not on the right: box %v in width %d", box, width)
	}
	if width-box.Max.X > 40 {
		t.Fatalf("README icon is not flush right enough: box %v in width %d", box, width)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source to %q", got)
	}
	// Touching the raw HTML image line reveals the source and draws no block.
	at := strings.Index(src, "<img")
	a.State().Select(at, at)
	a.Apply()
	tr.Frame()
	if len(a.State().Blocks()) != 0 || len(a.State().Replacements()) != 0 {
		t.Fatalf("revealed README icon kept blocks %+v replacements %+v", a.State().Blocks(), a.State().Replacements())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed source to %q", got)
	}
}

// Standalone raw HTML image attributes and style size the picture: width and
// height attributes (px), inline style width/height, max-width, percentage
// width and aspect-ratio preservation; align places it left, center or right.
func TestHTMLImageBlockSizingAndAlignment(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	for _, tc := range []struct {
		name           string
		src            string
		wantHeight     float32
		wantDW, wantDH int
		where          string
	}{
		{"width attr", "<img src=\"pic.png\" width=\"160\">\n", 80 + 16, 160, 80, "center"},
		{"height attr", "<img src=\"pic.png\" height=\"30\">\n", 30 + 16, 60, 30, "center"},
		{"style width and height", "<img src=\"pic.png\" style=\"width: 120px; height: 50px\">\n", 50 + 16, 120, 50, "center"},
		{"style max-width clamps width", "<img src=\"pic.png\" style=\"width: 300px; max-width: 120px\">\n", 60 + 16, 120, 60, "center"},
		{"align left", "<img src=\"pic.png\" align=\"left\">\n", 40 + 16, 80, 40, "left"},
		{"align center", "<img src=\"pic.png\" align=\"center\">\n", 40 + 16, 80, 40, "center"},
		{"align right", "<img src=\"pic.png\" align=\"right\">\n", 40 + 16, 80, 40, "right"},
		{"style text-align right", "<img src=\"pic.png\" style=\"text-align: right\">\n", 40 + 16, 80, 40, "right"},
		{"default center", "<img src=\"pic.png\">\n", 40 + 16, 80, 40, "center"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := imageApp(t, filepath.Join(dir, "note.md"), tc.src)
			block := imageBlockOf(t, a.State(), 0)
			if block.Height != tc.wantHeight {
				t.Fatalf("block height %v, want %v", block.Height, tc.wantHeight)
			}
			box, width := redBox(t, tr)
			if box.Dx() < tc.wantDW-2 || box.Dx() > tc.wantDW+2 || box.Dy() < tc.wantDH-2 || box.Dy() > tc.wantDH+2 {
				t.Fatalf("painted %dx%d, want %dx%d", box.Dx(), box.Dy(), tc.wantDW, tc.wantDH)
			}
			switch tc.where {
			case "left":
				if box.Min.X > width/4 || box.Max.X > width/2+4 {
					t.Fatalf("left-aligned box %v in width %d", box, width)
				}
			case "center":
				left, right := box.Min.X, width-box.Max.X
				if diff := left - right; diff > 16 || diff < -16 {
					t.Fatalf("centered box %v in width %d: %d left, %d right", box, width, left, right)
				}
			case "right":
				if box.Min.X < width/2-4 {
					t.Fatalf("right-aligned box %v in width %d", box, width)
				}
				if width-box.Max.X > 40 {
					t.Fatalf("right-aligned box %v is not flush right in width %d", box, width)
				}
			}
			if got := a.Document().Buffer().String(); got != tc.src {
				t.Fatalf("sizing changed source to %q", got)
			}
		})
	}

	// A percentage width resolves against the editor column and keeps the
	// aspect ratio: 100% is twice as tall as 50% for the same picture.
	a100, _ := imageApp(t, filepath.Join(dir, "note.md"), "<img src=\"pic.png\" width=\"100%\">\n")
	a50, _ := imageApp(t, filepath.Join(dir, "note.md"), "<img src=\"pic.png\" width=\"50%\">\n")
	h100 := imageBlockOf(t, a100.State(), 0).Height - 2*8
	h50 := imageBlockOf(t, a50.State(), 0).Height - 2*8
	if h50 <= 0 || math.Abs(float64(h100)-2*float64(h50)) > 1 {
		t.Fatalf("percentage heights: 100%% = %v, 50%% = %v (want 2:1)", h100, h50)
	}
}

// An <img> inside a rendered HTML block draws as a native picture sized by
// its width/height/style/max-width and container alignment, while the block's
// source stays hidden until touched and the bytes never change.
func TestHTMLBlockImageRendersNative(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	const src = "<div align=\"center\"><img src=\"pic.png\" width=\"120\" alt=\"HTML 图\"></div>\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	blocks := a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Label != "HTML" || blocks[0].Content == nil {
		t.Fatalf("blocks = %+v, want one native HTML block", blocks)
	}
	if blocks[0].Height != 60 {
		t.Fatalf("HTML block height %v, want 60 from the 120x60 image", blocks[0].Height)
	}
	box, width := redBox(t, tr)
	if box.Dx() < 118 || box.Dx() > 122 || box.Dy() < 58 || box.Dy() > 62 {
		t.Fatalf("HTML image painted %dx%d, want 120x60", box.Dx(), box.Dy())
	}
	if diff := box.Min.X - (width - box.Max.X); diff > 16 || diff < -16 {
		t.Fatalf("HTML image is not centered: box %v in width %d", box, width)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source to %q", got)
	}
	// Touching the HTML block shows source and no native image stack.
	inside := strings.Index(src, "HTML")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	if len(a.State().Blocks()) != 0 || len(a.State().Replacements()) != 0 {
		t.Fatalf("revealed HTML block kept blocks %+v replacements %+v", a.State().Blocks(), a.State().Replacements())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed source to %q", got)
	}
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "HTML" {
		t.Fatalf("leaving the HTML block did not restore the native block: %+v", blocks)
	}
}

// CSS width/max-width on an HTML block image sizes it and its block height;
// align attributes on div and p containers align the image left/right/center.
func TestHTMLBlockImageStyleAndContainerAlign(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	t.Run("style max-width", func(t *testing.T) {
		const src = "<div><img src=\"pic.png\" style=\"width: 400px; max-width: 150px\" alt=\"max\"></div>\n"
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		blocks := a.State().Blocks()
		if len(blocks) != 1 || blocks[0].Height != 75 {
			t.Fatalf("blocks = %+v, want height 75 for 150x75 image", blocks)
		}
		box, _ := redBox(t, tr)
		if box.Dx() < 148 || box.Dx() > 152 || box.Dy() < 73 || box.Dy() > 77 {
			t.Fatalf("styled HTML image painted %dx%d, want 150x75", box.Dx(), box.Dy())
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("source changed to %q", got)
		}
	})
	t.Run("percent width attr", func(t *testing.T) {
		const src = "<div><img src=\"pic.png\" width=\"50%\" alt=\"half\"></div>\n"
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		blocks := a.State().Blocks()
		if len(blocks) != 1 || blocks[0].Height < 150 || blocks[0].Height > 300 {
			t.Fatalf("blocks = %+v, want a half-width image height", blocks)
		}
		box, _ := redBox(t, tr)
		if box.Dx() < 380 || box.Dx() > 460 || box.Dy() < 180 || box.Dy() > 240 {
			t.Fatalf("percent-width HTML image painted %dx%d", box.Dx(), box.Dy())
		}
		if math.Abs(float64(float32(box.Dx())-2*blocks[0].Height)) > 2 && math.Abs(float64(box.Dx())/2-float64(blocks[0].Height)) > 1.5 {
			t.Fatalf("percent-width box %dx%d does not match block height %v", box.Dx(), box.Dy(), blocks[0].Height)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("source changed to %q", got)
		}
	})
	for _, tc := range []struct {
		name, src, where string
	}{
		{"div align right", "<div align=\"right\"><img src=\"pic.png\" width=\"80\" alt=\"r\"></div>\n", "right"},
		{"div align left", "<div align=\"left\"><img src=\"pic.png\" width=\"80\" alt=\"l\"></div>\n", "left"},
		{"p align center", "<p align=\"center\"><img src=\"pic.png\" width=\"80\" alt=\"c\"></p>\n", "center"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, tr := imageApp(t, filepath.Join(dir, "note.md"), tc.src)
			box, width := redBox(t, tr)
			switch tc.where {
			case "left":
				if box.Min.X > width/4 || box.Max.X > width/2+4 {
					t.Fatalf("left container box %v in width %d", box, width)
				}
			case "center":
				if c := center(box.Min.X, box.Max.X); c < float64(width)/4 || c > float64(width)*3/4 {
					t.Fatalf("center container box %v in width %d", box, width)
				}
			case "right":
				if box.Min.X < width/2-4 || width-box.Max.X > 40 {
					t.Fatalf("right container box %v in width %d", box, width)
				}
			}
		})
	}
}

// Percentage-sized images inside fixed-width, padded and flex-row HTML
// containers resolve against the container's content width: painted images
// stay inside their container and the block height matches the painted size.
func TestHTMLBlockImageFitsConstrainedContainers(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "blue.png", 80, 40, color.RGBA{30, 40, 220, 255})
	// A standalone 100% image spans the editor column and gives its bounds.
	_, ref := imageApp(t, filepath.Join(dir, "ref.md"), `<img src="pic.png" width="100%" alt="ref">
`)
	column, _ := redBox(t, ref)
	columnW := float32(column.Dx())
	if columnW <= 200 {
		t.Fatalf("editor column width %v is too narrow", columnW)
	}

	t.Run("fixed width container", func(t *testing.T) {
		const src = `<div style="width: 300px"><img src="pic.png" width="100%" alt="fixed"></div>
`
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		block := imageBlockOf(t, a.State(), 0)
		box, _ := redBox(t, tr)
		if box.Dx() < 298 || box.Dx() > 302 || box.Dy() < 148 || box.Dy() > 152 {
			t.Fatalf("fixed-width image painted %dx%d, want 300x150", box.Dx(), box.Dy())
		}
		if math.Abs(float64(block.Height)-float64(box.Dy())) > 2 {
			t.Fatalf("fixed-width block height %v, painted height %d", block.Height, box.Dy())
		}
		if box.Min.X < column.Min.X-2 || box.Max.X > column.Min.X+302 {
			t.Fatalf("fixed-width image %v overflows its 300px container at x=%d", box, column.Min.X)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("fixed-width rendering changed source: %q", got)
		}
	})

	t.Run("padded container", func(t *testing.T) {
		const src = `<div style="padding: 0 100px"><img src="pic.png" width="100%" alt="padded"></div>
`
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		block := imageBlockOf(t, a.State(), 0)
		box, _ := redBox(t, tr)
		wantW := int(columnW) - 200
		wantH := wantW / 2
		if box.Dx() < wantW-4 || box.Dx() > wantW+4 || box.Dy() < wantH-4 || box.Dy() > wantH+4 {
			t.Fatalf("padded image painted %dx%d, want %dx%d", box.Dx(), box.Dy(), wantW, wantH)
		}
		if box.Min.X < column.Min.X+100-3 || box.Max.X > column.Max.X-100+3 {
			t.Fatalf("padded image %v overflows its container [%d,%d]", box, column.Min.X+100, column.Max.X-100)
		}
		if math.Abs(float64(block.Height)-float64(box.Dy())) > 2 {
			t.Fatalf("padded block height %v, painted height %d", block.Height, box.Dy())
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("padded rendering changed source: %q", got)
		}
	})

	t.Run("flex row shares width", func(t *testing.T) {
		const src = `<div style="display: flex"><img src="pic.png" width="100%" alt="a"><img src="blue.png" width="100%" alt="b"></div>
`
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		block := imageBlockOf(t, a.State(), 0)
		frame := tr.Image()
		red, ok := pictureBox(frame, redMatch)
		if !ok {
			t.Fatal("first flex image was not painted")
		}
		blue, ok := pictureBox(frame, blueMatch)
		if !ok {
			t.Fatal("second flex image was not painted")
		}
		if red.Overlaps(blue) {
			t.Fatalf("flex images overlap: %v and %v", red, blue)
		}
		if red.Dx() < int(columnW/2)-4 || red.Dx() > int(columnW/2)+4 || blue.Dx() < int(columnW/2)-4 || blue.Dx() > int(columnW/2)+4 {
			t.Fatalf("flex images painted %d and %d wide, want half of %v", red.Dx(), blue.Dx(), columnW)
		}
		if red.Min.X < column.Min.X-2 || blue.Max.X > column.Max.X+2 {
			t.Fatalf("flex images [%v %v] overflow column %v", red, blue, column)
		}
		if math.Abs(float64(block.Height)-float64(red.Dy())) > 2 || math.Abs(float64(block.Height)-float64(blue.Dy())) > 2 {
			t.Fatalf("flex block height %v, painted heights %d and %d", block.Height, red.Dy(), blue.Dy())
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("flex rendering changed source: %q", got)
		}
	})
}

// Flex-row children receive their allocated share as their emitted box
// width: nested fixed-width children shrink from 200px to 150px in a 300px
// row, auto children divide the row, and text children narrow so their boxes
// and text stay inside the container.
func TestHTMLFlexChildAllocatedWidths(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "blue.png", 80, 40, color.RGBA{30, 40, 220, 255})
	_, ref := imageApp(t, filepath.Join(dir, "ref.md"), `<img src="pic.png" width="100%" alt="ref">`+"\n")
	column, _ := redBox(t, ref)
	if column.Dx() <= 200 {
		t.Fatalf("editor column width %d is too narrow", column.Dx())
	}

	checkPair := func(t *testing.T, src string, wantW, wantH int) {
		t.Helper()
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		block := imageBlockOf(t, a.State(), 0)
		frame := tr.Image()
		red, ok := pictureBox(frame, redMatch)
		if !ok {
			t.Fatal("red flex image was not painted")
		}
		blue, ok := pictureBox(frame, blueMatch)
		if !ok {
			t.Fatal("blue flex image was not painted")
		}
		if red.Overlaps(blue) {
			t.Fatalf("flex images overlap: %v and %v", red, blue)
		}
		if red.Dx() < wantW-4 || red.Dx() > wantW+4 || red.Dy() < wantH-4 || red.Dy() > wantH+4 {
			t.Fatalf("red flex image painted %dx%d, want %dx%d", red.Dx(), red.Dy(), wantW, wantH)
		}
		if blue.Dx() < wantW-4 || blue.Dx() > wantW+4 || blue.Dy() < wantH-4 || blue.Dy() > wantH+4 {
			t.Fatalf("blue flex image painted %dx%d, want %dx%d", blue.Dx(), blue.Dy(), wantW, wantH)
		}
		if red.Min.X < column.Min.X-3 || blue.Max.X > column.Min.X+303 {
			t.Fatalf("flex children [%v %v] overflow the 300px row at column x=%d", red, blue, column.Min.X)
		}
		if blue.Min.X < red.Max.X-2 || blue.Min.X > red.Max.X+3 {
			t.Fatalf("flex children are not adjacent: red=%v blue=%v", red, blue)
		}
		if math.Abs(float64(block.Height)-float64(red.Dy())) > 2 {
			t.Fatalf("flex block height %v, painted height %d", block.Height, red.Dy())
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("flex rendering changed source: %q", got)
		}
	}

	t.Run("nested fixed width children", func(t *testing.T) {
		const src = `<div style="display: flex; width: 300px"><div style="width: 200px"><img src="pic.png" width="100%" alt="a"></div><div style="width: 200px"><img src="blue.png" width="100%" alt="b"></div></div>` + "\n"
		checkPair(t, src, 150, 75)
	})

	t.Run("auto width children", func(t *testing.T) {
		const src = `<div style="display: flex; width: 300px"><div><img src="pic.png" width="100%" alt="a"></div><div><img src="blue.png" width="100%" alt="b"></div></div>` + "\n"
		checkPair(t, src, 150, 75)
	})

	t.Run("three fixed width text children", func(t *testing.T) {
		const src = `<div style="display: flex; width: 300px"><div style="width: 200px; background-color: #dc2828">one</div><div style="width: 200px; background-color: #1e28dc">two</div><div style="width: 200px; background-color: #28c83c">three</div></div>` + "\n"
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		frame := tr.Image()
		exact := func(r, g, b uint8) func(color.RGBA) bool {
			return func(c color.RGBA) bool { return c.R == r && c.G == g && c.B == b && c.A == 255 }
		}
		red, ok := pictureBox(frame, exact(220, 40, 40))
		if !ok {
			t.Fatal("first text child box was not painted")
		}
		blue, ok := pictureBox(frame, exact(30, 40, 220))
		if !ok {
			t.Fatal("second text child box was not painted")
		}
		green, ok := pictureBox(frame, exact(40, 200, 60))
		if !ok {
			t.Fatal("third text child box was not painted")
		}
		for name, box := range map[string]image.Rectangle{"first": red, "second": blue, "third": green} {
			if box.Dx() < 96 || box.Dx() > 104 {
				t.Fatalf("%s text child painted %d wide, want 100", name, box.Dx())
			}
		}
		if red.Min.X < column.Min.X-3 || green.Max.X > column.Min.X+304 {
			t.Fatalf("text children [%v %v %v] overflow the 300px row at column x=%d", red, blue, green, column.Min.X)
		}
		if blue.Min.X < red.Max.X-2 || green.Min.X < blue.Max.X-2 {
			t.Fatalf("text children overlap: red=%v blue=%v green=%v", red, blue, green)
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("text flex rendering changed source: %q", got)
		}
	})
}

// Flex-row gap is subtracted from the available width before child shares are
// computed, for both fixed-width and full-column rows.
func TestHTMLFlexRowGapDistribution(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "blue.png", 80, 40, color.RGBA{30, 40, 220, 255})
	_, ref := imageApp(t, filepath.Join(dir, "ref.md"), `<img src="pic.png" width="100%" alt="ref">`+"\n")
	column, _ := redBox(t, ref)
	columnW := float32(column.Dx())
	if columnW <= 200 {
		t.Fatalf("editor column width %v is too narrow", columnW)
	}

	checkGap := func(t *testing.T, src string, wantW int, wantRow int) {
		t.Helper()
		a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
		block := imageBlockOf(t, a.State(), 0)
		frame := tr.Image()
		red, ok := pictureBox(frame, redMatch)
		if !ok {
			t.Fatal("red flex image was not painted")
		}
		blue, ok := pictureBox(frame, blueMatch)
		if !ok {
			t.Fatal("blue flex image was not painted")
		}
		if red.Dx() < wantW-4 || red.Dx() > wantW+4 || blue.Dx() < wantW-4 || blue.Dx() > wantW+4 {
			t.Fatalf("gap flex images painted %d and %d wide, want %d", red.Dx(), blue.Dx(), wantW)
		}
		gap := blue.Min.X - red.Max.X
		if gap < 18 || gap > 22 {
			t.Fatalf("flex gap painted %dpx, want 20", gap)
		}
		if red.Min.X < column.Min.X-3 || blue.Max.X > column.Min.X+wantRow+3 {
			t.Fatalf("gap flex row [%v %v] overflows %dpx at column x=%d", red, blue, wantRow, column.Min.X)
		}
		if math.Abs(float64(block.Height)-float64(red.Dy())) > 2 || math.Abs(float64(block.Height)-float64(blue.Dy())) > 2 {
			t.Fatalf("gap flex block height %v, painted heights %d and %d", block.Height, red.Dy(), blue.Dy())
		}
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("gap rendering changed source: %q", got)
		}
	}

	t.Run("300px row", func(t *testing.T) {
		const src = `<div style="display: flex; width: 300px; gap: 20px"><img src="pic.png" width="100%" alt="a"><img src="blue.png" width="100%" alt="b"></div>` + "\n"
		checkGap(t, src, 140, 300)
	})

	t.Run("full column row", func(t *testing.T) {
		const src = `<div style="display: flex; gap: 20px"><img src="pic.png" width="100%" alt="a"><img src="blue.png" width="100%" alt="b"></div>` + "\n"
		wantW := int((columnW - 20) / 2)
		checkGap(t, src, wantW, int(columnW))
	})
}

// Missing, remote and unsupported <img> destinations inside HTML blocks draw
// an alt-text fallback, including CJK alt text, with no panic or source edit.
func TestHTMLBlockImageFallbacksCJK(t *testing.T) {
	const src = "<div><img src=\"missing.png\" alt=\"缺失图片\"></div>\n\n" +
		"<p><img src=\"https://example.com/x.png\" alt=\"远程图片\"></p>\n\n" +
		"<div><img src=\"data:image/png,notbase64\" alt=\"不支持图片\"></div>\n"
	a, tr := imageApp(t, filepath.Join(t.TempDir(), "note.md"), src)
	if blocks := a.State().Blocks(); len(blocks) != 3 {
		t.Fatalf("blocks = %+v, want three HTML blocks", blocks)
	}
	for _, want := range []string{"缺失图片", "远程图片", "不支持图片"} {
		if _, ok := tr.Find(want); !ok {
			t.Errorf("alt fallback %q not drawn: %q", want, tr.Texts())
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("fallback rendering changed source to %q", got)
	}
}

// An HTML block image title becomes a native tooltip.
func TestHTMLBlockImageTitleTooltip(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	const src = "<div><img src=\"pic.png\" width=\"80\" alt=\"图\" title=\"图片标题\"></div>\n"
	_, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	box, _ := redBox(t, tr)
	tr.MoveTo(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
	tr.Advance(time.Second)
	if _, ok := tr.Find("图片标题"); !ok {
		t.Fatalf("HTML block image title tooltip missing: %q", tr.Texts())
	}
}

// The HTML block's measured height accounts for the picture's dimensions and
// updates after the asynchronous decode lands.
func TestHTMLBlockImageHeightUpdatesAfterLoad(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	const src = "<div><img src=\"pic.png\" width=\"120\" alt=\"load\"></div>\n"
	a := shell.New(document.New(filepath.Join(dir, "note.md"), src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("blocks after first Apply = %+v", blocks)
	}
	before := blocks[0].Height
	if before != 96 {
		t.Fatalf("initial HTML image placeholder height %v, want 96", before)
	}
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	after := a.State().Blocks()
	if len(after) != 1 {
		t.Fatalf("blocks after load = %+v", after)
	}
	if after[0].Height != 60 {
		t.Fatalf("HTML block height after load %v, want 60 (120x60 image)", after[0].Height)
	}
	if after[0].Height >= before {
		t.Fatalf("height did not update after async load: before %v after %v", before, after[0].Height)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("async load changed source to %q", got)
	}
}
