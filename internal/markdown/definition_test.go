package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func TestDefinitionIsAHiddenNode(t *testing.T) {
	const src = "text [r]\n\n[r]: https://example.com \"t\"\n"
	d := markdown.Parse(src)
	var def *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.Definition {
			def = &d.Nodes()[i]
		}
	}
	if def == nil {
		t.Fatal("the definition line is not a node")
	}
	if def.Start != 10 || def.Line != 2 {
		t.Fatalf("definition at %d line %d", def.Start, def.Line)
	}

	res := projection.Build(d, nil, projection.RevealSpan)
	if r, ok := hiddenAt(res, 10); !ok || r.End != len(src) {
		t.Fatalf("the line and its newline are not hidden: %+v", res.Replacements)
	}

	// With the caret on the line, the source shows again.
	shown := projection.Build(d, []projection.Selection{{Anchor: 12, Head: 12}}, projection.RevealSpan)
	if r, ok := hiddenAt(shown, 10); ok {
		t.Fatalf("caret on the line left %+v", r)
	}
}

// A definition inside a fenced code block is code, not a definition.
// hiddenAt returns the replacement starting at off.
func hiddenAt(res projection.Result, off int) (projection.Replacement, bool) {
	for _, r := range res.Replacements {
		if r.Start == off {
			return r, true
		}
	}
	return projection.Replacement{}, false
}

func TestDefinitionInsideFence(t *testing.T) {
	d := markdown.Parse("```\n[r]: https://example.com\n```\n")
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Definition {
			t.Fatalf("a fenced line became a definition at %d", n.Start)
		}
	}
}
