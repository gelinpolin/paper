package export_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/export"
)

func TestRawHTMLCSSBlocksRenderComputedStyles(t *testing.T) {
	src := strings.Join([]string{
		"<style>",
		".card { color: #123456; background-color: #fff; padding: 4px 8px; border: 1px solid #ccc; }",
		".card .hi { font-weight: 700; }",
		"</style>",
		"",
		`<div class="card" onclick="alert(1)">Hi <span class="hi">there</span> <a href="javascript:alert(2)">bad</a> <a href="https://example.com/a">ok</a></div>`,
		"",
		"before <span class=\"hi\">hi</span> after",
		"",
		`<span style="color: red">**bold**</span>`,
		"",
	}, "\n")
	before := src
	out := render(t, src, export.Options{})
	bodyHTML := body(t, src)
	if src != before {
		t.Fatal("source string changed")
	}
	if n := strings.Count(out, "<style"); n != 1 {
		t.Errorf("document has %d <style> elements, want only the embedded CSS", n)
	}
	wantNone(t, bodyHTML,
		"<script", "</script", "onclick", "javascript:", "class=\"hi\"", "&lt;style&gt;",
	)
	wantAll(t, bodyHTML,
		"<div style=\"color: #123456; background-color: #ffffff; padding: 4px 8px 4px 8px; border: 1px solid #cccccc\">",
		"<span style=\"font-weight: 700\">there</span>",
		"<a>bad</a>",
		"<a href=\"https://example.com/a\">ok</a>",
		"<p>before hi after</p>",
		"<p><span style=\"color: #ff0000\"><strong>bold</strong></span></p>",
	)
}

func TestRawHTMLUnsafeAndUnsupportedDegradeSafely(t *testing.T) {
	src := strings.Join([]string{
		`<iframe src="https://evil.test/x">frame</iframe>`,
		"",
		`<div style="background-image: url(javascript:alert(1)); color: expression(alert(2)); color: red" onclick="alert(3)">safe</div>`,
		"",
		`<a href="javascript:alert(4)">bad</a>`,
		"",
		`<img src="data:image/png;base64,AAAA" onerror="alert(5)" alt="pic">`,
		"",
		"Inline <script>alert(6)</script> and <svg onload=\"alert(7)\"><text>T</text></svg> " +
			`and <span style="background-image:url(https://evil.test/x); color: blue">ok</span>.`,
		"",
	}, "\n")
	render(t, src, export.Options{})
	bodyHTML := body(t, src)
	wantNone(t, bodyHTML,
		"<iframe", "<script", "</script", "<svg", "<img src=\"data:", "src=\"javascript:",
		"href=\"javascript:", "onclick=", "onerror=", "expression(", "url(javascript",
		"url(https", "background-image",
	)
	wantAll(t, bodyHTML,
		"<pre class=\"raw-html\">&lt;iframe src=\"https://evil.test/x\"&gt;frame&lt;/iframe&gt;</pre>",
		"<div style=\"color: #ff0000\">safe</div>",
		"<a>bad</a>",
		"<img alt=\"pic\">",
		"<span style=\"color: #0000ff\">ok</span>",
		"&lt;script&gt;alert(6)&lt;/script&gt;",
		"&lt;svg onload=\"alert(7)\"&gt;",
	)
}

func TestRawHTMLDisplayFlexAndImageAttrs(t *testing.T) {
	src := `<div style="display: flex; gap: 4px; justify-content: center; align-items: end">` +
		`<img src="a.png" alt="A" width="20" height="10" style="border-radius: 3px"><span>cap</span></div>` + "\n"
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML,
		"display: flex", "gap: 4px", "justify-content: center", "align-items: flex-end",
		`src="a.png"`, `alt="A"`, "width: 20px", "height: 10px", "border-radius: 3px",
	)
}

