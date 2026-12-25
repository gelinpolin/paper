package assets

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// testWebP is a 1×1 lossy WebP fixture (decoded by golang.org/x/image/webp).
func testWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="3" viewBox="0 0 4 3"><rect width="4" height="3" fill="#f00"/></svg>`

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func jpegBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 4, 3))
	var b bytes.Buffer
	if err := jpeg.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func gifBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.Black, color.White})
	var b bytes.Buffer
	if err := gif.Encode(&b, img, nil); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestValidateFormatsAndRejects(t *testing.T) {
	if ext, err := Validate(pngBytes(t, 3, 2)); err != nil || ext != ".png" {
		t.Fatalf("png: ext=%q err=%v", ext, err)
	}
	if ext, err := Validate(jpegBytes(t)); err != nil || ext != ".jpg" {
		t.Fatalf("jpeg: ext=%q err=%v", ext, err)
	}
	if ext, err := Validate(gifBytes(t)); err != nil || ext != ".gif" {
		t.Fatalf("gif: ext=%q err=%v", ext, err)
	}
	if ext, err := Validate(testWebP(t)); err != nil || ext != ".webp" {
		t.Fatalf("webp: ext=%q err=%v", ext, err)
	}
	if ext, err := Validate([]byte(testSVG)); err != nil || ext != ".svg" {
		t.Fatalf("svg: ext=%q err=%v", ext, err)
	}
	for _, bad := range [][]byte{
		nil,
		[]byte("not an image"),
		{0x89, 0x50, 0x4e, 0x47},
		append(testWebP(t), 0, 0, 0)[:20], // truncated WebP
	} {
		if _, err := Validate(bad); err == nil {
			t.Errorf("Validate(%q) succeeded", bad)
		}
	}
}

func TestValidateSVGRejectsUnsafeAndMalformed(t *testing.T) {
	valid := []string{
		testSVG,
		"\xef\xbb\xbf<?xml version=\"1.0\"?>\n<svg viewBox=\"0 0 8 8\"><path d=\"M0 0h8v8z\"/></svg>",
		"<svg width=\"10\" height=\"10\"><style>.a{fill:red}</style><rect class=\"a\" width=\"10\" height=\"10\"/></svg>",
		"<svg viewBox=\"0 0 4 4\"><defs><linearGradient id=\"g\"><stop offset=\"0\" stop-color=\"#fff\"/></linearGradient></defs><rect width=\"4\" height=\"4\" fill=\"url(#g)\"/></svg>",
	}
	for _, s := range valid {
		if ext, err := Validate([]byte(s)); err != nil || ext != ".svg" {
			t.Fatalf("valid SVG rejected: ext=%q err=%v (%q)", ext, err, s)
		}
	}
	invalid := map[string]string{
		"malformed":       "<svg><rect></svg>",
		"wrong root":      "<html><body>no</body></html>",
		"script":          "<svg><script>alert(1)</script></svg>",
		"foreignObject":   "<svg><foreignObject><div>x</div></foreignObject></svg>",
		"event handler":   "<svg onload=\"alert(1)\"><rect width=\"1\" height=\"1\"/></svg>",
		"external image":  "<svg><image href=\"https://example.com/a.png\" width=\"1\" height=\"1\"/></svg>",
		"external style":  "<svg><style>@import url(https://example.com/a.css);</style></svg>",
		"external url":    "<svg><rect style=\"fill:url(https://example.com/a)\" width=\"1\" height=\"1\"/></svg>",
		"doctype":         "<!DOCTYPE svg [<!ENTITY x \"y\">]><svg width=\"1\" height=\"1\"/>",
		"javascript link": "<svg><a href=\"javascript:alert(1)\"><rect width=\"1\" height=\"1\"/></a></svg>",
		"no root":         "hello",
		"unclosed":        "<svg width=\"1\" height=\"1\"><g>",
	}
	for name, s := range invalid {
		if ext, err := Validate([]byte(s)); err == nil {
			t.Errorf("%s: Validate = %q, nil; want an error", name, ext)
		}
	}
	big := append([]byte(testSVG), bytes.Repeat([]byte(" "), MaxSVGBytes)...)
	if _, err := Validate(big); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("oversized SVG err = %v", err)
	}
	tooBig := make([]byte, MaxImageBytes+1)
	if _, err := Validate(tooBig); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Fatalf("oversized image err = %v", err)
	}
}

func TestImportFileSupportsWebPAndSVG(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "note.md")
	outside := t.TempDir()
	webp := filepath.Join(outside, "绘图.WEBP")
	if err := os.WriteFile(webp, testWebP(t), 0o644); err != nil {
		t.Fatal(err)
	}
	imp, err := ImportFileTracked(doc, webp)
	if err != nil {
		t.Fatal(err)
	}
	if imp.Path != "assets/绘图.webp" || imp.Created != filepath.Join(dir, "assets", "绘图.webp") {
		t.Fatalf("webp import = %+v", imp)
	}
	if _, err := os.Stat(imp.Created); err != nil {
		t.Fatalf("webp asset missing: %v", err)
	}
	svg := filepath.Join(outside, "icon.svg")
	if err := os.WriteFile(svg, []byte(testSVG), 0o644); err != nil {
		t.Fatal(err)
	}
	imp, err = ImportFileTracked(doc, svg)
	if err != nil {
		t.Fatal(err)
	}
	if imp.Path != "assets/icon.svg" || imp.Created != filepath.Join(dir, "assets", "icon.svg") {
		t.Fatalf("svg import = %+v", imp)
	}
	if _, err := os.Stat(imp.Created); err != nil {
		t.Fatalf("svg asset missing: %v", err)
	}
	// An in-folder SVG is referenced in place and never reported as created.
	inDoc := filepath.Join(dir, "pics", "badge.svg")
	if err := os.MkdirAll(filepath.Dir(inDoc), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(inDoc, []byte(testSVG), 0o644); err != nil {
		t.Fatal(err)
	}
	imp, err = ImportFileTracked(doc, inDoc)
	if err != nil || imp.Path != "pics/badge.svg" || imp.Created != "" {
		t.Fatalf("in-folder svg = %+v err=%v", imp, err)
	}
}

func TestRemoveCreatedOnlyRemovesBatchFiles(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "note.md")
	assetsDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	preexisting := filepath.Join(assetsDir, "keep.png")
	if err := os.WriteFile(preexisting, pngBytes(t, 2, 2), 0o644); err != nil {
		t.Fatal(err)
	}
	one, err := ImportBytesTracked(doc, "one.png", pngBytes(t, 2, 2))
	if err != nil {
		t.Fatal(err)
	}
	if one.Created == "" {
		t.Fatal("import did not report the created path")
	}
	// A tampered path outside the assets folder is refused; only the batch
	// file is removed.
	outside := filepath.Join(t.TempDir(), "user.png")
	if err := os.WriteFile(outside, []byte("user data"), 0o644); err != nil {
		t.Fatal(err)
	}
	errs := RemoveCreated(doc, []string{one.Created, outside, filepath.Join(assetsDir, "missing.png")})
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "not inside the assets folder") {
		t.Fatalf("expected one refusal for the outside path, got %v", errs)
	}
	if _, err := os.Stat(one.Created); !os.IsNotExist(err) {
		t.Fatalf("batch file survived cleanup: %v", err)
	}
	if _, err := os.Stat(preexisting); err != nil {
		t.Fatalf("pre-existing asset removed: %v", err)
	}
	if got, err := os.ReadFile(outside); err != nil || string(got) != "user data" {
		t.Fatalf("outside file touched: %q %v", got, err)
	}
	// A batch import colliding with the pre-existing file creates a new
	// suffixed asset; rolling the batch back removes only that new file.
	colliding, err := ImportBytesTracked(doc, "keep.png", pngBytes(t, 3, 3))
	if err != nil {
		t.Fatal(err)
	}
	if colliding.Path != "assets/keep-2.png" || colliding.Created == "" {
		t.Fatalf("colliding import = %+v", colliding)
	}
	if errs := RemoveCreated(doc, []string{colliding.Created}); len(errs) != 0 {
		t.Fatalf("cleanup errors: %v", errs)
	}
	if _, err := os.Stat(preexisting); err != nil {
		t.Fatalf("pre-existing asset removed by colliding cleanup: %v", err)
	}
	if _, err := os.Stat(colliding.Created); !os.IsNotExist(err) {
		t.Fatalf("colliding asset survived cleanup: %v", err)
	}
}

func TestImportBytesCreatesUniqueAssets(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "note.md")
	data := pngBytes(t, 2, 2)
	rel, err := ImportBytes(doc, "我的 图.PNG", data)
	if err != nil {
		t.Fatal(err)
	}
	if rel != "assets/我的 图.png" {
		t.Fatalf("rel = %q", rel)
	}
	got, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(rel)))
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("saved asset mismatch: %v", err)
	}
	rel2, err := ImportBytes(doc, "我的 图.PNG", data)
	if err != nil {
		t.Fatal(err)
	}
	if rel2 != "assets/我的 图-2.png" {
		t.Fatalf("second rel = %q", rel2)
	}
	if _, err := ImportBytes("", "x.png", data); !errors.Is(err, ErrNoDocumentPath) {
		t.Fatalf("untitled err = %v", err)
	}
}

func TestImportFileInsideAndOutsideDocumentFolder(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "docs", "note.md")
	if err := os.MkdirAll(filepath.Dir(doc), 0o755); err != nil {
		t.Fatal(err)
	}
	inside := filepath.Join(filepath.Dir(doc), "pics", "a.png")
	if err := os.MkdirAll(filepath.Dir(inside), 0o755); err != nil {
		t.Fatal(err)
	}
	data := pngBytes(t, 2, 2)
	if err := os.WriteFile(inside, data, 0o644); err != nil {
		t.Fatal(err)
	}
	rel, err := ImportFile(doc, inside)
	if err != nil || rel != "pics/a.png" {
		t.Fatalf("inside: rel=%q err=%v", rel, err)
	}
	// Referenced in place, not copied.
	if _, err := os.Stat(filepath.Join(filepath.Dir(doc), "assets")); !os.IsNotExist(err) {
		t.Fatalf("inside file was copied: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "outside.jpeg")
	if err := os.WriteFile(outside, jpegBytes(t), 0o644); err != nil {
		t.Fatal(err)
	}
	rel2, err := ImportFile(doc, outside)
	if err != nil || rel2 != "assets/outside.jpg" {
		t.Fatalf("outside: rel=%q err=%v", rel2, err)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(doc), "assets", "outside.jpg")); err != nil {
		t.Fatal(err)
	}
	txt := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(txt, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportFile(doc, txt); err == nil {
		t.Fatal("non-image imported")
	}
}

func TestRelativePathRejectsOutside(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "a", "note.md")
	if err := os.MkdirAll(filepath.Dir(doc), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := RelativePath(doc, filepath.Join(dir, "b.png")); err == nil {
		t.Fatal("outside path accepted")
	}
	rel, err := RelativePath(doc, filepath.Join(dir, "a", "img.png"))
	if err != nil || rel != "img.png" {
		t.Fatalf("rel=%q err=%v", rel, err)
	}
}

func TestImportFileRejectsNonRegular(t *testing.T) {
	dir := t.TempDir()
	doc := filepath.Join(dir, "note.md")
	if _, err := ImportFile(doc, dir); err == nil {
		t.Fatal("directory imported as image")
	}
}

func TestImportRefusesEscapingAssetsSymlink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	dir := t.TempDir()
	docDir := filepath.Join(dir, "doc")
	if err := os.MkdirAll(docDir, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(dir, "outside")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(docDir, "assets")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	doc := filepath.Join(docDir, "note.md")
	if _, err := ImportBytes(doc, "x.png", pngBytes(t, 2, 2)); err == nil {
		t.Fatal("import followed assets symlink outside document folder")
	}
	if items, _ := os.ReadDir(outside); len(items) != 0 {
		t.Fatalf("wrote outside document folder: %v", items)
	}
}

func TestMarkdownImageSanitizesMultilineAlt(t *testing.T) {
	got := MarkdownImage("a[b]\nnext\r\rline", "a.png")
	if got != "![a\\[b\\] next  line](a.png)" {
		t.Fatalf("got %q", got)
	}
}

func TestMarkdownImage(t *testing.T) {
	if got := MarkdownImage("alt", "assets/a.png"); got != "![alt](assets/a.png)" {
		t.Fatalf("got %q", got)
	}
	if got := MarkdownImage("a]b", "assets/my image (1).png"); !strings.HasPrefix(got, "![a\\]b](<assets/my image (1).png>)") {
		t.Fatalf("got %q", got)
	}
}
