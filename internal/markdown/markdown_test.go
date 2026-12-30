package markdown_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// summary renders nodes as "kind@start:[marker,marker]", with byte offsets the
// test can compare exactly.
func summary(nodes []markdown.Node) []string {
	out := make([]string, 0, len(nodes))
	for _, n := range nodes {
		out = append(out, nodeSummary(n))
	}
	return out
}

func nodeSummary(n markdown.Node) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s@%d:[", n.Kind, n.Start)
	for i, m := range n.Markers {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, "%d:%d", m.Start, m.End)
	}
	b.WriteString("]")
	return b.String()
}

// summariesOf renders the nodes of one kind as "start:[marker,marker]", for
// tests that compare a construct's exact bytes.
func summariesOf(d *markdown.Doc, kind markdown.Kind) []string {
	var out []string
	for _, n := range d.Nodes() {
		if n.Kind != kind {
			continue
		}
		s := nodeSummary(n)
		if i := strings.IndexByte(s, '@'); i >= 0 {
			s = s[i+1:]
		}
		out = append(out, s)
	}
	return out
}

func TestMarkers(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want []string
	}{
		{"atx heading", "# Title", []string{"heading@0:[0:2]"}},
		{"closing hashes", "## H2 ##", []string{"heading@0:[0:3,5:8]"}},
		{"setext heading", "Setext\n======", []string{"heading@0:[7:13]"}},
		{"strong stars", "**bold**", []string{"strong@0:[0:2,6:8]"}},
		{"strong underscores", "__bold__", []string{"strong@0:[0:2,6:8]"}},
		{"emphasis star", "_it_", []string{"emphasis@0:[0:1,3:4]"}},
		{"nested emphasis", "***a***", []string{"emphasis@0:[0:1,6:7]", "strong@1:[1:3,4:6]"}},
		{"strikethrough tildes", "~~gone~~", []string{"strikethrough@0:[0:2,6:8]"}},
		{"strikethrough single tilde", "~gone~", []string{"strikethrough@0:[0:1,5:6]"}},
		{"strikethrough cjk", "~~删除~~", []string{"strikethrough@0:[0:2,8:10]"}},
		{"nested strikethrough strong", "~~**x**~~", []string{"strikethrough@0:[0:2,7:9]", "strong@2:[2:4,5:7]"}},
		{"strong inside strikethrough", "**~~x~~**", []string{"strong@0:[0:2,7:9]", "strikethrough@2:[2:4,5:7]"}},
		{"incomplete strikethrough", "~~a", nil},
		{"code span", "`code`", []string{"code@0:[0:1,5:6]"}},
		{"double backticks", "``a`b``", []string{"code@0:[0:2,5:7]"}},
		{"link", "[text](https://x)", []string{"link@0:[0:1,5:17]"}},
		{"bullet", "- item", []string{"bullet@0:[0:2]"}},
		{"task item", "- [ ] item", []string{"task@0:[0:6]"}},
		{"ordered item keeps its marker", "1. item", nil},
		{"mixed inline", "A **b** and *c*", []string{"strong@2:[2:4,5:7]", "emphasis@12:[12:13,14:15]"}},
		{"cjk strong", "**粗体**", []string{"strong@0:[0:2,8:10]"}},
		{"cjk heading", "# 标题", []string{"heading@0:[0:2]"}},
		{"cjk emphasis", "*强调*", []string{"emphasis@0:[0:1,7:8]"}},
		{"cjk code", "`代码`", []string{"code@0:[0:1,7:8]"}},
		{"cjk link", "[文本](u)", []string{"link@0:[0:1,7:11]"}},
		{"cjk bullet", "- 项目", []string{"bullet@0:[0:2]"}},
		{"angle destination", "[t](<u v>)", []string{"link@0:[0:1,2:10]"}},
		{"incomplete strong", "**a", nil},
		{"image is recorded without markers", "![i](j)", []string{"image@0:[]"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := summary(markdown.Parse(tc.src).Nodes())
			if len(got) != len(tc.want) {
				t.Fatalf("nodes %v, want %v", got, tc.want)
			}
			for i := range tc.want {
				if got[i] != tc.want[i] {
					t.Fatalf("node %d is %s, want %s", i, got[i], tc.want[i])
				}
			}
		})
	}
}

