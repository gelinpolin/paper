package export

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	pmath "github.com/gelinpolin/paper/internal/math"
	"github.com/gelinpolin/paper/internal/mermaid"
)

func TestMathEngineFailureFallsBackToEscapedTeX(t *testing.T) {
	old := newMathEngine
	newMathEngine = func() (*pmath.UntieEngine, error) { return nil, errors.New("boom") }
	defer func() { newMathEngine = old }()

	src := "Inline $a < b$ and display:\n\n$$\n\\frac{1}{2}\n$$\n"
	out, err := HTML(src, Options{})
	if err != nil {
		t.Fatalf("HTML: %v", err)
	}
	body := string(out)
	for _, want := range []string{
		`<code class="math math-inline math-error">a &lt; b</code>`,
		`<pre class="math math-display math-error"><code>\frac{1}{2}</code></pre>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("missing fallback %q in output:\n%s", want, body)
		}
	}
	if strings.Contains(body, "<svg class=\"math") || strings.Contains(body, "<script") {
		t.Errorf("failed math render emitted SVG or script:\n%s", body)
	}
}

func TestMermaidTimeoutAndEngineFailureFallBack(t *testing.T) {
	src := "```mermaid\ngraph TD\n  A-->B\n```\n"

	t.Run("timeout", func(t *testing.T) {
		old := mermaidRenderTimeout
		mermaidRenderTimeout = 10 * time.Millisecond
		defer func() { mermaidRenderTimeout = old }()
		// A large diagram makes the render exceed the tiny budget; the engine's
		// watchdog must interrupt it and the exporter must fall back promptly.
		var large strings.Builder
		large.WriteString("```mermaid\nflowchart LR\n")
		for i := 0; i < 1000; i++ {
			large.WriteString("N")
			large.WriteString(strconv.Itoa(i))
			large.WriteString(" --> N")
			large.WriteString(strconv.Itoa(i + 1))
			large.WriteByte('\n')
		}
		large.WriteString("```\n")
		start := time.Now()
		out, err := HTML(large.String(), Options{})
		if err != nil {
			t.Fatalf("HTML: %v", err)
		}
		if elapsed := time.Since(start); elapsed > 10*time.Second {
			t.Errorf("timed-out Mermaid render took %v, want prompt fallback", elapsed)
		}
		body := string(out)
		main := body[strings.Index(body, "<main"):]
		if strings.Contains(main, "mermaid-diagram") || strings.Contains(main, "<svg") {
			t.Errorf("timed-out Mermaid emitted SVG:\n%.500s", main)
		}
		if !strings.Contains(body, `<pre><code class="language-mermaid">flowchart LR`) {
			t.Errorf("timed-out Mermaid did not fall back to escaped code:\n%.800s", body)
		}
	})

	t.Run("engine failure", func(t *testing.T) {
		old := newMermaidEngine
		newMermaidEngine = func(...mermaid.Option) (mermaid.Engine, error) {
			return nil, errors.New("no engine")
		}
		defer func() { newMermaidEngine = old }()
		out, err := HTML(src, Options{})
		if err != nil {
			t.Fatalf("HTML: %v", err)
		}
		body := string(out)
		main := body[strings.Index(body, "<main"):]
		if strings.Contains(main, "mermaid-diagram") || strings.Contains(main, "<svg") {
			t.Errorf("failed Mermaid engine emitted SVG:\n%s", main)
		}
		if !strings.Contains(body, `<pre><code class="language-mermaid">graph TD`) {
			t.Errorf("failed Mermaid engine did not fall back:\n%s", body)
		}
	})
}

