package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/markdown"
)

func TestQuoteTextUsesMutedBaseTokens(t *testing.T) {
	const src = "> plain **bold** and `code`\n>\n> second\n\noutside\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	doc := markdown.Parse(src)
	f := &faces{a: a}
	line := "> plain **bold** and `code`"
	toks, _ := f.Tokens(0, line, nil)
	kinds := map[editor.TokenKind]bool{}
	for _, tk := range toks {
		kinds[tk.Kind] = true
	}
	if !kinds[editor.TokenComment] || !kinds[editor.TokenStrong] || !kinds[editor.TokenCode] {
		t.Fatalf("quote line token kinds %+v (tokens %+v)", kinds, toks)
	}
	blank, _ := f.Tokens(1, ">", nil)
	if len(blank) == 0 || blank[len(blank)-1].Kind != editor.TokenComment {
		t.Fatalf("blank quote line tokens %+v", blank)
	}
	out, _ := f.Tokens(4, "outside", nil)
	if len(out) != 0 {
		t.Fatalf("plain outside line has tokens %+v", out)
	}
	q := markdown.Parse("> ```go\n> var x = 1\n> ```\n")
	ql := quoteTextLines(q)
	for line := 0; line < len(ql); line++ {
		if ql[line] {
			t.Fatalf("quote code line %d marked muted", line)
		}
	}
	if doc.MarkRanges() != nil {
		t.Fatal("unexpected mark ranges")
	}
}

// Indented code inside a quote and the body of an unclosed unknown-language
// fence are code, not muted quote text.
func TestQuoteTextLinesExcludesCodeInContainer(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		lines int
	}{
		{"indented code in quote", ">     code\n", 2},
		{"open unknown fence in quote", "> ```text\n> code\n", 3},
		{"open known fence in quote", "> ```go\n> x := 1\n", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := markdown.Parse(tc.src)
			ql := quoteTextLines(q)
			if len(ql) != tc.lines {
				t.Fatalf("quoteTextLines(%q) = %v (len %d), want len %d", tc.src, ql, len(ql), tc.lines)
			}
			for line, marked := range ql {
				if marked {
					t.Errorf("line %d of %q marked muted: %v", line, tc.src, ql)
				}
			}
		})
	}
}
