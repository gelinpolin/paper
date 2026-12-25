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

func TestHTMLExtensionsFootnoteTabsAndEmpty(t *testing.T) {
	const src = "x[^a]\n\n[^a]: line\n\tcont tab\n  \tcont2\n"
	out := body(t, src)
	wantAll(t, out, "line\ncont tab\ncont2", "<li id=\"fn-1\">")
	// Empty definitions resolve in containers and still render a footnote
	// list entry with a backlink.
	for _, s := range []string{
		"> x[^a]\n\n[^a]:\n",
		"- x[^a]\n\n[^a]:\n",
		"| h |\n| - |\n| x[^a] |\n\n[^a]:\n",
	} {
		out := body(t, s)
		wantAll(t, out, "href=\"#fn-1\"", "<li id=\"fn-1\">", "footnote-backref")
		if strings.Contains(out, "fn-2") {
			t.Errorf("%q rendered an extra footnote:\n%s", s, out)
		}
	}
}

func TestHTMLExtensionsAlertParserClassification(t *testing.T) {
	for _, s := range []string{
		"> [!NOTE]",
		"> [!NOTE]\n",
		"> [!NOTE]\n>\n",
		">     [!NOTE]\n> body\n",
	} {
		out := body(t, s)
		if strings.Contains(out, "markdown-alert") {
			t.Errorf("%q was promoted to an alert:\n%s", s, out)
		}
		if !strings.Contains(out, "[!NOTE]") {
			t.Errorf("%q lost its literal marker:\n%s", s, out)
		}
	}
	out := body(t, ">     [!NOTE]\n> body\n")
	wantAll(t, out, "body")
	out = body(t, "> [!NOTE]\n> body\n")
	wantAll(t, out, "markdown-alert-note", "markdown-alert-title")
}

func TestHTMLExtensionsNestedFootnotes(t *testing.T) {
	const src = "x[^a]\n\n[^a]: see[^b]\n\n[^b]: B\n"
	out := body(t, src)
	wantAll(t, out,
		"href=\"#fn-1\" id=\"fnref-1\" data-footnote-ref>1</a>",
		"href=\"#fn-2\" id=\"fnref-2\" data-footnote-ref>2</a>",
		"<li id=\"fn-1\">", "<li id=\"fn-2\">", "<p>B</p>",
		"href=\"#fnref-2\" class=\"footnote-backref\">↩</a>",
	)
	for _, m := range regexp.MustCompile(`href="#fn-(\d+)"`).FindAllStringSubmatch(out, -1) {
		if !strings.Contains(out, "<li id=\"fn-"+m[1]+"\">") {
			t.Errorf("dangling footnote link %s in:\n%s", m[0], out)
		}
	}
	// Self and mutual cycles terminate and render every note once.
	out = body(t, "x[^a]\n\n[^a]: self[^a]\n")
	wantAll(t, out, "<li id=\"fn-1\">", "href=\"#fn-1\"")
	if strings.Count(out, "<li id=\"fn-") != 1 {
		t.Fatalf("self-reference duplicated footnotes:\n%s", out)
	}
	out = body(t, "x[^a]\n\n[^a]: to b[^b]\n\n[^b]: back a[^a]\n")
	wantAll(t, out, "<li id=\"fn-1\">", "<li id=\"fn-2\">", "back a")
	if strings.Count(out, "<li id=\"fn-") != 2 {
		t.Fatalf("mutual reference duplicated footnotes:\n%s", out)
	}
}

func TestHTMLExtensionsHeadingFootnoteRefsAndTOCSlugs(t *testing.T) {
	const src = "[TOC]\n\n# Title[^a]\n\n[^a]: note\n"
	out := body(t, src)
	wantAll(t, out,
		"<h1 id=\"title1\">Title<sup class=\"footnote-ref\">",
		"<li class=\"toc-item toc-level-1\"><a href=\"#title1\">Title1</a></li>",
	)
	full := render(t, src, export.Options{})
	if !strings.Contains(full, "<title>Title1</title>") {
		t.Fatalf("heading footnote ref title = \n%s", full)
	}
	// A heading inside a footnote definition is rendered in the footnote
	// section after top-level headings; it is not a TOC entry and does not
	// steal a slug from the top-level duplicate headings.
	const dup = "[TOC]\n\n[^a]:\n    # Dup\n\nx[^a]\n\n# Dup\n\n# Dup\n"
	out = body(t, dup)
	links := htmlTOCLinkRe.FindAllStringSubmatch(out, -1)
	if len(links) != 2 || links[0][2] != "dup" || links[1][2] != "dup-1" {
		t.Fatalf("TOC links with footnote heading = %+v:\n%s", links, out)
	}
	headings := htmlHeadingRe.FindAllStringSubmatch(out, -1)
	if len(headings) != 3 || headings[0][2] != "dup" || headings[1][2] != "dup-1" || headings[2][2] != "dup-2" {
		t.Fatalf("heading ids with footnote heading = %+v:\n%s", headings, out)
	}
	// Single top-level heading: TOC #dup matches the top-level id; the
	// footnote heading gets #dup-1 later.
	out = body(t, "[TOC]\n\n[^a]:\n    # Dup\n\nx[^a]\n\n# Dup\n")
	links = htmlTOCLinkRe.FindAllStringSubmatch(out, -1)
	headings = htmlHeadingRe.FindAllStringSubmatch(out, -1)
	if len(links) != 1 || links[0][2] != "dup" || len(headings) != 2 || headings[0][2] != "dup" || headings[1][2] != "dup-1" {
		t.Fatalf("single duplicate TOC/heading ids = links %+v headings %+v:\n%s", links, headings, out)
	}
}

