package editing_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

func TestRenderedText(t *testing.T) {
	for _, tc := range []struct {
		name       string
		src        string
		start, end int
		want       string
	}{
		{"strong", "A **bold** word.", 2, 10, "bold"},
		{"emphasis", "*it* ok", 0, 4, "it"},
		{"strikethrough", "~~gone~~", 0, 8, "gone"},
		{"single-tilde strikethrough", "~gone~", 0, 6, "gone"},
		{"strikethrough cjk", "~~删除~~", 0, 10, "删除"},
		{"partial strikethrough keeps markers", "~~gone~~", 0, 4, "~~go"},
		{"code", "`c` x", 0, 3, "c"},
		{"link", "[x](https://a)", 0, len("[x](https://a)"), "x"},
		{"heading", "# Title", 0, 7, "Title"},
		{"bullet", "- a", 0, 3, "• a"},
		{"task item", "- [ ] t", 0, 7, "☐ t"},
		{"checked task item", "- [x] t", 0, 7, "☑ t"},
		{"quote", "> q\n", 0, 4, "│ q\n"},
		{"nested quote", "> > q\n", 0, 6, "│ │ q\n"},
		{"setext heading", "Title\n===\n", 0, 10, "Title\n"},
		{"thematic break", "***\n", 0, 4, ""},
		{"rule in a list item", "- ***\n", 0, 6, ""},
		{"rule in a task item", "- [ ] ***\n", 0, 10, ""},
		{"partial keeps markers", "**bold**", 0, 4, "**bo"},
		{"plain", "hello", 1, 4, "ell"},
		{"cjk", "**粗体**", 0, 10, "粗体"},
		// K2b: a selected tag or comment is syntax, not text, and left out
		// of the rendered copy. A tag whose visible effect stays source
		// copies as written, like any other text.
		{"inline html", "<kbd>Ctrl</kbd>", 0, 15, "Ctrl"},
		{"two inline tags", "<sup>上标</sup>", 0, 17, "上标"},
		{"inline comment", "a <!-- c --> b", 0, 14, "a  b"},
		{"block comment", "<!-- c -->\n", 0, 11, ""},
		{"source html image", `<img src="x.png">`, 0, 17, `<img src="x.png">`},
		{"two-space hard break", "a  \nb", 0, 5, "a\nb"},
		{"backslash hard break", "a\\\nb", 0, 4, "a\nb"},
		{"two-space hard break in a quote", "> a  \n> b\n", 2, 6, "a\n"},
		{"backslash hard break in a quote", "> a\\\n> b\n", 2, 5, "a\n"},
		{"entity", "&amp;", 0, 5, "&"},
		{"entity in strong", "**&amp;**", 0, 9, "&"},
		{"partial entity keeps source", "&amp;", 0, 3, "&am"},
		// An autolink label is the raw URL, not decoded text; copying it keeps
		// the source spelling that the click destination also uses.
		{"angle autolink entity", "<https://example.com/?a=1&amp;b=2>\n", 1, 33,
			"https://example.com/?a=1&amp;b=2"},
		{"angle autolink whole", "<https://example.com/?a=1&amp;b=2>\n", 0, 35,
			"https://example.com/?a=1&amp;b=2\n"},
		{"bare autolink entity", "https://example.com/?a=1&amp;b=2\n", 0, 33,
			"https://example.com/?a=1&amp;b=2\n"},
		// A source-only subtree copies as source: no tag or entity in it was
		// hidden by the projection.
		{"svg source", "a <svg><rect/><text>T</text></svg> b\n", 0, 37,
			"a <svg><rect/><text>T</text></svg> b\n"},
		{"picture source", `a <picture><source srcset="x"><img src="y"></picture> b` + "\n", 0, 56,
			`a <picture><source srcset="x"><img src="y"></picture> b` + "\n"},
		{"object source", `a <object><param name="x"></object> b` + "\n", 0, 38,
			`a <object><param name="x"></object> b` + "\n"},
		// A link reference definition's own marker carries the line's
		// newline, so a selection of the line alone cuts through it and
		// keeps the source. Selecting the newline too hides it with the
		// line, as the preview does.
		{"definition line without its newline", "[ref]: https://example.com\n", 0, 26,
			"[ref]: https://example.com"},
		{"definition line with its newline", "[ref]: https://example.com\n", 0, 27, ""},
		// A definition at the end of the source has no newline to carry,
		// so its whole line is inside a selection of that line.
		{"definition at eof", "[ref]: https://example.com", 0, 26, ""},
		// A heading's closing hashes sit after the block, so a selection
		// that stops at the heading's text keeps them.
		{"heading up to its closing hashes", "## H2 ##", 0, 5, "H2"},
		{"heading whole", "## H2 ##", 0, 8, "H2"},
		{"cjk heading up to its closing hashes", "## 标题 ##", 0, 12, "标题"},
		{"cjk definition line without its newline", "[参考]: https://example.com/中文\n", 0, 36,
			"[参考]: https://example.com/中文"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := markdown.Parse(tc.src)
			if got := editing.RenderedText(doc, tc.src, tc.start, tc.end); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// The filter across every construct the app ships: a whole selection loses the
// construct's markers, and a selection that cuts one keeps the source bytes. A
// table is one whole-line marker in the projection, so its rendered copy is
// its cells as TSV rather than the hidden source. A block image's Markdown is
// not a marker, so it stays in the rendered copy.
func TestRenderedTextShippedConstructs(t *testing.T) {
	const table = "| a | b |\n|---|---|\n| c | d |\n"
	const quoted = "> | a | b |\n> |---|---|\n> | c | d |\n"
	const listed = "- | a | b |\n  |---|---|\n  | c | d |\n"
	for _, tc := range []struct {
		name       string
		src        string
		start, end int
		want       string
	}{
		{"heading", "# Title\n", 0, 8, "Title\n"},
		{"heading with closing hashes", "## H2 ##\n", 0, 9, "H2\n"},
		{"setext heading", "Title\n===\n", 0, 10, "Title\n"},
		{"unordered list", "- a\n- b\n", 0, 8, "• a\n• b\n"},
		{"ordered list keeps its numbers", "1. a\n2. b\n", 0, 10, "1. a\n2. b\n"},
		{"quote", "> q\n> > q2\n", 0, 11, "│ q\n│ │ q2\n"},
		{"task list", "- [ ] t\n- [x] d\n", 0, 16, "☐ t\n☑ d\n"},
		{"thematic break", "***\n", 0, 4, ""},
		{"table", table, 0, len(table), "a\tb\nc\td\n"},
		{"table at eof without a newline", table[:len(table)-1], 0, len(table) - 1, "a\tb\nc\td"},
		{"table with only a header row", "| a | b |\n|---|---|\n", 0, 20, "a\tb\n"},
		{"table in a quote keeps its cells", quoted, 0, len(quoted), "a\tb\nc\td\n"},
		{"table in a list keeps its cells", listed, 0, len(listed), "a\tb\nc\td\n"},
		{"table with cjk and inline markup", "| 标题 | **粗体** |\n|---|---|\n| 值 | `code` |\n",
			0, len("| 标题 | **粗体** |\n|---|---|\n| 值 | `code` |\n"), "标题\t**粗体**\n值\t`code`\n"},
		{"table with empty cells", "| a |  |\n|---|---|\n|  | b |\n", 0, 28, "a\t\n\tb\n"},
		{"table with crlf keeps its line ending", "| a | b |\r\n|---|---|\r\n| c | d |\r\n",
			0, len("| a | b |\r\n|---|---|\r\n| c | d |\r\n"), "a\tb\r\nc\td\r\n"},
		{"table with crlf at eof keeps its separator", "| a | b |\r\n|---|---|\r\n| c | d |",
			0, len("| a | b |\r\n|---|---|\r\n| c | d |"), "a\tb\r\nc\td"},
		{"table with cr keeps its line ending", "| a | b |\r|---|---|\r| c | d |\r",
			0, len("| a | b |\r|---|---|\r| c | d |\r"), "a\tb\rc\td\r"},
		{"table with cr at eof keeps its separator", "| a | b |\r|---|---|\r| c | d |",
			0, len("| a | b |\r|---|---|\r| c | d |"), "a\tb\rc\td"},
		{"partial table keeps source", table, 0, 5, "| a |"},
		{"fenced code keeps its code", "```go\nx := 1\n```\n", 0, 17, "x := 1\n"},
		{"block image keeps its source", "![alt](pic.png)\n", 0, 16, "![alt](pic.png)\n"},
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
		{"reference link", "See [x][r].\n\n[r]: https://a\n", 0, 12, "See x.\n"},
		{"partial inline link keeps source", "[x](https://a)\n", 0, 5, "[x](h"},
		{"partial task keeps source", "- [ ] t\n", 0, 5, "- [ ]"},
		{"partial fence keeps source", "```go\nx\n```\n", 0, 8, "```go\nx\n"},
		{"cjk heading", "# 标题\n", 0, 9, "标题\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := markdown.Parse(tc.src)
			if got := editing.RenderedText(doc, tc.src, tc.start, tc.end); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

// No selection of any document may make the filter panic: a construct and its
// markers are not required to end where the node does, so a selection can cut
// through one of them.
func TestRenderedTextNeverPanics(t *testing.T) {
	const src = "# 标题\n\n[ref]: https://example.com\n\nA **粗体** and `code` text.\n## H2 ##\n[二]: https://example.com/二\n\n> 引用\n> > 嵌套\n> - [x] 任务\n\nSetext\n---\n\n***\n"
	doc := markdown.Parse(src)
	for start := 0; start <= len(src); start++ {
		for end := start; end <= len(src); end++ {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("RenderedText(%d, %d) panicked: %v", start, end, r)
					}
				}()
				editing.RenderedText(doc, src, start, end)
			}()
		}
	}
}

// The K2b nodes reach the filter too: a selection may start or end inside a
// tag, a comment, a hard-break marker or an entity, and no pair of offsets may
// make RenderedText panic.
func TestRenderedTextK2bNeverPanics(t *testing.T) {
	const src = "A <kbd>K</kbd> B <!-- c --> C\n\n" +
		"<details>\n<summary>s</summary>\n\nX\n\n</details>\n\n" +
		"D  \nE\\\nF &amp; &copy; **<sup>s</sup>**\n"
	doc := markdown.Parse(src)
	for start := 0; start <= len(src); start++ {
		for end := start; end <= len(src); end++ {
			func() {
				defer func() {
					if r := recover(); r != nil {
						t.Fatalf("RenderedText(%d, %d) panicked: %v", start, end, r)
					}
				}()
				editing.RenderedText(doc, src, start, end)
			}()
		}
	}
}

func TestRenderedCopyPrefixedBlockCommentKeepsLines(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want string
	}{
		{"> <!-- c -->\n> d\n", "│ \n│ d\n"},
		{"- <!-- c -->\n- d\n", "• \n• d\n"},
		{"- a\n  <!-- c -->\n  b\n", "• a\n  b\n"},
		{"<!-- c -->\n", ""},
	} {
		doc := markdown.Parse(tc.src)
		if got := editing.RenderedText(doc, tc.src, 0, len(tc.src)); got != tc.want {
			t.Errorf("RenderedText(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
}
