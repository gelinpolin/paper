package projection_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// TestEmptyQuoteRevealsAtTheEnd pins the case FuzzParse found: ">" is a quote
// whose block has no content. Once its marker is inside the node, a caret at
// the end of the source reveals the prefix, as a caret at the end of any
// construct does; without a caret the prefix stays hidden behind its bar.
func TestEmptyQuoteRevealsAtTheEnd(t *testing.T) {
	const src = ">"
	d := markdown.Parse(src)
	hidden := projection.Build(d, nil, projection.RevealSpan)
	if len(hidden.QuoteBars) != 1 || hidden.QuoteBars[0] != (projection.QuoteBar{Start: 0, End: 1}) {
		t.Fatalf("quote bars %+v, want one at 0..1", hidden.QuoteBars)
	}
	for _, caretAt := range []int{0, len(src)} {
		res := projection.Build(d, []projection.Selection{{Anchor: caretAt, Head: caretAt}}, projection.RevealSpan)
		if len(res.QuoteBars) != 0 || len(res.Replacements) != 0 {
			t.Fatalf("caret %d left the prefix hidden: bars %+v, replacements %+v",
				caretAt, res.QuoteBars, res.Replacements)
		}
	}
}
