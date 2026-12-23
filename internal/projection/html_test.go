package projection_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func project(src string, sels ...projection.Selection) projection.Result {
	return projection.Build(markdown.Parse(src), sels, projection.RevealSpan)
}

func caret(at int) projection.Selection { return projection.Selection{Anchor: at, Head: at} }

// An inline tag hides while the caret is away from it, and its own tag comes
// back when the caret touches it, as every other inline construct does. The
// text between the tags is never hidden.
func TestInlineHTMLHidesAndReveals(t *testing.T) {
	const src = "<kbd>Ctrl</kbd> x\n"
	at := func(s string) int { return strings.Index(src, s) }
	open, close := at("<kbd>"), at("</kbd>")
	for _, tc := range []struct {
		name string
		sels []projection.Selection
		want string
	}{
		{"no caret", nil, "0:5 9:15"},
		{"inside the text", []projection.Selection{caret(at("Ctrl") + 1)}, "0:5 9:15"},
		{"on the opening tag", []projection.Selection{caret(open)}, "9:15"},
		{"at the opening tag's end", []projection.Selection{caret(open + 5)}, "9:15"},
		{"on the closing tag", []projection.Selection{caret(close)}, "0:5"},
		{"after the closing tag", []projection.Selection{caret(close + 7)}, "0:5 9:15"},
		{"selection over the tag", []projection.Selection{{Anchor: open, Head: open + 5}}, "9:15"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := project(src, tc.sels...)
			if got := ranges(res.Replacements); got != tc.want {
				t.Fatalf("hidden %q, want %q", got, tc.want)
			}
			for _, r := range res.Replacements {
				if r.Text != "" {
					t.Fatalf("a tag replacement shows text: %+v", r)
				}
			}
		})
	}
}

// A tag whose visible effect the preview cannot draw is never hidden: a line
// break or control would otherwise leave nothing at all. An inline <img> is
// now an inline image descriptor (see images_test.go), not a source tag.
func TestInlineHTMLSourceTagsStayVisible(t *testing.T) {
	for _, src := range []string{
		"a<br>b\n",
		"a<hr>b\n",
		`a<input type="text">b` + "\n",
		"a<script>x</script>b\n",
		`a <?php echo "x" ?> b` + "\n",
		"a <![CDATA[<b>]]> b\n",
		"a <!DOCTYPE html> b\n",
	} {
		t.Run(src, func(t *testing.T) {
			for at := 0; at <= len(src); at++ {
				res := project(src, caret(at))
				if len(res.Replacements) != 0 {
					t.Fatalf("caret %d hid a source tag: %q", at, ranges(res.Replacements))
				}
			}
		})
	}
}

// While a source-only element is open, every tag inside it stays source, and
// the context ends with the matching close tag. Embedded pictures, SVG and
// objects are therefore never partially hidden.
func TestSourceOnlyHTMLStaysSource(t *testing.T) {
	for _, src := range []string{
		"a <svg><rect/><text>T</text></svg> b\n",
		`a <picture><source srcset="x"><img src="y"></picture> b` + "\n",
		`a <object><param name="x"></object> b` + "\n",
		"a <svg><b>x</b></svg> b\n",
		"a <svg><!-- c --></svg> b\n",
		"a <svg><text>&amp;</text></svg> b\n",
	} {
		t.Run(src, func(t *testing.T) {
			for at := 0; at <= len(src); at++ {
				res := project(src, caret(at))
				if len(res.Replacements) != 0 {
					t.Fatalf("caret %d hid part of a source-only element: %q", at, ranges(res.Replacements))
				}
				if len(res.ImageInlines) != 0 {
					t.Fatalf("caret %d emitted an inline image inside a source-only element: %+v", at, res.ImageInlines)
				}
			}
		})
	}

	// A formatting tag after the closing source-only tag is ordinary syntax.
	const after = "a <svg></svg> <b>y</b>\n"
	if got := ranges(project(after).Replacements); got != "14:17 18:22" {
		t.Fatalf("the tag after the context hid %q", got)
	}
}

