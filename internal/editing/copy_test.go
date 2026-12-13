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