func TestHTMLExtensionsFootnoteNumberingMatchesExport(t *testing.T) {
	// Repro 1: only c is referenced from the body; heading/TOC/title use 1.
	const repro1 = "[^a]: see[^b]\n\n[TOC]\n\n# H[^c]\n\n[^b]: B\n[^c]: C\n"
	out := body(t, repro1)
	wantAll(t, out,
		"<li class=\"toc-item toc-level-1\"><a href=\"#h1\">H1</a></li>",
		"<h1 id=\"h1\">H<sup class=\"footnote-ref\"><a href=\"#fn-1\" id=\"fnref-1\" data-footnote-ref>1</a></sup></h1>",
		"<li id=\"fn-1\">", "<p>C</p>",
	)
	if strings.Contains(out, "fn-2") || strings.Contains(out, "see") {
		t.Fatalf("repro1 rendered unreferenced definitions:\n%s", out)
	}
	full := render(t, repro1, export.Options{})
	if !strings.Contains(full, "<title>H1</title>") {
		t.Fatalf("repro1 title = \n%s", full)
	}

	// Repro 2: body refs c=1, a=2; a's content reference b=3; list order
	// c, a, b; heading/TOC/title use 1.
	const repro2 = "[^a]: see[^b]\n\n# H[^c]\n\nx[^a]\n\n[^b]: B\n[^c]: C\n"
	out = body(t, repro2)
	wantAll(t, out,
		"<h1 id=\"h1\">H<sup class=\"footnote-ref\"><a href=\"#fn-1\" id=\"fnref-1\" data-footnote-ref>1</a></sup></h1>",
		"x<sup class=\"footnote-ref\"><a href=\"#fn-2\" id=\"fnref-2\" data-footnote-ref>2</a></sup>",
		"see<sup class=\"footnote-ref\"><a href=\"#fn-3\" id=\"fnref-3\" data-footnote-ref>3</a></sup>",
		"<li id=\"fn-1\">", "<li id=\"fn-2\">", "<li id=\"fn-3\">",
		"<p>B</p>", "<p>C</p>",
	)
	i1 := strings.Index(out, "<li id=\"fn-1\">")
	i2 := strings.Index(out, "<li id=\"fn-2\">")
	i3 := strings.Index(out, "<li id=\"fn-3\">")
	if i1 < 0 || i2 < 0 || i3 < 0 || !(i1 < i2 && i2 < i3) {
		t.Fatalf("repro2 footnote order wrong (%d,%d,%d):\n%s", i1, i2, i3, out)
	}
	if !strings.Contains(out[i1:i2], "<p>C</p>") ||
		!strings.Contains(out[i2:i3], "see<sup") ||
		!strings.Contains(out[i3:], "<p>B</p>") {
		t.Fatalf("repro2 footnote bodies out of order:\n%s", out)
	}
	full = render(t, repro2, export.Options{})
	if !strings.Contains(full, "<title>H1</title>") {
		t.Fatalf("repro2 title = \n%s", full)
	}
	// TOC variant of repro 2.
	const repro2TOC = "[^a]: see[^b]\n\n[TOC]\n\n# H[^c]\n\nx[^a]\n\n[^b]: B\n[^c]: C\n"
	out = body(t, repro2TOC)
	wantAll(t, out,
		"<li class=\"toc-item toc-level-1\"><a href=\"#h1\">H1</a></li>",
		"<h1 id=\"h1\">H<sup class=\"footnote-ref\"><a href=\"#fn-1\" id=\"fnref-1\" data-footnote-ref>1</a></sup></h1>",
		"x<sup class=\"footnote-ref\"><a href=\"#fn-2\" id=\"fnref-2\" data-footnote-ref>2</a></sup>",
	)
	// A heading inside footnote content uses the document-wide numbering
	// for its label/slug and visible superscript.
	const nestedHeading = "# H[^c]\n\nx[^a]\n\n[^a]: y[^a] z[^c]\n    # Sub[^c]\n\n[^c]: C\n"
	out = body(t, nestedHeading)
	wantAll(t, out,
		"<h1 id=\"sub1\">Sub<sup class=\"footnote-ref\"><a href=\"#fn-1\" id=\"fnref-1-3\" data-footnote-ref>1</a></sup></h1>",
	)
}

