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
		if elapsed := time.Since(start); elapsed > 3*time.Second {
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
