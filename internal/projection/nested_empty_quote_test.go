package projection_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func TestNestedEmptyQuotesRevealOuterBars(t *testing.T) {
	// A caret touching an empty inner quote must reveal the outer quote's
	// bar as well: every marker of the chain then shows as source.
	for _, src := range []string{">>", "> >", ">>>", "> > "} {
		d := markdown.Parse(src)
		res := projection.Build(d, []projection.Selection{{Anchor: len(src), Head: len(src)}}, projection.RevealSpan)
		if len(res.QuoteBars) != 0 {
			t.Errorf("%q caret at end left bars %+v", src, res.QuoteBars)
		}
		// A caret inside the innermost marker also reveals every level.
		for caret := 1; caret <= len(src); caret++ {
			res := projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
			for _, b := range res.QuoteBars {
				if b.Start == 0 {
					t.Errorf("%q caret %d left the outer bar %+v", src, caret, b)
				}
			}
		}
	}
	// In a longer quote the inner empty quote's marker is still the inner
	// range; the outer prefix is revealed whenever the inner marker is.
	const src = "> >\n> x\n"
	d := markdown.Parse(src)
	for _, caret := range []int{2, 3} {
		res := projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
		if len(res.QuoteBars) != 0 {
			t.Errorf("%q caret %d left bars %+v", src, caret, res.QuoteBars)
		}
	}
}
