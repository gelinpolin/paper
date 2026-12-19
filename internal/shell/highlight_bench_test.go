package shell

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// highlightBenchDoc builds a ~1 MB fenced Go block, the large-code case
// ADR 0021 measures synchronous tokenization against.
func highlightBenchDoc() *markdown.Doc {
	var b strings.Builder
	b.WriteString("```go\n")
	line := "func f(x int) int { // 注释\n\treturn x + 1\n}\n"
	for b.Len() < 1<<20 {
		b.WriteString(line)
	}
	b.WriteString("```\n")
	return markdown.Parse(b.String())
}

func BenchmarkCodeLineTokens1MB(b *testing.B) {
	doc := highlightBenchDoc()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		codeLineTokens(doc)
	}
}

// The App reuses the block cache across parses; this measures the hash lookup
// and per-line mapping cost paid on subsequent Apply calls.
func BenchmarkCodeTokenCacheReuse1MB(b *testing.B) {
	doc := highlightBenchDoc()
	var c codeTokenCache
	if c.lines(doc) == nil {
		b.Fatal("no tokens")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		c.lines(doc)
	}
}