func TestHTMLExtensionsNestedContainerFootnoteNumbering(t *testing.T) {
	for _, tc := range []struct{ name, src string }{
		{"quote list", "[TOC]\n\n# Top[^b]\n\nx[^a]\n\n> - # Sub[^a]\n\n[^a]: A\n[^b]: B\n"},
		{"list quote", "[TOC]\n\n# Top[^b]\n\nx[^a]\n\n- > # Sub[^a]\n\n[^a]: A\n[^b]: B\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out := body(t, tc.src)
			links := htmlTOCLinkRe.FindAllStringSubmatch(out, -1)
			headings := htmlHeadingRe.FindAllStringSubmatch(out, -1)
			if len(links) != 2 || len(headings) != 2 {
				t.Fatalf("links=%+v headings=%+v:\n%s", links, headings, out)
			}
			if links[0][2] != "top1" || links[0][3] != "Top1" || links[1][2] != "sub2" || links[1][3] != "Sub2" {
				t.Fatalf("TOC links = %+v, want top1/Top1 and sub2/Sub2", links)
			}
			if headings[0][2] != "top1" || headings[1][2] != "sub2" {
				t.Fatalf("heading ids = %+v, want top1 and sub2", headings)
			}
			wantAll(t, out,
				"<h1 id=\"top1\">Top<sup class=\"footnote-ref\"><a href=\"#fn-1\" id=\"fnref-1\" data-footnote-ref>1</a></sup></h1>",
				"<h1 id=\"sub2\">Sub<sup class=\"footnote-ref\"><a href=\"#fn-2\" id=\"fnref-2-2\" data-footnote-ref>2</a></sup></h1>",
			)
		})
	}
	// Footnote content nested list/quote headings: excluded from TOC but
	// rendered with root numbering in the footnote section.
	for _, src := range []string{
		"[TOC]\n\n# Top[^b]\n\nx[^a]\n\n[^a]: - # Sub[^a]\n\n[^b]: B\n",
		"[TOC]\n\n# Top[^b]\n\nx[^a]\n\n[^a]: > # Sub[^a]\n\n[^b]: B\n",
	} {
		out := body(t, src)
		links := htmlTOCLinkRe.FindAllStringSubmatch(out, -1)
		if len(links) != 1 || links[0][2] != "top1" || links[0][3] != "Top1" {
			t.Fatalf("footnote-content TOC links = %+v, want only top1:\n%s", links, out)
		}
		wantAll(t, out,
			"<h1 id=\"sub2\">Sub<sup class=\"footnote-ref\"><a href=\"#fn-2\" id=\"fnref-2-2\" data-footnote-ref>2</a></sup></h1>",
		)
		if strings.Contains(out, "href=\"#sub2\"") {
			t.Fatalf("TOC linked a footnote-definition heading:\n%s", out)
		}
	}
}

func TestHTMLExtensionsFrontMatterTitleComments(t *testing.T) {
	cases := []struct{ src, want string }{
		{"---\ntitle: \"Foo\" # comment\n---\n\n# H\n", "Foo"},
		{"---\ntitle: Foo # comment\n---\n\n# H\n", "Foo"},
		{"+++\ntitle = \"Foo\" # comment\n+++\n\n# H\n", "Foo"},
		{"+++\ntitle = \"\"\"Multi\"\"\"\n+++\n\n# H\n", "H"},
		{"+++\ntitle = '''Multi'''\n+++\n\n# H\n", "H"},
		{"---\ntitle: \"Foo\"#comment\n---\n\n# H\n", "H"},
	}
	for _, tc := range cases {
		out := render(t, tc.src, export.Options{})
		if !strings.Contains(out, "<title>"+tc.want+"</title>") {
			t.Errorf("%q: title not %q:\n%s", tc.src, tc.want, out)
		}
	}
}
