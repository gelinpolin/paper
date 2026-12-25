package export

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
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

// hugeWebP builds a header-only extended WebP (VP8X chunk) whose config
// reports the requested dimensions; DecodeConfig stops at the header, so the
// size cap must reject it before any full pixel decode or fpdf registration.
func hugeWebP(width, height int) []byte {
	payload := make([]byte, 10)
	wm := uint32(width - 1)
	hm := uint32(height - 1)
	payload[4], payload[5], payload[6] = byte(wm), byte(wm>>8), byte(wm>>16)
	payload[7], payload[8], payload[9] = byte(hm), byte(hm>>8), byte(hm>>16)
	var b bytes.Buffer
	b.WriteString("RIFF")
	_ = binary.Write(&b, binary.LittleEndian, uint32(4+8+10))
	b.WriteString("WEBP")
	b.WriteString("VP8X")
	_ = binary.Write(&b, binary.LittleEndian, uint32(10))
	b.Write(payload)
	return b.Bytes()
}

func TestPDFWebPRejectsOversizedDimensionsAndFallsBack(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name string
		w, h int
	}{
		{"side", 20000, 10},
		{"pixels", 10000, 10000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := hugeWebP(tc.w, tc.h)
			cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
			if err != nil || cfg.Width != tc.w || cfg.Height != tc.h {
				t.Fatalf("fixture config = %dx%d err=%v, want %dx%d", cfg.Width, cfg.Height, err, tc.w, tc.h)
			}
			p := testPDFEngine(t)
			t.Cleanup(p.closeMath)
			if _, err := p.registerImageData(data); err == nil || !strings.Contains(err.Error(), "dimensions exceed limits") {
				t.Fatalf("registerImageData err = %v, want dimension limit error", err)
			}
			name := tc.name + ".webp"
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				t.Fatal(err)
			}
			out, err := PDF("![大图]("+name+")\n", PDFOptions{BaseDir: dir})
			if err != nil {
				t.Fatalf("PDF: %v", err)
			}
			if !bytes.HasPrefix(out, []byte("%PDF-")) {
				t.Fatal("output is not a PDF")
			}
			if strings.Contains(string(out), "/Subtype /Image") {
				t.Fatal("oversized WebP was embedded instead of falling back to alt")
			}
		})
	}
}