func TestHeadingLevels(t *testing.T) {
	d := markdown.Parse("# One\n\n### Three\n\nTitle\n=====\n")
	var levels []int
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Heading {
			levels = append(levels, n.Level)
		}
	}
	want := []int{1, 3, 1}
	if len(levels) != len(want) {
		t.Fatalf("levels %v, want %v", levels, want)
	}
	for i := range want {
		if levels[i] != want[i] {
			t.Fatalf("levels %v, want %v", levels, want)
		}
	}
}

func TestHeadingMarkersIncludeTabSeparator(t *testing.T) {
	for _, src := range []string{"##\tTitle\n", "> ##\tTitle\n", "- ##\tTitle\n"} {
		found := false
		for _, n := range markdown.Parse(src).Nodes() {
			if n.Kind != markdown.Heading {
				continue
			}
			found = true
			if len(n.Markers) == 0 {
				t.Fatalf("%q: heading has no markers", src)
			}
			m := n.Markers[0]
			if got := src[m.Start:m.End]; got != "##\t" {
				t.Fatalf("%q: opening marker = %q, want %q", src, got, "##\t")
			}
		}
		if !found {
			t.Fatalf("%q: no heading node", src)
		}
	}
}

func TestEmptyHeadingMarkersAreUnique(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"## \n", "## "},
		{"##\t\n", "##\t"},
		{"##\n", "##"},
		{"> ## \n", "## "},
	} {
		var heading markdown.Node
		found := false
		for _, n := range markdown.Parse(tc.src).Nodes() {
			if n.Kind == markdown.Heading {
				heading, found = n, true
				break
			}
		}
		if !found {
			t.Fatalf("%q: no heading", tc.src)
		}
		if len(heading.Markers) != 1 {
			t.Fatalf("%q: markers = %+v, want one", tc.src, heading.Markers)
		}
		m := heading.Markers[0]
		if got := tc.src[m.Start:m.End]; got != tc.want {
			t.Fatalf("%q: marker = %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestLines(t *testing.T) {
	d := markdown.Parse("one\n\nthree\n")
	if got := d.LineOf(0); got != 0 {
		t.Errorf("LineOf(0) = %d", got)
	}
	if got := d.LineOf(4); got != 1 {
		t.Errorf("LineOf(4) = %d", got)
	}
	if got := d.LineStart(1); got != 4 {
		t.Errorf("LineStart(1) = %d", got)
	}
	if got := d.LineEnd(0); got != 3 {
		t.Errorf("LineEnd(0) = %d", got)
	}
	// The last line has no newline: the line ends where the source does.
	if got := d.LineEnd(2); got != 10 {
		t.Errorf("LineEnd(2) = %d", got)
	}
}

// The code is source, not Markdown: only the block itself is a node.
func TestCodeBlockIsNotProjected(t *testing.T) {
	d := markdown.Parse("```go\n**not strong**\n```\n")
	nodes := d.Nodes()
	if len(nodes) != 1 || nodes[0].Kind != markdown.CodeBlock {
		t.Fatalf("nodes in a code block: %v", summary(nodes))
	}
}

func TestLinkAt(t *testing.T) {
	d := markdown.Parse("A [text](https://x) and [b](mailto:y).")
	for _, tc := range []struct {
		offset int
		want   string
		ok     bool
	}{
		{10, "https://x", true},
		{2, "https://x", true}, // the "[" itself is the link
		{19, "", false},        // the space between the links
		{25, "mailto:y", true}, // inside the second link
		{0, "", false},         // before any link
	} {
		got, ok := d.LinkAt(tc.offset)
		if got != tc.want || ok != tc.ok {
			t.Errorf("LinkAt(%d) = %q, %v; want %q, %v", tc.offset, got, ok, tc.want, tc.ok)
		}
	}
}
