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
