package shell_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// tableImageApp mounts a document beside image files and waits for table cell
// images to load and redraw.
func tableImageApp(t *testing.T, dir, src string) (*shell.App, *ui.Tester) {
	t.Helper()
	a := shell.New(document.New(filepath.Join(dir, "note.md"), src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	for i := 0; i < 3; i++ {
		tr.Frame()
		a.Apply()
		a.WaitImages()
	}
	tr.Frame()
	a.WaitImages()
	tr.Frame()
	a.Apply()
	pumpFrames(tr, 3)
	return a, tr
}

func redMatch(c color.RGBA) bool   { return c.R > 180 && c.G < 90 && c.B < 90 && c.A == 255 }
func greenMatch(c color.RGBA) bool { return c.G > 140 && c.R < 90 && c.B < 90 && c.A == 255 }
func blueMatch(c color.RGBA) bool  { return c.B > 180 && c.R < 90 && c.G < 90 && c.A == 255 }

func pngDataURL(t *testing.T, w, h int, c color.RGBA) string {
	t.Helper()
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
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(b.Bytes())
}

// A Markdown image in an inactive cell becomes a native bitmap fitted to its
// own size; the cell row grows, the source stays byte-identical, and no
// Markdown source or destination leaks into the rendered text.
func TestTableImageCellRendersBitmap(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 80, 40, color.RGBA{220, 40, 40, 255})
	const src = "| 图片 | 说明 |\n| --- | --- |\n| ![land](pic.png) | text |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "land")
	if cell.H < 40+10 {
		t.Fatalf("image cell height %v, want the 40 DIP picture plus padding", cell.H)
	}
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("the cell picture was not drawn")
	}
	if w, h := red.Dx(), red.Dy(); w < 78 || w > 82 || h < 38 || h > 42 {
		t.Fatalf("cell picture painted %dx%d, want 80x40", w, h)
	}
	if x, y := float32(red.Min.X), float32(red.Min.Y); x < cell.X-2 || x+float32(red.Dx()) > cell.X+cell.W+2 ||
		y < cell.Y-2 || y+float32(red.Dy()) > cell.Y+cell.H+2 {
		t.Fatalf("picture %v is outside its cell %v", red, cell)
	}
	if tr.HasText("![land]") || tr.HasText("pic.png") {
		t.Fatalf("image cell shows raw Markdown: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source: %q", got)
	}
	// Clicking the image-only cell opens the embedded editor with the raw
	// Markdown source, and leaving it draws the image again.
	if err := tr.Click("land"); err != nil {
		t.Fatalf("click image-only cell: %v", err)
	}
	pumpFrames(tr, 3)
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("image-only cell did not take focus: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("activating image-only cell changed source: %q", got)
	}
	tr.Key(0, ui.KeyEscape)
	pumpFrames(tr, 3)
	if _, ok := pictureBox(tr.Image(), redMatch); !ok {
		t.Fatal("leaving image-only cell did not restore the picture")
	}
}

// An image wider than the cell is narrowed to the cell content width with its
// aspect ratio kept.
func TestTableImageCellFitsWidthAndAspect(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "wide.png", 1200, 300, color.RGBA{210, 30, 30, 255})
	const src = "| big | note |\n| --- | --- |\n| ![wide](wide.png) | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "wide")
	contentW := cell.W - 19 // padding 9+9 and the right cell border
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("the fitted picture was not drawn")
	}
	w, h := float32(red.Dx()), float32(red.Dy())
	if w > contentW+2 {
		t.Fatalf("picture width %v exceeds cell content width %v", w, contentW)
	}
	if w < contentW-3 {
		t.Fatalf("picture width %v did not fill the cell content width %v", w, contentW)
	}
	if ratio := w / h; ratio < 3.85 || ratio > 4.15 {
		t.Fatalf("picture %vx%v ratio %.2f, want 4:1", w, h, ratio)
	}
	if cell.H < h+10 {
		t.Fatalf("cell height %v shorter than fitted picture %v", cell.H, h)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source: %q", got)
	}
}

