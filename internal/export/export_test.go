package export_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/export"
)

const (
	bt    = "\x60"
	fence = "\x60\x60\x60"
)

func render(t *testing.T, src string, opts export.Options) string {
	t.Helper()
	out, err := export.HTML(src, opts)
	if err != nil {
		t.Fatalf("HTML(%q): %v", src, err)
	}
	return string(out)
}

func body(t *testing.T, src string) string {
	t.Helper()
	out := render(t, src, export.Options{})
	i := strings.Index(out, "<main class=\"markdown-body\">")
	if i < 0 {
		t.Fatalf("document has no main body: %s", out)
	}
	return out[i:]
}

func wantAll(t *testing.T, got string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(got, w) {
			t.Errorf("missing %q in output:\n%s", w, got)
		}
	}
}

func wantNone(t *testing.T, got string, bads ...string) {
	t.Helper()
	for _, b := range bads {
		if strings.Contains(got, b) {
			t.Errorf("unexpected %q in output:\n%s", b, got)
		}
	}
}

func TestStandaloneDocumentAndTitle(t *testing.T) {
	out := render(t, "# Hello **World**\n\nBody.", export.Options{})
	wantAll(t, out,
		"<!DOCTYPE html>",
		"<html lang=\"en\">",
		"<meta charset=\"utf-8\">",
		"<meta name=\"viewport\"",
		"<title>Hello World</title>",
		"<style>",
		".markdown-body",
		"</style>",
		"<main class=\"markdown-body\">",
		"</html>",
	)
	wantNone(t, out, "<script", "javascript:")

	// An explicit title overrides the first heading and is escaped.
	out = render(t, "# Heading\n", export.Options{Title: "A <Title> & \"More\""})
	wantAll(t, out, "<title>A &lt;Title&gt; &amp; \"More\"</title>")
	wantNone(t, out, "<title>A <Title>")

	// No heading and no option falls back to Untitled.
	out = render(t, "just a paragraph\n", export.Options{})
	wantAll(t, out, "<title>Untitled</title>")

	// A malicious title cannot close the title element.
	out = render(t, "# x\n", export.Options{Title: "</title><script>alert(1)</script>"})
	wantNone(t, out, "</title><script>")
	wantAll(t, out, "&lt;/title&gt;&lt;script&gt;alert(1)&lt;/script&gt;")
}

func TestHeadings(t *testing.T) {
	src := strings.Join([]string{
		"# One",
		"## Two ##",
		"### Three",
		"#### Four",
		"##### Five",
		"###### Six",
		"",
		"Setext One",
		"===",
		"",
		"Setext Two",
		"---",
		"",
		"## 中文 **标题** 😀",
		"",
		"## Repeat",
		"## Repeat",
		"",
	}, "\n")
	out := body(t, src)
	wantAll(t, out,
		"<h1 id=\"one\">One</h1>",
		"<h2 id=\"two\">Two</h2>",
		"<h3 id=\"three\">Three</h3>",
		"<h4 id=\"four\">Four</h4>",
		"<h5 id=\"five\">Five</h5>",
		"<h6 id=\"six\">Six</h6>",
		"<h1 id=\"setext-one\">Setext One</h1>",
		"<h2 id=\"setext-two\">Setext Two</h2>",
		"<h2 id=\"中文-标题\">中文 <strong>标题</strong> 😀</h2>",
		"<h2 id=\"repeat\">Repeat</h2>",
		"<h2 id=\"repeat-1\">Repeat</h2>",
	)
	wantNone(t, out, "## Two", "### Three")
}

func TestInlineFormattingLinksImagesAndEntities(t *testing.T) {
	src := "*em* **strong** ~~gone~~ " + bt + "a < b && c" + bt + " \\*literal\\*\n\n" +
		"[relative](./docs/a.md \"A title\") and <https://example.com/x?a=1&b=2> and [ref][id].\n\n" +
		"![alt *text*](images/pic.png \"Pic & <title>\")\n\n" +
		"[id]: /target \"Ref Title\"\n\n" +
		"&amp; &copy; &#x4e2d; &#20013; &lt;tag&gt;\n"
	out := body(t, src)
	wantAll(t, out,
		"<em>em</em>",
		"<strong>strong</strong>",
		"<del>gone</del>",
		"<code>a &lt; b &amp;&amp; c</code>",
		"*literal*",
		"<a href=\"./docs/a.md\" title=\"A title\">relative</a>",
		"<a href=\"https://example.com/x?a=1&amp;b=2\">https://example.com/x?a=1&amp;b=2</a>",
		"<a href=\"/target\">ref</a>",
		"<img src=\"images/pic.png\" alt=\"alt text\" title=\"Pic &amp; &lt;title&gt;\">",
		"&amp; © 中 中 &lt;tag&gt;",
	)
	wantNone(t, out, "<em>literal</em>")
}

