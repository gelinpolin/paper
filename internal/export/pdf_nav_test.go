package export

import (
	"bytes"
	"regexp"
	"strings"
	"testing"
	"unicode/utf16"

	"github.com/gelinpolin/paper/internal/markdown"
)

func pdfUTF16Title(s string) []byte {
	u := utf16.Encode([]rune(s))
	out := []byte{0xFE, 0xFF}
	for _, v := range u {
		out = append(out, byte(v>>8), byte(v))
	}
	return out
}

var (
	pdfDestRe  = regexp.MustCompile("/Dest \\[(\\d+) 0 R /XYZ 0 ([\\d.]+) null\\]")
	pdfKidsRe  = regexp.MustCompile("/Kids \\[([^\\]]+)\\]")
	pdfObjIDRe = regexp.MustCompile("(\\d+) 0 R")
	pdfPageRe  = regexp.MustCompile("/Type /Page\\s")
)

func pdfObjectChunks(out []byte) []string {
	return strings.Split(string(out), "endobj")
}

// bookmarkDest returns the /Dest string fpdf wrote for the bookmark whose
// UTF-16 title matches label.
func bookmarkDest(t *testing.T, chunks []string, label string) string {
	t.Helper()
	want := "/Title (" + string(pdfUTF16Title(label)) + ")"
	for _, chunk := range chunks {
		if !strings.Contains(chunk, want) {
			continue
		}
		m := pdfDestRe.FindStringSubmatch(chunk)
		if len(m) == 3 {
			return m[1] + ":" + m[2]
		}
	}
	t.Fatalf("bookmark %q not found in PDF objects", label)
	return ""
}