// A loaded image row and the table block grow to hold the picture, and the
// paragraph below stays clear of the grown row.
func TestTableImageRowFitsBlockAndMovesFollowingText(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "tall.png", 100, 80, color.RGBA{30, 160, 50, 255})
	const src = "| pic | note |\n| --- | --- |\n| ![tall](tall.png) | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "tall")
	if cell.H < 80+10 {
		t.Fatalf("loaded image cell height %v, want at least 90", cell.H)
	}
	if end := docRect(a, "end"); end.Y+4 < cell.Y+cell.H {
		t.Fatalf("paragraph at %+v overlaps the image row bottom %v", end, cell.Y+cell.H)
	}
	if _, ok := pictureBox(tr.Image(), greenMatch); !ok {
		t.Fatal("the loaded picture was not painted")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("loading changed source: %q", got)
	}
}

// Reference-style images resolve through the document definitions.
func TestTableImageReferenceDefinition(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pics/ref.png", 60, 30, color.RGBA{30, 160, 50, 255})
	const src = "| img | note |\n| --- | --- |\n| ![参考图][pic] | ref |\n\n[pic]: pics/ref.png \"标题\"\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "参考图")
	if cell.H < 30+10 {
		t.Fatalf("reference image cell height %v", cell.H)
	}
	green, ok := pictureBox(tr.Image(), greenMatch)
	if !ok {
		t.Fatal("reference-style image was not drawn")
	}
	if w, h := green.Dx(), green.Dy(); w < 58 || w > 62 || h < 28 || h > 32 {
		t.Fatalf("reference image painted %dx%d, want 60x30", w, h)
	}
	if tr.HasText("![参考图][pic]") || tr.HasText("pics/ref.png") {
		t.Fatalf("reference image cell shows raw source: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reference image rendering changed source: %q", got)
	}
}

// A standalone raw HTML <img> in a cell draws through the same loader,
// honoring width/height attributes, percent-decoded paths and decoded alt.
func TestTableRawHTMLImageAttributesAndPath(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pics/a b.png", 90, 60, color.RGBA{210, 30, 30, 255})
	const src = "| h | n |\n| --- | --- |\n| <img src=\"pics/a%20b.png\" alt=\"HTML 图\" width=\"60\" height=\"30\" title=\"标题\"> | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "HTML 图")
	if cell.H < 30+10 {
		t.Fatalf("HTML attr image cell height %v", cell.H)
	}
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("raw HTML img was not drawn")
	}
	if w, h := red.Dx(), red.Dy(); w < 58 || w > 62 || h < 28 || h > 32 {
		t.Fatalf("HTML attr image painted %dx%d, want 60x30", w, h)
	}
	texts := strings.Join(tr.Texts(), "|")
	for _, raw := range []string{"<img", "pics/a%20b.png"} {
		if strings.Contains(texts, raw) {
			t.Fatalf("raw HTML image cell leaks %q: %v", raw, tr.Texts())
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("raw HTML image rendering changed source: %q", got)
	}
}

// Inline style width/height overrides the tag's width/height attributes.
func TestTableRawHTMLImageStyleOverride(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "green.png", 80, 80, color.RGBA{30, 160, 50, 255})
	const src = "| h | n |\n| --- | --- |\n| <img src=\"green.png\" alt=\"styled\" width=\"80\" height=\"80\" style=\"width: 40px; height: 20px\"> | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cellBounds(t, tr, ui.RoleCell, "styled")
	green, ok := pictureBox(tr.Image(), greenMatch)
	if !ok {
		t.Fatal("styled raw HTML img was not drawn")
	}
	if w, h := green.Dx(), green.Dy(); w < 38 || w > 42 || h < 18 || h > 22 {
		t.Fatalf("styled HTML image painted %dx%d, want 40x20", w, h)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("style override changed source: %q", got)
	}
}

