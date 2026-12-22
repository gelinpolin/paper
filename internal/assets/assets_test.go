package assets

import (
	"bytes"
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
	for _, bad := range [][]byte{nil, []byte("not an image"), []byte{0x89, 0x50, 0x4e, 0x47}} {
		if _, err := Validate(bad); err == nil {
			t.Errorf("Validate(%q) succeeded", bad)
		}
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