func TestListsNestedTasksAndLooseItems(t *testing.T) {
	src := strings.Join([]string{
		"- one",
		"  - nested a",
		"  - nested b",
		"- [ ] todo",
		"- [x] done",
		"",
		"3. third",
		"4. fourth",
		"",
		"- loose one",
		"",
		"  second paragraph",
		"",
		"- loose two",
		"",
	}, "\n")
	out := body(t, src)
	wantAll(t, out,
		"<ul class=\"task-list\">",
		"<li>one<ul>",
		"<li>nested a</li>",
		"<li>nested b</li>",
		"<li class=\"task-list-item\"><input type=\"checkbox\" disabled> todo</li>",
		"<li class=\"task-list-item\"><input type=\"checkbox\" disabled checked> done</li>",
		"<ol start=\"3\">",
		"<li>third</li>",
		"<li>fourth</li>",
		"<p>loose one</p>",
		"<p>second paragraph</p>",
		"<p>loose two</p>",
	)
}

func TestBlockquotesBreaksAndRules(t *testing.T) {
	src := strings.Join([]string{
		"> outer **bold**",
		">",
		"> > nested",
		">",
		"> - quoted item",
		"",
		"soft",
		"break and  ",
		"hard and\\",
		"hard too",
		"",
		"***",
		"",
	}, "\n")
	out := body(t, src)
	wantAll(t, out,
		"<blockquote>",
		"<p>outer <strong>bold</strong></p>",
		"<blockquote>",
		"<p>nested</p>",
		"<li>quoted item</li>",
		"soft\nbreak and<br>\nhard and<br>\nhard too",
		"<hr>",
	)
}

func TestCodeMathAndMermaidFallback(t *testing.T) {
	src := strings.Join([]string{
		fence + "go",
		"fmt.Println(\"<script>alert(1)</script>\")",
		fence,
		"",
		fence,
		"plain & <tag>",
		fence,
		"",
		fence + "mermaid",
		"graph TD",
		"  A-->B",
		fence,
		"",
		"Inline $x^2 < y$ and $$z$$.",
		"",
		"$$",
		"a_1 & b_2",
		"$$",
		"",
	}, "\n")
	out := body(t, src)
	wantAll(t, out,
		"<pre><code class=\"language-go\">fmt.Println(\"&lt;script&gt;alert(1)&lt;/script&gt;\")\n</code></pre>",
		"<pre><code>plain &amp; &lt;tag&gt;\n</code></pre>",
		"<pre><code class=\"language-mermaid\">graph TD\n  A--&gt;B\n</code></pre>",
		"<code class=\"math math-inline\">x^2 &lt; y</code>",
		"<code class=\"math math-display\">z</code>",
		"<pre class=\"math math-display\"><code>a_1 &amp; b_2</code></pre>",
	)
	wantNone(t, out, "<script>", "</script>")
}

func TestMermaidAtEOFWithoutNewline(t *testing.T) {
	src := "intro\n\n" + fence + "mermaid\ngraph TD\n" + fence
	out := body(t, src)
	wantAll(t, out,
		"<p>intro</p>",
		"<pre><code class=\"language-mermaid\">graph TD\n</code></pre>",
	)
	wantNone(t, out, "<script")
}

func TestTablesWithAlignment(t *testing.T) {
	src := strings.Join([]string{
		"| Left | Center | Right | None |",
		"| :--- | :---: | ---: | --- |",
		"| a | *b* | " + bt + "c" + bt + " | d |",
		"| 中 | 😀 | [x](./x.md) | <tag> |",
		"",
	}, "\n")
	out := body(t, src)
	wantAll(t, out,
		"<table>",
		"<thead>",
		"<th style=\"text-align: left\">Left</th>",
		"<th style=\"text-align: center\">Center</th>",
		"<th style=\"text-align: right\">Right</th>",
		"<th>None</th>",
		"<td style=\"text-align: left\">a</td>",
		"<td style=\"text-align: center\"><em>b</em></td>",
		"<td style=\"text-align: right\"><code>c</code></td>",
		"<td>d</td>",
		"<td style=\"text-align: left\">中</td>",
		"<td style=\"text-align: center\">😀</td>",
		"<td style=\"text-align: right\"><a href=\"./x.md\">x</a></td>",
		"<td>&lt;tag&gt;</td>",
		"</tbody>",
	)
}