// A percent-width raw HTML img resolves against the cell content width and
// preserves the bitmap's aspect ratio.
func TestTableRawHTMLImagePercentWidth(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "blue.png", 200, 100, color.RGBA{30, 40, 210, 255})
	const src = "| h | n |\n| --- | --- |\n| <img src=\"blue.png\" alt=\"half\" style=\"width: 50%\"> | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "half")
	contentW := cell.W - 19
	blue, ok := pictureBox(tr.Image(), blueMatch)
	if !ok {
		t.Fatal("percent-width image not drawn")
	}
	w, h := float32(blue.Dx()), float32(blue.Dy())
	if want := contentW * 0.5; w < want-4 || w > want+4 {
		t.Fatalf("percent-width image %v wide, want half of %v", w, contentW)
	}
	if ratio := w / h; ratio < 1.85 || ratio > 2.15 {
		t.Fatalf("percent-width image %vx%v ratio %.2f, want 2:1", w, h, ratio)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("percent width changed source: %q", got)
	}
}

// Mixed text and multiple images flow in one cell; CJK alt/text stays intact,
// the cell label names the images, and the source is untouched.
func TestTableImageMixedTextMultipleAndCJK(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "red.png", 40, 30, color.RGBA{210, 30, 30, 255})
	writePNG(t, dir, "blue.png", 30, 40, color.RGBA{30, 40, 210, 255})
	const src = "| h | n |\n| --- | --- |\n| 前 ![红图](red.png) 中 ![蓝图](blue.png) 后 | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "前 红图 中 蓝图 后")
	if cell.H < 40+10 {
		t.Fatalf("mixed cell height %v, want room for the taller image", cell.H)
	}
	frame := tr.Image()
	red, ok := pictureBox(frame, redMatch)
	if !ok {
		t.Fatal("first mixed image was not drawn")
	}
	blue, ok := pictureBox(frame, blueMatch)
	if !ok {
		t.Fatal("second mixed image was not drawn")
	}
	if red.Overlaps(blue) {
		t.Fatalf("the two images overlap: %v and %v", red, blue)
	}
	if !tr.HasText("前") || !tr.HasText("中") || !tr.HasText("后") {
		t.Fatalf("mixed text is missing: %v", tr.Texts())
	}
	if tr.HasText("![红图]") || tr.HasText("![蓝图]") || tr.HasText("blue.png") {
		t.Fatalf("mixed cell shows raw Markdown: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("mixed cell rendering changed source: %q", got)
	}
}

// Image alt text containing entities, emphasis, a code span or an escaped
// pipe renders once as the image's accessible name; no fragment of the raw
// Markdown source leaks into the inactive cell's visible text.
func TestTableImageAltSyntaxDoesNotLeakSource(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 40, 20, color.RGBA{210, 30, 30, 255})
	const src = "| alt | note |\n| --- | --- |\n" +
		"| ![a &amp; b](pic.png) | entity |\n" +
		"| ![`code` alt](pic.png) | code |\n" +
		"| ![a *x*](pic.png) | emphasis |\n" +
		"| ![a\\|b](pic.png) | pipe |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	for _, alt := range []string{"a & b", "code alt", "a x", "a|b"} {
		cell := cellBounds(t, tr, ui.RoleCell, alt)
		if cell.H < 20+10 {
			t.Fatalf("cell %q height %v, want the 20 DIP image plus padding", alt, cell.H)
		}
	}
	texts := strings.Join(tr.Texts(), "|")
	for _, leak := range []string{"&amp;", "](pic.png)", "`code`", "*x*", "a|b|b", "code altcode alt", "\\|"} {
		if strings.Contains(texts, leak) {
			t.Fatalf("image alt source %q leaked into cell text: %v", leak, tr.Texts())
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("image alt rendering changed source: %q", got)
	}
}