func TestStyledInlineHTMLRuleAndNestedMarkdown(t *testing.T) {
	src := "<style>\n.hi { color: #d33; }\n</style>\n\n" +
		"before <span class=\"hi\">hi</span> after\n\n" +
		"<span style=\"font-weight: bold\">*em* and <mark>mark</mark></span>\n"
	bodyHTML := body(t, src)
	wantNone(t, bodyHTML, "&lt;style", "class=\"hi\"")
	wantAll(t, bodyHTML,
		"<span style=\"color: #dd3333\">hi</span>",
		"<span style=\"font-weight: 700\"><em>em</em> and <mark>mark</mark></span>",
	)
}

func TestMathSVGInlineDisplayAndSafety(t *testing.T) {
	src := "Inline $\\frac{1}{2}$ and display:\n\n$$\nx^2 + y^2 < z^2\n$$\n"
	render(t, src, export.Options{})
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML,
		`class="math math-inline math-svg"`,
		`class="math math-display math-svg"`,
		`role="img"`, `aria-label="1 over 2"`, "<title>1 over 2</title>",
		`fill="currentColor"`, "<path ",
	)
	wantNone(t, bodyHTML, "<script", "javascript:", "href=", "src=", "&lt;script")

	malicious := "Inline $\\text{<script>alert(1)</script>}$ and $\\href{javascript:alert(2)}{x}$ " +
		"and $\\text{<img src=x onerror=alert(3)>}$\n"
	render(t, malicious, export.Options{})
	bodyMal := body(t, malicious)
	wantNone(t, bodyMal, "<script", "<img", "href=", "javascript:", "src=\"x\"")
	wantAll(t, bodyMal, "&lt;script&gt;alert(1)&lt;/script&gt;", "<title>x</title>")
}

func TestMermaidSVGEmbedDeterministicAndSafe(t *testing.T) {
	src := "# Diagram\n\n" + fence + "mermaid\ngraph TD\n  A[Start] --> B[End]\n" + fence + "\n"
	a := render(t, src, export.Options{})
	b := render(t, src, export.Options{})
	if a != b {
		t.Error("Mermaid export is not deterministic")
	}
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML,
		"<div class=\"mermaid-diagram\"><svg",
		"<title>Mermaid diagram (flowchart)</title>",
		"Start", "End",
	)
	wantNone(t, bodyHTML,
		"<script", "</script", "<foreignObject", "<foreignobject", "<image", "<iframe",
		"<object", "<embed", "<style", " href=", "xlink", "http://", "https://",
		"url(http", "url(//",
	)
	if n := strings.Count(a, "<style"); n != 1 {
		t.Errorf("document has %d <style> elements, want only embedded CSS", n)
	}
}

func TestMermaidFallbacksToEscapedFence(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"malformed", fence + "mermaid\nflowchart TD\n  A -->\n" + fence + "\n"},
		{"unsupported", fence + "mermaid\nthis is not a diagram at all\n" + fence + "\n"},
		{"empty", fence + "mermaid\n\n" + fence + "\n"},
		{"open fence", fence + "mermaid\ngraph TD\n  A-->B\n"},
		{"eof without newline", fence + "mermaid\ngraph TD\n  A-->B\n" + fence},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			render(t, tc.src, export.Options{})
			bodyHTML := body(t, tc.src)
			wantNone(t, bodyHTML, "<script", "mermaid-diagram", "<svg")
			wantAll(t, bodyHTML, "<pre><code class=\"language-mermaid\">")
			if tc.name != "empty" && !strings.Contains(bodyHTML, "graph TD") &&
				!strings.Contains(bodyHTML, "flowchart") && !strings.Contains(bodyHTML, "this is not") {
				t.Errorf("fallback dropped the Mermaid source: %s", bodyHTML)
			}
		})
	}
}

