package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestMarkRanges(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want []markdown.Range
	}{
		{"simple", "a <mark>hi</mark> b\n", []markdown.Range{{Start: 8, End: 10}}},
		{"attributes", "<mark class=\"x\">中</mark>\n", []markdown.Range{{Start: 16, End: 19}}},
		{"nested", "<mark>a<mark>b</mark>c</mark>\n", []markdown.Range{{Start: 13, End: 14}, {Start: 6, End: 22}}},
		{"unclosed", "<mark>hi\n", nil},
		{"orphan close", "hi</mark>\n", nil},
		{"inside svg source", "<svg><mark>x</mark></svg>\n", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			got := d.MarkRanges()
			if len(got) != len(tc.want) {
				t.Fatalf("MarkRanges = %+v, want %+v", got, tc.want)
			}
			for i := range got {
				if got[i] != tc.want[i] {
					t.Fatalf("MarkRanges[%d] = %+v, want %+v", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestMarkRangesDoNotPairAcrossBlocks(t *testing.T) {
	for _, src := range []string{
		"a <mark>b\n\nc </mark> d\n",
		"<mark>open\n\ntext</mark>\n",
	} {
		if got := markdown.Parse(src).MarkRanges(); got != nil {
			t.Errorf("MarkRanges(%q) = %+v, want none across blocks", src, got)
		}
	}
}
