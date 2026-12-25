package projection

import (
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

func firstTagNode(root *htmlcss.Node, tag string) *htmlcss.Node {
	if root == nil {
		return nil
	}
	if !root.IsText() && root.Tag == tag {
		return root
	}
	for _, c := range root.Children {
		if n := firstTagNode(c, tag); n != nil {
			return n
		}
	}
	return nil
}

func TestHeadingFontSizeForScalesFromBody(t *testing.T) {
	for level, want := range map[int]float32{1: 48, 2: 42, 3: 36, 4: 31.5, 5: 27, 6: 24} {
		if got := HeadingFontSizeFor(24, level); got != want {
			t.Errorf("HeadingFontSizeFor(24, %d) = %v, want %v", level, got, want)
		}
	}
	for level, want := range map[int]float32{1: 32, 2: 28, 3: 24, 4: 21, 5: 18, 6: 16} {
		if got := HeadingFontSize(level); got != want {
			t.Errorf("HeadingFontSize(%d) = %v, want %v", level, got, want)
		}
	}
}

func TestBuildUsesBaseFontSizeForHTMLCSS(t *testing.T) {
	src := "# <span style=\"font-size:1em\">Hi</span>\n\n<div style=\"font-size:1em\">Block</div>\n"
	doc := markdown.Parse(src)
	for _, tc := range []struct {
		name string
		base float32
		want float32
	}{
		{"default", 16, 32},
		{"large", 24, 48},
	} {
		res := Build(doc, nil, RevealSpan, tc.base)
		if len(res.HTMLInlines) != 1 {
			t.Fatalf("%s: HTMLInlines = %d, want 1", tc.name, len(res.HTMLInlines))
		}
		span := firstTagNode(res.HTMLInlines[0].Root, "span")
		if span == nil || !span.Style.HasFontSize() {
			t.Fatalf("%s: inline span style missing: %+v", tc.name, span)
		}
		if got := span.Style.FontSize.Value; got != tc.want {
			t.Errorf("%s: inline heading 1em = %v, want %v", tc.name, got, tc.want)
		}
		if len(res.HTMLBlocks) != 1 {
			t.Fatalf("%s: HTMLBlocks = %d, want 1", tc.name, len(res.HTMLBlocks))
		}
		div := firstTagNode(res.HTMLBlocks[0].Root, "div")
		if div == nil || !div.Style.HasFontSize() {
			t.Fatalf("%s: block div style missing: %+v", tc.name, div)
		}
		if got := div.Style.FontSize.Value; got != tc.base {
			t.Errorf("%s: block 1em = %v, want %v", tc.name, got, tc.base)
		}
	}
}
