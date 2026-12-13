package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestItemAt(t *testing.T) {
	const src = "- one\n- [ ] task\n  - nested\n- \n\n1. first\n2) second\n"
	d := markdown.Parse(src)
	for _, tc := range []struct {
		line    int
		indent  int
		marker  string
		ordered bool
		number  int
		delim   byte
		task    bool
		empty   bool
	}{
		{0, 0, "- ", false, 0, 0, false, false},
		{1, 0, "- [ ] ", false, 0, 0, true, false},
		{2, 2, "- ", false, 0, 0, false, false},
		{3, 0, "- ", false, 0, 0, false, true},
		{5, 0, "1. ", true, 1, '.', false, false},
		{6, 0, "2) ", true, 2, ')', false, false},
	} {
		it, ok := d.ItemAt(tc.line)
		if !ok {
			t.Fatalf("line %d is not an item", tc.line)
		}
		if it.Indent != tc.indent || it.Marker != tc.marker || it.Ordered != tc.ordered ||
			it.Number != tc.number || it.Delim != tc.delim || it.Task != tc.task || it.Empty != tc.empty {
			t.Fatalf("line %d: %+v", tc.line, it)
		}
	}
	if _, ok := d.ItemAt(4); ok {
		t.Fatal("a blank line is an item")
	}
}
