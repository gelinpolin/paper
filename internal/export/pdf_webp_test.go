package export

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testWebP(t *testing.T) []byte {
	t.Helper()
	data, err := base64.StdEncoding.DecodeString("UklGRiQAAABXRUJQVlA4IBgAAAAwAQCdASoBAAEAAwA0JaQAA3AA/vuUAAA=")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// Local .webp and data:image/webp images decode to raster pixels and embed
// through the existing PNG pipeline; unsupported SVG falls back to alt.
func TestPDFWebPLocalAndDataURL(t *testing.T) {
	dir := t.TempDir()
	webp := testWebP(t)
	if err := os.WriteFile(filepath.Join(dir, "pic.webp"), webp, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "icon.svg"), []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="10"><rect width="10" height="10" fill="#f00"/></svg>`), 0o644); err != nil {
		t.Fatal(err)
	}
	url := "data:image/webp;base64," + base64.StdEncoding.EncodeToString(webp)
	data, isData, err := decodeDataImageURL(url)
	if !isData || err != nil || !bytes.Equal(data, webp) {
		t.Fatalf("webp data URL decoded len=%d isData=%v err=%v", len(data), isData, err)
	}
	for name, src := range map[string]string{
		"local":        "![本地](pic.webp)\n",
		"data URL":     "![内嵌](" + url + ")\n",
		"svg fallback": "![本地](pic.webp)\n\n![矢量](icon.svg)\n",
	} {
		out, err := PDF(src, PDFOptions{BaseDir: dir})
		if err != nil {
			t.Fatalf("%s PDF: %v", name, err)
		}
		if !bytes.HasPrefix(out, []byte("%PDF-")) {
			t.Fatalf("%s output is not a PDF", name)
		}
		if got := strings.Count(string(out), "/Subtype /Image"); got < 1 {
			t.Fatalf("%s embedded image objects = %d, want at least 1", name, got)
		}
	}
	// An invalid WebP is not fatal: it falls back to alt text.
	if err := os.WriteFile(filepath.Join(dir, "bad.webp"), []byte("RIFFxxxxWEBP"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := PDF("![bad](bad.webp)\n", PDFOptions{BaseDir: dir}); err != nil || !bytes.HasPrefix(out, []byte("%PDF-")) {
		t.Fatalf("invalid WebP PDF err=%v", err)
	}
}
