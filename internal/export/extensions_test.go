package export_test

import (
	"regexp"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/export"
)

func TestHTMLExtensionsFootnotes(t *testing.T) {
	const src = "正文[^注]与[^a]再次[^a]，缺失[^missing].\n\n[^注]: 中文脚注 **粗体**\n\n[^a]: First line\n    continuation with `code`\n\n    Second paragraph.\n\n[^unused]: never shown\n"
	out := body(t, src)
	wantAll(t, out,
		"<sup class=\"footnote-ref\"><a href=\"#fn-1\" id=\"fnref-1\" data-footnote-ref>1</a></sup>",
		"<sup class=\"footnote-ref\"><a href=\"#fn-2\" id=\"fnref-2\" data-footnote-ref>2</a></sup>",
		"<sup class=\"footnote-ref\"><a href=\"#fn-2\" id=\"fnref-2-2\" data-footnote-ref>2</a></sup>",
		"[^missing]",
		"<section class=\"footnotes\" data-footnotes>",
		"<li id=\"fn-1\">",
		"<li id=\"fn-2\">",
		"<strong>粗体</strong>",
		"First line",
		"continuation with <code>code</code>",
		"<p>Second paragraph.</p>",
		"<a href=\"#fnref-1\" class=\"footnote-backref\">↩</a>",
		"<a href=\"#fnref-2\" class=\"footnote-backref\">↩</a>",
		"<a href=\"#fnref-2-2\" class=\"footnote-backref\">↩2</a>",
	)
	if strings.Contains(out, "never shown") || strings.Contains(out, "unused") {
		t.Fatalf("unreferenced definition rendered:\n%s", out)
	}
	if strings.Count(out, "class=\"footnote-ref\"") != 3 {
		t.Fatalf("footnote ref count wrong:\n%s", out)
	}
	// Escaping inside footnote content and safe numeric ids.
	out = body(t, "x[^a]\n\n[^a]: a < b & \"q\" > 'z'\n")
	if strings.Contains(out, "<b ") || strings.Contains(out, "<script>") {
		t.Fatalf("footnote content not escaped:\n%s", out)
	}
	wantAll(t, out, "<p>a &lt; b &amp; \"q\" &gt; 'z'</p>")
	// Duplicate labels: first definition wins, one list entry.
	out = body(t, "a[^x] b[^X]\n\n[^x]: first\n\n[^X]: second\n")
	if strings.Count(out, "id=\"fn-1\"") != 1 || !strings.Contains(out, "first") || strings.Contains(out, "second") {
		t.Fatalf("duplicate definitions:\n%s", out)
	}
	// A document without references has no footnote section, and a literal
	// reference in code stays literal.
	out = body(t, "`[^a]`\n\n[^a]: note\n")
	if strings.Contains(out, "footnote-ref") || strings.Contains(out, "class=\"footnotes\"") {
		t.Fatalf("code reference or unused footnote rendered:\n%s", out)
	}
	if !strings.Contains(out, "[^a]") {
		t.Fatalf("code span lost source reference:\n%s", out)
	}
}