func TestRawHTMLIsEscapedAndScriptNeverEmitted(t *testing.T) {
	src := strings.Join([]string{
		"<script>alert(1)</script>",
		"",
		"<div onclick=\"alert(2)\">block</div>",
		"",
		"<style>body{background:url(javascript:alert(3))}</style>",
		"",
		"<!-- <script>alert(4)</script> -->",
		"",
		"Inline <img src=x onerror=alert(5)> and <script>bad()</script> end.",
		"",
	}, "\n")
	out := render(t, src, export.Options{})
	bodyHTML := out[strings.Index(out, "<main"):]
	wantNone(t, bodyHTML,
		"<script",
		"</script",
		"<div",
		"<style",
		"<img src=x",
		"onerror=alert(5)>",
		"<script>alert(4)",
		"alert(4)",
	)
	wantAll(t, bodyHTML,
		"<pre class=\"raw-html\">&lt;script&gt;alert(1)&lt;/script&gt;</pre>",
		"&lt;div onclick=\"alert(2)\"&gt;block&lt;/div&gt;",
		"&lt;style&gt;body{background:url(javascript:alert(3))}&lt;/style&gt;",
		"&lt;img src=x onerror=alert(5)&gt;",
		"&lt;script&gt;bad()&lt;/script&gt;",
	)
	// Only the package's own <style> element exists.
	if n := strings.Count(out, "<style"); n != 1 {
		t.Errorf("document has %d <style> elements, want exactly the embedded CSS", n)
	}
	wantNone(t, out, "<script", "</script")
}

func TestUnsafeURLsAreOmitted(t *testing.T) {
	src := strings.Join([]string{
		"[js](javascript:alert(1))",
		"[mixed](JaVaScRiPt:alert(2))",
		"[entity](java&#x73;cript:alert(3))",
		"[colon](javascript&colon;alert(4))",
		"[data](data:text/html;base64,PHNjcmlwdD4=)",
		"[vb](vbscript:msgbox(1))",
		"![img](javascript:alert(5))",
		"![data](data:image/png;base64,AAAA)",
		"[safe](relative/file.md)",
		"[up](../a.png)",
		"[frag](#section)",
		"[mail](mailto:a@example.com)",
		"[web](https://example.com/a?x=1&y=2)",
		"",
	}, "\n")
	out := body(t, src)
	wantNone(t, out,
		"href=\"javascript:",
		"href=\"JaVaScRiPt:",
		"href=\"data:",
		"href=\"vbscript:",
		"src=\"javascript:",
		"src=\"data:",
		"javascript:",
	)
	wantAll(t, out,
		"<a>js</a>",
		"<a>mixed</a>",
		"<a>entity</a>",
		"<a>colon</a>",
		"<a>data</a>",
		"<a>vb</a>",
		"<img alt=\"img\">",
		"<img alt=\"data\">",
		"<a href=\"relative/file.md\">safe</a>",
		"<a href=\"../a.png\">up</a>",
		"<a href=\"#section\">frag</a>",
		"<a href=\"mailto:a@example.com\">mail</a>",
		"<a href=\"https://example.com/a?x=1&amp;y=2\">web</a>",
	)
}

func TestCJKEmojiAndCRLF(t *testing.T) {
	lf := "# 中文 😀\n\n- 项目一 ✅\n- 项目二\n\n段落 **粗体** 与 " + bt + "代码" + bt + "。\n\n| 列 | 值 |\n| --- | --- |\n| 中文 | 😀 |\n"
	crlf := strings.ReplaceAll(lf, "\n", "\r\n")
	cr := strings.ReplaceAll(lf, "\n", "\r")
	a := render(t, lf, export.Options{})
	b := render(t, crlf, export.Options{})
	c := render(t, cr, export.Options{})
	if a != b || a != c {
		t.Errorf("CRLF/CR output differs from LF:\nLF:\n%s\nCRLF:\n%s\nCR:\n%s", a, b, c)
	}
	wantAll(t, a,
		"<title>中文 😀</title>",
		"<h1 id=\"中文\">中文 😀</h1>",
		"<li>项目一 ✅</li>",
		"<p>段落 <strong>粗体</strong> 与 <code>代码</code>。</p>",
		"<td>中文</td>",
		"<td>😀</td>",
	)
}

