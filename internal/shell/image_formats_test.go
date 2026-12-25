package shell_test

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// webpFixture is a 1×1 lossy WebP image decoded by golang.org/x/image/webp.
func webpFixture(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func svgRect(w, h int, fill string) string {
	return `<svg xmlns="http://www.w3.org/2000/svg" width="` + itoa(w) + `" height="` + itoa(h) + `" viewBox="0 0 ` + itoa(w) + ` ` + itoa(h) + `"><rect width="` + itoa(w) + `" height="` + itoa(h) + `" fill="` + fill + `"/></svg>`
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func writeImageBytes(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestBlockImageWebPAndSVG(t *testing.T) {
	dir := t.TempDir()
	writeImageBytes(t, dir, "pic.webp", webpFixture(t))
	writeImageBytes(t, dir, "icon.svg", []byte(svgRect(80, 40, "#ff0000")))
	const src = "intro\n\n![webp图](pic.webp)\n\n![矢量图](icon.svg)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	if b := imageBlockOf(t, st, 2); b.Height != 1+2*8 || b.Label != "webp图" {
		t.Fatalf("webp block = %+v, want 1px tall with alt", b)
	}
	if b := imageBlockOf(t, st, 4); b.Height != 40+2*8 || b.Label != "矢量图" {
		t.Fatalf("svg block = %+v, want 80x40 fitted with alt", b)
	}
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("SVG block painted no red pixels")
	}
	if w, h := red.Dx(), red.Dy(); w < 78 || w > 82 || h < 38 || h > 42 {
		t.Fatalf("SVG block painted %dx%d, want 80x40", w, h)
	}
	// The explicit viewer button is present for ready block images without
	// making the picture itself interactive.
	if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: 矢量图"); !ok {
		t.Fatalf("SVG viewer button missing: %v", tr.Texts())
	}
	// The 1×1 WebP fixture is below the 20 DIP tiny-picture threshold, so it
	// deliberately has no overlay viewer button (its center click reveals).
	if _, ok := tr.AccessByRole(ui.RoleButton, "Open image viewer: webp图"); ok {
		t.Fatalf("tiny 1x1 WebP should not show a viewer button: %v", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source to %q", got)
	}
}

func TestBlockImageSVGDataURL(t *testing.T) {
	dir := t.TempDir()
	svg := svgRect(60, 30, "#0000ff")
	url := "data:image/svg+xml;base64," + base64.StdEncoding.EncodeToString([]byte(svg))
	src := "![data](" + url + ")\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	if b := imageBlockOf(t, a.State(), 0); b.Height != 30+2*8 {
		t.Fatalf("SVG data URL block height %v, want %d", b.Height, 30+2*8)
	}
	blue, ok := pictureBox(tr.Image(), blueMatch)
	if !ok {
		t.Fatal("SVG data URL painted no blue pixels")
	}
	if w, h := blue.Dx(), blue.Dy(); w < 58 || w > 62 || h < 28 || h > 32 {
		t.Fatalf("SVG data URL painted %dx%d, want 60x30", w, h)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source to %q", got)
	}
}