func TestHTMLExtensionsFootnoteContainersAndTable(t *testing.T) {
	const src = "> quote[^q]\n\n- item[^l]\n\n| h |\n| - |\n| cell[^c] |\n\n> [!NOTE]\n> alert[^a]\n\n[^q]: quote note\n[^l]: list note\n[^c]: cell note\n[^a]: alert note\n"
	out := body(t, src)
	for _, want := range []string{
		"quote<sup class=\"footnote-ref\"><a href=\"#fn-1\" id=\"fnref-1\" data-footnote-ref>1</a></sup>",
		"item<sup class=\"footnote-ref\"><a href=\"#fn-2\" id=\"fnref-2\" data-footnote-ref>2</a></sup>",
		"cell<sup class=\"footnote-ref\"><a href=\"#fn-3\" id=\"fnref-3\" data-footnote-ref>3</a></sup>",
		"alert<sup class=\"footnote-ref\"><a href=\"#fn-4\" id=\"fnref-4\" data-footnote-ref>4</a></sup>",
		"quote note", "list note", "cell note", "alert note",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Count(out, "<li id=\"fn-") != 4 {
		t.Fatalf("footnote list count:\n%s", out)
	}
}

func TestHTMLExtensionsAlerts(t *testing.T) {
	src := "> [!NOTE]\n> Note body with **bold** and [link](https://example.com).\n>\n> - item\n\n" +
		"> [!TIP]\n> Tip body.\n\n" +
		"> [!IMPORTANT]\n> Important body.\n\n" +
		"> [!WARNING]\n> Warning body.\n\n" +
		"> [!CAUTION]\n> Caution body.\n\n" +
		"> [!note]\n> lower case marker.\n\n" +
		"> [!UNKNOWN]\n> Stays quote.\n"
	out := body(t, src)
	for _, kind := range []string{"note", "tip", "important", "warning", "caution"} {
		title := strings.ToUpper(kind[:1]) + kind[1:]
		wantAll(t, out,
			"<div class=\"markdown-alert markdown-alert-"+kind+"\">",
			"<p class=\"markdown-alert-title\">"+title+"</p>",
		)
	}
	wantAll(t, out,
		"<strong>bold</strong>",
		"<a href=\"https://example.com\">link</a>",
		"<li>item</li>",
	)
	if !strings.Contains(out, "<blockquote>\n<p>[!UNKNOWN]\nStays quote.</p>\n</blockquote>") {
		t.Fatalf("unknown marker did not stay a blockquote:\n%s", out)
	}
	if strings.Count(out, "markdown-alert-title") != 6 {
		t.Fatalf("alert count wrong:\n%s", out)
	}
	// A blank line before the marker is still an alert; a marker inside a
	// nested quote or a code fence stays source/quote.
	out = body(t, ">\n> [!NOTE]\n> Body.\n\n> > [!TIP]\n> > Nested.\n\n```\n> [!WARNING]\n> Fenced.\n```\n")
	if !strings.Contains(out, "<div class=\"markdown-alert markdown-alert-note\">") ||
		strings.Contains(out, "markdown-alert-tip") || strings.Contains(out, "markdown-alert-warning") {
		t.Fatalf("alert boundary detection wrong:\n%s", out)
	}
	if !strings.Contains(out, "&gt; [!WARNING]") && !strings.Contains(out, "[!WARNING]") {
		t.Fatalf("fenced alert marker missing from code:\n%s", out)
	}
	// Alert CSS exists in the standalone document.
	full := render(t, src, export.Options{})
	wantAll(t, full, ".markdown-alert {", ".markdown-alert-note {", ".markdown-alert-title {")
}

func TestHTMLExtensionsFrontMatter(t *testing.T) {
	// Front matter is metadata, not body content; its title names the page.
	const yaml = "---\ntitle: \"Meta & <Title>\"\nauthor: Paper\n---\n\n# Heading\n\nBody.\n"
	out := render(t, yaml, export.Options{})
	if !strings.Contains(out, "<title>Meta &amp; &lt;Title&gt;</title>") {
		t.Fatalf("front matter title not used/escaped:\n%s", out)
	}
	b := body(t, yaml)
	if strings.Contains(b, "author: Paper") || strings.Contains(b, "title:") || strings.Contains(b, "<hr>") {
		t.Fatalf("front matter leaked into body:\n%s", b)
	}
	wantAll(t, b, "<h1 id=\"heading\">Heading</h1>", "<p>Body.</p>")
	// Explicit title overrides front matter.
	out = render(t, yaml, export.Options{Title: "Override"})
	if !strings.Contains(out, "<title>Override</title>") {
		t.Fatalf("explicit title lost:\n%s", out)
	}
	// TOML front matter title works; CRLF too.
	out = render(t, "+++\ntitle = 'Toml Title'\n+++\r\nBody\r\n", export.Options{})
	if !strings.Contains(out, "<title>Toml Title</title>") || strings.Contains(body(t, "+++\ntitle = 'Toml Title'\n+++\r\nBody\r\n"), "Toml Title") {
		t.Fatalf("TOML front matter:\n%s", out)
	}
	// A block scalar title is not parsed; the first heading is the fallback.
	out = render(t, "---\ntitle: |\n  Block\n---\n\n# Fallback\n", export.Options{})
	if !strings.Contains(out, "<title>Fallback</title>") {
		t.Fatalf("block scalar title fallback:\n%s", out)
	}
	// Unclosed leading --- is ordinary Markdown, not front matter.
	out = render(t, "---\nunclosed\n\n# H\n", export.Options{})
	if strings.Contains(out, "<title>unclosed</title>") {
		t.Fatal("malformed front matter parsed as metadata")
	}
	if !strings.Contains(body(t, "---\nunclosed\n\n# H\n"), "<h1 id=\"h\">H</h1>") {
		t.Fatalf("body after malformed front matter wrong:\n%s", out)
	}
	// Front matter ending at EOF without a newline is still metadata and
	// does not leak into the body.
	out = render(t, "---\ntitle: EOF\n---", export.Options{})
	if !strings.Contains(out, "<title>EOF</title>") || strings.Contains(body(t, "---\ntitle: EOF\n---"), "EOF") {
		t.Fatalf("EOF front matter:\n%s", out)
	}
}

var (
	htmlHeadingRe = regexp.MustCompile(`<h([1-6]) id="([^"]*)">`)
	htmlTOCLinkRe = regexp.MustCompile(`<li class="toc-item (toc-level-[1-6])"><a href="#([^"]*)">([^<]*)</a></li>`)
)

func TestHTMLExtensionsTOC(t *testing.T) {
	const src = "[TOC]\n\n# One\n\n## **Two** and `code`\n\n## Dup\n\n## Dup\n\n## \n\n### 中文标题\n"
	out := body(t, src)
	if !strings.Contains(out, "<nav class=\"table-of-contents\" aria-label=\"Table of contents\">") {
		t.Fatalf("missing TOC nav:\n%s", out)
	}
	// Extract heading ids and TOC hrefs; every TOC link must target a real
	// heading id and the order must match the document outline.
	headingRe := htmlHeadingRe.FindAllStringSubmatch(out, -1)
	linkRe := htmlTOCLinkRe.FindAllStringSubmatch(out, -1)
	if len(headingRe) != 6 || len(linkRe) != 6 {
		t.Fatalf("headings=%d toc links=%d:\n%s", len(headingRe), len(linkRe), out)
	}
	wantLabels := []string{"One", "Two and code", "Dup", "Dup", "(empty heading)", "中文标题"}
	wantLevels := []string{"toc-level-1", "toc-level-2", "toc-level-2", "toc-level-2", "toc-level-2", "toc-level-3"}
	for i := range linkRe {
		if linkRe[i][2] != headingRe[i][2] {
			t.Errorf("TOC link %d href %q != heading id %q", i, linkRe[i][2], headingRe[i][2])
		}
		if linkRe[i][3] != wantLabels[i] || linkRe[i][1] != wantLevels[i] {
			t.Errorf("TOC entry %d = %q/%q, want %q/%q", i, linkRe[i][3], linkRe[i][1], wantLabels[i], wantLevels[i])
		}
	}
	if headingRe[3][2] != "dup-1" || headingRe[4][2] != "section" {
		t.Fatalf("duplicate/empty heading ids = %+v", headingRe)
	}
	// TOC before headings and duplicate headings stay consistent; no TOC
	// source leaks into the body.
	if strings.Contains(out, "[TOC]") {
		t.Fatal("TOC source leaked into HTML")
	}
	// On repeat render the slugs are stable (no duplicate suffix drift).
	if out2 := body(t, src); out2 != out {
		t.Fatal("TOC render is not deterministic")
	}
	// No headings: explicit empty state.
	out = body(t, "[TOC]\n")
	if !strings.Contains(out, "<p class=\"toc-empty\">No headings</p>") {
		t.Fatalf("empty TOC = \n%s", out)
	}
	// TOC inside a fence or quote is not a TOC; a literal paragraph stays.
	for _, s := range []string{"```\n[TOC]\n```\n", "> [TOC]\n", "[TOC] extra\n"} {
		out := body(t, s)
		if strings.Contains(out, "table-of-contents") {
			t.Errorf("%q rendered TOC:\n%s", s, out)
		}
	}
	// Multiple TOCs all render; CSS includes TOC levels.
	out = body(t, "[TOC]\n\n# A\n\n[TOC]\n")
	if strings.Count(out, "<nav class=\"table-of-contents\"") != 2 {
		t.Fatalf("multiple TOCs:\n%s", out)
	}
	full := render(t, src, export.Options{})
	wantAll(t, full, ".table-of-contents {", ".toc-level-6 {", ".toc-empty {")
}