func TestCodeSyntaxHighlightingAndUnknownFallback(t *testing.T) {
	src := fence + "go\n// 注释\nfunc main() { s := \"<script>\" }\n" + fence + "\n\n" +
		fence + "python\ndef f():\n    return \"ok\"\n" + fence + "\n\n" +
		fence + "notalang\nplain <tag> & stuff\n" + fence + "\n\n" +
		fence + "\nplain no lang\n" + fence + "\n"
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML,
		"<span class=\"hl-com\">// 注释</span>",
		"<span class=\"hl-kw\">func</span>",
		"<span class=\"hl-str\">\"&lt;script&gt;\"</span>",
		"<span class=\"hl-kw\">def</span>",
		"<pre><code class=\"language-notalang\">plain &lt;tag&gt; &amp; stuff\n</code></pre>",
		"<pre><code>plain no lang\n</code></pre>",
	)
	wantNone(t, bodyHTML, "<script")
	// The unknown-language and plain blocks contain no highlight spans.
	if got := between(t, bodyHTML, `language-notalang">`, "</code></pre>"); strings.Contains(got, "hl-") {
		t.Errorf("unknown language was highlighted: %q", got)
	}
	if got := between(t, bodyHTML, `<pre><code>plain no lang`, "</code></pre>"); strings.Contains(got, "hl-") {
		t.Errorf("language-less fence was highlighted: %q", got)
	}
}

func TestContainersRenderMermaidAndHTML(t *testing.T) {
	src := "> " + fence + "mermaid\n> graph TD\n>   A-->B\n> " + fence + "\n\n" +
		"- item\n\n  <div>inside</div>\n\n  " + fence + "mermaid\n  graph TD\n  B-->C\n  " + fence + "\n"
	bodyHTML := body(t, src)
	if n := strings.Count(bodyHTML, `<div class="mermaid-diagram">`); n != 2 {
		t.Errorf("got %d Mermaid diagrams, want 2:\n%s", n, bodyHTML)
	}
	wantAll(t, bodyHTML, "<div>inside</div>", "<blockquote>", "<li><p>item</p>")
	wantNone(t, bodyHTML, "<script", "language-mermaid")
}

func TestLangOptionAndInvalidFallback(t *testing.T) {
	out := render(t, "# 标题\n", export.Options{Lang: "zh-CN"})
	wantAll(t, out, `<html lang="zh-CN">`)
	out = render(t, "# Title\n", export.Options{Lang: `en"><script>alert(1)</script>`})
	wantAll(t, out, `<html lang="en">`, "<title>Title</title>")
	wantNone(t, out, "<script", "alert(1)")
	if strings.Contains(out, `lang="en"&gt;`) {
		t.Errorf("invalid lang leaked: %s", out)
	}
}

func TestStandaloneOutputIsSelfContained(t *testing.T) {
	src := strings.Join([]string{
		"# Standalone",
		"",
		`<style>.note { color: #123456; }</style>`,
		"",
		`<div class="note">HTML <b>bold</b> <img src="a.png" alt="A"></div>`,
		"",
		"Inline $x^2$ and " + bt + "code" + bt + ".",
		"",
		"$$",
		"\\frac{1}{2}",
		"$$",
		"",
		fence + "go\nfmt.Println(\"hi\")\n" + fence,
		"",
		fence + "mermaid\ngraph TD\n  A-->B\n" + fence,
		"",
	}, "\n")
	out := render(t, src, export.Options{Title: "Standalone"})
	wantAll(t, out, "<!DOCTYPE html>", "<html lang=\"en\">", "<title>Standalone</title>", "</html>")
	wantNone(t, out,
		"<script", "</script", "<link", "<iframe", "<object", "<embed",
		"@import", "url(http", "url(https", "url(//", "onerror=", "onload=",
		"javascript:", "vbscript:", "data:", "http://", "https://",
	)
}

func TestCJKAndCRLFWithHighlightHTMLAndMath(t *testing.T) {
	lf := "# 中文 😀\n\n" +
		"段落 **粗体** 与 " + bt + "代码" + bt + "。\n\n" +
		fence + "go\n// 中文注释\nfmt.Println(\"你好\")\n" + fence + "\n\n" +
		"<div>中文 <span>文本</span></div>\n\n" +
		"Inline $x^2$ 中文\n\n" +
		"$$\nx + y\n$$\n"
	crlf := strings.ReplaceAll(lf, "\n", "\r\n")
	cr := strings.ReplaceAll(lf, "\n", "\r")
	a := render(t, lf, export.Options{})
	b := render(t, crlf, export.Options{})
	c := render(t, cr, export.Options{})
	if a != b || a != c {
		t.Errorf("CRLF/CR output differs from LF")
	}
	wantAll(t, a,
		"<title>中文 😀</title>",
		"<div>中文 <span>文本</span></div>",
		"<span class=\"hl-com\">// 中文注释</span>",
		"<span class=\"hl-str\">\"你好\"</span>",
		`class="math math-inline math-svg"`,
		`class="math math-display math-svg"`,
	)
}

