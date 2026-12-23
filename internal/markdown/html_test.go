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

// A tag that renders something other than text stays source: hiding a line
// break, rule, control or script would leave nothing where the source has
// content. An inline <img> is the exception, now a non-block Image node.
func TestHTMLTagsThatStaySource(t *testing.T) {
	const src = `a <br>b<hr>c<input type="text">d` +
		`<script>alert(1)</script>` + "\n"
	d := markdown.Parse(src)
	nodes := nodesOf(d, markdown.InlineHTML)
	if len(nodes) != 5 {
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
		prefix  bool // the block starts after a quote/list prefix
	}{
		{"inline", "a <!-- c --> b\n", "<!-- c -->", false, false},
		{"inline with dashes after", "a <!-- x --> y --> z\n", "<!-- x -->", false, false},
		{"block", "<!-- a\nb\n-->\n", "<!-- a\nb\n-->", true, false},
		{"indented block", "   <!-- c -->\n", "<!-- c -->", true, false},
		{"block in a quote", "> <!-- c -->\n> next\n", "<!-- c -->", true, true},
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
				// A block's marker reaches its line ending, and hides the
				// indentation unless a list/quote prefix owns the start.
				first := d.LineOf(n.Start)
				last := d.LineOf(max(n.Start, n.End-1))
				start := d.LineStart(first)
				if tc.prefix {
					start = n.BlockStart
				}
				if n.Start != start || n.End != min(d.LineEnd(last)+1, len(tc.src)) {
					t.Fatalf("block comment %+v hides %d..%d, want %d..%d", n.Markers, n.Start, n.End, start,
						min(d.LineEnd(last)+1, len(tc.src)))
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

// Declarations, processing instructions and CDATA sections are not formatting
// tags. They have no element to draw, so their source stays exactly as written.
func TestHTMLDeclarationsAndCDATAStaySource(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"processing instruction", "a <?php echo \"x\" ?> b\n"},
		{"CDATA", "a <![CDATA[<b>]]> b\n"},
		{"declaration", "a <!DOCTYPE html> b\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.InlineHTML)
			if len(nodes) != 1 {
				t.Fatalf("%d inline tags: %+v", len(nodes), nodes)
			}
			if len(nodes[0].Markers) != 0 {
				t.Fatalf("%q is hidden: %+v", nodes[0].Text, nodes[0].Markers)
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// A source-only element carries a context: while it is open, every tag inside
// it stays source, even a formatting tag that would otherwise hide. The context
// closes with the matching end tag, so formatting after it hides again.
func TestSourceOnlyHTMLContext(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"svg", "a <svg><rect/><text>T</text></svg> b\n"},
		{"picture", `a <picture><source srcset="x"><img src="y"></picture> b` + "\n"},
		{"object", `a <object><param name="x"></object> b` + "\n"},
		{"formatting inside", "a <svg><b>x</b></svg> b\n"},
		{"nested source-only", "a <svg><foreignObject><div>x</div></foreignObject></svg> b\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.InlineHTML)
			if len(nodes) == 0 {
				t.Fatal("no inline tags")
			}
			for _, n := range nodes {
				if len(n.Markers) != 0 {
					t.Fatalf("%q is hidden inside a source-only element: %+v", n.Text, n.Markers)
				}
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}

	// The context ends with its close tag: the later formatting tags hide.
	const after = "a <svg></svg> <b>y</b>\n"
	d := markdown.Parse(after)
	nodes := nodesOf(d, markdown.InlineHTML)
	if len(nodes) != 4 {
		t.Fatalf("%d tags: %+v", len(nodes), nodes)
	}
	if len(nodes[0].Markers) != 0 || len(nodes[1].Markers) != 0 {
		t.Fatalf("the svg tags hid: %+v", nodes[:2])
	}
	for _, n := range nodes[2:] {
		if len(n.Markers) != 1 || n.Markers[0] != (markdown.Range{Start: n.Start, End: n.End}) {
			t.Fatalf("the tag after the context did not hide: %q %+v", n.Text, n.Markers)
		}
	}
}

// A comment or an entity inside a source-only element stays source with it:
// the raw embedded subtree is not partially rendered.
func TestSourceOnlyHTMLKeepsCommentsAndEntities(t *testing.T) {
	const comment = "a <svg><!-- c --></svg> b\n"
	d := markdown.Parse(comment)
	if got := nodesOf(d, markdown.HTMLComment); len(got) != 0 {
		t.Fatalf("the comment became a hidden comment: %+v", got)
	}
	for _, n := range nodesOf(d, markdown.InlineHTML) {
		if len(n.Markers) != 0 {
			t.Fatalf("%q hid inside svg: %+v", n.Text, n.Markers)
		}
	}

	const entity = "a <svg><text>&amp;</text></svg> b\n"
	if got := nodesOf(markdown.Parse(entity), markdown.Entity); len(got) != 0 {
		t.Fatalf("an entity in svg became a node: %+v", got)
	}

	// The context ends with the close tag: the next entity decodes again.
	const after = "a <svg></svg> &amp; b\n"
	if got := nodesOf(markdown.Parse(after), markdown.Entity); len(got) != 1 || got[0].Text != "&" {
		t.Fatalf("the entity after svg did not decode: %+v", got)
	}
}

// A void source-only tag does not open a source-only context: formatting after
// a frame still hides, as it does after an img or a br.
func TestVoidSourceOnlyHTMLTagDoesNotOpenContext(t *testing.T) {
	const src = "a <frame src=x> <b>y</b>\n"
	for _, n := range markdown.Parse(src).Nodes() {
		if n.Kind == markdown.InlineHTML && n.Text == "<b>" {
			if len(n.Markers) != 1 {
				t.Fatalf("the b after a frame did not hide: %+v", n)
			}
			return
		}
	}
	t.Fatal("no b tag after the frame")
}

// A standalone raw HTML <img> tag is now a block image with decoded
// attributes; inline, mixed, empty-src and multi-line forms stay source.
func TestHTMLImageBlocks(t *testing.T) {
	for _, tc := range []struct {
		name, src, dest, alt, title string
	}{
		{"basic", "<img src=\"pic.png\" alt=\"A &amp; B\" title='T'>\n", "pic.png", "A & B", "T"},
		{"self closing", "<img src=pic.png alt=Hi />\n", "pic.png", "Hi", ""},
		{"spaces", "  <IMG SRC=\"p.png\" ALT='x' TITLE=\"t\">  \n", "p.png", "x", "t"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.Image)
			if len(nodes) != 1 {
				t.Fatalf("images %+v, want 1", nodes)
			}
			n := nodes[0]
			if !n.ImageBlock || n.Dest != tc.dest || n.Alt != tc.alt || n.Title != tc.title {
				t.Fatalf("node %+v", n)
			}
			if len(nodesOf(d, markdown.HTMLBlock)) != 0 {
				t.Fatalf("html image stayed an HTMLBlock")
			}
			if d.Src() != tc.src {
				t.Fatalf("source changed to %q", d.Src())
			}
		})
	}
	for _, src := range []string{
		"a <img src=\"\" alt=\"x\"> b\n",
		"<img src=\"\" alt=\"x\">\n",
		"<img src=\"x.png\"\n  alt=\"x\">\n",
		"<img src=\"x.png\" alt=\"x\" / >\n",
	} {
		d := markdown.Parse(src)
		if nodes := nodesOf(d, markdown.Image); len(nodes) != 0 {
			t.Errorf("%q became image nodes %+v", src, nodes)
		}
		if d.Src() != src {
			t.Errorf("%q changed source", src)
		}
	}
	// Inline tags mixed with text and trailing text are non-block images now.
	for _, tc := range []struct {
		src, block string
	}{
		{"a <img src=\"x.png\"> b\n", "<img src=\"x.png\">"},
		{"<img src=\"x.png\"> tail\n", "<img src=\"x.png\">"},
	} {
		d := markdown.Parse(tc.src)
		nodes := nodesOf(d, markdown.Image)
		if len(nodes) != 1 {
			t.Fatalf("%q: %d image nodes, want 1", tc.src, len(nodes))
		}
		n := nodes[0]
		if n.ImageBlock {
			t.Fatalf("%q: inline HTML image marked as a block", tc.src)
		}
		if got := tc.src[n.Start:n.End]; got != tc.block {
			t.Fatalf("%q: image range %q, want %q", tc.src, got, tc.block)
		}
		if len(n.Markers) != 0 || n.Dest != "x.png" {
			t.Fatalf("%q: image node %+v", tc.src, n)
		}
		if d.Src() != tc.src {
			t.Fatalf("%q changed source", tc.src)
		}
	}
}

// A complete single-line raw HTML <img> outside a source-only container is an
// Image node in every inline context, with its decoded attributes and exact
// tag range; markup inside picture/svg/object stays source.
func TestInlineHTMLImageNode(t *testing.T) {
	const tag = `<img src="pics/a%20b.png" alt="A &amp; B" title='T' width="100" height="40" align="right" style="max-width: 80px">`
	const src = "before " + tag + " after\n"
	d := markdown.Parse(src)
	nodes := imagesOf(d)
	if len(nodes) != 1 {
		t.Fatalf("%d image nodes: %+v", len(nodes), nodes)
	}
	n := nodes[0]
	start := strings.Index(src, "<img")
	if n.ImageBlock || n.Start != start || n.End != start+len(tag) || src[n.Start:n.End] != tag {
		t.Fatalf("inline HTML image node %+v", n)
	}
	if n.Dest != "pics/a%20b.png" || n.Alt != "A & B" || n.Title != "T" ||
		n.Width != "100" || n.Height != "40" || n.Align != "right" || n.Style != "max-width: 80px" {
		t.Fatalf("inline HTML image attrs %+v", n)
	}
	if len(n.Markers) != 0 || d.Src() != src {
		t.Fatalf("inline HTML image hid markers or changed source: %+v", n)
	}
	for _, tc := range []struct {
		name, src, alt string
	}{
		{"heading", "# a " + tag + " b\n", "A & B"},
		{"list", "- item " + tag + " end\n", "A & B"},
		{"quote", "> quote " + tag + " end\n", "A & B"},
		{"emphasis", "**" + tag + "**\n", "A & B"},
		{"linked", "[" + tag + "](https://e.test)\n", "A & B"},
		{"table cell", "| h |\n| - |\n| a " + tag + " |\n", "A & B"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			imgs := imagesOf(d)
			if len(imgs) != 1 {
				t.Fatalf("%d image nodes, want 1: %+v", len(imgs), imgs)
			}
			if imgs[0].ImageBlock || imgs[0].Alt != tc.alt {
				t.Fatalf("node %+v", imgs[0])
			}
			if got := tc.src[imgs[0].Start:imgs[0].End]; got != tag {
				t.Fatalf("range %q, want the tag", got)
			}
			if d.Src() != tc.src {
				t.Fatalf("source changed to %q", d.Src())
			}
		})
	}
	// Inside a source-only container the img stays inline HTML source.
	for _, tc := range []struct{ name, src string }{
		{"picture", `a <picture><source srcset="x"><img src="y"></picture> b` + "\n"},
		{"svg", `a <svg><image href="x"/><img src="y"></svg> b` + "\n"},
		{"object", `a <object><img src="y"></object> b` + "\n"},
	} {
		t.Run("source-only "+tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			if imgs := imagesOf(d); len(imgs) != 0 {
				t.Fatalf("source-only %s image recorded: %+v", tc.name, imgs)
			}
			if d.Src() != tc.src {
				t.Fatalf("source changed to %q", d.Src())
			}
		})
	}
}

// A complete <img> tag inside a Markdown image's description is recorded as
// an Image node too, with a range strictly inside the outer image; the
// projection yields the nested one to the outer image (tested in projection).
func TestInlineHTMLImageInsideMarkdownImageAlt(t *testing.T) {
	const src = `![<img src="inner.png">](outer.png)` + "\n"
	imgs := imagesOf(markdown.Parse(src))
	if len(imgs) != 2 {
		t.Fatalf("images = %+v, want outer and nested inner", imgs)
	}
	if !imgs[0].ImageBlock {
		t.Fatalf("outer image is not a block: %+v", imgs[0])
	}
	if imgs[1].ImageBlock || imgs[1].Dest != "inner.png" ||
		imgs[1].Start <= imgs[0].Start || imgs[1].End >= imgs[0].End {
		t.Fatalf("nested image node = %+v inside %+v", imgs[1], imgs[0])
	}
	if markdown.Parse(src).Src() != src {
		t.Fatal("source changed")
	}
}

// Paired simple <sup>/<sub> tags produce a Script node over the whole span
// while the InlineHTML tag nodes stay for reveal and copy; nested or broken
// pairs stay ordinary inline HTML.
func TestInlineHTMLScriptPairs(t *testing.T) {
	const src = "E = mc<sup>2</sup> and H<sub>2</sub>O, <sup><b>x</b></sup> <sub>a&amp;b</sub> <sup>open" + "\n"
	d := markdown.Parse(src)
	var scripts []markdown.Node
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Script {
			scripts = append(scripts, n)
		}
	}
	if len(scripts) != 2 {
		t.Fatalf("scripts = %d, want only the two simple pairs: %+v", len(scripts), scripts)
	}
	if got := src[scripts[0].Start:scripts[0].End]; got != "<sup>2</sup>" || scripts[0].Text != "2" || !scripts[0].Super {
		t.Fatalf("first script = %q text=%q super=%v", got, scripts[0].Text, scripts[0].Super)
	}
	if got := src[scripts[1].Start:scripts[1].End]; got != "<sub>2</sub>" || scripts[1].Text != "2" || scripts[1].Super {
		t.Fatalf("second script = %q text=%q super=%v", got, scripts[1].Text, scripts[1].Super)
	}
	// Notes order: Script nodes are inserted in source order with line/block
	// set like their tags.
	if scripts[0].Line != 0 || scripts[0].BlockStart != scripts[0].BlockStart {
		t.Fatal("script lost its line metadata")
	}
}