func TestSanitizeMermaidSVGAdversarialVectors(t *testing.T) {
	bad := []string{
		// Relative/external URL references in paint, style and href.
		`<svg><rect fill="url(relative.svg#x)"/></svg>`,
		`<svg><rect fill="url(x)"/></svg>`,
		`<svg><rect fill="url(//evil.test/x)"/></svg>`,
		`<svg><rect fill="url(https://evil.test/x)"/></svg>`,
		`<svg><rect fill="url(data:image/png;base64,AAAA)"/></svg>`,
		`<svg><rect style="fill:url(relative.svg#x)"/></svg>`,
		`<svg><rect style="fill:url(x)"/></svg>`,
		`<svg><rect style="fill:url(//evil.test/x)"/></svg>`,
		`<svg><rect style="fill:url(https://evil.test/x)"/></svg>`,
		`<svg><rect style="fill:url(data:image/png;base64,AAAA)"/></svg>`,
		`<svg><rect style="fill:url(#ok) url(relative)"/></svg>`,
		`<svg><use href="relative.svg#x"/></svg>`,
		`<svg><use href="https://evil.test/x"/></svg>`,
		`<svg><use href="//evil.test/x"/></svg>`,
		`<svg><use href="javascript:alert(1)"/></svg>`,
		`<svg><use href="data:image/svg+xml,<svg/>"/></svg>`,
		`<svg><use xlink:href="#ok" xmlns:xlink="http://www.w3.org/1999/xlink"/></svg>`,
		// CSS escape vectors.
		`<svg><rect style="fill:url(\2f\2f evil.test/x)"/></svg>`,
		`<svg><rect style="fill:u\72 l(https://evil.test/x)"/></svg>`,
		`<svg><rect style="fill:url(\00002f\00002f evil.test)"/></svg>`,
		`<svg><rect fill="url(\2f\2f evil.test/x)"/></svg>`,
		`<svg><rect fill="u\72 l(https://evil.test/x)"/></svg>`,
		`<svg><rect style="fill:var(--x, url(\2f\2f evil))"/></svg>`,
		`<svg><rect style="fill:var(--x, u\72 l(https://evil.test))"/></svg>`,
		// Unsafe CSS functions / schemes / at-rules.
		`<svg><rect style="fill:expression(alert(1))"/></svg>`,
		`<svg><rect style="fill:javascript:alert(1)"/></svg>`,
		`<svg><rect style="fill:var(--x, expression(alert(1)))"/></svg>`,
		`<svg><rect style="fill:var(--x, javascript:alert(1))"/></svg>`,
		`<svg><rect style="fill:var(--x, //evil.test)"/></svg>`,
		`<svg><rect style="fill:var(--x, http://evil.test)"/></svg>`,
		`<svg><rect style="fill:var(--x, data:image/png;base64,AAAA)"/></svg>`,
		`<svg><rect style="fill:var(--x, @import url(x))"/></svg>`,
		`<svg><rect style="fill:var(--x, behavior:url(x))"/></svg>`,
		`<svg><rect style="fill:var(--x, -moz-binding:url(x))"/></svg>`,
		`<svg><rect style="fill:var(--x, image-set(url(x)))"/></svg>`,
		`<svg><rect style="fill:var(--x, cross-fade(url(x)))"/></svg>`,
		`<svg><rect style="fill:var(--x, element(#x))"/></svg>`,
		`<svg><rect style="fill:var(--x, attr(x))"/></svg>`,
		// color-mix() accepts only safe color components.
		`<svg><rect fill="color-mix(in srgb, url(https://evil.test/x) 50%, red)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, url(relative.svg#x) 50%, red)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red 50%, blue) url(x)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, u\\72 l(https://evil.test/x) 50%, red)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, red /*x*/ 50%, blue)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, red 50%, blue) /*x*/"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, javascript:alert(1), red)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, expression(alert(1)), red)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, var(--x, url(https://evil.test)), red)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, var(--x, url(//evil.test)), red)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, var(--x, expression(alert(1))), red)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, var(--x, attr(x)), red)"/></svg>`,
		`<svg><rect style="fill:color-mix(unknown, red, blue)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, red, blue, green)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, red, blue))"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, url(#ok) 50%, red)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red url(relative.svg#x) 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red expression(alert(1)) 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red behavior:url(relative) 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red /*x*/ 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red 50% 60%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red blue 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red 50, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in oklab, red, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in lab, red, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in lch, red, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in oklch, red, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in hwb, red, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in xyz, red, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, oklch(0.5 0.1 30), blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, lab(50% 0 0), blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, lch(50% 10 20), blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, hwb(120 0% 0%), blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, color(srgb 1 0 0), blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, var(--x, url(#ok)) 50%, red)"/></svg>`,
		`<svg><rect style="fill:url(#ok) expression(1)"/></svg>`,
		`<svg><rect style="fill:url(#ok) @import"/></svg>`,
		`<svg><rect style="fill:url(#ok) behavior:url(x)"/></svg>`,
		`<svg><rect style="fill:url(#ok) -moz-binding:url(x)"/></svg>`,
		`<svg><rect style="fill:url(#ok) image-set(url(x))"/></svg>`,
		`<svg><rect style="fill:url(#ok) cross-fade(url(x))"/></svg>`,
		`<svg><rect style="fill:url(#ok) element(#x)"/></svg>`,
		`<svg><rect style="fill:url(#ok) attr(x)"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, url(relative))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, url(//evil.test))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, url(https://evil.test))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, url(data:image/png;base64,AAAA))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, url(\2f\2f evil))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, u\72 l(https://evil.test))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, expression(alert(1)))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, javascript:alert(1))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, //evil.test)"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, http://evil.test)"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, data:image/png;base64,AAAA)"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, @import url(x))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, behavior:url(x))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, -moz-binding:url(x))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, image-set(url(x)))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, cross-fade(url(x)))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, element(#x))"/></svg>`,
		`<svg><rect style="fill:url(#ok) var(--x, attr(x))"/></svg>`,
		// Active/embedded/HTML/MathML integration elements and attributes.
		`<svg><script>alert(1)</script></svg>`,
		`<svg><style>@import url(https://evil.test/x.css);</style></svg>`,
		`<svg><iframe src="https://evil.test"/></svg>`,
		`<svg><object data="https://evil.test"/></svg>`,
		`<svg><embed src="https://evil.test"/></svg>`,
		`<svg><foreignObject><body><img src="x"/></body></foreignObject></svg>`,
		`<svg><image href="x.png"/></svg>`,
		`<svg><img srcset="x.png 1x" src="x.png"/></svg>`,
		`<svg><a href="https://evil.test">x</a></svg>`,
		`<svg><form action="https://evil.test"><input ping="https://evil.test" formaction="https://evil.test"/></form></svg>`,
		`<svg><meta http-equiv="refresh" content="0;url=https://evil.test"/></svg>`,
		`<svg><base href="https://evil.test/"/></svg>`,
		`<svg><math><mtext><meta http-equiv="refresh" content="0;url=https://evil.test"/></mtext></math></svg>`,
		`<svg><annotation-xml encoding="text/html"><form action="https://evil.test"><input name="x"/></form></annotation-xml></svg>`,
		`<svg><rect onclick="alert(1)"/></svg>`,
		`<svg><rect onload="alert(1)"/></svg>`,
		`<svg><rect srcset="x.png 1x"/></svg>`,
		`<svg><rect action="https://evil.test"/></svg>`,
		`<svg><rect formaction="https://evil.test"/></svg>`,
		`<svg><rect ping="https://evil.test"/></svg>`,
		`<svg><rect content="0;url=https://evil.test"/></svg>`,
		`<svg><rect http-equiv="refresh"/></svg>`,
		// CDATA, doctype and malformed XML.
		`<svg><text><![CDATA[<script>alert(1)</script>]]></text></svg>`,
		`<svg><text><script>alert(1)</script></text></svg>`,
		`<!DOCTYPE svg [<!ENTITY x "y">]><svg></svg>`,
		`<svg>`,
		`<svg></svg><svg></svg>`,
		`<svg><rect style="fill:url(#ok)"/></svg>trailing`,
	}
	for _, payload := range bad {
		if out, ok := sanitizeMermaidSVG([]byte(payload), "flowchart"); ok {
			t.Errorf("unsafe SVG accepted: %s\noutput: %s", payload, out)
		}
	}

	good := []string{
		`<svg viewBox="0 0 10 10"><rect fill="url(#grad)" style="fill:url(#grad)"/></svg>`,
		`<svg><rect fill="url('#grad')"/></svg>`,
		`<svg><rect style="fill:url('#grad')"/></svg>`,
		`<svg><rect style='fill:url("#grad")'/></svg>`,
		`<svg><rect fill="var(--x,#fff)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb,var(--_a) 50%,var(--_bg))"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb, #fff 50%, rgb(1, 2, 3))"/></svg>`,
		`<svg><rect style="stroke:color-mix(in srgb, color-mix(in hsl, red 25%, #000), var(--x, blue))"/></svg>`,
		`<svg><rect fill="color-mix(in srgb-linear, hsl(120 50% 50%) 30%, transparent)"/></svg>`,
		`<svg><rect fill="color-mix(in hsl, 25% red, blue 75%)"/></svg>`,
		`<svg><rect fill="var(--x,url(#grad))"/></svg>`,
		`<svg><rect style="fill:var(--x, url(#grad))"/></svg>`,
		`<svg><rect style="fill:var(--x, url('#grad'))"/></svg>`,
		`<svg><rect style="fill:var(--x, url(&quot;#grad&quot;))"/></svg>`,
		`<svg><rect style="fill:url(#a) url(#b)"/></svg>`,
		`<svg><rect fill="currentColor" stroke="rgb(1, 2, 3)"/></svg>`,
		`<svg><defs><linearGradient id="grad"><stop offset="0%" stop-color="#fff"/></linearGradient></defs><rect fill="url(#grad)"/></svg>`,
		`<svg><use href="#ok"/></svg>`,
		`<svg><text>safe &amp; &lt;script&gt;</text></svg>`,
		`<svg><!-- comment --><path d="M0 0L1 1"/></svg>`,
		`<?xml-stylesheet type="text/css" href="https://evil.test/x.css"?><svg viewBox="0 0 1 1"><path d="M0 0"/></svg>`,
	}
	for _, payload := range good {
		out, ok := sanitizeMermaidSVG([]byte(payload), "flowchart")
		if !ok {
			t.Errorf("safe SVG rejected: %s", payload)
			continue
		}
		lower := strings.ToLower(out)
		for _, badMarker := range []string{"<script", "<style", "<iframe", "<object", "<embed", "<foreignobject", "<image", "<math", "<mtext", "<annotation-xml", "<form", "<input", "<meta", "<base", "<img", "xml-stylesheet", "<?", "<!--", "<![cdata[", "onload=", "onclick=", "javascript:", "vbscript:", "data:", "http://", "https://", "xlink"} {
			if strings.Contains(lower, badMarker) {
				t.Errorf("sanitized output contains %q for %s: %s", badMarker, payload, out)
			}
		}
	}
}

