package shell_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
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

// writePNG writes a solid w×h PNG under dir and returns its path relative to
// dir, in the slash form Markdown uses.
func writePNG(t *testing.T, dir, name string, w, h int, c color.RGBA) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

// imageApp mounts an app whose document lives at path, so relative image
// destinations resolve against its directory, and waits for every image to
// land before returning a painted frame.
func imageApp(t *testing.T, path, src string) (*shell.App, *ui.Tester) {
	t.Helper()
	a := shell.New(document.New(path, src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	// A fresh editor's caret is at byte 0, which would reveal an image on the
	// first line: park it at the end so every block image is drawn.
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	tr.Frame()
	return a, tr
}

// editorValue returns the source the editor's text field reads, as assistive
// technology sees it.
func editorValue(t *testing.T, tr *ui.Tester) string {
	t.Helper()
	for _, info := range tr.AccessAll() {
		if info.Role == ui.RoleTextField && info.Value != "" {
			return info.Value
		}
	}
	t.Fatal("the editor's text field is not in the accessibility tree")
	return ""
}

// imageBlockOf returns the block on line, failing when there is none.
func imageBlockOf(t *testing.T, st *editor.State, line int) editor.Block {
	t.Helper()
	for _, b := range st.Blocks() {
		if b.Line == line {
			return b
		}
	}
	t.Fatalf("no block on line %d: %+v", line, st.Blocks())
	return editor.Block{}
}

// A relative image resolves against the document's directory, is drawn at its
// own size with its aspect ratio kept, and its source line hides without the
// buffer changing.
func TestBlockImageRelative(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pics/land.png", 80, 40, color.RGBA{220, 40, 40, 255})
	src := "intro\n\n![landscape](pics/land.png)\n\noutro\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	block := imageBlockOf(t, st, 2)
	if block.Height != 40+2*8 {
		t.Fatalf("block height %v, want 56", block.Height)
	}
	if block.Interactive {
		t.Fatal("the image block takes presses away from the text")
	}
	if block.Label != "landscape" {
		t.Fatalf("block label %q", block.Label)
	}
	lineStart := strings.Index(src, "![landscape]")
	var hidden bool
	for _, r := range st.Replacements() {
		if r.Start == lineStart && r.End == lineStart+len("![landscape](pics/land.png)\n") &&
			r.Text == "" && r.Content == nil {
			hidden = true
		}
	}
	if !hidden {
		t.Fatalf("the image line is not hidden: %+v", st.Replacements())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the buffer changed to %q", got)
	}
	if value := editorValue(t, tr); !strings.HasPrefix(value, "intro\n") {
		t.Fatalf("the text before the image is gone: %q", value)
	}
}

// A data: URL is decoded without any file, and a 1×1 picture keeps its aspect.
func TestBlockImageDataURL(t *testing.T) {
	const tiny = "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg=="
	src := "![point](" + tiny + ")\n"
	a, _ := imageApp(t, filepath.Join(t.TempDir(), "note.md"), src)
	block := imageBlockOf(t, a.State(), 0)
	if block.Height != 1+2*8 {
		t.Fatalf("block height %v, want 17", block.Height)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the buffer changed to %q", got)
	}
}

// A missing file shows a placeholder with the alt text and the rest of the
// document keeps rendering: no panic, no blocked frame.
func TestBlockImageMissing(t *testing.T) {
	src := "Body text\n\n![这张图不存在](no-such-file.png)\n\nmore\n"
	a, tr := imageApp(t, filepath.Join(t.TempDir(), "note.md"), src)
	block := imageBlockOf(t, a.State(), 2)
	if block.Height != 96 {
		t.Fatalf("placeholder height %v, want 96", block.Height)
	}
	if _, ok := tr.Find("这张图不存在"); !ok {
		t.Fatalf("the alt text is not drawn: %q", tr.Texts())
	}
	if value := editorValue(t, tr); !strings.HasPrefix(value, "Body text\n") {
		t.Fatalf("the rest of the document stopped rendering: %q", value)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the buffer changed to %q", got)
	}
}

// A file that is not a picture is a placeholder too, never an error or a panic.
func TestBlockImageUndecodable(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.png"), []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "![broken](bad.png)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	block := imageBlockOf(t, a.State(), 0)
	if block.Height != 96 {
		t.Fatalf("placeholder height %v, want 96", block.Height)
	}
	if _, ok := tr.Find("broken"); !ok {
		t.Fatalf("the alt text is not drawn: %q", tr.Texts())
	}
}

// A remote picture is not fetched in K2a: it shows the alt text instead.
func TestBlockImageRemote(t *testing.T) {
	src := "![remote](https://example.com/x.png)\n"
	a, tr := imageApp(t, filepath.Join(t.TempDir(), "note.md"), src)
	if block := imageBlockOf(t, a.State(), 0); block.Height != 96 {
		t.Fatalf("placeholder height %v, want 96", block.Height)
	}
	if _, ok := tr.Find("remote"); !ok {
		t.Fatalf("the alt text is not drawn: %q", tr.Texts())
	}
}

// A document with no path has no base for a relative destination, so the image
// is a placeholder rather than a guess against the process's directory.
func TestBlockImageNoDocumentPath(t *testing.T) {
	src := "![rel](x.png)\n"
	a := shell.New(document.New("", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	if block := imageBlockOf(t, a.State(), 0); block.Height != 96 {
		t.Fatalf("placeholder height %v, want 96", block.Height)
	}
}

// A caret anywhere on the image's line reveals the exact source; a caret
// elsewhere hides it and draws the picture again.
func TestBlockImageReveal(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{40, 200, 80, 255})
	src := "before\n\n![alt](pic.png)\n\nafter\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	line := strings.Index(src, "![alt]")

	st.Select(line, line)
	a.Apply()
	tr.Frame()
	if blocks := st.Blocks(); len(blocks) != 0 {
		t.Fatalf("a revealed image still draws a block: %+v", blocks)
	}
	if got := st.Replacements(); len(got) != 0 {
		t.Fatalf("a revealed image still hides %+v", got)
	}
	// Revealed means exactly this: no hidden range and no block stand-in on
	// the image's line, so the editor lays the source bytes out as text.
	if len(st.Replacements()) != 0 || len(st.Blocks()) != 0 {
		t.Fatalf("the source is not revealed: %+v %+v", st.Replacements(), st.Blocks())
	}

	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	imageBlockOf(t, st, 2)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed the buffer to %q", got)
	}
}

// A click on the placeholder falls through to the text: the caret enters the
// image's line and the source is revealed, so the block never makes the line
// unclickable.
func TestBlockImageClickEntersSource(t *testing.T) {
	src := "before\n\n![click me](no-such-file.png)\n"
	a, tr := imageApp(t, filepath.Join(t.TempDir(), "note.md"), src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	if err := tr.Click("click me"); err != nil {
		t.Fatalf("clicking the placeholder: %v", err)
	}
	tr.Frame()
	tr.Frame()
	if got := st.CursorPos().Line; got != 2 {
		t.Fatalf("the click put the caret on line %d, want the image's line 2", got)
	}
	if blocks := st.Blocks(); len(blocks) != 0 {
		t.Fatalf("the source was not revealed by the click: %+v", blocks)
	}
}

// A linked image still draws; its link destination is kept in the
// descriptor's source data, which the block label does not change.
func TestLinkedBlockImage(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 30, 10, color.RGBA{20, 40, 220, 255})
	src := "[![badge](pic.png)](https://example.com)\n"
	a, _ := imageApp(t, filepath.Join(dir, "note.md"), src)
	block := imageBlockOf(t, a.State(), 0)
	if block.Height != 10+2*8 || block.Label != "badge" {
		t.Fatalf("block %+v, want the linked picture", block)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the buffer changed to %q", got)
	}
}

// center returns the middle of a run of columns, for the centering check.
func center(lo, hi int) float64 { return float64(lo+hi) / 2 }

// pictureBox returns the box of the pixels of one colour in the rendered frame.
func pictureBox(img *image.RGBA, match func(color.RGBA) bool) (image.Rectangle, bool) {
	b := image.Rectangle{}
	ok := false
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if !match(img.RGBAAt(x, y)) {
				continue
			}
			if !ok {
				b = image.Rect(x, y, x+1, y+1)
				ok = true
				continue
			}
			if x < b.Min.X {
				b.Min.X = x
			}
			if y < b.Min.Y {
				b.Min.Y = y
			}
			if x+1 > b.Max.X {
				b.Max.X = x + 1
			}
			if y+1 > b.Max.Y {
				b.Max.Y = y + 1
			}
		}
	}
	return b, ok
}

