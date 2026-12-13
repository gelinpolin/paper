package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// TestParseSetextHeadingStartingWithHash is the smallest input that made
// FuzzParse panic: "#\xe4\n\xb8\r-" is a setext heading whose first line
// starts with "#" but is not ATX, and heading() sliced the source past that
// line's end. The parser must return a document, never panic.
func TestParseSetextHeadingStartingWithHash(t *testing.T) {
	const src = "#\xe4\n\xb8\r-"
	d := markdown.Parse(src)
	checkDoc(t, src, d)
	for _, n := range d.Nodes() {
		for _, m := range n.Markers {
			if m.Start == 0 && m.End > 0 {
				t.Fatalf("the heading's first byte is text, not an ATX prefix, but %s hides it: %+v", n.Kind, m)
			}
		}
	}
}

// A valid setext heading may also have text that starts with "#": "#a" is a
// paragraph to CommonMark (no space after the hash), and the next line turns
// it into a setext heading. The "#" is content, so only the underline hides.
func TestSetextHeadingKeepsALiteralHash(t *testing.T) {
	const src = "#a\n-\n"
	d := markdown.Parse(src)
	checkDoc(t, src, d)
	var found bool
	for _, n := range d.Nodes() {
		if n.Kind != markdown.Heading {
			continue
		}
		found = true
		if !n.Setext {
			t.Fatalf("heading is not marked setext: %+v", n)
		}
		if len(n.Markers) != 1 || n.Markers[0] != (markdown.Range{Start: 3, End: 5}) {
			t.Fatalf("markers %+v, want only the underline at 3..5", n.Markers)
		}
	}
	if !found {
		t.Fatal("the fixture parsed no heading")
	}
}

// An empty quote's block is empty, but its prefix is still source: the node
// must span its markers so a caret at the end is inside the construct.
func TestEmptyQuoteCoversItsMarkers(t *testing.T) {
	for _, src := range []string{">", ">\n", "> ", ">>", "> >"} {
		d := markdown.Parse(src)
		checkDoc(t, src, d)
		for _, n := range d.Nodes() {
			if n.Kind != markdown.Quote {
				continue
			}
			if n.End <= n.Start {
				t.Fatalf("%q: quote is the empty range %d..%d", src, n.Start, n.End)
			}
			for _, m := range n.Markers {
				if m.Start < n.Start || m.End > n.End {
					t.Fatalf("%q: quote is %d..%d but its marker is %d..%d", src, n.Start, n.End, m.Start, m.End)
				}
			}
		}
	}
}

// A lone carriage return is a line ending in CommonMark, and MyGo's parser
// reads it as one. The line index must agree: while it split only on "\n", a
// quote after two lone CRs got a prefix from the line before it.
func TestLoneCRIsALineEnding(t *testing.T) {
	const src = ">\r\r>0"
	d := markdown.Parse(src)
	checkDoc(t, src, d)
	if got := d.LineStart(1); got != 2 {
		t.Fatalf("line 1 starts at %d, want 2", got)
	}
	if got := d.LineStart(2); got != 3 {
		t.Fatalf("line 2 starts at %d, want 3", got)
	}
	if got := d.LineOf(3); got != 2 {
		t.Fatalf("offset 3 is on line %d, want 2", got)
	}
	for _, n := range d.Nodes() {
		if n.Kind != markdown.Quote {
			continue
		}
		for _, m := range n.Markers {
			if m.Start < n.Start || m.End > n.End {
				t.Fatalf("quote is %d..%d but its marker is %d..%d", n.Start, n.End, m.Start, m.End)
			}
		}
	}
}
