package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func fencedCodeNode(t *testing.T, src string) markdown.Node {
	t.Helper()
	d := markdown.Parse(src)
	for _, n := range d.Nodes() {
		if n.Kind == markdown.CodeBlock {
			return n
		}
	}
	t.Fatalf("no code block node in %q", src)
	return markdown.Node{}
}

// CodeLines records each fenced content line's source start so the shell can
// tokenize the source slice without copying code bytes into the node. Fence
// lines are excluded; container prefixes and fence indentation are stripped;
// blank lines and open fences stay aligned.
func TestCodeLinesOffsets(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		want  []string
		lines []int // source lines holding the want entries
	}{
		{
			name:  "plain with info and blank line",
			src:   "```go title=x\nx := 1\n// 中文\n\n```\n",
			want:  []string{"x := 1", "// 中文", ""},
			lines: []int{1, 2, 3},
		},
		{
			name:  "tilde fence",
			src:   "~~~python\nprint(1)\n~~~\n",
			want:  []string{"print(1)"},
			lines: []int{1},
		},
		{
			name:  "quote",
			src:   "> ```rust\n> // c\n> let x = 1;\n> ```\n\nafter\n",
			want:  []string{"// c", "let x = 1;"},
			lines: []int{1, 2},
		},
		{
			name:  "list",
			src:   "- item\n\n  ```go\n  x := 1\n  ```\n\n",
			want:  []string{"x := 1"},
			lines: []int{3},
		},
		{
			name:  "quote in list",
			src:   "> - item\n>\n>   ```go\n>   x := 1\n>   ```\n",
			want:  []string{"x := 1"},
			lines: []int{3},
		},
		{
			name:  "quote with blank line",
			src:   "> ```go\n> x := 1\n>\n> y := 2\n> ```\n",
			want:  []string{"x := 1", "", "y := 2"},
			lines: []int{1, 2, 3},
		},
		{
			name:  "open fence",
			src:   "a\n\n```go\nfunc f() {\n",
			want:  []string{"func f() {"},
			lines: []int{3},
		},
		{
			name: "empty fence",
			src:  "```go\n```\n",
		},
		{
			name:  "no language",
			src:   "```\nplain\n```\n",
			want:  []string{"plain"},
			lines: []int{1},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			n := fencedCodeNode(t, tc.src)
			if len(n.CodeLines) != len(tc.want) {
				t.Fatalf("CodeLines %v, want %d entries for %q", n.CodeLines, len(tc.want), tc.want)
			}
			for i, off := range n.CodeLines {
				line := d.LineOf(off)
				if line != tc.lines[i] {
					t.Errorf("entry %d is on line %d, want %d", i, line, tc.lines[i])
				}
				if off < 0 || off > len(tc.src) {
					t.Fatalf("entry %d offset %d is outside the source", i, off)
				}
				if got := tc.src[off:d.LineTextEnd(line)]; got != tc.want[i] {
					t.Errorf("entry %d slices %q, want %q", i, got, tc.want[i])
				}
			}
		})
	}
}

// Indented code blocks are not fenced nodes and carry no code line starts.
func TestIndentedCodeLinesStayUnrecorded(t *testing.T) {
	d := markdown.Parse("    x := 1\n")
	if len(d.Nodes()) != 0 {
		t.Fatalf("indented code produced nodes: %+v", d.Nodes())
	}
}

// A fence inside a list whose content starts inside a partly consumed tab
// cannot be mapped back byte-for-byte; the block keeps no code-line offsets
// so the shell leaves it plain rather than coloring shifted text.
func TestCodeLinesPaddedTabFallback(t *testing.T) {
	for _, src := range []string{
		"- item\n\n\t```go\n\tx := 1\n\t```\n",
		"- item\n\n \t```go\n \tx := 1\n \t```\n",
	} {
		d := markdown.Parse(src)
		n := fencedCodeNode(t, src)
		if len(n.CodeLines) != 0 {
			t.Errorf("padded line offsets %v for %q, want none", n.CodeLines, src)
		}
		if d.Src() != src {
			t.Errorf("source changed to %q", d.Src())
		}
	}
}
