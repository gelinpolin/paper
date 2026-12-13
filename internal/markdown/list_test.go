package markdown_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// Every bullet character nests, and each item's marker hides on its own: the
// indentation before it stays in the source.
func TestNestedBulletMarkers(t *testing.T) {
	const src = "- outer\n  * inner\n    + deepest\n"
	d := markdown.Parse(src)
	want := []string{"bullet@0:[0:2]", "bullet@10:[10:12]", "bullet@22:[22:24]"}
	var got []string
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Bullet {
			got = append(got, nodeSummary(n))
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("bullets %v, want %v", got, want)
	}
	res := projection.Build(d, nil, projection.RevealSpan)
	if got := hiddenRanges(res.Replacements); got != "0:2 10:12 22:24" {
		t.Fatalf("hidden %q", got)
	}
	for _, r := range res.Replacements {
		if r.Text != "• " {
			t.Fatalf("replacement %+v", r)
		}
	}
}

// Ordered items nest by their own numbers and delimiters; their markers are
// already the text the preview shows, so they stay source, and no bullet is
// drawn over a number.
func TestNestedOrderedLists(t *testing.T) {
	const src = "1. one\n   1. one-one\n      1. one-one-one\n2. two\n"
	d := markdown.Parse(src)
	if got := summariesOf(d, markdown.Bullet); len(got) != 0 {
		t.Fatalf("ordered items became bullets: %v", got)
	}
	for _, tc := range []struct {
		line    int
		indent  int
		number  int
		delim   byte
		ordered bool
	}{
		{0, 0, 1, '.', true},
		{1, 3, 1, '.', true},
		{2, 6, 1, '.', true},
		{3, 0, 2, '.', true},
	} {
		it, ok := d.ItemAt(tc.line)
		if !ok {
			t.Fatalf("line %d is not an item", tc.line)
		}
		if it.Indent != tc.indent || it.Number != tc.number || it.Delim != tc.delim || !it.Ordered {
			t.Fatalf("line %d: %+v", tc.line, it)
		}
	}
	res := projection.Build(d, nil, projection.RevealSpan)
	if len(res.Replacements) != 0 {
		t.Fatalf("ordered markers were hidden: %+v", res.Replacements)
	}
}

// A nested item keeps its own marker even when its parent has inline text
// before it.
func TestNestedMixedList(t *testing.T) {
	const src = "- a\n  1. b\n     * c\n"
	d := markdown.Parse(src)
	var got []string
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Bullet {
			got = append(got, nodeSummary(n))
		}
	}
	want := []string{"bullet@0:[0:2]", "bullet@16:[16:18]"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("bullets %v, want %v", got, want)
	}
	if got := hiddenRanges(projection.Build(d, nil, projection.RevealSpan).Replacements); got != "0:2 16:18" {
		t.Fatalf("hidden %q", got)
	}
}

// A bullet whose text merely starts with a bracket is not a task: there is no
// space after the box, so it stays a bullet and its marker is drawn as one.
func TestBracketTextIsNotATask(t *testing.T) {
	for _, src := range []string{"- [x]foo\n", "- [ ]bar\n"} {
		d := markdown.Parse(src)
		if got := summariesOf(d, markdown.Task); len(got) != 0 {
			t.Fatalf("%q became a task: %v", src, got)
		}
		if got := summariesOf(d, markdown.Bullet); !reflect.DeepEqual(got, []string{"0:[0:2]"}) {
			t.Fatalf("%q bullets %v", src, got)
		}
	}
}

func hiddenRanges(rs []projection.Replacement) string {
	parts := make([]string, 0, len(rs))
	for _, r := range rs {
		parts = append(parts, fmt.Sprintf("%d:%d", r.Start, r.End))
	}
	return strings.Join(parts, " ")
}
