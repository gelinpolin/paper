package shell_test

import (
	"math"
	"strings"
	"testing"
)

// Issue 14 defect 1: a top-level HTML block reserves exactly its own text
// line plus vertical margins, not an extra blank line.
func TestHTMLBlockHeightDoesNotDoubleCountText(t *testing.T) {
	const src = "<p>Hi</p>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("blocks = %+v, want 1", blocks)
	}
	const want = float32(16*1.45 + 32)
	if math.Abs(float64(blocks[0].Height-want)) > 0.01 {
		t.Fatalf("HTML block height = %v, want %v (one line + margins)", blocks[0].Height, want)
	}
}

// Issue 14 defect 3: <pre> preserves repeated spaces and newlines in native
// rendering.
func TestHTMLPreRendersWhitespaceAndNewlines(t *testing.T) {
	const src = "<pre>  a   b\n    c</pre>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "HTML" {
		t.Fatalf("blocks = %+v", blocks)
	}
	texts := joinedTexts(tr)
	if !strings.Contains(texts, "  a   b") || !strings.Contains(texts, "\n    c") {
		t.Fatalf("pre rendered texts = %q, want preserved spaces and newline", texts)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Editing an HTML block shows only its source, like a fenced code block:
// never the native rendered block plus the source at the same time.
func TestHTMLBlockEditingShowsSourceOnly(t *testing.T) {
	const src = "<details>\n<summary>summary</summary>\n\nbody\n\n</details>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "HTML" {
		t.Fatalf("outside the block blocks = %+v, want one HTML block", blocks)
	}
	inside := strings.Index(src, "summary")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("editing the block drew both source and native block: %+v", blocks)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "HTML" {
		t.Fatalf("leaving the block did not restore native rendering: %+v", blocks)
	}
}
