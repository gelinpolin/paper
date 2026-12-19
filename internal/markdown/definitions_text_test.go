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

func TestDefinitionsTextNestedInList(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want string
	}{
		{"- [a]: /url\n\n[x][a]\n", "[a]: /url\n"},
		{"> - [a]: /url\n>\n> [x][a]\n", "[a]: /url\n"},
		{"1. [a]: /url\n\n[x][a]\n", "[a]: /url\n"},
	} {
		if got := markdown.Parse(tc.src).DefinitionsText(); got != tc.want {
			t.Errorf("DefinitionsText(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
	// The synthetic parse built from DefinitionsText still resolves the link.
	const src = "- [a]: /url\n\n[x][a]\n"
	defs := markdown.Parse(src).DefinitionsText()
	if defs == "" {
		t.Fatal("list-nested definition was not extracted")
	}
	syn := markdown.Parse(defs + "[x][a]\n")
	resolved := false
	for _, n := range syn.Nodes() {
		if n.Kind == markdown.Link && n.Dest == "/url" {
			resolved = true
		}
	}
	if !resolved {
		t.Fatalf("synthetic parse of %q did not resolve [x][a]", defs)
	}
}