// Pictures are centered with their aspect ratio kept: a landscape is wide, a
// portrait stays tall, and both sit in the middle of the editor, not at its
// left edge.
func TestBlockImagePixelsCenteredAndAspect(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "wide.png", 80, 40, color.RGBA{230, 20, 20, 255})
	writePNG(t, dir, "tall.png", 40, 80, color.RGBA{20, 20, 230, 255})
	src := "wide\n\n![wide](wide.png)\n\ntall\n\n![tall](tall.png)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	if wide, tall := imageBlockOf(t, st, 2), imageBlockOf(t, st, 6); wide.Height != 56 || tall.Height != 96 {
		t.Fatalf("block heights %v and %v, want 56 and 96", wide.Height, tall.Height)
	}
	frame := tr.Image()
	red, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.R > 180 && c.G < 90 && c.B < 90 && c.A == 255
	})
	if !ok {
		t.Fatal("the wide picture was not drawn")
	}
	blue, ok := pictureBox(frame, func(c color.RGBA) bool {
		return c.B > 180 && c.R < 90 && c.G < 90 && c.A == 255
	})
	if !ok {
		t.Fatal("the tall picture was not drawn")
	}
	if w, h := red.Dx(), red.Dy(); w < 78 || w > 82 || h < 38 || h > 42 {
		t.Fatalf("the wide picture painted %dx%d, want 80x40", w, h)
	}
	if w, h := blue.Dx(), blue.Dy(); w < 38 || w > 42 || h < 78 || h > 82 {
		t.Fatalf("the tall picture painted %dx%d, want 40x80 (portrait kept)", w, h)
	}
	// Both are centered in the editor's text column, symmetric left and right.
	width := frame.Bounds().Dx()
	for name, box := range map[string]image.Rectangle{"wide": red, "tall": blue} {
		left, right := box.Min.X, width-box.Max.X
		if diff := left - right; diff > 16 || diff < -16 {
			t.Fatalf("the %s picture is not centered: %d DIPs left, %d right", name, left, right)
		}
		if c := center(box.Min.X, box.Max.X); c < float64(width)/4 || c > float64(width)*3/4 {
			t.Fatalf("the %s picture's center is x=%.0f, far from the middle", name, c)
		}
	}
	// A press on the drawn picture falls through to the text, like a press on
	// the placeholder: the caret enters the hidden line and reveals it.
	tr.ClickAt(ui.Point{X: float32(center(red.Min.X, red.Max.X)), Y: float32(center(red.Min.Y, red.Max.Y))})
	tr.Frame()
	if got := st.CursorPos().Line; got != 2 {
		t.Fatalf("clicking the picture put the caret on line %d, want 2", got)
	}
	if blocks := st.Blocks(); len(blocks) != 1 || blocks[0].Line != 6 {
		t.Fatalf("clicking the first picture left %+v, want only the second block", blocks)
	}
}

