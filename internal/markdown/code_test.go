package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

const fenced = "# T\n\n```go\nx := 1\n```\n\nafter\n"

func TestCodeBlockNode(t *testing.T) {
	d := markdown.Parse(fenced)
	var cb *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.CodeBlock {
			cb = &d.Nodes()[i]
		}
	}
	if cb == nil {
		t.Fatal("no code block node")
	}
	if cb.Lang != "go" {
		t.Fatalf("language %q", cb.Lang)
	}
	if got := fenced[cb.InnerStart:cb.InnerEnd]; got != "x := 1\n" {
		t.Fatalf("inner %q", got)
	}
	if len(cb.Markers) != 2 {
		t.Fatalf("markers %+v", cb.Markers)
	}
}

// The fences hide while the caret is elsewhere and show when it is inside.
func TestCodeBlockFences(t *testing.T) {
	d := markdown.Parse(fenced)
	outside := projection.Build(d, []projection.Selection{{Anchor: 0, Head: 0}}, projection.RevealSpan)
	if len(outside.Replacements) != 2 {
		t.Fatalf("fences %+v", outside.Replacements)
	}
	if len(outside.Code) != 1 || outside.Code[0].First != 3 || outside.Code[0].Last != 3 {
		t.Fatalf("code spans %+v", outside.Code)
	}
	inside := projection.Build(d, []projection.Selection{{Anchor: 13, Head: 13}}, projection.RevealSpan)
	for _, r := range inside.Replacements {
		if r.Start >= 10 {
			t.Fatalf("caret in the block left fence %+v", r)
		}
	}
}

// An indented code block has no fences to hide.
func TestIndentedCodeHasNoNode(t *testing.T) {
	d := markdown.Parse("    x := 1\n")
	for _, n := range d.Nodes() {
		if n.Kind == markdown.CodeBlock {
			t.Fatal("an indented block became a fenced one")
		}
	}
}
