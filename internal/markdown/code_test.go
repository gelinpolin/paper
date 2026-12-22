package markdown_test

import (
	"strings"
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

// A Mermaid fence is recognised by its first info word, trimmed and without
// case; its code is kept with a container's prefixes stripped, and no other
// language is copied.
func TestMermaidCodeBlockNode(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		code string
	}{
		{"plain", "```mermaid\ngraph TD\n  A-->B\n```\n", "graph TD\n  A-->B\n"},
		{"case", "```Mermaid\ngraph TD\n```\n", "graph TD\n"},
		{"info string", "```mermaid title=x\ngraph TD\n```\n", "graph TD\n"},
		{"quote", "> ```mermaid\n> graph TD\n>   A-->B\n> ```\n", "graph TD\n  A-->B\n"},
		{"list", "- item\n\n  ```mermaid\n  graph TD\n  A-->B\n  ```\n", "graph TD\nA-->B\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			var mermaid *markdown.Node
			for i := range d.Nodes() {
				if d.Nodes()[i].IsMermaid() {
					mermaid = &d.Nodes()[i]
				}
			}
			if mermaid == nil {
				t.Fatalf("no Mermaid node in %q", tc.src)
			}
			if mermaid.Code != tc.code {
				t.Fatalf("code %q, want %q", mermaid.Code, tc.code)
			}
			if mermaid.Open {
				t.Fatal("a closed fence is open")
			}
		})
	}
	for _, lang := range []string{"mermaidx", "go", ""} {
		if markdown.IsMermaidLanguage(lang) {
			t.Fatalf("%q matched Mermaid", lang)
		}
	}
	d := markdown.Parse("```go\nx\n```\n")
	for _, n := range d.Nodes() {
		if n.Kind == markdown.CodeBlock && n.Code != "" {
			t.Fatalf("a Go block's code was copied: %q", n.Code)
		}
	}
}

// An unclosed fence is open: every line after the opening fence is code, so
// only the opening fence is a marker and the inner range reaches the end.
func TestUnclosedFenceNode(t *testing.T) {
	const src = "a\n\n```mermaid\ngraph TD\n  A-->B\n"
	d := markdown.Parse(src)
	var cb *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.CodeBlock {
			cb = &d.Nodes()[i]
		}
	}
	if cb == nil {
		t.Fatal("no code block")
	}
	if !cb.Open || !cb.IsMermaid() {
		t.Fatalf("node %+v", cb)
	}
	if len(cb.Markers) != 1 || cb.Markers[0].Start != 3 {
		t.Fatalf("markers %+v, want only the opening fence", cb.Markers)
	}
	if cb.InnerEnd != len(src) {
		t.Fatalf("inner end %d, want the end of the source %d", cb.InnerEnd, len(src))
	}
	if cb.Code != "graph TD\n  A-->B\n" {
		t.Fatalf("code %q", cb.Code)
	}
	res := projection.Build(d, []projection.Selection{{Anchor: 0, Head: 0}}, projection.RevealSpan)
	if len(res.Code) != 1 || res.Code[0].First != 3 || res.Code[0].Last != 4 {
		t.Fatalf("code spans %+v, want lines 3 and 4", res.Code)
	}
}

// A closing fence at the end of the file with no trailing newline is still a
// closed Mermaid block to the parser wrapper: the block has both fence
// markers, an inner range that keeps the code newline, and Open false. The
// source-only fallback lives in projection because MyGo's editor cannot hide
// an unterminated final line (tested in projection/diagram_test.go).
func TestMermaidClosingFenceAtEOFWithoutNewlineParsed(t *testing.T) {
	const src = "intro\n\n" + "```" + "mermaid\ngraph TD\n" + "```"
	d := markdown.Parse(src)
	var cb *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].IsMermaid() {
			cb = &d.Nodes()[i]
		}
	}
	if cb == nil {
		t.Fatalf("no Mermaid block parsed in %q", src)
	}
	if cb.Open {
		t.Fatal("a closed fence at EOF without a newline is open")
	}
	if cb.Start != strings.Index(src, "```mermaid") || cb.End != len(src) {
		t.Fatalf("block range %d..%d, want %d..%d", cb.Start, cb.End, strings.Index(src, "```mermaid"), len(src))
	}
	if got := src[cb.InnerStart:cb.InnerEnd]; got != "graph TD\n" {
		t.Fatalf("inner source %q, want %q", got, "graph TD\n")
	}
	if cb.Code != "graph TD\n" {
		t.Fatalf("Mermaid code %q, want %q", cb.Code, "graph TD\n")
	}
	if len(cb.Markers) != 2 || cb.Markers[1].Start != strings.LastIndex(src, "```") || cb.Markers[1].End != len(src) {
		t.Fatalf("fence markers %+v, want opening and closing fences through EOF", cb.Markers)
	}
	if d.Src() != src {
		t.Fatalf("parser changed the source to %q", d.Src())
	}
}