// A JPEG is decoded like a PNG: the format is MyGo's, not a second decoder's.
func TestBlockImageJPEG(t *testing.T) {
	dir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 64, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, color.RGBA{30, 160, 60, 255})
		}
	}
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pic.jpg"), b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "x\n\n![jpeg](pic.jpg)\n"
	a, _ := imageApp(t, filepath.Join(dir, "note.md"), src)
	block := imageBlockOf(t, a.State(), 2)
	if want := float32(32 + 2*8); block.Height != want {
		t.Fatalf("block height %v, want %v", block.Height, want)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("the buffer changed to %q", got)
	}
}

// The headless render of block images is kept as visual evidence when asked
// for by PAPER_SCREENSHOT=1, so an ordinary test run writes nothing.
func TestBlockImageScreenshot(t *testing.T) {
	if os.Getenv("PAPER_SCREENSHOT") != "1" {
		t.Skip("set PAPER_SCREENSHOT=1 to write docs/images/k2-image.png")
	}
	// A stable directory keeps the status bar's path in the committed PNG
	// reproducible; a t.TempDir() path would change every run.
	dir := filepath.Join(os.TempDir(), "paper-k2-image")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	writePNG(t, dir, "landscape.png", 400, 200, color.RGBA{58, 122, 180, 255})
	writePNG(t, dir, "portrait.png", 140, 280, color.RGBA{196, 118, 62, 255})
	const src = "# Images\n\n" +
		"A picture from the document's own directory:\n\n" +
		"![landscape](landscape.png)\n\n" +
		"A portrait stays a portrait:\n\n" +
		"![portrait](portrait.png)\n\n" +
		"Missing pictures show their alt text:\n\n" +
		"![这里没有图片](missing.png)\n"
	// A taller window than the tests use, and the caret at the top, so the
	// evidence shows the heading, both pictures and the placeholder at once.
	a := shell.New(document.New(filepath.Join(dir, "note.md"), src))
	tr := ui.NewTester(a.Mount, 900, 900)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	a.State().Select(0, 0)
	a.Apply()
	tr.Frame()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 3 {
		t.Fatalf("%d blocks in the screenshot, want 3", len(blocks))
	}
	out := filepath.Join("..", "..", "docs", "images")
	path := filepath.Join(out, "k2-image.png")
	f, err := os.CreateTemp(out, ".k2-image-*.png")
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

// A picture alone on the last line, with no final newline and CRLF endings, is
// still a block: the hidden range reaches the end of the source and the bytes
// stay as written.
func TestBlockImageLastLineCRLF(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 20, 10, color.RGBA{90, 90, 90, 255})
	src := "x\r\n\r\n![last](pic.png)"
	a := shell.New(document.New(filepath.Join(dir, "note.md"), src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(0, 0)
	a.Apply()
	a.WaitImages()
	tr.Frame()
	block := imageBlockOf(t, a.State(), 2)
	if want := float32(10 + 2*8); block.Height != want {
		t.Fatalf("block height %v, want %v", block.Height, want)
	}
	// The buffer reads lines ending in "\n"; the file keeps its own endings.
	text := a.Document().Buffer().String()
	start := strings.Index(text, "![last]")
	var end int
	for _, r := range a.State().Replacements() {
		if r.Start == start {
			end = r.End
		}
	}
	if end != len(text) {
		t.Fatalf("the hidden line ends at %d, want the end of the text %d", end, len(text))
	}
	if got := a.Document().Bytes(); string(got) != src {
		t.Fatalf("the file bytes changed to %q", got)
	}
}

// A four-by-two picture is wide and a two-by-four one is tall: the block height
// follows the bitmap's own pixels, so the aspect ratio survives.
func TestBlockImageTinyAspect(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "wide.png", 4, 2, color.RGBA{200, 50, 50, 255})
	writePNG(t, dir, "tall.png", 2, 4, color.RGBA{50, 50, 200, 255})
	src := "a\n\n![wide](wide.png)\n\n![tall](tall.png)\n"
	a, _ := imageApp(t, filepath.Join(dir, "note.md"), src)
	if wide, tall := imageBlockOf(t, a.State(), 2), imageBlockOf(t, a.State(), 4); wide.Height != 2+2*8 || tall.Height != 4+2*8 {
		t.Fatalf("block heights %v and %v, want 18 and 20", wide.Height, tall.Height)
	}
}
