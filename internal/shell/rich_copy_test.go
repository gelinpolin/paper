package shell_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// Cmd+C copies what the preview shows for every shipped construct, and
// Cmd+Shift+C always copies the selected source bytes. A selection that cuts
// through a construct keeps its syntax in both modes.
func TestCopyRenderedAndSourceAcrossConstructs(t *testing.T) {
	const table = "| a | b |\n|---|---|\n| c | d |\n"
	const quotedTable = "> | a | b |\n> |---|---|\n> | c | d |\n"
	const cjkTable = "| 标题 | **粗体** |\n|---|---|\n| 值 | `code` |\n"
	for _, tc := range []struct {
		name       string
		src        string
		start, end int
		rendered   string
	}{
		{"heading", "# Title\n", 0, 8, "Title\n"},
		{"heading with closing hashes", "## H2 ##\n", 0, 9, "H2\n"},
		{"setext heading", "Title\n===\n", 0, 10, "Title\n"},
		{"unordered list", "- a\n- b\n", 0, 8, "• a\n• b\n"},
		{"ordered list keeps its numbers", "1. a\n2. b\n", 0, 10, "1. a\n2. b\n"},
		{"quote", "> q\n> > q2\n", 0, 11, "│ q\n│ │ q2\n"},
		{"task list", "- [ ] t\n- [x] d\n", 0, 16, "☐ t\n☑ d\n"},
		{"thematic break", "***\n", 0, 4, ""},
		// A table is one whole-line marker in the projection, so its rendered
		// copy is its cells as TSV: header and body rows, tabs between cells,
		// newlines between rows, the source spelling of each cell.
		{"table", table, 0, len(table), "a\tb\nc\td\n"},
		{"table at eof without a newline", table[:len(table)-1], 0, len(table) - 1, "a\tb\nc\td"},
		{"table in a quote", quotedTable, 0, len(quotedTable), "a\tb\nc\td\n"},
		{"table with cjk and inline markup", cjkTable, 0, len(cjkTable), "标题\t**粗体**\n值\t`code`\n"},
		{"table with empty cells", "| a |  |\n|---|---|\n|  | b |\n", 0, 28, "a\t\n\tb\n"},
		{"partial table keeps source", table, 0, 5, "| a |"},
		{"fenced code keeps its code", "```go\nx := 1\n```\n", 0, 17, "x := 1\n"},
		// A Mermaid block's rendered copy keeps the whole fenced source, so the
		// diagram can be pasted into another Mermaid-aware editor; a quote's
		// prefix stays as written too.
		{"mermaid block", "```mermaid\ngraph TD\nA-->B\n```\n", 0, len("```mermaid\ngraph TD\nA-->B\n```\n"), "```mermaid\ngraph TD\nA-->B\n```\n"},
		{"mermaid block in a quote", "> ```mermaid\n> graph TD\n> ```\n", 0, len("> ```mermaid\n> graph TD\n> ```\n"), "> ```mermaid\n> graph TD\n> ```\n"},
		{"partial mermaid keeps source", "```mermaid\ngraph TD\n```\n", 0, 15, "```mermaid\ngrap"},
		// A block image's syntax is not a marker in the parse, so the
		// rendered copy keeps the Markdown source rather than inventing an
		// image for a text-only clipboard.
		{"block image", "![alt](pic.png)\n", 0, 16, "![alt](pic.png)\n"},
		{"inline html", "<kbd>K</kbd>\n", 0, 13, "K\n"},
		{"raw html block stays source", "<div>\nx\n</div>\n", 0, 15, "<div>\nx\n</div>\n"},
		{"inline comment", "a <!-- c --> b\n", 0, 15, "a  b\n"},
		{"block comment", "<!-- c -->\n", 0, 11, ""},
		{"two-space hard break", "a  \nb\n", 0, 6, "a\nb\n"},
		{"backslash hard break", "a\\\nb\n", 0, 5, "a\nb\n"},
		{"entities", "&amp; &copy;\n", 0, 13, "& ©\n"},
		{"inline link", "[x](https://a)\n", 0, 15, "x\n"},
		{"angle autolink", "<https://a>\n", 0, 12, "https://a\n"},
		{"bare autolink", "https://a\n", 0, 10, "https://a\n"},
		{"partial inline link keeps source", "[x](https://a)\n", 0, 5, "[x](h"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := shell.New(document.New("t.md", tc.src))
			tr := ui.NewTester(a.Mount, 900, 700)
			t.Cleanup(tr.Close)
			a.Apply()
			tr.Frame()

			a.State().Select(tc.start, tc.end)
			tr.Key(ui.Cmd, ui.KeyC)
			if got := tr.Clipboard(); got != tc.rendered {
				t.Fatalf("Cmd+C copied %q, want %q", got, tc.rendered)
			}

			a.State().Select(tc.start, tc.end)
			tr.Key(ui.Cmd|ui.Shift, ui.KeyC)
			if got, want := tr.Clipboard(), tc.src[tc.start:tc.end]; got != want {
				t.Fatalf("Cmd+Shift+C copied %q, want the source %q", got, want)
			}
			if got := a.Document().Buffer().String(); got != tc.src {
				t.Fatalf("copying changed the source to %q", got)
			}
		})
	}
}