// A standalone raw HTML <img> block records its display attributes
// (width/height/align/style) decoded alongside src/alt/title; Markdown images
// leave them empty. The README icon line is the exact regression fixture.
func TestHTMLImageBlockDisplayAttributes(t *testing.T) {
	const readme = "<img src=\"assets/icon.png\" width=\"128\" alt=\"Paper 图标\" align=\"right\">\n"
	d := markdown.Parse(readme)
	nodes := nodesOf(d, markdown.Image)
	if len(nodes) != 1 {
		t.Fatalf("images %+v, want 1", nodes)
	}
	n := nodes[0]
	if !n.ImageBlock || n.Dest != "assets/icon.png" || n.Width != "128" || n.Height != "" ||
		n.Align != "right" || n.Style != "" || n.Alt != "Paper 图标" {
		t.Fatalf("README image node = %+v", n)
	}
	if d.Src() != readme {
		t.Fatalf("source changed to %q", d.Src())
	}

	for _, tc := range []struct {
		name, src, width, height, align, style string
	}{
		{"numeric and percent", "<img src=\"a.png\" width=\"50%\" height=\"24\" align=center>\n", "50%", "24", "center", ""},
		{"style decoded", "<img src='a.png' style=\"width: 64px; max-width: 50%\" />\n", "", "", "", "width: 64px; max-width: 50%"},
		{"case and spaces", "  <IMG SRC=\"a.png\" WIDTH=\"120 \" HEIGHT=\"60\" ALIGN=\"LEFT\" STYLE=\"max-width: 90px\">  \n", "120 ", "60", "LEFT", "max-width: 90px"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			nodes := nodesOf(d, markdown.Image)
			if len(nodes) != 1 {
				t.Fatalf("images %+v, want 1", nodes)
			}
			n := nodes[0]
			if n.Width != tc.width || n.Height != tc.height || n.Align != tc.align || n.Style != tc.style {
				t.Fatalf("node attrs = width %q height %q align %q style %q", n.Width, n.Height, n.Align, n.Style)
			}
			if d.Src() != tc.src {
				t.Fatalf("source changed to %q", d.Src())
			}
		})
	}
	// A Markdown block image never carries HTML display attributes.
	md := markdown.Parse("![alt](pic.png)\n")
	if got := nodesOf(md, markdown.Image); len(got) != 1 || got[0].Width != "" || got[0].Height != "" || got[0].Align != "" || got[0].Style != "" {
		t.Fatalf("Markdown image attrs = %+v", got)
	}
}
