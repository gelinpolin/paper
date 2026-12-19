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

// A definition line ending in a lone CR hides that CR too: the line model
// treats CR as a line ending (CommonMark), and leaving it behind would add an
// extra empty line to the preview.
func TestDefinitionLoneCRHidesTheLineEnding(t *testing.T) {
	const src = "[a]: /u\rx\r"
	d := markdown.Parse(src)
	for _, n := range d.Nodes() {
		if n.Kind != markdown.Definition {
			continue
		}
		if len(n.Markers) != 1 || n.Markers[0].Start != 0 || n.Markers[0].End != 8 {
			t.Fatalf("definition markers %+v, want [0,8)", n.Markers)
		}
		res := projection.Build(d, nil, projection.RevealSpan)
		if r, ok := hiddenAt(res, 0); !ok || r.End != 8 {
			t.Fatalf("the lone CR is not hidden: %+v", res.Replacements)
		}
		return
	}
	t.Fatal("no definition node")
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

// A definition inside a quote is still a definition: the parser consumes it
// and emits no leaf block for the line, so the ">" prefixes must be stripped
// before its shape is checked. Its whole line hides, including the prefixes.
func TestDefinitionInsideQuote(t *testing.T) {
	const src = "> [a]: /x\n> [a]\n"
	d := markdown.Parse(src)
	var def *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.Definition {
			def = &d.Nodes()[i]
		}
	}
	if def == nil {
		t.Fatal("the definition inside the quote is not a node")
	}
	if def.Start != 0 || def.End != 9 || def.Markers[0] != (markdown.Range{Start: 0, End: 10}) {
		t.Fatalf("definition %+v", def)
	}
	res := projection.Build(d, nil, projection.RevealSpan)
	if got := hiddenRanges(res.Replacements); got != "0:10 12:13 14:15" {
		t.Fatalf("hidden %q", got)
	}
	if res.Replacements[0].Text != "" {
		t.Fatalf("replacements %+v", res.Replacements)
	}
	// The definition hides its whole line, prefix included, so the quote bar
	// is drawn only on the second line, where it does not overlap the hidden
	// definition.
	if len(res.QuoteBars) != 1 || res.QuoteBars[0] != (projection.QuoteBar{Start: 10, End: 12}) {
		t.Fatalf("quote bars %+v", res.QuoteBars)
	}
	// The caret on the definition brings its source back.
	shown := projection.Build(d, []projection.Selection{{Anchor: 3, Head: 3}}, projection.RevealSpan)
	for _, r := range shown.Replacements {
		if r.Start == 0 {
			t.Fatalf("caret on the definition left %+v", r)
		}
	}
}

func TestDefinitionInsideNestedQuote(t *testing.T) {
	const src = ">> [a]: /x\n> [a]\n"
	d := markdown.Parse(src)
	var def *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.Definition {
			def = &d.Nodes()[i]
		}
	}
	if def == nil {
		t.Fatal("no definition")
	}
	if def.Markers[0] != (markdown.Range{Start: 0, End: 11}) {
		t.Fatalf("marker %+v", def.Markers[0])
	}
}

// A definition cannot interrupt a paragraph: the parser gives both lines one
// paragraph block, so the second line is content and must not be detected as a
// definition from its shape alone.
func TestDefinitionCannotInterruptParagraph(t *testing.T) {
	const src = "text\n[a]: /x\n"
	for _, n := range markdown.Parse(src).Nodes() {
		if n.Kind == markdown.Definition {
			t.Fatalf("a paragraph line became a definition at %d", n.Start)
		}
	}
}

// A definition after a block is still a definition: the block's lines are
// covered, the definition's own line is not.
func TestDefinitionAfterTable(t *testing.T) {
	const src = "| a |\n| --- |\n| 1 |\n\n[a]: /x\n"
	d := markdown.Parse(src)
	var def *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.Definition {
			def = &d.Nodes()[i]
		}
	}
	if def == nil {
		t.Fatal("the definition after the table is not a node")
	}
	if def.Line != 4 {
		t.Fatalf("definition on line %d, want 4", def.Line)
	}
}

func TestMultiLineDefinitionHidesAllLines(t *testing.T) {
	for _, tc := range []struct {
		name    string
		src     string
		lastEnd int
	}{
		{"title next line", "[a]: /url\n  \"title\"\n\n[a]\n", 19},
		{"destination next line", "[a]:\n  /url\n  \"title\"\n\n[a]\n", 21},
		{"quoted continuation", "> [a]: /url\n>   \"title\"\n> [a]\n", 23},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			var def *markdown.Node
			for i := range d.Nodes() {
				if d.Nodes()[i].Kind == markdown.Definition {
					def = &d.Nodes()[i]
				}
			}
			if def == nil {
				t.Fatalf("no definition in %q", tc.src)
			}
			if def.Start != 0 || def.End != tc.lastEnd {
				t.Fatalf("definition span %d..%d, want 0..%d", def.Start, def.End, tc.lastEnd)
			}
			if len(def.Markers) != 1 || def.Markers[0].Start != 0 {
				t.Fatalf("markers %+v", def.Markers)
			}
			res := projection.Build(d, nil, projection.RevealSpan)
			if r, ok := hiddenAt(res, 0); !ok || r.End != def.Markers[0].End {
				t.Fatalf("hidden range %+v, want through %d", r, def.Markers[0].End)
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
	// A line that only looks like a broken definition is ordinary text.
	const invalid = "[a]: /url \"title\" trailing\n"
	for _, n := range markdown.Parse(invalid).Nodes() {
		if n.Kind == markdown.Definition {
			t.Fatalf("invalid definition hidden at %d", n.Start)
		}
	}
}
