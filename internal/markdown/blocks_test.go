package markdown_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// LeafBlocks returns only true leaf blocks, nested in lists, quotes and
// footnotes included, so Focus Mode can find the block under a caret without
// depending on parser types. Containers (Quote/List/Item/FootnoteDefinition)
// and table sub-rows/cells are excluded; a table is one leaf unit.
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

	// A three-line table is one leaf block covering header and body cells,
	// never one block per row/cell.
	hcell, vcell := strings.Index(src, "hcell"), strings.Index(src, "vcell")
	var tableBlocks int
	for _, r := range blocks {
		if r.Start <= hcell && hcell < r.End || r.Start <= vcell && vcell < r.End {
			tableBlocks++
			if !(r.Start <= hcell && hcell < r.End && r.Start <= vcell && vcell < r.End) {
				t.Fatalf("table cell is a separate block: %+v (%q)", r, src[r.Start:r.End])
			}
		}
		if got := src[r.Start:r.End]; got == "hcell" || got == "vcell" {
			t.Fatalf("table cell leaked as a leaf block: %q", got)
		}
	}
	if tableBlocks != 1 {
		t.Fatalf("table covered by %d leaf blocks, want 1: %+v", tableBlocks, blocks)
	}

	// A footnote definition is a container; its inner paragraph is the leaf
	// block, and the marker prefix stays outside the leaf range.
	footSrc := "Text[^1]\n\n[^1]: Footnote body\n\nMore.\n"
	foot := markdown.Parse(footSrc).LeafBlocks()
	if len(foot) != 3 {
		t.Fatalf("footnote leaf blocks = %+v, want 3", foot)
	}
	marker := strings.Index(footSrc, "[^1]:")
	body := strings.Index(footSrc, "Footnote body")
	for _, r := range foot {
		if r.Start <= marker && marker < r.End {
			t.Fatalf("footnote container leaked into leaf blocks: %+v", r)
		}
	}
	var bodyBlocks int
	for _, r := range foot {
		if r.Start <= body && body < r.End {
			bodyBlocks++
		}
	}
	if bodyBlocks != 1 {
		t.Fatalf("footnote body paragraph blocks = %d, want 1: %+v", bodyBlocks, foot)
	}

	// Definitions-only documents have no leaf blocks (the shell adds
	// Definition nodes separately for Focus Mode).
	if defs := markdown.Parse("[a]: /a\n[b]: /b\n").LeafBlocks(); len(defs) != 0 {
		t.Fatalf("definition-only document produced leaf blocks: %+v", defs)
	}
}
