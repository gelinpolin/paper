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
