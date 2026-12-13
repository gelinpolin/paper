package markdown_test

import (
	"reflect"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// The parser decodes entities and reports the raw range; the local nodes carry
// both: the source spelling is the marker and the decoded character is Text.
func TestEntityNodes(t *testing.T) {
	const src = "&amp; &lt; &gt; &copy; &hellip; &#35; &#x41;\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.Entity)
	want := []struct{ raw, text string }{
		{"&amp;", "&"},
		{"&lt;", "<"},
		{"&gt;", ">"},
		{"&copy;", "©"},
		{"&hellip;", "…"},
		{"&#35;", "#"},
		{"&#x41;", "A"},
	}
	if len(nodes) != len(want) {
		t.Fatalf("%d entities, want %d: %+v", len(nodes), len(want), nodes)
	}
	for i, n := range nodes {
		if got := src[n.Start:n.End]; got != want[i].raw {
			t.Fatalf("entity %d bytes %q, want %q", i, got, want[i].raw)
		}
		if n.Text != want[i].text {
			t.Fatalf("entity %q text %q, want %q", want[i].raw, n.Text, want[i].text)
		}
		if len(n.Markers) != 1 || n.Markers[0] != (markdown.Range{Start: n.Start, End: n.End}) {
			t.Fatalf("entity %q markers %+v", n.Text, n.Markers)
		}
	}
	if got := d.Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Only references the parser decodes are nodes. Unknown names, a missing
// semicolon, an escaped ampersand and a code span all stay source.
func TestEntitiesNotDecoded(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"unknown name", "&nope;\n"},
		{"missing semicolon", "&amp\n"},
		{"empty numeric", "&#; &#x;\n"},
		{"escaped ampersand", `a \&amp; b` + "\n"},
		{"three backslashes", `a \\\&amp; b` + "\n"},
		{"code span", "`&amp;`\n"},
		{"plain text", "a & b\n"},
		{"newline reference", "a &NewLine; b\n"},
		{"numeric line feed", "a &#10; b\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			if got := nodesOf(d, markdown.Entity); len(got) != 0 {
				t.Fatalf("%q became entities: %+v", tc.src, got)
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// An escaped backslash before an entity does not escape the ampersand, so the
// reference is still decoded: the parity of the backslash run decides.
func TestEntityAfterEscapedBackslash(t *testing.T) {
	const src = `a \\&amp; b` + "\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.Entity)
	if len(nodes) != 1 {
		t.Fatalf("%d entities in %q: %+v", len(nodes), src, nodes)
	}
	if nodes[0].Text != "&" {
		t.Fatalf("entity text %q", nodes[0].Text)
	}
}

// Entities in the text of emphasis, links and an image's description are
// recorded like any other text; destinations and code spans are not searched.
func TestEntityContexts(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want []string
	}{
		{"emphasis", "**&amp;**\n", []string{"&"}},
		{"link text", "[&amp;](u)\n", []string{"&"}},
		{"image description", "![&amp;](a.png)\n", []string{"&"}},
		{"heading", "# &copy;\n", []string{"©"}},
		{"table cell", "| &amp; |\n| - |\n", []string{"&"}},
		{"code is literal", "`&amp;` and &amp;\n", []string{"&"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got []string
			for _, n := range nodesOf(markdown.Parse(tc.src), markdown.Entity) {
				got = append(got, n.Text)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("entities %v, want %v", got, tc.want)
			}
		})
	}
}

// An autolink's label is built from the raw URL bytes, so an entity in a URL is
// not decoded text and must not become an Entity node: the copied URL has to
// match the source and the link's click destination.
func TestAutolinkEntitiesStaySource(t *testing.T) {
	for _, src := range []string{
		"<https://example.com/?a=1&amp;b=2>\n",
		"https://example.com/?a=1&amp;b=2\n",
		"<https://example.com/?a=1&#38;b=2>\n",
	} {
		t.Run(src, func(t *testing.T) {
			d := markdown.Parse(src)
			if got := nodesOf(d, markdown.Entity); len(got) != 0 {
				t.Fatalf("%q became entities: %+v", src, got)
			}
			if got := d.Src(); got != src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}

	// A decoded entity beside an autolink is still text.
	const mixed = "A &amp; <https://example.com/?a=1&amp;b=2>\n"
	nodes := nodesOf(markdown.Parse(mixed), markdown.Entity)
	if len(nodes) != 1 || nodes[0].Text != "&" {
		t.Fatalf("mixed text entities %+v, want only the text one", nodes)
	}
}