func TestValidColorMixRejectsUnsafeArguments(t *testing.T) {
	badPaints := []string{
		"color-mix(in srgb, red 50%\x00, blue)",
		`color-mix(in srgb, red\, blue)`,
		`color-mix(in srgb, red /*x*/, blue)`,
		`color-mix(in srgb, expression(alert(1)), blue)`,
		`color-mix(in srgb, javascript:alert(1), blue)`,
		`color-mix(in srgb, url(https://evil.test/x), blue)`,
		`color-mix(in srgb, var(--x, url(https://evil.test)), blue)`,
		`color-mix(in srgb, var(--x, attr(x)), blue)`,
		`color-mix(in srgb, red 50%, blue) expression(1)`,
		`color-mix(in srgb, red calc(50%), blue)`,
		`color-mix(in srgb, red url(relative) 50%, blue)`,
		`color-mix(in srgb, red expression(alert(1)) 50%, blue)`,
		`color-mix(in srgb, red behavior:url(relative) 50%, blue)`,
		`color-mix(in srgb, red /*x*/ 50%, blue)`,
		`color-mix(in srgb, red 50% 60%, blue)`,
		`color-mix(in srgb, red blue 50%, blue)`,
		`color-mix(in srgb, red 50, blue)`,
		`color-mix(in srgb, var(--x, url(#ok)) 50%, red)`,
		`color-mix(in oklab, red, blue)`,
		`color-mix(in lab, red, blue)`,
		`color-mix(in lch, red, blue)`,
		`color-mix(in oklch, red, blue)`,
		`color-mix(in hwb, red, blue)`,
		`color-mix(in xyz, red, blue)`,
		`color-mix(in srgb, oklch(0.5 0.1 30), blue)`,
		`color-mix(in srgb, lab(50% 0 0), blue)`,
		`color-mix(in srgb, lch(50% 10 20), blue)`,
		`color-mix(in srgb, hwb(120 0% 0%), blue)`,
		`color-mix(in srgb, color(srgb 1 0 0), blue)`,
	}
	for _, p := range badPaints {
		if validPaint(p, 0) {
			t.Errorf("unsafe paint accepted: %q", p)
		}
	}
	badStyles := []string{
		`fill:color-mix(in srgb, red /*x*/, blue)`,
		`fill:color-mix(in srgb, expression(alert(1)), blue)`,
		`fill:color-mix(in srgb, url(https://evil.test/x), blue)`,
		`fill:color-mix(in srgb, var(--x, url(//evil.test)), blue)`,
		`fill:color-mix(in srgb, red 50%, blue) @import`,
		`fill:color-mix(in srgb, red url(relative) 50%, blue)`,
		`fill:color-mix(in srgb, red 50% 60%, blue)`,
		`fill:color-mix(in oklab, red, blue)`,
		`fill:color-mix(in srgb, oklch(0.5 0.1 30), blue)`,
	}
	for _, s := range badStyles {
		if validSVGStyle(s) {
			t.Errorf("unsafe style accepted: %q", s)
		}
	}
	for _, p := range []string{
		`color-mix(in srgb,var(--_a) 50%,var(--_bg))`,
		`color-mix(in srgb, 50% red, blue 50%)`,
		`color-mix(in srgb-linear, hsl(120 50% 50%) 30%, transparent)`,
		`color-mix(in hsl, 25% red, blue 75%)`,
		`color-mix(in srgb, color-mix(in hsl, red 25%, #000), var(--x, blue))`,
		`color-mix(in hsl, rgb(1, 2, 3), rgba(0, 0, 0, 0.5))`,
	} {
		if !validPaint(p, 0) {
			t.Errorf("safe color-mix paint rejected: %q", p)
		}
	}
	if !validSVGStyle(`fill:color-mix(in srgb,var(--_a) 50%,var(--_bg))`) {
		t.Error("canonical Pele color-mix style rejected")
	}
}

