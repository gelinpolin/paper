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
		{"task item keeps its syntax", "- [ ] t", 0, 7, "- [ ] t"},
		{"partial keeps markers", "**bold**", 0, 4, "**bo"},
		{"plain", "hello", 1, 4, "ell"},
		{"cjk", "**粗体**", 0, 10, "粗体"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := markdown.Parse(tc.src)
			if got := editing.RenderedText(doc, tc.src, tc.start, tc.end); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