// An image wrapped in a Markdown link renders as a picture whose link is not
// leaked as source text.
func TestTableImageWrappedInLink(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 50, 25, color.RGBA{210, 30, 30, 255})
	const src = "| h | n |\n| --- | --- |\n| [![链接图](pic.png)](https://example.com) | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cellBounds(t, tr, ui.RoleCell, "链接图")
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("linked image was not drawn")
	}
	if w, h := red.Dx(), red.Dy(); w < 48 || w > 52 || h < 23 || h > 27 {
		t.Fatalf("linked image painted %dx%d, want 50x25", w, h)
	}
	texts := strings.Join(tr.Texts(), "|")
	if strings.Contains(texts, "https://example.com") || strings.Contains(texts, "![") {
		t.Fatalf("linked image cell leaks source: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("linked image rendering changed source: %q", got)
	}
}

// Missing, undecodable, remote and HTML img cells show the alt placeholder,
// never raw source or a crash; the rest of the table and document render.
func TestTableImagePlaceholders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.png"), []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "| kind | note |\n| --- | --- |\n" +
		"| ![缺失图](missing.png) | missing |\n" +
		"| ![坏图](bad.png) | bad |\n" +
		"| ![远程图](https://example.com/x.png) | remote |\n" +
		"| <img src=\"missing.png\" alt=\"HTML 缺失\"> | html |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	for _, label := range []string{"缺失图", "坏图", "远程图", "HTML 缺失"} {
		cell := cellBounds(t, tr, ui.RoleCell, label)
		if cell.W <= 0 || cell.H <= 0 {
			t.Fatalf("placeholder cell %q has no box: %v", label, cell)
		}
		if !tr.HasText(label) {
			t.Fatalf("placeholder alt %q missing from %v", label, tr.Texts())
		}
	}
	texts := strings.Join(tr.Texts(), "|")
	for _, raw := range []string{"![", "missing.png", "bad.png", "https://example.com", "<img"} {
		if strings.Contains(texts, raw) {
			t.Fatalf("placeholder cell shows raw %q: %v", raw, tr.Texts())
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("placeholder rendering changed source: %q", got)
	}
}

// A base64 data: URL resolves without a file, as it does for block images.
func TestTableImageDataURL(t *testing.T) {
	url := pngDataURL(t, 24, 12, color.RGBA{210, 30, 30, 255})
	src := "| h | n |\n| --- | --- |\n| ![点](" + url + ") | x |\n\nend\n"
	a, tr := tableImageApp(t, t.TempDir(), src)
	cellBounds(t, tr, ui.RoleCell, "点")
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("data URL image was not drawn")
	}
	if w, h := red.Dx(), red.Dy(); w < 22 || w > 26 || h < 10 || h > 14 {
		t.Fatalf("data URL image painted %dx%d, want 24x12", w, h)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("data URL rendering changed source: %q", got)
	}
}

// Image syntax inside a code span stays literal text and is not loaded.
func TestTableImageCodeSpanStaysSource(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 40, 20, color.RGBA{210, 30, 30, 255})
	const src = "| h | n |\n| --- | --- |\n| `![图](pic.png)` | `<img src=\"pic.png\" alt=\"x\">` |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	if _, ok := pictureBox(tr.Image(), redMatch); ok {
		t.Fatal("image syntax inside code spans was drawn")
	}
	if !tr.HasText("![图](pic.png)") || !tr.HasText("<img src=\"pic.png\" alt=\"x\">") {
		t.Fatalf("code-span image source missing: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("code-span rendering changed source: %q", got)
	}
}