func TestSanitizeMermaidSVGColorMixAttributeTokens(t *testing.T) {
	bad := []string{
		`<svg><rect fill="color-mix(in srgb, red url(relative.svg#x) 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red expression(alert(1)) 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red behavior:url(relative) 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red /*x*/ 50%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red 50% 60%, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, red blue 50%, blue)"/></svg>`,
	}
	for _, payload := range bad {
		out, ok := sanitizeMermaidSVG([]byte(payload), "flowchart")
		if ok {
			t.Errorf("unsafe color-mix SVG accepted: %s\noutput: %s", payload, out)
		}
		for _, marker := range []string{"url(relative", "expression(", "behavior:", "/*", "red blue", "50% 60%"} {
			if strings.Contains(out, marker) {
				t.Errorf("sanitized output contains %q for %s: %s", marker, payload, out)
			}
		}
	}
	good := []string{
		`<svg><rect fill="color-mix(in srgb,var(--_a) 50%,var(--_bg))"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, 50% red, blue)"/></svg>`,
		`<svg><rect fill="color-mix(in hsl, 25% red, blue 75%)"/></svg>`,
		`<svg><rect style="fill:color-mix(in srgb-linear, hsl(120 50% 50%) 30%, transparent)"/></svg>`,
		`<svg><rect fill="color-mix(in srgb, color-mix(in hsl, red 25%, #000), var(--x, blue))"/></svg>`,
	}
	for _, payload := range good {
		out, ok := sanitizeMermaidSVG([]byte(payload), "flowchart")
		if !ok {
			t.Errorf("safe color-mix SVG rejected: %s", payload)
			continue
		}
		for _, marker := range []string{"url(relative", "expression(", "behavior:", "/*"} {
			if strings.Contains(out, marker) {
				t.Errorf("sanitized output contains %q for safe %s: %s", marker, payload, out)
			}
		}
	}
}

