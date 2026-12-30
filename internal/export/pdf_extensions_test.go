package export

import (
	"bytes"
	"regexp"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func footnoteLabel(s string) string { return markdown.NormalizeLabel(s) }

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
	if st == nil || len(st.order) != 1 || st.order[0] != footnoteLabel("A") || st.nums[footnoteLabel("A")] != 1 {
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
		key := footnoteLabel(want)
		if st.order[i] != key || st.nums[key] != i+1 {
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

func TestPDFExtensionsFootnoteTabsAndEmpty(t *testing.T) {
	const src = "x[^a]\n\n[^a]: line\n\tcont tab\n  \tcont2\n"
	root := newRenderer(src, make(map[string]bool))
	def, ok := root.doc.FootnoteDef("a")
	if !ok || root.doc.FootnoteContent(def) != "line\ncont tab\ncont2" {
		t.Fatalf("tab continuation content = %q", root.doc.FootnoteContent(def))
	}
	p := testPDFEngine(t)
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	if root.state.footnotes == nil || len(root.state.footnotes.order) != 1 {
		t.Fatalf("footnote state = %+v", root.state.footnotes)
	}
	if _, err := PDF(src, PDFOptions{}); err != nil {
		t.Fatalf("PDF tab continuation: %v", err)
	}
	for _, s := range []string{
		"> x[^a]\n\n[^a]:\n",
		"- x[^a]\n\n[^a]:\n",
		"| h |\n| - |\n| x[^a] |\n\n[^a]:\n",
	} {
		root := newRenderer(s, make(map[string]bool))
		p := testPDFEngine(t)
		p.renderBlocks(root, pdfCtx{})
		p.renderFootnotes(root, pdfCtx{})
		if root.state.footnotes == nil || len(root.state.footnotes.order) != 1 {
			t.Errorf("%q: footnote state = %+v", s, root.state.footnotes)
		}
		if _, err := PDF(s, PDFOptions{}); err != nil {
			t.Errorf("%q: PDF: %v", s, err)
		}
	}
}

func TestPDFExtensionsAlertParserClassification(t *testing.T) {
	for _, s := range []string{
		"> [!NOTE]",
		"> [!NOTE]\n",
		"> [!NOTE]\n>\n",
		">     [!NOTE]\n> body\n",
	} {
		root := newRenderer(s, make(map[string]bool))
		if len(root.alertByLine) != 0 {
			t.Errorf("%q classified as alert: %+v", s, root.alertByLine)
		}
		p := testPDFEngine(t)
		p.renderBlocks(root, pdfCtx{})
		if _, err := PDF(s, PDFOptions{}); err != nil {
			t.Errorf("%q: PDF: %v", s, err)
		}
	}
	root := newRenderer("> [!NOTE]\n> body\n", make(map[string]bool))
	if len(root.alertByLine) != 1 || root.alertByLine[0].Alert != "note" {
		t.Fatalf("valid alert classification = %+v", root.alertByLine)
	}
}

func TestPDFExtensionsNestedFootnotes(t *testing.T) {
	const src = "x[^a]\n\n[^a]: see[^b]\n\n[^b]: B\n"
	root := newRenderer(src, make(map[string]bool))
	p := testPDFEngine(t)
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	st := root.state.footnotes
	if st == nil || len(st.order) != 2 || st.order[0] != footnoteLabel("A") || st.order[1] != footnoteLabel("B") {
		t.Fatalf("nested footnote order = %+v", st)
	}
	if p.y <= p.marginTop {
		t.Fatal("nested footnote section drew nothing")
	}
	if _, err := PDF(src, PDFOptions{}); err != nil {
		t.Fatalf("PDF nested footnotes: %v", err)
	}
	for _, s := range []string{
		"x[^a]\n\n[^a]: self[^a]\n",
		"x[^a]\n\n[^a]: to b[^b]\n\n[^b]: back a[^a]\n",
	} {
		root := newRenderer(s, make(map[string]bool))
		p := testPDFEngine(t)
		p.renderBlocks(root, pdfCtx{})
		p.renderFootnotes(root, pdfCtx{})
		if _, err := PDF(s, PDFOptions{}); err != nil {
			t.Errorf("%q: PDF: %v", s, err)
		}
	}
}

func TestPDFExtensionsHeadingFootnoteRefsAndTOCSlugs(t *testing.T) {
	const src = "[TOC]\n\n# Title[^a]\n\n[^a]: note\n"
	root := newRenderer(src, make(map[string]bool))
	outline := root.doc.Outline()
	if len(outline) != 1 || outline[0].Text != "Title1" {
		t.Fatalf("outline = %+v, want Title1", outline)
	}
	p := testPDFEngine(t)
	p.anchorLabels = []string{outline[0].Text}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	if len(p.internalLinks) != 1 || p.internalLinks[0].dest != "#title1" {
		t.Fatalf("TOC internal links = %+v, want #title1", p.internalLinks)
	}
	out, err := PDF(src, PDFOptions{})
	if err != nil {
		t.Fatalf("PDF heading footnote ref: %v", err)
	}
	if !bytes.Contains(out, pdfUTF16Title("Title1")) {
		t.Fatal("heading footnote ref title fallback missing")
	}
	// Duplicate top-level headings plus a heading inside a footnote
	// definition: TOC and top-level ids agree; the footnote heading renders
	// last and takes the next slug.
	const dup = "[TOC]\n\n[^a]:\n    # Dup\n\nx[^a]\n\n# Dup\n\n# Dup\n"
	root = newRenderer(dup, make(map[string]bool))
	outline = root.doc.Outline()
	if len(outline) != 2 {
		t.Fatalf("outline with footnote heading = %+v, want two top-level headings", outline)
	}
	p = testPDFEngine(t)
	p.anchorLabels = make([]string, len(outline))
	for i, o := range outline {
		p.anchorLabels[i] = o.Text
	}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	if len(p.internalLinks) != 2 || p.internalLinks[0].dest != "#dup" || p.internalLinks[1].dest != "#dup-1" {
		t.Fatalf("duplicate TOC links = %+v", p.internalLinks)
	}
	// Headings inside footnote definitions are excluded from Doc.Outline and
	// from PDF bookmarks/heading targets; only the two top-level headings
	// remain.
	if len(p.headingTargets) != 2 {
		t.Fatalf("heading targets = %+v, want 2 top-level headings", p.headingTargets)
	}
}

func TestPDFExtensionsFootnoteNumberingMatchesExport(t *testing.T) {
	// Repro 1: only c is referenced from the body; TOC/title/heading use 1.
	const repro1 = "[^a]: see[^b]\n\n[TOC]\n\n# H[^c]\n\n[^b]: B\n[^c]: C\n"
	root := newRenderer(repro1, make(map[string]bool))
	outline := root.doc.Outline()
	if len(outline) != 1 || outline[0].Text != "H1" {
		t.Fatalf("repro1 outline = %+v, want H1", outline)
	}
	p := testPDFEngine(t)
	p.anchorLabels = []string{"H1"}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	if len(p.internalLinks) != 1 || p.internalLinks[0].dest != "#h1" {
		t.Fatalf("repro1 TOC links = %+v, want #h1", p.internalLinks)
	}
	if len(p.headingTargets) != 1 || p.headingTargets[0].label != "H1" {
		t.Fatalf("repro1 heading targets = %+v, want H1", p.headingTargets)
	}
	st := root.state.footnotes
	if st == nil || len(st.order) != 1 || st.order[0] != footnoteLabel("C") || st.nums[footnoteLabel("C")] != 1 {
		t.Fatalf("repro1 footnote state = %+v", st)
	}
	out, err := PDF(repro1, PDFOptions{})
	if err != nil {
		t.Fatalf("repro1 PDF: %v", err)
	}
	if !bytes.Contains(out, pdfUTF16Title("H1")) {
		t.Fatal("repro1 PDF title not H1")
	}

	// Repro 2: body refs c=1, a=2; a's content reference b=3; list order
	// c, a, b; heading/title use 1.
	const repro2 = "[^a]: see[^b]\n\n# H[^c]\n\nx[^a]\n\n[^b]: B\n[^c]: C\n"
	root = newRenderer(repro2, make(map[string]bool))
	outline = root.doc.Outline()
	if len(outline) != 1 || outline[0].Text != "H1" {
		t.Fatalf("repro2 outline = %+v, want H1", outline)
	}
	p = testPDFEngine(t)
	p.anchorLabels = []string{"H1"}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	st = root.state.footnotes
	if st == nil || len(st.order) != 3 || st.order[0] != footnoteLabel("C") || st.order[1] != footnoteLabel("A") || st.order[2] != footnoteLabel("B") {
		t.Fatalf("repro2 footnote order = %+v, want [C A B]", st)
	}
	if st.nums[footnoteLabel("C")] != 1 || st.nums[footnoteLabel("A")] != 2 || st.nums[footnoteLabel("B")] != 3 {
		t.Fatalf("repro2 footnote nums = %+v, want C=1 A=2 B=3", st.nums)
	}
	if len(p.headingTargets) != 1 || p.headingTargets[0].label != "H1" {
		t.Fatalf("repro2 heading targets = %+v, want H1", p.headingTargets)
	}
	out, err = PDF(repro2, PDFOptions{})
	if err != nil {
		t.Fatalf("repro2 PDF: %v", err)
	}
	if !bytes.Contains(out, pdfUTF16Title("H1")) {
		t.Fatal("repro2 PDF title not H1")
	}
	// TOC variant of repro 2.
	const repro2TOC = "[^a]: see[^b]\n\n[TOC]\n\n# H[^c]\n\nx[^a]\n\n[^b]: B\n[^c]: C\n"
	root = newRenderer(repro2TOC, make(map[string]bool))
	p = testPDFEngine(t)
	p.anchorLabels = []string{"H1"}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	if len(p.internalLinks) != 1 || p.internalLinks[0].dest != "#h1" {
		t.Fatalf("repro2 TOC links = %+v, want #h1", p.internalLinks)
	}
	// A heading inside footnote content uses document-wide numbering.
	const nestedHeading = "# H[^c]\n\nx[^a]\n\n[^a]: y[^a] z[^c]\n    # Sub[^c]\n\n[^c]: C\n"
	root = newRenderer(nestedHeading, make(map[string]bool))
	p = testPDFEngine(t)
	p.anchorLabels = []string{"H1"}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	var labels []string
	for _, ht := range p.headingTargets {
		labels = append(labels, ht.label)
	}
	// The heading inside footnote content is excluded from Doc.Outline and
	// PDF bookmarks/targets; only the body heading remains.
	if len(labels) != 1 || labels[0] != "H1" {
		t.Fatalf("nested heading targets = %v, want [H1]", labels)
	}
}

func TestPDFExtensionsNestedContainerFootnoteNumbering(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"quote list", "[TOC]\n\n# Top[^b]\n\nx[^a]\n\n> - # Sub[^a]\n\n[^a]: A\n[^b]: B\n"},
		{"list quote", "[TOC]\n\n# Top[^b]\n\nx[^a]\n\n- > # Sub[^a]\n\n[^a]: A\n[^b]: B\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := newRenderer(tc.src, make(map[string]bool))
			outline := root.doc.Outline()
			if len(outline) != 2 || outline[0].Text != "Top1" || outline[1].Text != "Sub2" {
				t.Fatalf("outline = %+v, want Top1, Sub2", outline)
			}
			p := testPDFEngine(t)
			p.anchorLabels = []string{outline[0].Text, outline[1].Text}
			p.renderBlocks(root, pdfCtx{})
			p.renderFootnotes(root, pdfCtx{})
			if len(p.internalLinks) != 2 || p.internalLinks[0].dest != "#top1" || p.internalLinks[1].dest != "#sub2" {
				t.Fatalf("TOC internal links = %+v, want #top1 and #sub2", p.internalLinks)
			}
			if len(p.headingTargets) != 2 || p.headingTargets[0].label != "Top1" || p.headingTargets[1].label != "Sub2" {
				t.Fatalf("heading targets = %+v, want Top1, Sub2", p.headingTargets)
			}
			p.finishInternalLinks()
			out, err := PDF(tc.src, PDFOptions{})
			if err != nil {
				t.Fatalf("PDF: %v", err)
			}
			if !bytes.Contains(out, pdfUTF16Title("Top1")) || !bytes.Contains(out, pdfUTF16Title("Sub2")) {
				t.Fatal("PDF bookmarks missing Top1/Sub2")
			}
		})
	}
	// Footnote content nested list/quote headings are excluded from TOC and
	// PDF bookmarks/targets, while the body heading remains.
	for _, src := range []string{
		"[TOC]\n\n# Top[^b]\n\nx[^a]\n\n[^a]: - # Sub[^a]\n\n[^b]: B\n",
		"[TOC]\n\n# Top[^b]\n\nx[^a]\n\n[^a]: > # Sub[^a]\n\n[^b]: B\n",
	} {
		root := newRenderer(src, make(map[string]bool))
		outline := root.doc.Outline()
		if len(outline) != 1 || outline[0].Text != "Top1" {
			t.Fatalf("footnote-content outline = %+v, want only Top1", outline)
		}
		p := testPDFEngine(t)
		p.anchorLabels = []string{"Top1"}
		p.renderBlocks(root, pdfCtx{})
		p.renderFootnotes(root, pdfCtx{})
		if len(p.internalLinks) != 1 || p.internalLinks[0].dest != "#top1" {
			t.Fatalf("footnote-content TOC links = %+v, want only #top1", p.internalLinks)
		}
		if len(p.headingTargets) != 1 || p.headingTargets[0].label != "Top1" {
			t.Fatalf("footnote-content heading targets = %+v, want only Top1", p.headingTargets)
		}
		out, err := PDF(src, PDFOptions{})
		if err != nil {
			t.Fatalf("PDF: %v", err)
		}
		if bytes.Contains(out, pdfUTF16Title("Sub2")) {
			t.Fatal("footnote-content heading became a PDF bookmark")
		}
		if !bytes.Contains(out, pdfUTF16Title("Top1")) {
			t.Fatal("body heading bookmark missing")
		}
	}
}

