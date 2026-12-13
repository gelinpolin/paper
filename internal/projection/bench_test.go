package projection_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/markdowntest"
	"github.com/gelinpolin/paper/internal/projection"
)

// BenchmarkProjectionBuild builds the projection of a realistic document at
// about 1 KB, 100 KB and 1 MB. The parse is outside the loop: this measures
// Build alone, the other half of the app's per-Apply cost. A caret at the
// middle of the source is the selection, so one construct is revealed and the
// rest hidden as it is while typing.
func BenchmarkProjectionBuild(b *testing.B) {
	for _, size := range markdowntest.Sizes {
		b.Run(size.Name, func(b *testing.B) {
			src := markdowntest.Source(size.Bytes)
			doc := markdown.Parse(src)
			sels := []projection.Selection{{Anchor: len(src) / 2, Head: len(src) / 2}}
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				_ = projection.Build(doc, sels, projection.RevealSpan)
			}
		})
	}
}