func TestEmptyAndMalformedMarkdownDegradeSafely(t *testing.T) {
	for _, src := range []string{
		"",
		"   \n\n\t\n",
		fence + "go\nunclosed <script>",
		"$$\nx + y",
		"**unclosed *and [broken](javascript:alert(1)",
		"| a | b\n| --- |",
		"<div><span>unclosed",
		"> quote without end\n\n\n",
		"- item\n    - deep",
		"~~~\ncode at EOF without newline",
	} {
		out := render(t, src, export.Options{})
		wantAll(t, out, "<!DOCTYPE html>", "<meta charset=\"utf-8\">", "</html>")
		wantNone(t, out, "<script", "</script")
		if strings.Contains(src, "javascript:") {
			wantNone(t, out, "href=\"javascript:")
		}
	}
	empty := render(t, "", export.Options{})
	wantAll(t, empty, "<title>Untitled</title>", "<main class=\"markdown-body\">")
}

func TestEscapedRawHTMLBlockAndComments(t *testing.T) {
	src := "<div class=\"x\">\n  <span>hello</span>\n</div>\n\nInline <!-- hidden --> text.\n"
	out := body(t, src)
	wantNone(t, out, "<div", "<span", "<!--", "<script")
	wantAll(t, out,
		"<pre class=\"raw-html\">&lt;div class=\"x\"&gt;\n  &lt;span&gt;hello&lt;/span&gt;\n&lt;/div&gt;</pre>",
		"<p>Inline  text.</p>",
	)
}

func TestBareAutolinksAndLinkedImages(t *testing.T) {
	src := "Visit https://example.com/a?x=1&y=2, www.example.com, and user@example.com now.\n\n" +
		"[![alt](img/a.png)](https://example.com/page)\n\n" +
		"<mailto:user@example.com>\n"
	out := body(t, src)
	wantAll(t, out,
		"<a href=\"https://example.com/a?x=1&amp;y=2\">https://example.com/a?x=1&amp;y=2</a>",
		"<a href=\"http://www.example.com\">www.example.com</a>",
		"<a href=\"mailto:user@example.com\">user@example.com</a>",
		"<a href=\"https://example.com/page\"><img src=\"img/a.png\" alt=\"alt\"></a>",
		"<a href=\"mailto:user@example.com\">mailto:user@example.com</a>",
	)
}

func TestSafeSubsetHTMLSpans(t *testing.T) {
	src := "Under <u>line</u> and <ins>inserted</ins>, x<sup>2</sup> and H<sub>2</sub>O, " +
		"but <b onclick=\"x\">bold</b> and <mark>mark</mark> stay literal.\n"
	out := body(t, src)
	wantAll(t, out,
		"<u>line</u>",
		"<ins>inserted</ins>",
		"x<sup>2</sup>",
		"H<sub>2</sub>O",
		"&lt;b onclick=\"x\"&gt;bold&lt;/b&gt;",
		"&lt;mark&gt;mark&lt;/mark&gt;",
	)
	wantNone(t, out, "<b onclick", "<mark>")
}

func TestIndentedCodeAndEOFFence(t *testing.T) {
	src := "    indented <code> & stuff\n    second line\n\n" +
		fence + "python\nprint(\"no newline at EOF\")\n" + fence
	out := body(t, src)
	wantAll(t, out,
		"<pre><code>indented &lt;code&gt; &amp; stuff\nsecond line</code></pre>",
		"<pre><code class=\"language-python\">print(\"no newline at EOF\")\n</code></pre>",
	)
}

func TestMixedListMarkersAndContinuation(t *testing.T) {
	src := strings.Join([]string{
		"* star item",
		"  continuation line",
		"+ plus item",
		"",
		"1) paren ordered",
		"2) second",
		"",
		"- outer",
		"  1. nested ordered",
		"  2. second nested",
		"",
	}, "\n")
	out := body(t, src)
	wantAll(t, out,
		"<ul>",
		"<li>star item\ncontinuation line</li>",
		"<li>plus item</li>",
		"<ol>",
		"<li>paren ordered</li>",
		"<li>second</li>",
		"<li>outer<ol>",
		"<li>nested ordered</li>",
		"<li>second nested</li>",
	)
}
