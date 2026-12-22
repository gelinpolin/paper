package projection_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// Inline HTML in a Markdown paragraph with an inline style becomes a styled
// inline descriptor while the caret is away, and reveals ordinary inline
// tags/text when the caret touches it.
func TestHTMLCSSInlineSpanProjection(t *testing.T) {
	const src = "before <span style=\"color: red; font-weight: bold;\">hi</span> after\n"
	res := projection.Build(markdown.Parse(src), []projection.Selection{{Anchor: len(src), Head: len(src)}}, projection.RevealSpan)
	if len(res.HTMLInlines) != 1 {
		t.Fatalf("inline descriptors = %+v, want 1", res.HTMLInlines)
	}
	hi := res.HTMLInlines[0]
	start := strings.Index(src, "<span")
	end := strings.Index(src, "</span>") + len("</span>")
	if hi.Start != start || hi.End != end || hi.Tag != "span" {
		t.Fatalf("descriptor range = %d..%d, want %d..%d", hi.Start, hi.End, start, end)
	}
	span := htmlTag(hi.Root, "span")
	if span == nil || span.Style.Color.R != 255 || span.Style.FontWeight != 700 {
		t.Fatalf("span style = %+v", span)
	}
	found := false
	for _, r := range res.Replacements {
		if r.Start == start && r.End == end {
			found = true
		}
	}
	if !found {
		t.Fatalf("replacements = %+v, want the whole span hidden", res.Replacements)
	}
	// Caret inside the span reveals it as ordinary inline HTML tags.
	inside := strings.Index(src, "hi")
	res = projection.Build(markdown.Parse(src), []projection.Selection{{Anchor: inside, Head: inside}}, projection.RevealSpan)
	if len(res.HTMLInlines) != 0 {
		t.Fatalf("caret inside left inline descriptors %+v", res.HTMLInlines)
	}
	if got := markdown.Parse(src).Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// A CSS rule from a <style> block can style an inline HTML element in a
// Markdown paragraph too.
func TestHTMLCSSInlineSpanRuleProjection(t *testing.T) {
	const src = "<style>\n.hi { color: #d33; }\n</style>\n\nbefore <span class=\"hi\">hi</span> after\n"
	res := projection.Build(markdown.Parse(src), []projection.Selection{{Anchor: len(src), Head: len(src)}}, projection.RevealSpan)
	if len(res.HTMLInlines) != 1 {
		t.Fatalf("inline descriptors = %+v, want 1", res.HTMLInlines)
	}
	span := htmlTag(res.HTMLInlines[0].Root, "span")
	if span == nil || span.Style.Color.R != 0xdd || span.Style.Color.G != 0x33 {
		t.Fatalf("span style = %+v", span)
	}
}

// Issue 14 defect 2: inline HTML spans inside a heading or Markdown strong
// carry that context and do not get a forced 16px/400 style of their own;
// explicit CSS still overrides the surrounding typography.
func TestHTMLCSSInlineSpanContextAndNoForcedTypography(t *testing.T) {
	const src = "# Hello <span style=\"color: red\">world</span>\n\n**a <span style=\"color: red\">b</span> c**\n"
	res := projection.Build(markdown.Parse(src), []projection.Selection{{Anchor: len(src), Head: len(src)}}, projection.RevealSpan)
	if len(res.HTMLInlines) != 2 {
		t.Fatalf("inline descriptors = %+v, want 2", res.HTMLInlines)
	}
	headingSpan := res.HTMLInlines[0]
	if headingSpan.HeadingLevel != 1 {
		t.Fatalf("heading span level = %d, want 1", headingSpan.HeadingLevel)
	}
	hs := htmlTag(headingSpan.Root, "span")
	if hs == nil || hs.Style.HasFontSize() || hs.Style.HasFontWeight() {
		t.Fatalf("heading span forced typography: %+v", hs)
	}
	if !hs.Style.Color.Set || hs.Style.Color.R != 255 {
		t.Fatalf("heading span color = %+v, want red", hs.Style.Color)
	}
	strongSpan := res.HTMLInlines[1]
	if strongSpan.Context&projection.Bold == 0 {
		t.Fatalf("strong span context = %v, want bold", strongSpan.Context)
	}
	ss := htmlTag(strongSpan.Root, "span")
	if ss == nil || ss.Style.HasFontSize() || ss.Style.HasFontWeight() {
		t.Fatalf("strong span forced typography: %+v", ss)
	}
	// Explicit CSS overrides surrounding typography.
	const explicit = "# Hello <span style=\"font-size: 20px; font-weight: 300\">world</span>\n"
	res = projection.Build(markdown.Parse(explicit), []projection.Selection{{Anchor: len(explicit), Head: len(explicit)}}, projection.RevealSpan)
	if len(res.HTMLInlines) != 1 {
		t.Fatalf("explicit inline descriptors = %+v", res.HTMLInlines)
	}
	es := htmlTag(res.HTMLInlines[0].Root, "span")
	if es == nil || !es.Style.HasFontSize() || es.Style.FontSize.Value != 20 ||
		!es.Style.HasFontWeight() || es.Style.FontWeight != 300 {
		t.Fatalf("explicit CSS style = %+v", es)
	}
}