// An autolink's label is the raw URL. An entity in it is not decoded text, so
// no replacement may hide it: the copied URL and the click destination keep the
// source spelling.
func TestAutolinkEntitiesAreNotReplaced(t *testing.T) {
	const bare = "https://example.com/?a=1&amp;b=2\n"
	if res := project(bare); len(res.Replacements) != 0 {
		t.Fatalf("the bare autolink hides %q", ranges(res.Replacements))
	}

	const angle = "<https://example.com/?a=1&amp;b=2>\n"
	res := project(angle)
	for _, r := range res.Replacements {
		if r.Text != "" {
			t.Fatalf("the angle autolink replacement shows text: %+v", r)
		}
		entity := strings.Index(angle, "&amp;")
		if r.Start < entity+len("&amp;") && entity < r.End {
			t.Fatalf("replacement %+v hides the autolink entity", r)
		}
	}
}

// A comment hides exactly its own bytes, and a caret touching it reveals the
// source. Text beside it stays.
func TestInlineCommentHidesAndReveals(t *testing.T) {
	const src = "a <!-- c --> b\n"
	start := strings.Index(src, "<!--")
	end := start + len("<!-- c -->")
	for _, tc := range []struct {
		name string
		sels []projection.Selection
		want string
	}{
		{"no caret", nil, "2:12"},
		{"before it", []projection.Selection{caret(0)}, "2:12"},
		{"on its first byte", []projection.Selection{caret(start)}, ""},
		{"inside it", []projection.Selection{caret(start + 4)}, ""},
		{"on its end", []projection.Selection{caret(end)}, ""},
		{"after it", []projection.Selection{caret(end + 1)}, "2:12"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := project(src, tc.sels...)
			if got := ranges(res.Replacements); got != tc.want {
				t.Fatalf("hidden %q, want %q", got, tc.want)
			}
		})
	}
	if got := src[:start] + src[end:]; got != "a  b\n" {
		t.Fatalf("the comment does not hide exactly its bytes: %q", got)
	}
}

// A comment block hides its whole lines while the caret is outside it, and any
// caret on one of its lines reveals the source.
func TestBlockCommentHidesLines(t *testing.T) {
	const src = "<!-- a\nb\n-->\n\ntext\n"
	end := strings.Index(src, "-->") + len("-->\n")
	for _, tc := range []struct {
		name string
		sels []projection.Selection
		want string
	}{
		{"no caret", nil, "0:13"},
		{"inside the comment's first line", []projection.Selection{caret(2)}, ""},
		{"inside its middle line", []projection.Selection{caret(7)}, ""},
		{"inside its last line", []projection.Selection{caret(10)}, ""},
		{"on the blank line after it", []projection.Selection{caret(14)}, "0:13"},
		{"selection across it", []projection.Selection{{Anchor: 0, Head: end}}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ranges(project(src, tc.sels...).Replacements); got != tc.want {
				t.Fatalf("hidden %q, want %q", got, tc.want)
			}
		})
	}
}

// A comment block beside text hides the comment's lines only; the text on the
// next line is not part of the block.
func TestBlockCommentBesideText(t *testing.T) {
	const src = "<!-- c -->\ntext\n"
	res := project(src)
	if got := ranges(res.Replacements); got != "0:11" {
		t.Fatalf("hidden %q", got)
	}
	if got := src[res.Replacements[0].End:]; got != "text\n" {
		t.Fatalf("the comment took the text with it: %q", got)
	}
}

// A comment block in a quote hides the comment, not the quote's prefix: the bar
// stays and the quote's other lines keep their own bars.
func TestCommentBlockInQuoteKeepsBar(t *testing.T) {
	const src = "> <!-- c -->\n> next\n"
	res := project(src)
	if got := ranges(res.Replacements); got != "2:13" {
		t.Fatalf("hidden %q", got)
	}
	if got := bars(res.QuoteBars); got != "0:2 13:15" {
		t.Fatalf("bars %q, want the comment line's and the next line's", got)
	}
	assertApart(t, res)
}