func TestRepeatedStylesheetKeepsCascadeOrder(t *testing.T) {
	src := "<style>\n.x { color: red; }\n</style>\n\n" +
		"<div class=\"x\">a</div>\n\n" +
		"<style>\n.x { color: blue; }\n</style>\n\n" +
		"<style>\n.x { color: red; }\n</style>\n"
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML, "<div style=\"color: #ff0000\">a</div>")
	wantNone(t, bodyHTML, "#0000ff")
}

func TestMermaidEOFWithoutNewlineInContainersFallsBack(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"quote", "> " + fence + "mermaid\n> graph TD\n>   A-->B\n> " + fence},
		{"list", "- item\n\n  " + fence + "mermaid\n  graph TD\n  A-->B\n  " + fence},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bodyHTML := body(t, tc.src)
			wantNone(t, bodyHTML, "mermaid-diagram", "<svg", "<script")
			wantAll(t, bodyHTML, "<pre><code class=\"language-mermaid\">graph TD")
		})
	}
}

func TestDisplayMathEmptyOpenAndEOFFallbacks(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"empty", "$$\n\n$$\n", "<pre class=\"math math-display math-error\"><code></code></pre>"},
		{"open", "$$\nx^2\n", "<pre class=\"math math-display math-error\"><code>$$\nx^2</code></pre>"},
		{"eof without newline", "$$\nx^2\n$$", "<pre class=\"math math-display math-error\"><code>$$\nx^2\n$$</code></pre>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			bodyHTML := body(t, tc.src)
			wantAll(t, bodyHTML, tc.want)
			wantNone(t, bodyHTML, "math-svg", "<svg", "var(--danger)", "var(--muted)")
		})
	}
}

func TestRawHTMLImageAlignEffective(t *testing.T) {
	src := `<img src="a.png" alt="A" align="right">` + "\n\n" +
		`Inline <img src="b.png" alt="B" align="center"> image.` + "\n\n" +
		`<img src="c.png" alt="C" align="left">` + "\n\n" +
		`<div align="center"><img src="d.png" alt="D"></div>` + "\n"
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML,
		`<img src="a.png" alt="A" style="display: block; margin-left: auto; margin-right: 0">`,
		`<img src="b.png" alt="B" style="display: block; margin-left: auto; margin-right: auto">`,
		`<img src="c.png" alt="C" style="display: block; margin-left: 0; margin-right: auto">`,
		`<div style="text-align: center"><img src="d.png" alt="D"></div>`,
	)
	// text-align on the image itself is never emitted; alignment is effective.
	if strings.Contains(bodyHTML, `alt="A" style="text-align`) ||
		strings.Contains(bodyHTML, `alt="B" style="text-align`) {
		t.Errorf("image alignment emitted useless text-align:\n%s", bodyHTML)
	}
}

func TestInlineStyledExcludedTagsMatchEditor(t *testing.T) {
	src := `<mark style="color: red">m</mark> <u style="color: red">u</u> <ins style="color: red">i</ins> ` +
		`<sup style="color: red">2</sup> <sub style="color: red">2</sub> <span style="color: red">s</span>` + "\n\n" +
		`<sup style="color: red"><em>x</em></sup>` + "\n"
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML,
		"<mark>m</mark>",
		"<u>u</u>",
		"<ins>i</ins>",
		"<sup>2</sup>",
		"<sub>2</sub>",
		`<span style="color: #ff0000">s</span>`,
		"<sup><em>x</em></sup>",
	)
	wantNone(t, bodyHTML,
		`<mark style=`, `<u style=`, `<ins style=`, `<sup style=`, `<sub style=`,
	)
}

