package shell_test

import (
	"strings"
	"testing"
)

// Inline HTML with CSS in a Markdown paragraph renders as a measured native
// inline object, hides only that span's source, and reveals when edited.
func TestHTMLCSSInlineSpanRendersAndReveals(t *testing.T) {
	const src = "before <span style=\"color: red; font-weight: bold;\">hi</span> after\n"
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
				t.Fatalf("inline replacement = %+v, want a measured native object", r)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("replacements = %+v, want the styled span hidden as one object", a.State().Replacements())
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
			t.Fatalf("caret inside the span kept the inline object: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed the source to %q", got)
	}
}
