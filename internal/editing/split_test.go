package editing_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

func splitResult(t *testing.T, src string, caret int) (string, editor.Selection) {
	t.Helper()
	doc := markdown.Parse(src)
	edits, sel, ok := editing.SplitBlock(doc, editor.Selection{Anchor: caret, Head: caret})
	if !ok {
		t.Fatalf("SplitBlock refused caret %d in %q", caret, src)
	}
	if len(edits) != 1 {
		t.Fatalf("edits = %+v, want one", edits)
	}
	e := edits[0]
	if e.Start != e.End {
		t.Fatalf("edit replaces %d..%d, want an insertion", e.Start, e.End)
	}
	out := src[:e.Start] + e.Text + src[e.End:]
	if sel.Anchor != sel.Head || sel.Head < 0 || sel.Head > len(out) {
		t.Fatalf("selection %+v outside result %q", sel, out)
	}
	return out, sel
}

func TestSplitBlockParagraph(t *testing.T) {
	out, sel := splitResult(t, "abcdef", 3)
	if out != "abc\n\ndef" {
		t.Fatalf("split paragraph = %q", out)
	}
	if sel.Head != 5 {
		t.Fatalf("caret %d, want 5 at the second paragraph", sel.Head)
	}
	if !strings.HasPrefix(out[sel.Head:], "def") {
		t.Fatalf("caret is not at the second paragraph start: %q", out[sel.Head:])
	}
}

func TestSplitBlockAtLineEndOpensParagraph(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		caret int
		want  string
	}{
		{"line end with next line", "abc\nnext\n", 3, "abc\n\nnext\n"},
		{"eof with newline", "abc\n", 3, "abc\n\n"},
		{"eof without newline", "abc", 3, "abc\n\n"},
		{"empty line untouched", "\n", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == "" {
				doc := markdown.Parse(tc.src)
				if _, _, ok := editing.SplitBlock(doc, editor.Selection{Anchor: tc.caret, Head: tc.caret}); ok {
					t.Fatal("empty line was split")
				}
				return
			}
			out, sel := splitResult(t, tc.src, tc.caret)
			if out != tc.want {
				t.Fatalf("result %q, want %q", out, tc.want)
			}
			if sel.Head < len(tc.src) {
				// The caret is on a new empty line, not before existing text.
				line := 0
				for i := 0; i < sel.Head; i++ {
					if out[i] == '\n' {
						line++
					}
				}
				if line == 0 {
					t.Fatalf("caret %d stayed on the first line of %q", sel.Head, out)
				}
			}
		})
	}
}

