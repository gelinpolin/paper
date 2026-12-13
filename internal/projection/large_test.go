package projection_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/markdowntest"
	"github.com/gelinpolin/paper/internal/projection"
)

// TestLargeDocumentInvariants parses and projects a deterministic 1 MB
// document. It has no wall-clock assertion: a timing threshold would flake on
// a loaded machine and would not be evidence of correctness. What it pins is
// that the parse and every projection mode stay valid and disjoint at the size
// M3 cares about; the benchmarks report the cost.
func TestLargeDocumentInvariants(t *testing.T) {
	src := markdowntest.Source(1 << 20)
	if len(src) < 1<<20 {
		t.Fatalf("the generated document is %d bytes, want at least 1 MB", len(src))
	}
	d := markdown.Parse(src)
	checkParsedBounds(t, src, d)
	if len(d.Nodes()) < 1000 {
		t.Fatalf("the document parsed only %d nodes", len(d.Nodes()))
	}

	selections := [][]projection.Selection{
		nil,
		{{Anchor: 0, Head: 0}},
		{{Anchor: len(src) / 2, Head: len(src) / 2}},
		{{Anchor: len(src) / 4, Head: 3 * len(src) / 4}},
		{{Anchor: len(src), Head: len(src)}},
	}
	for _, mode := range projectionModes {
		for _, sels := range selections {
			res := projection.Build(d, sels, mode)
			checkProjection(t, src, d, res)
			if sels == nil && len(res.Replacements) == 0 {
				t.Fatalf("mode %s hides nothing in a 1 MB document", mode)
			}
		}
	}
}