func TestPDFBookmarksOutlineAndInternalLinks(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("# Top\n\n")
	sb.WriteString("[deep](#deep-target) [dup1](#dup) [dup2](#dup-1) [cjk](#%E6%8A%80%E6%9C%AF%E8%AF%B4%E6%98%8E) [missing](#missing) [quoted](#quoted) [list](#list-heading) [ext](https://example.com)\n\n")
	sb.WriteString("Inline <a href=\"#deep-target\">HTMLInline</a> link.\n\n")
	sb.WriteString("<div style=\"padding: 4px;\"><a href=\"#deep-target\">HTMLBlock</a></div>\n\n")
	sb.WriteString("## Dup\n\n")
	for i := 0; i < 45; i++ {
		sb.WriteString("paragraph line for pagination testing with enough text to fill the page slowly and consistently.\n\n")
	}
	sb.WriteString("## Dup\n\n> ## Quoted\n\n- ### List Heading\n\n## Deep Target\n\n")
	sb.WriteString("| A | B |\n| --- | --- |\n| [cell](#deep-target) | x |\n\n")
	sb.WriteString("## 技术说明\n\ntail\n")

	src := sb.String()
	out, err := PDF(src, PDFOptions{Title: "Navigation"})
	if err != nil {
		t.Fatalf("PDF: %v", err)
	}
	if !bytes.HasPrefix(out, []byte("%PDF-")) || !bytes.Contains(out, []byte("%%EOF")) {
		t.Fatal("navigation PDF is incomplete")
	}
	doc := markdown.Parse(src)
	outline := doc.Outline()
	chunks := pdfObjectChunks(out)

	// Core PDF outline: one bookmark per Markdown heading, including headings
	// inside a quote/list, with the catalog opening the outline panel.
	if !bytes.Contains(out, []byte("/Outlines")) || !bytes.Contains(out, []byte("/PageMode /UseOutlines")) {
		t.Fatal("PDF catalog has no outline panel")
	}
	bookmarkCount := 0
	for _, chunk := range chunks {
		if strings.Contains(chunk, "/Title (") && pdfDestRe.MatchString(chunk) {
			bookmarkCount++
		}
	}
	if bookmarkCount != len(outline) {
		t.Fatalf("bookmarks = %d, want %d (%+v)", bookmarkCount, len(outline), outline)
	}
	for _, e := range outline {
		label := e.Text
		if strings.TrimSpace(label) == "" {
			label = "(empty heading)"
		}
		wantTitle := []byte("/Title (" + string(pdfUTF16Title(label)) + ")")
		if !bytes.Contains(out, wantTitle) {
			t.Errorf("bookmark title %q missing from PDF", label)
		}
	}

	// Page object order comes from the /Pages /Kids tree; bookmark and link
	// destinations both use page object references.
	var pageObjs []string
	for _, chunk := range chunks {
		if !strings.Contains(chunk, "/Type /Pages") {
			continue
		}
		m := pdfKidsRe.FindStringSubmatch(chunk)
		if len(m) == 2 {
			for _, rm := range pdfObjIDRe.FindAllStringSubmatch(m[1], -1) {
				pageObjs = append(pageObjs, rm[1])
			}
		}
	}
	if len(pageObjs) < 2 {
		t.Fatalf("expected a multipage PDF, pages=%v", pageObjs)
	}
	pageIndex := func(obj string) int {
		for i, p := range pageObjs {
			if p == obj {
				return i + 1
			}
		}
		return 0
	}

	topDest := bookmarkDest(t, chunks, "Top")
	dup1Dest := bookmarkDest(t, chunks, "Dup")  // bookmark lookup returns first Dup
	dup2Dest := bookmarkDest(t, chunks, "技术说明") // valid but replaced below
	_ = dup2Dest
	// Read all bookmarks in order: the two Dup entries have different destinations.
	var dupDests []string
	for _, chunk := range chunks {
		if strings.Contains(chunk, "/Title ("+string(pdfUTF16Title("Dup"))+")") {
			if m := pdfDestRe.FindStringSubmatch(chunk); len(m) == 3 {
				dupDests = append(dupDests, m[1]+":"+m[2])
			}
		}
	}
	if len(dupDests) != 2 || dupDests[0] == dupDests[1] {
		t.Fatalf("duplicate heading destinations = %v, want two distinct targets", dupDests)
	}
	dup1Dest, dup2Dest = dupDests[0], dupDests[1]
	deepDest := bookmarkDest(t, chunks, "Deep Target")
	cjkDest := bookmarkDest(t, chunks, "技术说明")
	quotedDest := bookmarkDest(t, chunks, "Quoted")
	listDest := bookmarkDest(t, chunks, "List Heading")
	if topDest == deepDest || quotedDest == listDest {
		t.Fatalf("unexpected equal destinations top=%s deep=%s quoted=%s list=%s", topDest, deepDest, quotedDest, listDest)
	}
	deepPage, _ := func() (int, string) {
		parts := strings.Split(deepDest, ":")
		return pageIndex(parts[0]), parts[1]
	}()
	if deepPage < 2 {
		t.Fatalf("Deep Target is on page %d, want page >= 2 to exercise cross-page jumps (%v)", deepPage, pageObjs)
	}
	if pageIndex(strings.Split(quotedDest, ":")[0]) == 0 || pageIndex(strings.Split(listDest, ":")[0]) == 0 {
		t.Fatal("quote/list heading bookmark points outside the page tree")
	}

	// Collect internal /Dest annotations from page objects and external /URI
	// actions. Each expected internal link is one rectangle; missing anchors
	// create no annotation at all.
	allDests := map[string]int{}
	uriCount := 0
	for _, chunk := range chunks {
		if !pdfPageRe.MatchString(chunk) {
			continue
		}
		for _, m := range pdfDestRe.FindAllStringSubmatch(chunk, -1) {
			allDests[m[1]+":"+m[2]]++
		}
		uriCount += strings.Count(chunk, "/S /URI")
	}
	if allDests[deepDest] != 4 {
		t.Errorf("links to Deep Target = %d, want 4 (Markdown, inline HTML, HTML block, table cell)", allDests[deepDest])
	}
	if allDests[dup1Dest] != 1 || allDests[dup2Dest] != 1 || allDests[cjkDest] != 1 || allDests[quotedDest] != 1 || allDests[listDest] != 1 {
		t.Errorf("link destinations = %v, want dup1/dup2/cjk/quoted/list one each (dup1=%s dup2=%s cjk=%s quoted=%s list=%s)", allDests, dup1Dest, dup2Dest, cjkDest, quotedDest, listDest)
	}
	totalInternal := 0
	for _, n := range allDests {
		totalInternal += n
	}
	if totalInternal != 9 {
		t.Errorf("internal link annotations = %d, want 9 (missing anchor must add none): %v", totalInternal, allDests)
	}
	if uriCount != 1 {
		t.Errorf("external URI annotations = %d, want 1", uriCount)
	}
}

func TestPDFNavigationWithoutHeadingsOrAnchor(t *testing.T) {
	out, err := PDF("body [x](#missing) [ext](https://example.com)\n", PDFOptions{})
	if err != nil {
		t.Fatalf("PDF: %v", err)
	}
	if bytes.Contains(out, []byte("/Outlines")) || bytes.Contains(out, []byte("/PageMode /UseOutlines")) {
		t.Fatal("PDF without headings emitted an outline")
	}
	for _, chunk := range pdfObjectChunks(out) {
		if !pdfPageRe.MatchString(chunk) {
			continue
		}
		if pdfDestRe.MatchString(chunk) {
			t.Errorf("missing anchor emitted a destination annotation: %s", chunk)
		}
	}
	if !bytes.Contains(out, []byte("/S /URI")) {
		t.Fatal("external link was not emitted")
	}
}
