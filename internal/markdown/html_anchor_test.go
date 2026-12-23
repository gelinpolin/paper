package markdown_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestAnchorIndexSharedRules(t *testing.T) {
	labels := []string{
		"一级标题 H1",
		"Heading H2",
		"加粗 and code",
		"Hello, World! (v2)",
		"Dup",
		"Dup",
		"重复标题",
		"重复标题",
	}
	for _, tc := range []struct {
		frag string
		want int
		ok   bool
	}{
		{"#一级标题 H1", 0, true},
		{"heading-h2", 1, true},
		{"HEading H2", 1, true},
		{"加粗-and-code", 2, true},
		{"hello-world-v2", 3, true},
		{"dup", 4, true},
		{"dup-1", 5, true},
		{"重复标题", 6, true},
		{"重复标题-1", 7, true},
		{"missing", 0, false},
		{"#", 0, false},
		{"", 0, false},
	} {
		got, ok := markdown.AnchorIndex(tc.frag, labels)
		if ok != tc.ok || (ok && got != tc.want) {
			t.Errorf("AnchorIndex(%q) = %d, %v; want %d, %v", tc.frag, got, ok, tc.want, tc.ok)
		}
	}
}

func TestRawHTMLAnchorLinkRangeAt(t *testing.T) {
	src := "Before <a href=\"#target\">jump</a> after."
	doc := markdown.Parse(src)
	jump := strings.Index(src, "jump")
	got, ok := doc.LinkAt(jump)
	if !ok || got != "#target" {
		t.Fatalf("LinkAt(jump) = %q, %v; want #target", got, ok)
	}
	r, dest, ok := doc.LinkRangeAt(jump)
	if !ok || dest != "#target" {
		t.Fatalf("LinkRangeAt(jump) = %+v, %q, %v", r, dest, ok)
	}
	start := strings.Index(src, "<a ")
	end := strings.Index(src, "</a>") + len("</a>")
	if r.Start != start || r.End != end {
		t.Errorf("link range = [%d,%d), want [%d,%d)", r.Start, r.End, start, end)
	}
	if _, ok := doc.LinkAt(strings.Index(src, "Before")); ok {
		t.Error("plain text resolved as a link")
	}
	if _, ok := doc.LinkAt(strings.Index(src, "after")); ok {
		t.Error("text after the anchor resolved as a link")
	}
}

func TestRawHTMLAnchorLinkAttributesAndEdges(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want string
		ok   bool
	}{
		{"single quoted entity", "x <a href='https://example.com/?a=1&amp;b=2'>go</a> y", "https://example.com/?a=1&b=2", true},
		{"unquoted", "x <a href=https://example.com/u>go</a> y", "https://example.com/u", true},
		{"fragment", "x <a href=\"#技术\">go</a> y", "#技术", true},
		{"no href", "x <a>go</a> y", "", false},
		{"empty href", "x <a href=\"\">go</a> y", "", false},
		{"unclosed", "x <a href=\"#x\">go y", "", false},
		{"self closing", "x <a href=\"#x\"/>go y", "", false},
		{"source-only svg", "x <svg><a href=\"#inside\">go</a></svg> y", "", false},
		{"unmatched close", "x </a> go y", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := markdown.Parse(tc.src)
			off := strings.Index(tc.src, "go")
			got, ok := doc.LinkAt(off)
			if ok != tc.ok || (ok && got != tc.want) {
				t.Fatalf("LinkAt(go) = %q, %v; want %q, %v", got, ok, tc.want, tc.ok)
			}
		})
	}
	// A Markdown link nested inside a raw HTML anchor is still the innermost
	// link, while the surrounding text takes the HTML anchor's destination.
	src := "x <a href=\"#outer\">o [m](https://example.com) x</a> y"
	doc := markdown.Parse(src)
	if got, ok := doc.LinkAt(strings.Index(src, "o ")); !ok || got != "#outer" {
		t.Errorf("outer text link = %q, %v; want #outer", got, ok)
	}
	if got, ok := doc.LinkAt(strings.Index(src, "[m]")); !ok || got != "https://example.com" {
		t.Errorf("nested Markdown link = %q, %v; want https://example.com", got, ok)
	}
	// Raw anchors never become synthetic Markdown Link nodes, so export and
	// editing consumers keep their existing node semantics.
	nodes := doc.Nodes()
	links := 0
	for _, n := range nodes {
		if n.Kind == markdown.Link {
			links++
			if n.Dest == "#outer" {
				t.Errorf("raw HTML anchor leaked as a Markdown Link node: %+v", n)
			}
		}
	}
	if links != 1 {
		t.Errorf("Markdown Link node count = %d, want 1", links)
	}
}
