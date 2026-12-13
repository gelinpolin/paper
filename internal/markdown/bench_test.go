package markdown_test

import (
	"testing"

	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/markdowntest"
)

// BenchmarkParse parses a realistic document at about 1 KB, 100 KB and 1 MB.
// b.SetBytes reports throughput next to ns/op, and ReportAllocs reports the
// allocations one full parse costs; both are what the app pays on every
// Apply.
func BenchmarkParse(b *testing.B) {
	for _, size := range markdowntest.Sizes {
		b.Run(size.Name, func(b *testing.B) {
			src := markdowntest.Source(size.Bytes)
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				_ = markdown.Parse(src)
			}
		})
	}
}

// BenchmarkMyGoParseAndEdit measures the parser cost a full parse pays and an
// incremental edit would save. "full" parses the whole document and reads
// every block's inlines. "edit" starts from that parsed document, inserts one
// byte in the middle, reads the inlines back, then removes the byte again, so
// ns/op is one insert plus one delete: halve it for one keystroke. The edit
// case measures MyGo's parser only. It does not include rebuilding paper's
// node list or projecting it, which an integration would still pay in full;
// the decision note in docs/decisions/0016 records why that kept the app on
// full parses.
func BenchmarkMyGoParseAndEdit(b *testing.B) {
	for _, size := range markdowntest.Sizes {
		src := markdowntest.Source(size.Bytes)
		b.Run(size.Name+"/full", func(b *testing.B) {
			b.SetBytes(int64(len(src)))
			b.ReportAllocs()
			for b.Loop() {
				inlinesAll(parser.Parse(src))
			}
		})
		b.Run(size.Name+"/edit", func(b *testing.B) {
			p := parser.Parse(src)
			inlinesAll(p)
			at := len(src) / 2
			for at < len(src) && src[at] != ' ' {
				at++
			}
			b.ReportAllocs()
			for b.Loop() {
				p.Edit(at, at, "x")
				inlinesAll(p)
				p.Edit(at, at+1, "")
				inlinesAll(p)
			}
		})
	}
}

// inlinesAll reads every block's inlines, as a projection of the whole
// document does.
func inlinesAll(d *parser.Document) {
	for i := 0; i < d.Len(); i++ {
		d.Inlines(i)
	}
}
