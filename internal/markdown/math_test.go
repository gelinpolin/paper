package markdown_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// Display math blocks carry their exact full-line range and the parser's TeX
// lines (delimiters and container prefixes stripped); an unclosed block is
// reported Open so the projection can keep it as source.
func TestMathBlockNodes(t *testing.T) {
	for _, tc := range []struct {
		name     string
		src      string
		wantCode string
		wantOpen bool
		wantEnd  int
	}{
		{"single dollar line", "$$ x + y $$\n", "x + y", false, len("$$ x + y $$\n")},
		{"multiline dollar", "$$\nx + y\n$$\n", "x + y", false, len("$$\nx + y\n$$\n")},
		{"bracket", "\\[\na_1\n\\]\n", "a_1", false, len("\\[\na_1\n\\]\n")},
		{"with trailing para", "$$\nx\n$$\n\nafter\n", "x", false, len("$$\nx\n$$\n")},
		{"open at EOF", "$$\nx + y", "x + y", true, len("$$\nx + y")},
		{"CRLF", "$$\r\nx\r\n$$\r\n", "x", false, len("$$\r\nx\r\n$$\r\n")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			ns := nodesOf(d, markdown.MathBlock)
			if len(ns) != 1 {
				t.Fatalf("math blocks = %d, want 1: %+v", len(ns), ns)
			}
			n := ns[0]
			if n.Start != 0 || n.End != tc.wantEnd || n.Code != tc.wantCode || n.Open != tc.wantOpen {
				t.Fatalf("node = start %d end %d code %q open %v; want end %d code %q open %v\nsrc=%q",
					n.Start, n.End, n.Code, n.Open, tc.wantEnd, tc.wantCode, tc.wantOpen, tc.src[n.Start:n.End])
			}
		})
	}
}

// Inline math records its delimiter-inclusive range, stripped TeX body and
// display flag; single-dollar math follows the parser's currency heuristics.
func TestInlineMathNodes(t *testing.T) {
	const src = "text $x^2 + y$ and \\(a+b\\) and $$c$$ here\n"
	d := markdown.Parse(src)
	ns := nodesOf(d, markdown.Math)
	if len(ns) != 3 {
		t.Fatalf("inline math = %d, want 3: %+v", len(ns), ns)
	}
	want := []struct {
		slice   string
		code    string
		display bool
	}{
		{"$x^2 + y$", "x^2 + y", false},
		{"\\(a+b\\)", "a+b", false},
		{"$$c$$", "c", true},
	}
	for i, w := range want {
		n := ns[i]
		if got := src[n.Start:n.End]; got != w.slice || n.Code != w.code || n.Display != w.display {
			t.Fatalf("inline[%d] = %q code %q display %v; want %q code %q display %v",
				i, got, n.Code, n.Display, w.slice, w.code, w.display)
		}
	}
	// Currency-looking dollars stay text.
	cur := "Price $5 and $10 today.\n"
	if got := nodesOf(markdown.Parse(cur), markdown.Math); len(got) != 0 {
		t.Fatalf("currency parsed as math: %+v", got)
	}
	// Escaped delimiter stays literal.
	if got := nodesOf(markdown.Parse("cost \\$5 and \\$6\n"), markdown.Math); len(got) != 0 {
		t.Fatalf("escaped dollars parsed as math: %+v", got)
	}
}

// CJK text around and inside a formula keeps byte-exact source ranges and
// the stripped TeX body as written.
func TestMathCJKOffsets(t *testing.T) {
	const src = "前言 $x^2 + 中文$ 后记\n"
	d := markdown.Parse(src)
	ns := nodesOf(d, markdown.Math)
	if len(ns) != 1 {
		t.Fatalf("math nodes = %+v, want 1", ns)
	}
	n := ns[0]
	start := strings.Index(src, "$")
	end := start + len("$x^2 + 中文$")
	if n.Start != start || n.End != end || n.Code != "x^2 + 中文" {
		t.Fatalf("CJK math node = start %d end %d code %q; want %d..%d code %q",
			n.Start, n.End, n.Code, start, end, "x^2 + 中文")
	}
}

func TestMathInTableCellsStaysParsed(t *testing.T) {
	// Table cells are parsed through the same inline parser, so the wrapper
	// records the node; the shell decides to show cell math as its source.
	src := "| formula |\n| --- |\n| $x^2$ |\n"
	d := markdown.Parse(src)
	if got := nodesOf(d, markdown.Math); len(got) != 1 || got[0].Code != "x^2" {
		t.Fatalf("table inline math = %+v", got)
	}
	if !strings.Contains(src, "$x^2$") {
		t.Fatal("test source changed")
	}
}