func TestBlockImageSVGAndWebPFallbacks(t *testing.T) {
	dir := t.TempDir()
	writeImageBytes(t, dir, "unsupported.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><filter id="f"><feGaussianBlur stdDeviation="2"/></filter><rect width="20" height="20" filter="url(#f)"/></svg>`))
	writeImageBytes(t, dir, "broken.svg", []byte("<svg><rect></svg>"))
	writeImageBytes(t, dir, "broken.webp", []byte("RIFFxxxxWEBP"))
	writeImageBytes(t, dir, "oversized.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20000" height="10"><rect width="10" height="10"/></svg>`))
	src := "![unsupported](unsupported.svg)\n\n![broken](broken.svg)\n\n![badwebp](broken.webp)\n\n![oversized](oversized.svg)\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	for _, line := range []struct {
		line int
		alt  string
	}{
		{0, "unsupported"},
		{2, "broken"},
		{4, "badwebp"},
		{6, "oversized"},
	} {
		if b := imageBlockOf(t, st, line.line); b.Height != 96 || b.Label != line.alt {
			t.Fatalf("line %d block = %+v, want placeholder for %s", line.line, b, line.alt)
		}
	}
	for _, alt := range []string{"unsupported", "broken", "badwebp", "oversized"} {
		if _, ok := tr.Find(alt); !ok {
			t.Fatalf("fallback alt %q not drawn: %v", alt, tr.Texts())
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("fallback rendering changed source to %q", got)
	}
}

// SVG and WebP travel through the same inline, table-cell and HTML-block
// image paths as PNG/JPEG/GIF.
func TestSVGAndWebPInInlineTableAndHTML(t *testing.T) {
	dir := t.TempDir()
	writeImageBytes(t, dir, "icon.svg", []byte(svgRect(40, 20, "#ff0000")))
	writeImageBytes(t, dir, "pic.webp", webpFixture(t))

	const inlineSrc = "前 ![图标](icon.svg) 后\n"
	_, tr := imageApp(t, filepath.Join(dir, "inline.md"), inlineSrc)
	if _, ok := pictureBox(tr.Image(), redMatch); !ok {
		t.Fatal("inline SVG was not painted")
	}
	if info := accessNamed(t, tr, "图标"); info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("inline SVG accessible element has no bounds: %+v", info)
	}

	const tableSrc = "| 图 | 值 |\n| --- | --- |\n| ![图标](icon.svg) | 1 |\n\nend\n"
	_, tr = tableImageApp(t, dir, tableSrc)
	red, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("table SVG was not painted")
	}
	if w, h := red.Dx(), red.Dy(); w < 38 || w > 42 || h < 18 || h > 22 {
		t.Fatalf("table SVG painted %dx%d, want 40x20", w, h)
	}
	if tr.HasText("![图标]") || tr.HasText("icon.svg") {
		t.Fatalf("table shows raw image source: %v", tr.Texts())
	}

	const htmlSrc = "<div><img src=\"icon.svg\" width=\"50\" height=\"25\" alt=\"HTML图\"></div>\n\n" +
		"<p><img src=\"pic.webp\" alt=\"WebP块\"></p>\n"
	_, tr = imageApp(t, filepath.Join(dir, "html.md"), htmlSrc)
	if _, ok := tr.AccessByRole(ui.RoleImage, "HTML图"); !ok {
		t.Fatalf("HTML block SVG missing accessible image: %v", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleImage, "WebP块"); !ok {
		t.Fatalf("HTML block WebP missing accessible image: %v", tr.Texts())
	}
	red, ok = pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("HTML block SVG was not painted")
	}
	if w, h := red.Dx(), red.Dy(); w < 48 || w > 52 || h < 23 || h > 27 {
		t.Fatalf("HTML block SVG painted %dx%d, want 50x25", w, h)
	}
}

// Rendering SVGs and WebP must not rewrite CJK text or CRLF line endings.
func TestSVGWebPRenderingPreservesCJKAndCRLF(t *testing.T) {
	dir := t.TempDir()
	writeImageBytes(t, dir, "图.svg", []byte(svgRect(20, 10, "#ff0000")))
	writeImageBytes(t, dir, "照片.webp", webpFixture(t))
	src := "第一行\r\n\r\n![中文矢量](图.svg)\r\n\r\n![照片](照片.webp)\r\n\r\n末行\r\n"
	a, _ := imageApp(t, filepath.Join(dir, "note.md"), src)
	if got := string(a.Document().Bytes()); got != src {
		t.Fatalf("source bytes changed:\n got %q\nwant %q", got, src)
	}
}

// A standalone raw HTML <img> block and a Markdown image render in a document
// with no path only for data URLs; unsafe/missing local SVGs stay placeholders.
func TestSVGUnsafeFallbackInDirectDocument(t *testing.T) {
	dir := t.TempDir()
	writeImageBytes(t, dir, "unsafe.svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="20"><script>alert(1)</script><rect width="20" height="20"/></svg>`))
	const src = "![不安全](unsafe.svg)\n"
	a := shell.New(document.New(filepath.Join(dir, "note.md"), src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	block := imageBlockOf(t, a.State(), 0)
	if block.Height != 96 || block.Label != "不安全" {
		t.Fatalf("unsafe SVG block = %+v, want alt placeholder", block)
	}
	if !bytes.Equal(a.Document().Bytes(), []byte(src)) {
		t.Fatal("unsafe SVG rendering changed source")
	}
}
