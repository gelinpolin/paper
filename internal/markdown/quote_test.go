package markdown_test

import (
	"reflect"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// A quote's exact ">" prefixes, one per line and nesting level, optional
// space included. A line with no prefix, as a lazy continuation, adds none.
func TestQuoteMarkers(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want []string
	}{
		{"one line", "> text\n", []string{"0:[0:2]"}},
		{"two lines", "> one\n> two\n", []string{"0:[0:2,6:8]"}},
		{"blank quote line", "> a\n>\n> b\n", []string{"0:[0:2,4:5,6:8]"}},
		{"nested", "> outer\n> > inner\n", []string{"0:[0:2,8:10]", "10:[10:12]"}},
		{"compact nested", ">> a\n>> b\n", []string{"0:[0:1,5:6]", "1:[1:3,6:8]"}},
		{"three levels", ">>> deep\n", []string{"0:[0:1]", "1:[1:2]", "2:[2:4]"}},
		{"indented", "  > text\n", []string{"2:[2:4]"}},
		{"lazy continuation", "> one\ntwo\n", []string{"0:[0:2]"}},
		{"unclosed", "> unclosed", []string{"0:[0:2]"}},
		{"cjk", "> 中文\n>> 引用\n", []string{"0:[0:2,9:10]", "10:[10:12]"}},
		{"quote in a list item", "- > quote\n  > more\n", []string{"2:[2:4,12:14]"}},
		{"list quote with a three-space indent", "- > quote\n   > more\n", []string{"2:[2:4,13:15]"}},
		{"list quote with a four-space lazy line", "- > quote\n    > more\n", []string{"2:[2:4]"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := summariesOf(markdown.Parse(tc.src), markdown.Quote)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("quotes %v, want %v", got, tc.want)
			}
		})
	}
}

// A quote may hold paragraphs, a list and a fenced block. Its own prefixes
// hide on every content line; a fence line's prefix belongs to the fence's
// whole-line marker instead, so it is not listed twice.
func TestQuoteAroundBlocks(t *testing.T) {
	const src = "> - item\n>   - nested\n>\n> ```go\n> x := 1\n> ```\n"
	d := markdown.Parse(src)
	want := []string{"0:[0:2,9:11,22:23,32:34]"}
	if got := summariesOf(d, markdown.Quote); !reflect.DeepEqual(got, want) {
		t.Fatalf("quote markers %v, want %v", got, want)
	}
	for _, n := range d.Nodes() {
		if n.Kind != markdown.Bullet {
			continue
		}
		if got := src[n.Markers[0].Start:n.Markers[0].End]; got != "- " {
			t.Fatalf("bullet marker %q", got)
		}
	}
}

// A marker never leaves its source, however malformed the quote is.
func TestQuoteMarkersStayInsideSource(t *testing.T) {
	for _, src := range []string{
		">",
		"> ",
		">>",
		"> >",
		"> unclosed",
		"> 未闭合",
		">>> 引用",
		"> one\ntwo\n",
		"> a\n> > b\n> c\n",
	} {
		d := markdown.Parse(src)
		for _, n := range d.Nodes() {
			for _, m := range n.Markers {
				if m.Start < 0 || m.End > len(src) || m.Start > m.End {
					t.Fatalf("%q: marker %+v outside the source", src, m)
				}
				if m.End > m.Start && m.Start >= len(src) {
					t.Fatalf("%q: marker %+v starts past the source", src, m)
				}
			}
		}
	}
}