func TestSanitizeMermaidSVGRejectsUnsafePayloads(t *testing.T) {
	good := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 10" width="10" height="10"><path d="M0 0L1 1"/></svg>`)
	out, ok := sanitizeMermaidSVG(good, "flowchart")
	if !ok {
		t.Fatal("good SVG rejected")
	}
	if strings.Contains(out, "xmlns") {
		t.Errorf("default xmlns was not stripped: %s", out)
	}
	if !strings.Contains(out, "<title>Mermaid diagram (flowchart)</title>") {
		t.Errorf("accessible title missing: %s", out)
	}
	itself := []byte(`<svg viewBox="0 0 1 1"><title>Own</title></svg>`)
	out, ok = sanitizeMermaidSVG(itself, "")
	if !ok || strings.Contains(out, "<title>Mermaid diagram") || !strings.Contains(out, "<title>Own</title>") {
		t.Errorf("existing title handling wrong: ok=%v %s", ok, out)
	}
	for _, bad := range []string{
		`<svg><script>alert(1)</script></svg>`,
		`<svg onload="alert(1)"></svg>`,
		`<svg><a href="https://evil.test">x</a></svg>`,
		`<svg><image href="x.png"/></svg>`,
		`<svg><foreignObject><body>x</body></foreignObject></svg>`,
		`<svg><rect style="fill:url(https://evil.test/x)"/></svg>`,
		`<svg xmlns="http://evil.test/x"></svg>`,
		`<!DOCTYPE svg [<!ENTITY x "y">]><svg></svg>`,
		`<svg>`,
	} {
		if _, ok := sanitizeMermaidSVG([]byte(bad), "flowchart"); ok {
			t.Errorf("unsafe SVG accepted: %s", bad)
		}
	}
}