// Active cell editing keeps the source/buffer model: the cell edits its raw
// Markdown, leaving the cell shows the image again, and no source is lost.
func TestTableImageActiveCellEditingAndReturn(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 50, 30, color.RGBA{210, 30, 30, 255})
	const src = "| h | n |\n| --- | --- |\n| 前 ![图](pic.png) | x |\n\nend\n"
	const wantEdited = "| h | n |\n| --- | --- |\n| 前 ![图](pic.png)! | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	if err := tr.Click("前 图"); err != nil {
		t.Fatalf("click mixed image cell: %v", err)
	}
	pumpFrames(tr, 3)
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("activating the cell changed source: %q", got)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("image cell did not open its embedded editor: %v", tr.Texts())
	}
	tr.Type("!")
	pumpFrames(tr, 3)
	if got := a.Document().Buffer().String(); got != wantEdited {
		t.Fatalf("typing in image cell source:\ngot  %q\nwant %q", got, wantEdited)
	}
	tr.Key(0, ui.KeyEscape)
	pumpFrames(tr, 4)
	if _, ok := pictureBox(tr.Image(), redMatch); !ok {
		t.Fatal("leaving the active cell did not draw the image again")
	}
	cellBounds(t, tr, ui.RoleCell, "前 图!")
	if strings.Contains(strings.Join(tr.Texts(), "|"), "![") {
		t.Fatalf("inactive image cell shows raw source after editing: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != wantEdited {
		t.Fatalf("leaving the cell changed source: %q", got)
	}
}

// Tall collapsed tables still clamp and scroll with image rows; scrolling and
// clicking far cells leave the source byte-identical.
func TestTableImageTallTableScrollsAndKeepsSource(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "tall.png", 80, 60, color.RGBA{30, 160, 50, 255})
	var b strings.Builder
	b.WriteString("| h1 | h2 |\n| --- | --- |\n")
	for i := 1; i <= 20; i++ {
		if i == 5 {
			b.WriteString("| ![图](tall.png) | v5 |\n")
		} else {
			b.WriteString("| a" + strconv.Itoa(i) + " | v" + strconv.Itoa(i) + " |\n")
		}
	}
	b.WriteString("\nend\n")
	src := b.String()
	a, tr := tableImageApp(t, dir, src)
	if len(a.State().Blocks()) != 1 || !a.State().Blocks()[0].Interactive {
		t.Fatalf("tall image table block missing: %+v", a.State().Blocks())
	}
	header := cellBounds(t, tr, ui.RoleColumnHeader, "h1")
	toolbar := cellBounds(t, tr, ui.RoleButton, "Add row")
	// Tables start expanded; collapse this one to exercise the clamped grid.
	a.State().ScrollTo(0)
	pumpFrames(tr, 2)
	if err := tr.Click("Collapse table"); err != nil {
		t.Fatalf("collapse tall image table: %v", err)
	}
	pumpFrames(tr, 3)
	header = cellBounds(t, tr, ui.RoleColumnHeader, "h1")
	toolbar = cellBounds(t, tr, ui.RoleButton, "Add row")
	tr.Scroll(ui.Point{X: header.X + 10, Y: header.Y + 10}, 0, 3000)
	pumpFrames(tr, 3)
	if got := cellBounds(t, tr, ui.RoleButton, "Add row"); got != toolbar {
		t.Fatalf("inner scroll moved the toolbar: %v -> %v", toolbar, got)
	}
	if err := tr.Click("v20"); err != nil {
		t.Fatalf("click far cell after image table scroll: %v", err)
	}
	pumpFrames(tr, 3)
	if !tr.Focused("Row 21, column 2") {
		t.Fatalf("far cell did not take focus: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("scrolling image table changed source: %q", got)
	}
}

// A multi-line cell with canonical <br> breaks keeps the image between the
// lines, with the accessible label holding the breaks.
func TestTableImageInMultiLineCell(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 50, 30, color.RGBA{210, 30, 30, 255})
	const src = "| h | n |\n| --- | --- |\n| 上<br>![图](pic.png)<br>下 | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	cell := cellBounds(t, tr, ui.RoleCell, "上\n图\n下")
	if cell.H < 30+10+20 {
		t.Fatalf("multi-line image cell height %v, want the picture between two text lines", cell.H)
	}
	if _, ok := pictureBox(tr.Image(), redMatch); !ok {
		t.Fatal("image between <br> lines was not drawn")
	}
	if tr.HasText("![图]") || tr.HasText("<br>") {
		t.Fatalf("multi-line image cell shows raw syntax: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("multi-line rendering changed source: %q", got)
	}
}

