package markdown_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// LeafBlocks returns the source ranges of every leaf block, nested in lists
// and quotes included, so Focus Mode can find the block under a caret without
// depending on parser types.
func TestLeafBlocksCoverEveryConstruct(t *testing.T) {
	src := "# Head\n\npara one\nline two\n\n- item a\n- item b\n\n> quote line\n\n" +
		"```go\ncode line\n```\n\n| hcell |\n| --- |\n| vcell |\n\n$$\nx^2\n$$\n\n<div>raw</div>\n"
	doc := markdown.Parse(src)
	blocks := doc.LeafBlocks()
	if len(blocks) == 0 {
		t.Fatal("no leaf blocks")
	}
	for _, want := range []string{
		"Head", "para one", "line two", "item a", "item b", "quote line",
		"code line", "hcell", "vcell", "x^2", "<div>raw</div>",
	} {
		at := strings.Index(src, want)
		if at < 0 {
			t.Fatalf("fixture missing %q", want)
		}
		covered := false
		for _, r := range blocks {
			if r.Start <= at && at+len(want) <= r.End {
				covered = true
				break
			}
		}
		if !covered {
			t.Errorf("%q at %d..%d is not inside any leaf block %+v", want, at, at+len(want), blocks)
		}
	}
	if len(markdown.Parse("").LeafBlocks()) != 0 {
		t.Fatal("blank source produced leaf blocks")
	}
	// Nested list items are separate leaf blocks.
	var items int
	firstItem := strings.Index(src, "item a")
	for _, r := range blocks {
		if r.Start <= firstItem && firstItem < r.End {
			items++
		}
	}
	if items != 1 {
		t.Fatalf("first list item covered by %d blocks", items)
	}
}
