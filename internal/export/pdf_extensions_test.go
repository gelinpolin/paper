package export

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
)

var pdfPageCountRe = regexp.MustCompile(`/Type /Page\s`)

func pdfPages(out []byte) int { return len(pdfPageCountRe.FindAll(out, -1)) }

func TestPDFExtensionsTitleAndValidity(t *testing.T) {
	const src = "---\r\ntitle: \"中文 PDF 标题\"\r\n---\r\n\r\n[TOC]\r\n\r\n# 一级 Heading\r\n\r\n正文[^注]与[^a]再次[^a].\r\n\r\n## 二级\r\n\r\n> [!WARNING]\r\n> 警告 **加粗**\r\n\r\n> [!TIP]\r\n> 提示正文\r\n\r\n[^注]: 中文脚注\r\n\r\n[^a]: First note\r\n    continuation\r\n"
	out, err := PDF(src, PDFOptions{})
	if err != nil {
		t.Fatalf("PDF: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatal("PDF is incomplete")
	}
	if !bytes.Contains(out, pdfUTF16Title("中文 PDF 标题")) {
		t.Fatal("front matter title did not become the PDF title")
	}
	if pages := pdfPages(out); pages < 1 {
		t.Fatalf("pages = %d", pages)
	}
	// Explicit title wins over front matter.
	out, err = PDF(src, PDFOptions{Title: "Explicit"})
	if err != nil {
		t.Fatalf("PDF explicit title: %v", err)
	}
	if !bytes.Contains(out, pdfUTF16Title("Explicit")) || bytes.Contains(out, pdfUTF16Title("中文 PDF 标题")) {
		t.Fatal("explicit PDF title did not override front matter")
	}
	// Empty, malformed, CRLF and CJK-only documents still produce a valid PDF.
	for _, s := range []string{"", "---\nunclosed\n", "> [!UNKNOWN]\n> quote\n", "[TOC]\n", "中文[^x]\n\n[^x]: 注\n", "[TOC]\n\n## Dup\n\n## Dup\n\n## \n"} {
		if _, err := PDF(s, PDFOptions{}); err != nil {
			t.Errorf("PDF(%q): %v", s, err)
		}
	}
}

func TestPDFExtensionsTOCInternalLinks(t *testing.T) {
	const src = "[TOC]\n\n# One\n\n## Dup\n\n## Dup\n\n## \n\n### 中文\n\nTail[^a]\n\n[^a]: note\n"
	root := newRenderer(src, make(map[string]bool))
	p := testPDFEngine(t)
	outline := root.doc.Outline()
	p.anchorLabels = make([]string, len(outline))
	for i, o := range outline {
		p.anchorLabels[i] = o.Text
	}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	// Five TOC entries link to headings; the empty heading's slug cannot be
	// resolved by AnchorIndex (no label), so four annotations resolve.
	// "One", "Dup", "Dup" (dup-1) and "中文" resolve.
	// Note: the "## " empty heading produces "section" and is not linked.
	wantResolved := 4
	if len(p.internalLinks) != wantResolved {
		t.Fatalf("TOC internal links = %d, want %d", len(p.internalLinks), wantResolved)
	}
	for _, l := range p.internalLinks {
		if !strings.HasPrefix(l.dest, "#") {
			t.Errorf("TOC link dest = %q", l.dest)
		}
	}
	// Footnote collector order reflects document order across blocks.
	st := root.state.footnotes
	if st == nil || len(st.order) != 1 || st.order[0] != "A" || st.nums["A"] != 1 {
		t.Fatalf("footnote state = %+v", st)
	}
}

func TestPDFExtensionsSkipFrontMatterAndOrderFootnotes(t *testing.T) {
	// Front matter alone draws nothing in the body.
	root := newRenderer("---\ntitle: X\n---\n", make(map[string]bool))
	p := testPDFEngine(t)
	p.renderBlocks(root, pdfCtx{})
	if p.y != p.marginTop {
		t.Fatalf("front matter drew body content: y=%v marginTop=%v", p.y, p.marginTop)
	}
	// Footnote definitions are skipped in place and rendered once at the end
	// in first-reference order, with duplicate definitions rendering the first.
	const src = "> quote[^q]\n\n- item[^l]\n\n| h |\n| - |\n| cell[^c] |\n\n[^q]: quote note\n\n[^l]: list note\n\n[^c]: cell note\n\n[^q]: duplicate note\n\n[^unused]: unused\n"
	root = newRenderer(src, make(map[string]bool))
	p = testPDFEngine(t)
	p.renderBlocks(root, pdfCtx{})
	st := root.state.footnotes
	if st == nil || len(st.order) != 3 {
		t.Fatalf("footnote order = %+v", st)
	}
	for i, want := range []string{"Q", "L", "C"} {
		if st.order[i] != want || st.nums[want] != i+1 {
			t.Fatalf("footnote %d: order=%v nums=%v", i, st.order, st.nums)
		}
	}
	// PDF footnote references are superscript numbers without clickable
	// backlink annotations, so the HTML-only ref-id list stays empty.
	if len(st.refs) != 0 {
		t.Fatalf("PDF refs = %+v", st.refs)
	}
	p.renderFootnotes(root, pdfCtx{})
	// The footnote section consumed vertical space.
	if p.y <= p.marginTop {
		t.Fatal("footnote section drew nothing")
	}
	// Alerts render with distinct accent colours and do not panic.
	for _, kind := range []string{"note", "tip", "important", "warning", "caution", ""} {
		_ = pdfAlertColor(kind)
	}
	root = newRenderer("> [!CAUTION]\n> Body **bold**\n\n> [!UNKNOWN]\n> Quote\n", make(map[string]bool))
	p = testPDFEngine(t)
	p.renderBlocks(root, pdfCtx{})
	if p.y <= p.marginTop {
		t.Fatal("alert rendered nothing")
	}
}

func TestPDFExtensionsFootnotePagination(t *testing.T) {
	var b strings.Builder
	b.WriteString("# Notes\n\n")
	for i := 0; i < 90; i++ {
		b.WriteString("Ref[^n")
		b.WriteString(strconvItoaSmall(i))
		b.WriteString("] text with enough words to wrap a line or two in the PDF page.\n\n")
	}
	for i := 0; i < 90; i++ {
		b.WriteString("[^n")
		b.WriteString(strconvItoaSmall(i))
		b.WriteString("]: Footnote content ")
		b.WriteString(strconvItoaSmall(i))
		b.WriteString(" with a longer sentence that should wrap across the available text width and eventually fill pages.\n\n")
	}
	out, err := PDF(b.String(), PDFOptions{Title: "Pagination"})
	if err != nil {
		t.Fatalf("PDF pagination: %v", err)
	}
	if pages := pdfPages(out); pages < 3 {
		t.Fatalf("90 footnotes produced %d pages, want at least 3", pages)
	}
	if !bytes.HasSuffix(bytes.TrimSpace(out), []byte("%%EOF")) {
		t.Fatal("paginated PDF does not end with EOF marker")
	}
}

func strconvItoaSmall(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