// Dragging a column border narrower re-fits the image and shrinks the row
// without editing the source.
func TestTableImageReflowsOnColumnResize(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "wide.png", 300, 90, color.RGBA{210, 30, 30, 255})
	const src = "| wide | n |\n| --- | --- |\n| ![wide](wide.png) | x |\n\nend\n"
	a, tr := tableImageApp(t, dir, src)
	beforeCell := cellBounds(t, tr, ui.RoleCell, "wide")
	before, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("image before resize was not drawn")
	}
	info, ok := tr.AccessByRole(ui.RoleButton, "Resize column 1")
	if !ok {
		t.Fatalf("resize handle missing: %v", tr.Texts())
	}
	from := ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}
	tr.Drag(from, ui.Point{X: from.X - 180, Y: from.Y})
	pumpFrames(tr, 4)
	a.Apply()
	pumpFrames(tr, 2)
	afterCell := cellBounds(t, tr, ui.RoleCell, "wide")
	after, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("image after resize was not drawn")
	}
	if afterCell.W >= beforeCell.W-100 {
		t.Fatalf("column did not narrow: %v -> %v", beforeCell.W, afterCell.W)
	}
	contentAfter := float32(afterCell.W - 19)
	if w := float32(after.Dx()); w > contentAfter+2 {
		t.Fatalf("resized image width %v exceeds content width %v", w, contentAfter)
	}
	if after.Dx() >= before.Dx()-20 {
		t.Fatalf("image did not shrink with its column: %v -> %v", before.Dx(), after.Dx())
	}
	if ratio := float32(after.Dx()) / float32(after.Dy()); ratio < 3.2 || ratio > 3.45 {
		t.Fatalf("resized image %dx%d ratio %.2f, want 300:90", after.Dx(), after.Dy(), ratio)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("column resize changed source: %q", got)
	}
}

// Expanding a tall table with an image row shows every row and moves the
// paragraph below it; collapsing restores the clamped viewport without
// touching the source.
func TestTableImageExpandedTableLayout(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 60, 40, color.RGBA{210, 30, 30, 255})
	var b strings.Builder
	b.WriteString("| h1 | h2 |\n| --- | --- |\n")
	for i := 1; i <= 18; i++ {
		if i == 2 {
			b.WriteString("| ![图](pic.png) | v2 |\n")
		} else {
			b.WriteString("| a" + strconv.Itoa(i) + " | v" + strconv.Itoa(i) + " |\n")
		}
	}
	b.WriteString("\nend\n")
	src := b.String()
	a, tr := tableImageApp(t, dir, src)
	if _, ok := tr.AccessByRole(ui.RoleButton, "Collapse table"); !ok {
		t.Fatal("tall image table did not start expanded")
	}
	a.State().ScrollTo(0)
	pumpFrames(tr, 2)
	expandedEnd := docRect(a, "end")
	if err := tr.Click("Collapse table"); err != nil {
		t.Fatalf("collapse table: %v", err)
	}
	pumpFrames(tr, 4)
	a.Apply()
	pumpFrames(tr, 2)
	collapsedEnd := docRect(a, "end")
	if collapsedEnd.Y >= expandedEnd.Y-100 {
		t.Fatalf("collapsing image table did not shrink it: %v -> %v", expandedEnd.Y, collapsedEnd.Y)
	}
	if err := tr.Click("Expand table"); err != nil {
		t.Fatalf("expand table: %v", err)
	}
	pumpFrames(tr, 4)
	a.Apply()
	pumpFrames(tr, 2)
	if got := docRect(a, "end"); got.Y != expandedEnd.Y {
		t.Fatalf("expanded table paragraph moved: %v -> %v", expandedEnd.Y, got.Y)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("collapse/expand changed source: %q", got)
	}
}