func TestMermaidSanitizerAcceptsRealDiagramFamilies(t *testing.T) {
	cases := map[string]string{
		"sequence": "sequenceDiagram\n  Alice->>Bob: Hello\n  Bob-->>Alice: Hi",
		"class":    "classDiagram\n  class Animal {\n    +String name\n    +eat()\n  }\n  Animal <|-- Dog",
		"gantt":    "gantt\n  title Plan\n  dateFormat YYYY-MM-DD\n  section A\n  Task1 :a1, 2024-01-01, 30d",
	}
	for name, diagram := range cases {
		t.Run(name, func(t *testing.T) {
			src := fence + "mermaid\n" + diagram + "\n" + fence + "\n"
			bodyHTML := body(t, src)
			wantAll(t, bodyHTML, "<div class=\"mermaid-diagram\"><svg", "<title>Mermaid diagram (")
			wantNone(t, bodyHTML, "<script", "<foreignObject", "<foreignobject", " href=", "http://", "https://")
		})
	}
}

func TestMermaidSubgraphFlowchartRendersSVG(t *testing.T) {
	// Canonical flowchart from all-features.md: Pele paints the subgraph title
	// stroke with color-mix(in srgb, var(--_a) 50%, var(--_bg)), which the
	// allowlist must accept instead of falling back to language-mermaid.
	src := fence + "mermaid\nflowchart TD\n  A[开始] --> B{判断}\n  B -->|是| C[结束]\n" +
		"  B -->|否| D[重试]\n  D --> B\n  subgraph 子系统\n    D --> E[日志]\n  end\n" + fence + "\n"
	bodyHTML := body(t, src)
	wantAll(t, bodyHTML,
		`<div class="mermaid-diagram"><svg`,
		"<title>Mermaid diagram (flowchart)</title>",
		`stroke="color-mix(in srgb,var(--_a) 50%,var(--_bg))"`,
		"子系统",
	)
	wantNone(t, bodyHTML,
		"language-mermaid", "<script", "</script", "<foreignObject", "<foreignobject",
		" href=", "http://", "https://", "expression(",
	)
}

func TestAllFeaturesExportHasNoMermaidFallbackOrUnsafeContent(t *testing.T) {
	raw, err := os.ReadFile("../../all-features.md")
	if err != nil {
		t.Fatalf("read all-features.md: %v", err)
	}
	out := render(t, string(raw), export.Options{Title: "all-features"})
	bodyHTML := body(t, string(raw))
	wantNone(t, bodyHTML, `<pre><code class="language-mermaid">`)
	wantDiagrams := strings.Count(string(raw), fence+"mermaid\n")
	if wantDiagrams == 0 {
		t.Fatal("all-features.md has no Mermaid blocks")
	}
	if n := strings.Count(bodyHTML, `<div class="mermaid-diagram"><svg`); n != wantDiagrams {
		t.Errorf("all-features export rendered %d of %d Mermaid diagrams (fallback present)", n, wantDiagrams)
	}
	wantAll(t, bodyHTML, "子系统", "color-mix(in srgb,var(--_a) 50%,var(--_bg))")
	wantNone(t, out,
		"<script", "</script", "<foreignObject", "<foreignobject", "<iframe",
		`href="javascript:`, `src="javascript:`, `href="vbscript:`, `src="vbscript:`,
		`href="data:`, `src="data:`, ` onerror="`, ` onload="`, `style="expression(`,
		"url(http", "url(https", "url(//",
	)
}

func between(t *testing.T, s, start, end string) string {
	t.Helper()
	i := strings.Index(s, start)
	if i < 0 {
		t.Fatalf("missing %q", start)
	}
	i += len(start)
	j := strings.Index(s[i:], end)
	if j < 0 {
		t.Fatalf("missing %q", end)
	}
	return s[i : i+j]
}