func TestSplitBlockQuoteHeadingList(t *testing.T) {
	if out, sel := splitResult(t, "> abcdef", 5); out != "> abc\n\n> def" || out[sel.Head:] != "def" {
		t.Fatalf("quote split = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "## abcdef", 6); out != "## abc\n\n## def" || out[sel.Head:] != "def" {
		t.Fatalf("heading split = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "- abcdef", 5); out != "- abc\n\n- def" || out[sel.Head:] != "def" {
		t.Fatalf("list split = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "1. abcdef", 6); out != "1. abc\n\n2. def" || out[sel.Head:] != "def" {
		t.Fatalf("ordered split = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "- [ ] abcdef", 9); out != "- [ ] abc\n\n- [ ] def" || out[sel.Head:] != "def" {
		t.Fatalf("task split = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "> - abcdef", 7); out != "> - abc\n\n> - def" || out[sel.Head:] != "def" {
		t.Fatalf("quoted list split = %q caret %d", out, sel.Head)
	}
}

func TestSplitBlockFencedCode(t *testing.T) {
	const src = "```go title=x\nabcdef\n```\n"
	out, sel := splitResult(t, src, len("```go title=x\nabc"))
	const want = "```go title=x\nabc\n```\n```go title=x\ndef\n```\n"
	if out != want {
		t.Fatalf("code split =\n%q\nwant\n%q", out, want)
	}
	if out[sel.Head:] != "def\n```\n" {
		t.Fatalf("caret %d is not at the second code block: %q", sel.Head, out[sel.Head:])
	}

	const quoted = "> ```rust\n> let x = 1\n> ```\n"
	qout, qsel := splitResult(t, quoted, strings.Index(quoted, "x = 1"))
	qwant := "> ```rust\n> let \n> ```\n> ```rust\n> x = 1\n> ```\n"
	if qout != qwant {
		t.Fatalf("quoted code split =\n%q\nwant\n%q", qout, qwant)
	}
	if qout[qsel.Head:] != "x = 1\n> ```\n" {
		t.Fatalf("quoted caret %d is not at the second code block: %q", qsel.Head, qout[qsel.Head:])
	}

	const open = "```python\ndef f():\n    return 1\n"
	oout, _ := splitResult(t, open, strings.Index(open, "def ")+4)
	if !strings.Contains(oout, "\n```\n```python\n") {
		t.Fatalf("open fence split = %q", oout)
	}
}

func TestSplitBlockFenceLineOpensParagraphAfterBlock(t *testing.T) {
	const src = "```go\nx := 1\n```\n\ntail\n"
	out, sel := splitResult(t, src, 1) // on the opening fence line
	if !strings.HasPrefix(out, "```go\nx := 1\n```\n\n") {
		t.Fatalf("block changed: %q", out)
	}
	if !strings.HasSuffix(out, "tail\n") {
		t.Fatalf("tail lost: %q", out)
	}
	line := strings.Count(out[:sel.Head], "\n")
	if line != 3 {
		t.Fatalf("caret is on line %d, want an empty line after the block (line 3): %q", line, out)
	}
	if out[strings.LastIndex(out[:sel.Head], "\n")+1:sel.Head] != "" {
		t.Fatalf("caret did not land at the line start: %q", out[:sel.Head])
	}
}

func splitRefused(t *testing.T, src string, caret int) {
	t.Helper()
	doc := markdown.Parse(src)
	if edits, sel, ok := editing.SplitBlock(doc, editor.Selection{Anchor: caret, Head: caret}); ok {
		t.Fatalf("SplitBlock accepted caret %d in %q: edits %+v sel %+v", caret, src, edits, sel)
	}
}

// A setext heading keeps both halves valid: splitting its title duplicates the
// underline only between the two headings, and its underline is never cut.
func TestSplitBlockSetextHeading(t *testing.T) {
	if out, sel := splitResult(t, "Title\n=====\n", 5); out != "Title\n=====\n\n" || out[sel.Head:] != "\n" {
		t.Fatalf("setext line-end split = %q caret %d (tail %q)", out, sel.Head, out[sel.Head:])
	}
	if out, sel := splitResult(t, "Title\n=====\n", 11); out != "Title\n=====\n\n" || out[sel.Head:] != "\n" {
		t.Fatalf("setext underline-end split = %q caret %d (tail %q)", out, sel.Head, out[sel.Head:])
	}
	out, sel := splitResult(t, "Title\n=====\n", 2)
	const want = "Ti\n=====\n\ntle\n=====\n"
	if out != want {
		t.Fatalf("setext title split = %q, want %q", out, want)
	}
	if out[sel.Head:] != "tle\n=====\n" {
		t.Fatalf("setext title caret %d not at second heading: %q", sel.Head, out[sel.Head:])
	}
	if n := len(markdown.Parse(out).Outline()); n != 2 {
		t.Fatalf("setext split yielded %d headings: %q", n, out)
	}
	splitRefused(t, "Title\n=====\n", 8) // inside the underline

	if out, sel := splitResult(t, "> Title\n> =====\n", 4); out != "> Ti\n> =====\n\n> tle\n> =====\n" || out[sel.Head:] != "tle\n> =====\n" {
		t.Fatalf("quoted setext split = %q tail %q", out, out[sel.Head:])
	}
	if out, sel := splitResult(t, "- Title\n  =====\n", 4); out != "- Ti\n  =====\n\n- tle\n  =====\n" || out[sel.Head:] != "tle\n  =====\n" {
		t.Fatalf("listed setext split = %q tail %q", out, out[sel.Head:])
	}
}

// A caret inside a structural marker or container prefix is refused rather
// than splitting the marker itself.
func TestSplitBlockRefusesStructuralMarkers(t *testing.T) {
	for _, tc := range []struct {
		src   string
		caret int
	}{
		{"- abc\n", 1},
		{"1. abc\n", 1},
		{"- [ ] abc\n", 3},
		{"## abc\n", 2},
		{"> abc\n", 1},
		{"> # Head\n", 1},
		{"> # Head\n", 3},
		{"- # Head\n", 1},
		{"# Head\n", 1},
	} {
		splitRefused(t, tc.src, tc.caret)
	}
}

// Splitting inside a heading nested in a quote or list keeps both the
// container prefixes and the heading marker on the second block.
func TestSplitBlockHeadingInContainer(t *testing.T) {
	for _, tc := range []struct {
		src   string
		caret int
		want  string
		tail  string
	}{
		{"> # Head\n", 6, "> # He\n\n> # ad\n", "ad\n"},
		{"- # Head\n", 6, "- # He\n\n- # ad\n", "ad\n"},
		{"1. # Head\n", 6, "1. # H\n\n2. # ead\n", "ead\n"},
		{"> - # Head\n", 8, "> - # He\n\n> - # ad\n", "ad\n"},
		{"- > # Head\n", 8, "- > # He\n\n- > # ad\n", "ad\n"},
	} {
		out, sel := splitResult(t, tc.src, tc.caret)
		if out != tc.want || out[sel.Head:] != tc.tail {
			t.Errorf("split %q at %d = %q caret %d tail %q, want %q tail %q", tc.src, tc.caret, out, sel.Head, out[sel.Head:], tc.want, tc.tail)
		}
	}
}

// Cmd/Ctrl+Enter at the end of an unclosed fence first writes the closing
// fence, then opens a paragraph line in the same container.
func TestSplitBlockOpenFenceClosesAndOpensParagraph(t *testing.T) {
	for _, caret := range []int{1, 12, 13} {
		out, sel := splitResult(t, "```go\nx := 1\n", caret)
		const want = "```go\nx := 1\n```\n\n"
		if out != want {
			t.Fatalf("open fence caret %d = %q, want %q", caret, out, want)
		}
		if out[sel.Head:] != "\n" || strings.Count(out[:sel.Head], "\n") != 3 {
			t.Fatalf("open fence caret %d landed at %d tail %q", caret, sel.Head, out[sel.Head:])
		}
		doc := markdown.Parse(out)
		found := false
		for _, n := range doc.Nodes() {
			if n.Kind == markdown.CodeBlock {
				if n.Open {
					t.Fatalf("open fence caret %d left the block open: %q", caret, out)
				}
				found = true
			}
		}
		if !found {
			t.Fatalf("open fence caret %d lost the code block: %q", caret, out)
		}
	}
	if out, sel := splitResult(t, "> ```go\n> x := 1\n", 3); out != "> ```go\n> x := 1\n> ```\n> \n" ||
		out[sel.Head:] != "\n" || out[strings.LastIndex(out[:sel.Head], "\n")+1:sel.Head] != "> " {
		t.Fatalf("quoted open fence = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "- ```go\n  x := 1\n", 3); out != "- ```go\n  x := 1\n  ```\n  \n" ||
		out[sel.Head:] != "\n" || out[strings.LastIndex(out[:sel.Head], "\n")+1:sel.Head] != "  " {
		t.Fatalf("listed open fence = %q caret %d", out, sel.Head)
	}
}

// Paragraphs opened after a closed code block keep its quote/list container
// prefix, and splitting code inside a list keeps continuation indentation.
func TestSplitBlockCodeContainerPrefixes(t *testing.T) {
	if out, sel := splitResult(t, "> ```go\n> x := 1\n> ```\n", 2); out != "> ```go\n> x := 1\n> ```\n> \n" ||
		out[sel.Head:] != "\n" || out[strings.LastIndex(out[:sel.Head], "\n")+1:sel.Head] != "> " {
		t.Fatalf("quoted fence-line split = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "- ```go\n  x := 1\n  ```\n", 2); out != "- ```go\n  x := 1\n  ```\n  \n" ||
		out[sel.Head:] != "\n" || out[strings.LastIndex(out[:sel.Head], "\n")+1:sel.Head] != "  " {
		t.Fatalf("listed fence-line split = %q caret %d", out, sel.Head)
	}
	if out, sel := splitResult(t, "- ```go\n  x := 1\n  ```\n", 11); out != "- ```go\n  x\n  ```\n  ```go\n   := 1\n  ```\n" || out[sel.Head:] != " := 1\n  ```\n" {
		t.Fatalf("listed code split = %q caret tail %q", out, out[sel.Head:])
	}
}
