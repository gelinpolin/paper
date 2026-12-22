package projection_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// New selectors, !important and font-family flow through Build while the
// source remains untouched and unsupported selectors stay ignored.
func TestHTMLCSSSelectorsImportantFontFamilyProjection(t *testing.T) {
	const src = `<style>
p { color: orange !important; }
div > p:first-child { color: green; }
p[data-role~="note"] { color: red; }
p:nth-child(2) { color: blue; }
h2 + p { font-size: 20px; }
.big { font-family: "Noto Sans", sans-serif; }
.thin { font-weight: 300; }
p:hover { color: pink; }
@media screen { p { color: black; } }
</style>

<div>
  <p id="a" data-role="note primary" class="big" style="color: purple">one</p>
  <p id="b" class="thin" style="color: teal !important">two</p>
  <h2>h</h2>
  <p id="c" class="thin">three</p>
</div>
`
	res := hiddenProjection(src)
	if len(res.HTMLBlocks) != 1 {
		t.Fatalf("HTML blocks = %d, want 1", len(res.HTMLBlocks))
	}
	a := htmlTag(res.HTMLBlocks[0].Root, "p")
	if a == nil {
		t.Fatal("no p element")
	}
	// The stylesheet !important color beats both the inline purple style and
	// the more specific attribute/first-child rules.
	if a.Style.Color.R != 255 || a.Style.Color.G != 165 || a.Style.Color.B != 0 {
		t.Fatalf("a color = %+v, want orange", a.Style.Color)
	}
	if !a.Style.HasFontFamily() || a.Style.FontFamily != "Noto Sans" {
		t.Fatalf("a font family = %q (has=%v), want Noto Sans", a.Style.FontFamily, a.Style.HasFontFamily())
	}
	b := htmlTag(res.HTMLBlocks[0].Root, "p")
	var ps []*htmlcss.Node
	var walk func(*htmlcss.Node)
	walk = func(n *htmlcss.Node) {
		if n == nil || n.IsText() {
			return
		}
		if n.Tag == "p" {
			ps = append(ps, n)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(res.HTMLBlocks[0].Root)
	if len(ps) != 3 || b == nil {
		t.Fatalf("p count = %d, want 3", len(ps))
	}
	if ps[1].Style.Color.R != 0 || ps[1].Style.Color.G != 128 || ps[1].Style.Color.B != 128 {
		t.Fatalf("second p color = %+v, want inline !important teal", ps[1].Style.Color)
	}
	if ps[1].Style.FontWeight != 300 {
		t.Fatalf("second p weight = %d, want 300 from .thin", ps[1].Style.FontWeight)
	}
	if ps[2].Style.FontSize.Value != 20 || ps[2].Style.FontWeight != 300 {
		t.Fatalf("third p size=%v weight=%d, want 20px inherited weight 300",
			ps[2].Style.FontSize, ps[2].Style.FontWeight)
	}
	if ps[2].Style.Color.R != 255 || ps[2].Style.Color.G != 165 || ps[2].Style.Color.B != 0 {
		t.Fatalf("third p color = %+v, want orange important", ps[2].Style.Color)
	}
	if got := markdown.Parse(src).Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Attribute selector and !important also apply to inline HTML descriptors.
func TestHTMLCSSInlineSelectorImportantProjection(t *testing.T) {
	const src = `<style>
span { color: orange !important; }
span[data-x~="hi"] { font-family: Menlo; }
span { color: red; }
</style>

before <span data-x="hi there" style="color: blue">hi</span> after
`
	res := projection.Build(markdown.Parse(src), []projection.Selection{
		{Anchor: len(src), Head: len(src)},
	}, projection.RevealSpan)
	if len(res.HTMLInlines) != 1 {
		t.Fatalf("inline descriptors = %+v, want 1", res.HTMLInlines)
	}
	span := htmlTag(res.HTMLInlines[0].Root, "span")
	if span == nil {
		t.Fatal("no span")
	}
	if span.Style.Color.R != 255 || span.Style.Color.G != 165 || span.Style.Color.B != 0 {
		t.Fatalf("span color = %+v, want orange !important", span.Style.Color)
	}
	if span.Style.FontFamily != "Menlo" {
		t.Fatalf("span family = %q, want Menlo", span.Style.FontFamily)
	}
	if got := markdown.Parse(src).Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

func TestInlineHTMLRelativeFontSizeUsesHeadingBase(t *testing.T) {
	const src = "# 标题 <span style=\"font-size: 1em\">x</span>\n"
	res := hiddenProjection(src)
	if len(res.HTMLInlines) != 1 {
		t.Fatalf("inline html count = %d, want 1", len(res.HTMLInlines))
	}
	inline := res.HTMLInlines[0]
	if inline.HeadingLevel != 1 {
		t.Fatalf("heading level = %d, want 1", inline.HeadingLevel)
	}
	var span *htmlcss.Node
	var walk func(*htmlcss.Node)
	walk = func(n *htmlcss.Node) {
		if n == nil || n.IsText() || span != nil {
			return
		}
		if n.Tag == "span" {
			span = n
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(inline.Root)
	if span == nil || span.Style.FontSize.Value != 32 {
		t.Fatalf("span = %+v, want em base 32", span)
	}
}
