package editing_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

func rendered(src string) string {
	doc := markdown.Parse(src)
	return editing.RenderedText(doc, src, 0, len(src))
}

func TestRenderedCopyExtensions(t *testing.T) {
	const fnSrc = "A[^n] B[^n] C[^m].\n\n[^n]: first line\n    continuation\n\n[^m]: 中文\n"
	got := rendered(fnSrc)
	want := "A[1] B[1] C[2].\n\n1. first line\n    continuation\n\n2. 中文\n"
	if got != want {
		t.Fatalf("rendered footnotes = %q, want %q", got, want)
	}
	// Selecting through a reference keeps its source syntax.
	doc := markdown.Parse(fnSrc)
	if part := editing.RenderedText(doc, fnSrc, 1, 4); part != "[^n" {
		t.Fatalf("partial reference = %q", part)
	}
	// Unreferenced definitions render a neutral bullet rather than a number.
	const unref = "[^u]: alone\n"
	if got := rendered(unref); got != "• alone\n" {
		t.Fatalf("unreferenced definition = %q", got)
	}
	// CJK labels, CRLF and a duplicate label number once.
	const cjk = "前[^注]后[^注]\r\n\r\n[^注]: 内容\r\n"
	if got := rendered(cjk); got != "前[1]后[1]\r\n\r\n1. 内容\r\n" {
		t.Fatalf("CJK rendered copy = %q", got)
	}
}

func TestRenderedCopyAlerts(t *testing.T) {
	const src = "> [!NOTE]\n> Body **bold**\n"
	if got := rendered(src); got != "│ Note\n│ Body bold\n" {
		t.Fatalf("rendered alert = %q", got)
	}
	const unknown = "> [!FOO]\n> Body\n"
	if got := rendered(unknown); got != "│ [!FOO]\n│ Body\n" {
		t.Fatalf("rendered unknown quote = %q", got)
	}
	// A selection cutting the alert token keeps the source marker.
	doc := markdown.Parse(src)
	if part := editing.RenderedText(doc, src, 0, 6); part != "> [!NO" {
		t.Fatalf("partial alert = %q", part)
	}
}

func TestRenderedCopyUnnumberedFootnotes(t *testing.T) {
	// Unreferenced definitions and references inside them are unnumbered:
	// preview shows "*" for the reference and "•" for the definition, and
	// rendered copy matches.
	const unref = "[^a]: see[^b]\n\n[^b]: B\n"
	if got := rendered(unref); got != "• see*\n\n• B\n" {
		t.Fatalf("rendered unnumbered footnotes = %q, want %q", got, "• see*\n\n• B\n")
	}
	// Duplicate definitions: first is numbered, duplicate and its reference
	// stay unnumbered; normal numbered references keep [n].
	const dup = "x[^a]\n\n[^a]: first[^b]\n\n[^a]: dup[^b]\n\n[^b]: B\n"
	if got := rendered(dup); got != "x[1]\n\n1. first[2]\n\n• dup*\n\n2. B\n" {
		t.Fatalf("rendered duplicate footnotes = %q", got)
	}
}

func TestRenderedCopyKeepsFrontMatterAndTOCSource(t *testing.T) {
	const src = "---\ntitle: Keep\n---\n\n[TOC]\n\nH\n"
	if got := rendered(src); got != src {
		t.Fatalf("rendered copy changed front matter/TOC: %q", got)
	}
	const withHeading = "---\ntitle: Keep\n---\n\n[TOC]\n\n# H\n"
	if got := rendered(withHeading); got != src {
		t.Fatalf("rendered copy with heading = %q", got)
	}
	// A footnote reference in a heading is still rendered in the label only
	// when the heading is complete; whole-document copy renders the reference.
	const inHeading = "# Title[^a]\n\n[^a]: note\n"
	if got := rendered(inHeading); got != "Title[1]\n\n1. note\n" {
		t.Fatalf("heading footnote rendered copy = %q", got)
	}
	// Tables keep their TSV rendering and do not lose surrounding footnotes.
	const withTable = "| h |\n| - |\n| c |\n\nref[^a]\n\n[^a]: n\n"
	got := rendered(withTable)
	if !strings.Contains(got, "h\nc\n") || !strings.Contains(got, "ref[1]") || !strings.Contains(got, "1. n") {
		t.Fatalf("table + footnote rendered copy = %q", got)
	}
}
