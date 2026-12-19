package markdown_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestAnchorLine(t *testing.T) {
	lines := []string{
		"# 一级标题 H1",
		"",
		"## Heading H2",
		"",
		"### **加粗** and `code`",
		"",
		"#### Hello, World! (v2)",
		"",
		"## Dup",
		"",
		"## Dup",
		"",
		"## 重复标题",
		"",
		"## 重复标题",
	}
	src := strings.Join(lines, "\n") + "\n"
	doc := markdown.Parse(src)
	encoded := url.PathEscape("加粗 and code")
	for _, tc := range []struct {
		frag string
		line int
		ok   bool
	}{
		{"一级标题 H1", 0, true},
		{"#一级标题 H1", 0, true},
		{"一级标题-h1", 0, true},
		{"一级标题-H1", 0, true},
		{"heading-h2", 2, true},
		{"HEading H2", 2, true},
		{"加粗-and-code", 4, true},
		{encoded, 4, true},
		{"hello-world-v2", 6, true},
		{"dup", 8, true},
		{"dup-1", 10, true},
		{"重复标题", 12, true},
		{"重复标题-1", 14, true},
		{"missing", 0, false},
		{"", 0, false},
		{"#", 0, false},
		{"---", 0, false},
	} {
		line, ok := doc.AnchorLine(tc.frag)
		if ok != tc.ok || (ok && line != tc.line) {
			t.Errorf("AnchorLine(%q) = %d, %v; want %d, %v", tc.frag, line, ok, tc.line, tc.ok)
		}
	}
	if _, ok := markdown.Parse("no headings\n").AnchorLine("x"); ok {
		t.Fatal("empty document resolved an anchor")
	}
}

func TestAnchorLineCollidingExplicitSuffix(t *testing.T) {
	doc := markdown.Parse("# Doc\n\n## Doc-1\n\n## Doc\n")
	for _, tc := range []struct {
		frag string
		line int
	}{
		{"doc", 0},
		{"doc-1", 2},
		{"doc-2", 4},
	} {
		line, ok := doc.AnchorLine(tc.frag)
		if !ok || line != tc.line {
			t.Errorf("AnchorLine(%q) = %d, %v; want %d, true", tc.frag, line, ok, tc.line)
		}
	}
}
