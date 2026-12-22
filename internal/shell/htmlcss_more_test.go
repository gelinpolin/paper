package shell_test

import (
	"strings"
	"testing"
)

func TestHTMLCSSMoreSelectorsImportantRender(t *testing.T) {
	const src = `<style>
p { color: green !important; font-family: Menlo, monospace; }
div > p:first-child { color: red; }
p[data-role~="x"] { font-weight: bold; }
h2 + p { font-size: 20px; }
p:hover { color: pink; }
@media screen { p { color: black; } }
</style>

<div><p data-role="x">First &amp; Rich</p><p>Second</p><h2>H</h2><p>Third</p></div>
`
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	blocks := a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Label != "HTML" || blocks[0].Height <= 0 {
		t.Fatalf("blocks = %+v, want one native HTML block", blocks)
	}
	texts := joinedTexts(tr)
	for _, want := range []string{"First & Rich", "Second", "H", "Third"} {
		if !strings.Contains(texts, want) {
			t.Errorf("rendered texts = %q, missing %q", texts, want)
		}
	}
	if strings.Contains(texts, "p:hover") || strings.Contains(texts, "@media") {
		t.Fatalf("style source leaked into preview: %q", texts)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

func TestHTMLCSSInlineBorderFontFamilyRendersAndReveals(t *testing.T) {
	const src = "before <span style=\"border: 2px solid red; font-family: Menlo; color: blue\">hi</span> after\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	start := strings.Index(src, "<span")
	end := strings.Index(src, "</span>") + len("</span>")
	found := false
	for _, r := range a.State().Replacements() {
		if r.Start == start && r.End == end {
			if r.Content == nil || r.Width <= 0 || !strings.Contains(r.Label, "HTML inline") {
				t.Fatalf("inline replacement = %+v, want measured native object", r)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("replacements = %+v, want styled span hidden", a.State().Replacements())
	}
	if texts := joinedTexts(tr); !strings.Contains(texts, "hi") {
		t.Fatalf("rendered texts = %q, missing hi", texts)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
	inside := strings.Index(src, "hi")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	for _, r := range a.State().Replacements() {
		if r.Start == start && r.End == end {
			t.Fatalf("caret inside span kept inline object: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed source to %q", got)
	}
}
