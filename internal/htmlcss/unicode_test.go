package htmlcss

import (
	"strings"
	"testing"
)

// Unicode characters whose lower-case mapping changes UTF-8 byte length must
// not shift raw-text closing-tag offsets or panic.
func TestRawTextUnicodeOffsets(t *testing.T) {
	cases := []struct {
		src  string
		tag  string
		text string
	}{
		{"<style>ȺȺ</style><p>ok</p>", "style", "ȺȺ"},
		{"<SCRIPT>Ⱥ<b>x</b></SCRIPT><div>after</div>", "script", "Ⱥ<b>x</b>"},
		{"<textarea>İstanbul</textarea>", "textarea", "İstanbul"},
		{"<title>ẞ</title>", "title", "ẞ"},
	}
	for _, tc := range cases {
		root := ParseFragment(tc.src)
		tag, text := findTagText(root, tc.tag)
		if tag == nil {
			t.Fatalf("ParseFragment(%q): no <%s>", tc.src, tc.tag)
		}
		if text != tc.text {
			t.Fatalf("ParseFragment(%q): <%s> text = %q, want %q", tc.src, tc.tag, text, tc.text)
		}
		if tc.tag == "style" || tc.tag == "script" {
			if !strings.Contains(tc.src, "</") {
				t.Fatal("fixture lost closing tag")
			}
		}
	}
}

func findTagText(n *Node, tag string) (*Node, string) {
	if n == nil {
		return nil, ""
	}
	if n.Tag == tag {
		return n, n.TextContent()
	}
	for _, c := range n.Children {
		if found, text := findTagText(c, tag); found != nil {
			return found, text
		}
	}
	return nil, ""
}

func TestClosingTagBoundaryAndCase(t *testing.T) {
	root := ParseFragment("<style>a</styleX>b</STYLE><p>c</p>")
	style := root.Children[0]
	if style.TextContent() != "a</styleX>b" {
		t.Fatalf("style text = %q", style.TextContent())
	}
	if len(root.Children) < 2 || root.Children[1].Tag != "p" || root.Children[1].TextContent() != "c" {
		t.Fatalf("following paragraph lost: %+v", root.Children)
	}
}
