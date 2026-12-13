package markdown_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func nodesOf(d *markdown.Doc, kind markdown.Kind) []markdown.Node {
	var out []markdown.Node
	for _, n := range d.Nodes() {
		if n.Kind == kind {
			out = append(out, n)
		}
	}
	return out
}

// Inline HTML tags are recorded with their exact bytes and a marker over the
// whole tag, so the preview can hide the tag and leave its text. The body of
// the paragraph, the fixture's kbd/abbr/sup/sub/mark forms, is one case.
func TestInlineHTMLNodes(t *testing.T) {
	const src = "<kbd>Ctrl</kbd> + <abbr title=\"HyperText Markup Language\">HTML</abbr>、" +
		"<sup>上标</sup>、<sub>下标</sub>、<mark>高亮</mark>。\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.InlineHTML)
	want := []string{
		"<kbd>", "</kbd>",
		`<abbr title="HyperText Markup Language">`, "</abbr>",
		"<sup>", "</sup>", "<sub>", "</sub>", "<mark>", "</mark>",
	}
	if len(nodes) != len(want) {
		t.Fatalf("%d inline tags, want %d: %+v", len(nodes), len(want), nodes)
	}
	for i, n := range nodes {
		if got := src[n.Start:n.End]; got != want[i] {
			t.Fatalf("tag %d is %q, want %q", i, got, want[i])
		}
		if n.Text != want[i] {
			t.Fatalf("tag %d text %q, want %q", i, n.Text, want[i])
		}
		if len(n.Markers) != 1 || n.Markers[0] != (markdown.Range{Start: n.Start, End: n.End}) {
			t.Fatalf("tag %q markers %+v", n.Text, n.Markers)
		}
	}
	if got := d.Src(); got != src {
		t.Fatalf("parsing changed the source to %q", got)
	}
}

