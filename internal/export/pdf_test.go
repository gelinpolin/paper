package export

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-pdf/fpdf"
)

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.Set(x, y, color.RGBA{R: uint8(x * 255 / max(w, 1)), G: uint8(y * 255 / max(h, 1)), B: 180, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func testPDFEngine(t *testing.T) *pdfEngine {
	t.Helper()
	cov, err := newPDFFonts(pdfLatinFontData, pdfFontData)
	if err != nil {
		t.Fatal(err)
	}
	f := fpdf.New("P", "mm", "A4", "")
	f.AddUTF8FontFromBytes(pdfFontLatin, "", pdfLatinFontData)
	f.AddUTF8FontFromBytes(pdfFontCJK, "", pdfFontData)
	if err := f.Error(); err != nil {
		t.Fatal(err)
	}
	f.SetMargins(pdfMarginL, pdfMarginTop, pdfMarginR)
	f.SetAutoPageBreak(false, 0)
	f.AddPage()
	f.SetFont(pdfFontLatin, "", pdfBodyPt)
	return &pdfEngine{
		f:             f,
		cov:           cov,
		pageW:         pdfPageW,
		pageH:         pdfPageH,
		marginL:       pdfMarginL,
		marginR:       pdfMarginR,
		marginTop:     pdfMarginTop,
		marginBottom:  pdfMarginBottom,
		contentW:      pdfPageW - pdfMarginL - pdfMarginR,
		contentBottom: pdfPageH - pdfMarginBottom,
		y:             pdfMarginTop,
		diagramCache:  make(map[string]pdfDiagramResult),
	}
}

func TestPDFCoverageSanitizesUnsupportedRunes(t *testing.T) {
	cov, err := newPDFFonts(pdfLatinFontData, pdfFontData)
	if err != nil {
		t.Fatal(err)
	}
	got := cov.sanitize("中文 English Ⱥ\n😀\u200d\ufe0f")
	if strings.ContainsRune(got, '😀') || strings.ContainsRune(got, '\u200d') {
		t.Fatalf("sanitize left unsupported character: %q", got)
	}
	if !strings.Contains(got, "中文 English") || !strings.Contains(got, "\n") || !strings.Contains(got, "?") {
		t.Fatalf("sanitize = %q", got)
	}
}

func TestPDFWrapRunsRespectsWidth(t *testing.T) {
	p := testPDFEngine(t)
	runs := []pdfRun{
		{Text: "这是一段中文段落，", Style: 0},
		{Text: "with English words ", Style: styleBold},
		{Text: "and 中文混排。\n第二行", Style: 0},
	}
	for _, maxW := range []float64{30, 60, 100} {
		lines := p.wrapRuns(runs, maxW, pdfBodyPt)
		if len(lines) < 2 {
			t.Fatalf("maxW=%v produced %d lines", maxW, len(lines))
		}
		for i, line := range lines {
			if line.width > maxW+0.05 {
				t.Errorf("maxW=%v line %d width %.2f exceeds", maxW, i, line.width)
			}
		}
	}
	long := p.wrapRuns([]pdfRun{{Text: "supercalifragilisticexpialidocious", Style: 0}}, 20, pdfBodyPt)
	if len(long) < 2 {
		t.Fatalf("long word did not split: %d lines", len(long))
	}
	for _, line := range long {
		if line.width > 20.05 {
			t.Errorf("split line width %.2f > 20", line.width)
		}
	}
}

func TestPDFFitColumnsAndRowExpansion(t *testing.T) {
	widths := fitPDFColumnWidths([]float64{200, 200, 200}, 120, 9)
	total := 0.0
	for _, w := range widths {
		if w <= 0 {
			t.Fatalf("zero width: %v", widths)
		}
		total += w
	}
	if total > 120.01 {
		t.Fatalf("columns total %.2f > 120 (%v)", total, widths)
	}
	p := testPDFEngine(t)
	row := p.layoutTableRow([][]pdfRun{
		{{Text: "第一行<br>第二行<br>第三行", Style: 0}},
		{{Text: "第二列内容", Style: 0}},
	}, []float64{45, 45})
	if row.maxLines < 2 {
		t.Fatalf("multiline row maxLines = %d, want >1", row.maxLines)
	}
}

func TestPDFDocumentTablesAndMermaid(t *testing.T) {
	var table strings.Builder
	table.WriteString("| 名称 | 说明 | 值 |\n| :--- | :---: | ---: |\n")
	for i := 0; i < 70; i++ {
		table.WriteString("| 行 " + strings.Repeat("中", i%5+1) + " | 说明 **内容** <br>第二行 | " + strings.Repeat("x", i%9+1) + " |\n")
	}
	src := "# 标题 Ⱥ\n\n" +
		"段落包含 **粗体**、*斜体*、~~删除~~、\x60行内代码\x60 与 [链接](https://example.com)，还有中文长文本用于测试自动换行和分页。" +
		strings.Repeat("长内容 ", 90) + "\n\n" +
		"- 无序项一\n- [x] 任务项\n  1. 嵌套有序项\n\n" +
		"> 引用文字 **加粗**\n> 第二行\n\n" +
		"\x60\x60\x60go\nfunc main() { println(\"hi\") }\n" + strings.Repeat("longcode", 30) + "\n\x60\x60\x60\n\n" +
		"$$\nE = mc^2\n$$\n\n" +
		"<div>raw html</div>\n\n" +
		"\x60\x60\x60mermaid\ngraph TD\n  A[开始] --> B[结束]\n\x60\x60\x60\n\n" +
		table.String()

	var mermaidCalls []string
	img := testPNG(t, 240, 120)
	out, err := PDF(src, PDFOptions{
		Title: "测试 PDF",
		Mermaid: func(source string) (PDFImage, error) {
			mermaidCalls = append(mermaidCalls, source)
			return PDFImage{Data: img, Width: 240, Height: 120}, nil
		},
	})
	if err != nil {
		t.Fatalf("PDF: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatal("output is not a PDF")
	}
	if len(mermaidCalls) != 1 || !strings.Contains(mermaidCalls[0], "A[开始] --> B[结束]") {
		t.Fatalf("mermaid calls = %#v", mermaidCalls)
	}
	if !bytes.Contains(out, []byte("/Subtype /Type0")) || !bytes.Contains(out, []byte("/Subtype /Image")) {
		t.Fatal("PDF missing embedded font or Mermaid image")
	}
	pages := strings.Count(string(out), "/Type /Page")
	if pages < 2 {
		t.Fatalf("expected multipage PDF (long tables), page markers=%d", pages)
	}
	if outPath := os.Getenv("PAPER_PDF_OUT"); outPath != "" {
		if err := os.WriteFile(outPath, out, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPDFMermaidFallbackAndLocalImage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 64, 48), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "![本地图](pic.png)\n\n![缺失图](missing.png)\n\n\x60\x60\x60mermaid\ngraph LR\n A --> B\n\x60\x60\x60\n"
	out, err := PDF(src, PDFOptions{
		BaseDir: dir,
		Mermaid: func(string) (PDFImage, error) { return PDFImage{}, errors.New("render failed") },
	})
	if err != nil {
		t.Fatalf("PDF: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("/Subtype /Image")) {
		t.Fatal("local image was not embedded")
	}
	if pages := strings.Count(string(out), "/Type /Page"); pages < 1 {
		t.Fatal("no pages")
	}
}

func TestPDFEmptyAndUnsafeInput(t *testing.T) {
	for _, src := range []string{"", "   \n", "<script>alert(1)</script>", "\x00\xffbad"} {
		out, err := PDF(src, PDFOptions{})
		if err != nil {
			t.Fatalf("PDF(%q): %v", src, err)
		}
		if !bytes.HasPrefix(out, []byte("%PDF-")) {
			t.Fatalf("PDF(%q) did not start with PDF header", src)
		}
	}
}