// A comment block at the start of a list item or quote hides only the comment:
// the bullet, task box or quote bar remains a construct of its own.
func TestCommentBlockKeepsContainerMarkers(t *testing.T) {
	for _, tc := range []struct {
		name   string
		src    string
		hidden string
		texts  string
		boxes  string
		bars   string
	}{
		{"list", "- <!-- c -->\n", "0:2 2:13", "• |", "", ""},
		{"task", "- [ ] <!-- c -->\n", "0:2 6:17", "|", "2:6:false", ""},
		{"quote", "> <!-- c -->\n> next\n", "2:13", "", "", "0:2 13:15"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := project(tc.src)
			if got := ranges(res.Replacements); got != tc.hidden {
				t.Fatalf("hidden %q, want %q", got, tc.hidden)
			}
			if got := texts(res.Replacements); got != tc.texts {
				t.Fatalf("texts %q, want %q", got, tc.texts)
			}
			if got := boxes(res.TaskBoxes); got != tc.boxes {
				t.Fatalf("boxes %q, want %q", got, tc.boxes)
			}
			if got := bars(res.QuoteBars); got != tc.bars {
				t.Fatalf("bars %q, want %q", got, tc.bars)
			}
			assertApart(t, res)
			if got := markdown.Parse(tc.src).Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// A renderable raw HTML block is described for native rendering and its
// source lines hide while the caret is outside; a caret on one of its lines
// reveals the source. A declaration with no element stays source.
func TestRawHTMLBlocksProjectAndStaySource(t *testing.T) {
	const src = "<div align=\"center\">\n  text\n</div>\n"
	d := markdown.Parse(src)
	res := projection.Build(d, []projection.Selection{caret(len(src))}, projection.RevealSpan)
	if len(res.HTMLBlocks) != 1 || len(res.Replacements) != 1 {
		t.Fatalf("hidden block = %d descriptors, %d replacements: %+v", len(res.HTMLBlocks), len(res.Replacements), res)
	}
	hb := res.HTMLBlocks[0]
	if hb.Revealed || hb.Start != 0 || hb.End != len(src) || hb.Root == nil {
		t.Fatalf("block descriptor %+v", hb)
	}
	if res.Replacements[0].Start != 0 || res.Replacements[0].End != len(src) {
		t.Fatalf("replacement %+v", res.Replacements[0])
	}
	// A caret on the opening line reveals the source; the block descriptor
	// remains so the preview keeps its block while editing.
	res = projection.Build(d, []projection.Selection{caret(1)}, projection.RevealSpan)
	if len(res.HTMLBlocks) != 1 || !res.HTMLBlocks[0].Revealed || len(res.Replacements) != 0 {
		t.Fatalf("revealed block: %+v", res)
	}
	if d.Src() != src {
		t.Fatalf("source changed to %q", d.Src())
	}
	// A doctype has no renderable element and stays source.
	res = projection.Build(markdown.Parse("<!DOCTYPE html>\n"), nil, projection.RevealSpan)
	if len(res.Replacements) != 0 || len(res.HTMLBlocks) != 0 {
		t.Fatalf("doctype changed: %+v", res)
	}
}

// A hard break's spaces or backslash hide while the caret is elsewhere, and a
// caret on that line shows them again. The newline is never hidden, so the
// break itself stays in the source.
func TestHardBreakHidesAndReveals(t *testing.T) {
	for _, tc := range []struct {
		name     string
		src      string
		hidden   string
		lineEnd  int
		nextLine int
	}{
		{"two spaces", "line one  \nline two\n", "8:10", 10, 11},
		{"backslash", "line one\\\nline two\n", "8:9", 9, 10},
		{"cjk", "第一行  \n第二行\n", "9:11", 11, 12},
		{"three spaces", "line one   \nline two\n", "8:11", 11, 12},
		{"crlf", "line one  \r\nline two\r\n", "8:10", 11, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ranges(project(tc.src).Replacements); got != tc.hidden {
				t.Fatalf("hidden %q, want %q", got, tc.hidden)
			}
			if got := ranges(project(tc.src, caret(0)).Replacements); got != "" {
				t.Fatalf("caret on the line left %q", got)
			}
			if got := ranges(project(tc.src, caret(tc.lineEnd)).Replacements); got != "" {
				t.Fatalf("caret on the line ending left %q", got)
			}
			if got := ranges(project(tc.src, caret(tc.nextLine)).Replacements); got != tc.hidden {
				t.Fatalf("caret on the next line left %q, want %q", got, tc.hidden)
			}
		})
	}
}

// An entity shows the character the parser decoded while the caret is away
// from it, and reveals its source spelling when the caret touches it, as every
// other inline construct does.
func TestEntityProjection(t *testing.T) {
	const src = "A &amp; B &copy;\n"
	for _, tc := range []struct {
		name string
		sels []projection.Selection
		want string
	}{
		{"no caret", nil, "2:7 10:16"},
		{"after the second entity", []projection.Selection{caret(len(src))}, "2:7 10:16"},
		{"on the first entity", []projection.Selection{caret(2)}, "10:16"},
		{"inside the first entity", []projection.Selection{caret(4)}, "10:16"},
		{"on the second entity", []projection.Selection{caret(10)}, "2:7"},
		{"between them", []projection.Selection{caret(8)}, "2:7 10:16"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := project(src, tc.sels...)
			if got := ranges(res.Replacements); got != tc.want {
				t.Fatalf("hidden %q, want %q", got, tc.want)
			}
			for _, r := range res.Replacements {
				if r.Text != "&" && r.Text != "©" {
					t.Fatalf("entity replacement text %q", r.Text)
				}
			}
		})
	}
}

// An entity inside a construct that hides its whole line disappears with it:
// the whole-line replacement wins, and no two spans overlap.
func TestEntityInsideHiddenLine(t *testing.T) {
	const src = "![&amp;](a.png)\n"
	res := project(src, caret(len(src)))
	if len(res.Images) != 1 {
		t.Fatalf("%d images", len(res.Images))
	}
	if got := ranges(res.Replacements); got != "0:16" {
		t.Fatalf("hidden %q, want the whole image line", got)
	}
	assertApart(t, res)
}

// The new constructs share a document with the old ones without overlapping:
// a tag inside emphasis, a hard break after it, and an entity elsewhere.
func TestHTMLBreaksAndEntitiesDoNotOverlap(t *testing.T) {
	const src = "**<kbd>x</kbd>**  \nA &amp; B\n"
	res := project(src, caret(len(src)))
	assertApart(t, res)
	if got := ranges(res.Replacements); got != "0:2 2:7 8:14 14:16 16:18 21:26" {
		t.Fatalf("hidden %q", got)
	}
}

// No malformed HTML, comment or break may make the projection panic or leave a
// span outside the source, whatever the caret position.
func TestMalformedHTMLDoesNotPanic(t *testing.T) {
	for _, src := range []string{
		"<",
		"<kbd",
		"a <!--",
		"<!--",
		"<!-- a\n",
		"<div>",
		"<div>\n<!-- c -->\n</div>\n",
		"<img src=\"x\">",
		"a  \nb\n",
		"a\\\nb\n",
		"&amp;",
		"&#x;",
		"<kbd\nclass=\"x\">b</kbd>",
	} {
		t.Run(src, func(t *testing.T) {
			d := markdown.Parse(src)
			for at := 0; at <= len(src); at++ {
				res := projection.Build(d, []projection.Selection{caret(at)}, projection.RevealSpan)
				for _, r := range res.Replacements {
					if r.Start < 0 || r.End > len(src) || r.Start > r.End {
						t.Fatalf("caret %d: replacement %+v outside %q", at, r, src)
					}
				}
				assertApart(t, res)
			}
		})
	}
}

// A standalone raw HTML img is a block image descriptor, hidden on its line
// outside the caret and revealed on any byte of that line.
func TestHTMLImageBlockProjectsAsImage(t *testing.T) {
	const src = "<img src=\"x.png\" alt=\"A\" title=\"T\">\n"
	d := markdown.Parse(src)
	res := projection.Build(d, []projection.Selection{caret(len(src))}, projection.RevealSpan)
	if len(res.Images) != 1 || len(res.Replacements) != 1 {
		t.Fatalf("images %+v replacements %+v", res.Images, res.Replacements)
	}
	img := res.Images[0]
	if img.Line != 0 || img.Src != "x.png" || img.Alt != "A" || img.Title != "T" ||
		img.Start != 0 || img.End != len(src) || res.Replacements[0].Start != 0 || res.Replacements[0].End != len(src) {
		t.Fatalf("image %+v replacement %+v", img, res.Replacements[0])
	}
	for at := 0; at < len(src); at++ {
		res := projection.Build(d, []projection.Selection{caret(at)}, projection.RevealSpan)
		if len(res.Images) != 0 || len(res.Replacements) != 0 {
			t.Fatalf("caret %d did not reveal the HTML image: %+v", at, res)
		}
	}
	if d.Src() != src {
		t.Fatalf("source changed to %q", d.Src())
	}
}

// Simple <sup>/<sub> spans project a Script descriptor hiding the whole
// span; touching the span reveals it back to ordinary inline HTML/plain text.
func TestSupSubProjectToScripts(t *testing.T) {
	const src = "E = mc<sup>2</sup> and H<sub>2</sub>O\n"
	res := project(src)
	if len(res.Scripts) != 2 {
		t.Fatalf("scripts = %+v, want 2", res.Scripts)
	}
	supStart, supEnd := strings.Index(src, "<sup>"), strings.Index(src, "</sup>")+len("</sup>")
	subStart, subEnd := strings.Index(src, "<sub>"), strings.Index(src, "</sub>")+len("</sub>")
	if res.Scripts[0] != (projection.Script{Start: supStart, End: supEnd, Text: "2", Super: true}) {
		t.Fatalf("first script = %+v", res.Scripts[0])
	}
	if res.Scripts[1] != (projection.Script{Start: subStart, End: subEnd, Text: "2", Super: false}) {
		t.Fatalf("second script = %+v", res.Scripts[1])
	}
	found := false
	for _, r := range res.Replacements {
		if r.Start == supStart && r.End == supEnd && r.Text == "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("whole sup span not hidden: %+v", res.Replacements)
	}
	// A caret inside the inner text reveals the span: no Script descriptor,
	// the tags are ordinary inline HTML and the text stays editable.
	inside := strings.Index(src, "2</sup>")
	res = project(src, caret(inside))
	if len(res.Scripts) != 1 || res.Scripts[0].Super != false {
		t.Fatalf("caret inside sup: scripts = %+v", res.Scripts)
	}
	// A caret on the opening tag reveals the span too.
	onTag := supStart
	res = project(src, caret(onTag))
	if len(res.Scripts) != 1 || res.Scripts[0].Super != false {
		t.Fatalf("caret on sup tag: scripts = %+v", res.Scripts)
	}
	// Content inside complex tags is not a Script.
	rich := project("x <sup><b>2</b></sup> y\n")
	if len(rich.Scripts) != 0 {
		t.Fatalf("nested markup produced a script: %+v", rich.Scripts)
	}
}

// A standalone raw HTML <img> projects its resolved sizing and alignment
// attributes (the README icon case), leaves Markdown images unset, and still
// reveals only the hidden line range.
func TestHTMLImageBlockDisplayAttrsProject(t *testing.T) {
	const icon = "<img src=\"assets/icon.png\" width=\"128\" alt=\"Paper 图标\" align=\"right\">\n"
	res := project(icon, caret(len(icon)))
	if len(res.Images) != 1 {
		t.Fatalf("images %+v", res.Images)
	}
	img := res.Images[0]
	if img.Width.Unit != htmlcss.UnitPx || img.Width.Value != 128 ||
		img.Height.IsSet() || img.MaxWidth.IsSet() || img.Align != htmlcss.TextAlignRight {
		t.Fatalf("icon descriptor sizing = %+v %+v %+v %v", img.Width, img.Height, img.MaxWidth, img.Align)
	}
	if img.Alt != "Paper 图标" || img.Src != "assets/icon.png" {
		t.Fatalf("icon descriptor fields = %+v", img)
	}

	const styled = "<img src=\"pic.png\" style=\"width: 50%; height: 24px; max-width: 300px\">\n"
	res = project(styled, caret(len(styled)))
	si := res.Images[0]
	if si.Width.Unit != htmlcss.UnitPercent || si.Width.Value != 50 ||
		si.Height.Unit != htmlcss.UnitPx || si.Height.Value != 24 ||
		si.MaxWidth.Unit != htmlcss.UnitPx || si.MaxWidth.Value != 300 || si.Align != 0 {
		t.Fatalf("styled descriptor sizing = %+v %+v %+v align %v", si.Width, si.Height, si.MaxWidth, si.Align)
	}

	md := project("![m](pic.png)\n", caret(999))
	if len(md.Images) != 1 || md.Images[0].Width.IsSet() || md.Images[0].Height.IsSet() || md.Images[0].MaxWidth.IsSet() || md.Images[0].Align != 0 {
		t.Fatalf("Markdown image got HTML sizing: %+v", md.Images)
	}
	if got := markdown.Parse(icon).Src(); got != icon {
		t.Fatalf("source changed to %q", got)
	}
	// Every caret position on the raw HTML image line reveals it and emits no
	// image descriptor; source bytes are untouched.
	for at := 0; at < len(icon); at++ {
		r := project(icon, caret(at))
		if len(r.Images) != 0 || len(r.Replacements) != 0 {
			t.Fatalf("caret %d did not reveal raw HTML image: %+v", at, r)
		}
	}
}

// The align presentation attribute on a block container is resolved by
// htmlcss into the projection's HTML block root style.
func TestHTMLBlockContainerAlignProjected(t *testing.T) {
	const src = "<div align=\"center\"><img src=\"pic.png\" width=\"120\" alt=\"x\"></div>\n"
	d := markdown.Parse(src)
	res := projection.Build(d, []projection.Selection{caret(len(src))}, projection.RevealSpan)
	if len(res.HTMLBlocks) != 1 {
		t.Fatalf("html blocks %+v", res.HTMLBlocks)
	}
	div := res.HTMLBlocks[0].Root.Children[0]
	if div.Tag != "div" || div.Style.TextAlign != htmlcss.TextAlignCenter {
		t.Fatalf("container align = %v tag=%q", div.Style.TextAlign, div.Tag)
	}
	var img *htmlcss.Node
	for _, c := range div.Children {
		if !c.IsText() && c.Tag == "img" {
			img = c
		}
	}
	if img == nil || img.Style.Width.Unit != htmlcss.UnitPx || img.Style.Width.Value != 120 || img.Style.TextAlign != htmlcss.TextAlignCenter {
		t.Fatalf("img style = %+v", img)
	}
	// Touching the block reveals source with no block replacement.
	if got := projection.Build(d, []projection.Selection{caret(1)}, projection.RevealSpan); len(got.Replacements) != 0 {
		t.Fatalf("revealed block replacements = %+v", got.Replacements)
	}
	if d.Src() != src {
		t.Fatalf("source changed to %q", d.Src())
	}
}