// A tag that renders something other than text stays source: hiding an image
// or a line break would leave nothing where the source has content.
func TestHTMLTagsThatStaySource(t *testing.T) {
	const src = `a <img src="x.png" alt="X"> b<br>c<hr>d<input type="text">e` +
		`<script>alert(1)</script>` + "\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.InlineHTML)
	if len(nodes) != 6 {
		t.Fatalf("%d inline tags: %+v", len(nodes), nodes)
	}
	for _, n := range nodes {
		if len(n.Markers) != 0 {
			t.Fatalf("%q is hidden and would leave nothing: %+v", n.Text, n.Markers)
		}
	}
	// The formatting text around them is untouched, and a formatting tag of
	// the same paragraph still hides.
	if got := d.Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// A malformed tag is not an inline HTML node at all: the parser reports its
// bytes as text, and the source stays as written.
func TestMalformedInlineHTML(t *testing.T) {
	for _, src := range []string{
		"a <kbd b\n",
		"a < b\n",
		"a <!-- b\nc\n",
		"<",
		"<kbd",
	} {
		t.Run(src, func(t *testing.T) {
			d := markdown.Parse(src)
			if got := nodesOf(d, markdown.InlineHTML); len(got) != 0 {
				t.Fatalf("%q became inline HTML: %+v", src, got)
			}
			if got := nodesOf(d, markdown.HTMLComment); len(got) != 0 {
				t.Fatalf("%q became a comment: %+v", src, got)
			}
			if got := d.Src(); got != src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// A tag may span lines as HTML allows; its range still slices back exactly.
func TestInlineHTMLMultilineTag(t *testing.T) {
	const src = "a <kbd\nclass=\"x\">b</kbd> c\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.InlineHTML)
	if len(nodes) != 2 {
		t.Fatalf("%d tags: %+v", len(nodes), nodes)
	}
	if got := src[nodes[0].Start:nodes[0].End]; got != "<kbd\nclass=\"x\">" {
		t.Fatalf("open tag %q", got)
	}
	if got := src[nodes[1].Start:nodes[1].End]; got != "</kbd>" {
		t.Fatalf("close tag %q", got)
	}
}

// A comment is its own node whether it sits in text or on lines of its own.
// The parser's ranges are authoritative, so a "-->" later in the text does not
// extend the comment.
func TestHTMLComments(t *testing.T) {
	for _, tc := range []struct {
		name    string
		src     string
		comment string
		block   bool
	}{
		{"inline", "a <!-- c --> b\n", "<!-- c -->", false},
		{"inline with dashes after", "a <!-- x --> y --> z\n", "<!-- x -->", false},
		{"block", "<!-- a\nb\n-->\n", "<!-- a\nb\n-->", true},
		{"indented block", "   <!-- c -->\n", "<!-- c -->", true},
		{"block in a quote", "> <!-- c -->\n> next\n", "<!-- c -->", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.HTMLComment)
			if len(nodes) != 1 {
				t.Fatalf("%d comments: %+v", len(nodes), nodes)
			}
			n := nodes[0]
			if !strings.Contains(tc.src[n.Start:n.End], tc.comment) {
				t.Fatalf("comment range %q does not hold %q", tc.src[n.Start:n.End], tc.comment)
			}
			if !tc.block && n.Text != tc.comment {
				t.Fatalf("inline comment text %q, want %q", n.Text, tc.comment)
			}
			if n.Block != tc.block {
				t.Fatalf("comment block=%v, want %v", n.Block, tc.block)
			}
			if tc.block {
				// A block's marker is whole lines, its indentation and line
				// ending included, so no fragment of the comment remains.
				first := d.LineOf(n.Start)
				last := d.LineOf(max(n.Start, n.End-1))
				if n.Start != d.LineStart(first) || n.End != min(d.LineEnd(last)+1, len(tc.src)) {
					t.Fatalf("block comment %+v is not whole lines", n.Markers)
				}
			} else if len(n.Markers) != 1 || n.Markers[0] != (markdown.Range{Start: n.Start, End: n.End}) {
				t.Fatalf("inline comment markers %+v", n.Markers)
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// A comment beside text hides its own bytes only; the text on both sides is
// untouched by the node.
func TestHTMLCommentBesideText(t *testing.T) {
	const src = "before <!-- c --> after\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.HTMLComment)
	if len(nodes) != 1 {
		t.Fatalf("%d comments", len(nodes))
	}
	n := nodes[0]
	if got := src[n.Start:n.End]; got != "<!-- c -->" {
		t.Fatalf("comment range %q", got)
	}
	if !strings.HasPrefix(src, "before ") || !strings.HasSuffix(src, " after\n") {
		t.Fatalf("the fixture changed: %q", src)
	}
}

// Raw HTML blocks stay source in K2b: no marker, and no node that would hide
// their lines. A block whose first tag is a comment is the exception.
func TestHTMLBlocksStaySource(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		nodes int
	}{
		{"details", "<details>\n<summary>点我展开</summary>\n\nbody\n\n</details>\n", 2},
		{"div", "<div align=\"center\">\n  text\n</div>\n", 1},
		{"image on its own line", "<img src=\"x.png\" alt=\"X\">\n", 1},
		{"declaration", "<!DOCTYPE html>\n", 1},
		{"comment inside a tag", "<div><!-- c --></div>\n", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.HTMLBlock)
			if len(nodes) != tc.nodes {
				t.Fatalf("%d raw blocks, want %d: %+v", len(nodes), tc.nodes, nodes)
			}
			for _, n := range nodes {
				if len(n.Markers) != 0 {
					t.Fatalf("raw block %q has markers %+v", n.Text, n.Markers)
				}
			}
			if comments := nodesOf(d, markdown.HTMLComment); len(comments) != 0 {
				t.Fatalf("raw block %q became a comment: %+v", tc.src, comments)
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// The kinds keep their own names in reports, so a failing test says which
// construct it saw.
func TestHTMLKindNames(t *testing.T) {
	got := []string{
		markdown.InlineHTML.String(),
		markdown.HTMLComment.String(),
		markdown.HTMLBlock.String(),
		markdown.HardBreak.String(),
		markdown.Entity.String(),
	}
	want := []string{"inline html", "html comment", "html block", "hard break", "entity"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("kind names %v, want %v", got, want)
	}
}
