package shell

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

func TestApplyReusesParsedDocUntilSourceChanges(t *testing.T) {
	const src = "intro\n\n**bold** and <mark>x</mark>\n\n```go\nvar x = 1\n```\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(0, 0)
	a.Apply()
	tr.Frame()
	first := a.parsed
	if first == nil {
		t.Fatal("no parsed document")
	}
	builds := a.codeCache.builds
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	if a.parsed != first {
		t.Fatal("selection-only Apply reparsed the unchanged source")
	}
	if a.codeCache.builds != builds {
		t.Fatalf("selection-only Apply rebuilt code tokens: %d -> %d", builds, a.codeCache.builds)
	}
	a.Document().Buffer().Edit(editor.Edit{Start: 0, End: 0, Text: "X"})
	a.Apply()
	tr.Frame()
	if a.parsed == first {
		t.Fatal("edit reused a stale parsed document")
	}
	if got := a.parsed.Src(); !strings.HasPrefix(got, "Xintro") {
		t.Fatalf("reparsed source %q", got)
	}
}

func BenchmarkEnsureParsedUnchanged1MB(b *testing.B) {
	src := strings.Repeat("paragraph with **bold** and `code` text.\n\n", 22000)
	a := New(document.New("t.md", src))
	a.ensureParsed()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a.ensureParsed()
	}
}
