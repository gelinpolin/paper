package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestDefinitionsText(t *testing.T) {
	const src = "[r]: https://example.com \"t\"\n> [q]: /x\n\n[r] [q]\n"
	got := markdown.Parse(src).DefinitionsText()
	want := "[r]: https://example.com \"t\"\n[q]: /x\n"
	if got != want {
		t.Fatalf("DefinitionsText = %q, want %q", got, want)
	}
	if got := markdown.Parse("plain text\n").DefinitionsText(); got != "" {
		t.Fatalf("plain document definitions = %q", got)
	}
}

func TestDefinitionsTextMultiLine(t *testing.T) {
	const src = "[a]:\n  /url\n  \"title\"\n\n[a]\n"
	if got, want := markdown.Parse(src).DefinitionsText(), "[a]:\n  /url\n  \"title\"\n"; got != want {
		t.Fatalf("DefinitionsText = %q, want %q", got, want)
	}
}