func TestPDFExtensionsFootnoteDefinitionHeadingsNotBookmarked(t *testing.T) {
	const src = "# Top\n\nx[^a]\n\n[^a]:\n    # Zzzinside\n"
	root := newRenderer(src, make(map[string]bool))
	outline := root.doc.Outline()
	if len(outline) != 1 || outline[0].Text != "Top" {
		t.Fatalf("outline = %+v, want only Top", outline)
	}
	p := testPDFEngine(t)
	p.anchorLabels = []string{"Top"}
	p.renderBlocks(root, pdfCtx{})
	p.renderFootnotes(root, pdfCtx{})
	if len(p.headingTargets) != 1 || p.headingTargets[0].label != "Top" {
		t.Fatalf("heading targets = %+v, want only Top", p.headingTargets)
	}
	out, err := PDF(src, PDFOptions{})
	if err != nil {
		t.Fatalf("PDF: %v", err)
	}
	if bytes.Contains(out, pdfUTF16Title("Zzzinside")) {
		t.Fatal("footnote-definition heading became a PDF bookmark")
	}
	if !bytes.Contains(out, pdfUTF16Title("Top")) {
		t.Fatal("body heading bookmark missing")
	}
}

func TestPDFExtensionsFrontMatterTitleComments(t *testing.T) {
	cases := []struct{ src, want string }{
		{"---\ntitle: \"Foo\" # comment\n---\n\n# H\n", "Foo"},
		{"+++\ntitle = \"Foo\" # comment\n+++\n\n# H\n", "Foo"},
		{"+++\ntitle = \"\"\"Multi\"\"\"\n+++\n\n# H\n", "H"},
		{"---\ntitle: \"Foo\"#comment\n---\n\n# H\n", "H"},
	}
	for _, tc := range cases {
		out, err := PDF(tc.src, PDFOptions{})
		if err != nil {
			t.Fatalf("%q: PDF: %v", tc.src, err)
		}
		if !bytes.Contains(out, pdfUTF16Title(tc.want)) {
			t.Errorf("%q: PDF title not %q", tc.src, tc.want)
		}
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
