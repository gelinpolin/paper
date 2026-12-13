package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// Every form a link can take is a link node: inline with a title, reference,
// angle autolink, mail address and a bare GFM URL.
func TestLinkForms(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		start int
		dest  string
	}{
		{"inline", "a [x](https://a) b", 2, "https://a"},
		{"title", "a [x](https://a \"t\") b", 2, "https://a"},
		{"reference", "a [x][r] b\n\n[r]: https://ref", 2, "https://ref"},
		{"autolink", "a <https://auto> b", 2, "https://auto"},
		{"mail", "a <me@example.com> b", 2, "mailto:me@example.com"},
		{"bare url", "a https://bare/x b", 2, "https://bare/x"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			dest, ok := d.LinkAt(tc.start)
			if !ok || dest != tc.dest {
				t.Fatalf("LinkAt(%d) = %q, %v; want %q", tc.start, dest, ok, tc.dest)
			}
		})
	}
}

// An autolink hides its angle brackets; a bare URL has none to hide.
func TestAutolinkMarkers(t *testing.T) {
	d := markdown.Parse("a <https://auto> b")
	var got []markdown.Range
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Link {
			got = n.Markers
		}
	}
	if len(got) != 2 || got[0] != (markdown.Range{Start: 2, End: 3}) || got[1] != (markdown.Range{Start: 15, End: 16}) {
		t.Fatalf("markers %+v", got)
	}
	bare := markdown.Parse("a https://bare/x b")
	for _, n := range bare.Nodes() {
		if n.Kind == markdown.Link && len(n.Markers) != 0 {
			t.Fatalf("a bare URL has markers %+v", n.Markers)
		}
	}
}
