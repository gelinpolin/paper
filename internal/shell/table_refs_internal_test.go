package shell

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestCellSpansResolveReferenceDefinitions(t *testing.T) {
	const src = "| h |\n| --- |\n| [x][r] |\n\n[r]: https://example.com\n"
	doc := markdown.Parse(src)
	defs := doc.DefinitionsText()
	if defs == "" {
		t.Fatal("no definitions text for fixture")
	}
	spans := cellSpansWithDefs("[x][r]", defs)
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Text)
	}
	if got := b.String(); got != "x" {
		t.Fatalf("reference cell rendered %q, want %q (spans %+v)", got, "x", spans)
	}
	if got := cellSpans("[x][r]"); len(spans) == 0 || got[0].Text == "x" {
		t.Fatalf("without definitions the cell unexpectedly resolved: %+v", got)
	}
	// The unresolved cell keeps its source text; with definitions the
	// brackets and destination marker ranges are replacements.
	if rs, _, _ := cellProjectionWithDefs("[x][r]", "", nil); len(rs) != 0 {
		t.Fatalf("undef cell project replacements %+v", rs)
	}
	if rs, _, _ := cellProjectionWithDefs("[x][r]", defs, nil); len(rs) == 0 {
		t.Fatal("defined cell project has no reference markers")
	}
	if got := markdown.Parse(src).Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

func TestCellSpansResolveListNestedDefinitions(t *testing.T) {
	const src = "| h |\n| --- |\n| [x][a] |\n\n- [a]: /url\n"
	defs := markdown.Parse(src).DefinitionsText()
	if defs != "[a]: /url\n" {
		t.Fatalf("DefinitionsText = %q, want list-nested definition", defs)
	}
	spans := cellSpansWithDefs("[x][a]", defs)
	var b strings.Builder
	for _, sp := range spans {
		b.WriteString(sp.Text)
	}
	if got := b.String(); got != "x" {
		t.Fatalf("cell with list-nested definition rendered %q (spans %+v)", got, spans)
	}
}
