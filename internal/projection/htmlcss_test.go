package projection_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func htmlTag(n *htmlcss.Node, tag string) *htmlcss.Node {
	if n == nil || n.IsText() {
		return nil
	}
	if n.Tag == tag {
		return n
	}
	for _, c := range n.Children {
		if got := htmlTag(c, tag); got != nil {
			return got
		}
	}
	return nil
}

func htmlClass(n *htmlcss.Node, class string) *htmlcss.Node {
	if n == nil || n.IsText() {
		return nil
	}
	if n.HasClass(class) {
		return n
	}
	for _, c := range n.Children {
		if got := htmlClass(c, class); got != nil {
			return got
		}
	}
	return nil
}

func htmlText(n *htmlcss.Node, want string) *htmlcss.Node {
	if n == nil {
		return nil
	}
	if n.IsText() && n.Text == want {
		return n
	}
	for _, c := range n.Children {
		if got := htmlText(c, want); got != nil {
			return got
		}
	}
	return nil
}

func allTags(n *htmlcss.Node, tag string, out *[]*htmlcss.Node) {
	if n == nil || n.IsText() {
		return
	}
	if n.Tag == tag {
		*out = append(*out, n)
	}
	for _, c := range n.Children {
		allTags(c, tag, out)
	}
}

func hiddenProjection(src string) projection.Result {
	return projection.Build(markdown.Parse(src), []projection.Selection{
		{Anchor: len(src), Head: len(src)},
	}, projection.RevealSpan)
}

// Acceptance A: an inline style on a block sets color and bold on its text.
func TestHTMLCSSInlineStyleProjection(t *testing.T) {
	const src = "<p style=\"color: red; font-weight: bold;\">\n    Hello World\n</p>\n"
	res := hiddenProjection(src)
	if len(res.HTMLBlocks) != 1 {
		t.Fatalf("HTML blocks = %d, want 1", len(res.HTMLBlocks))
	}
	p := htmlTag(res.HTMLBlocks[0].Root, "p")
	if p == nil {
		t.Fatal("no p element")
	}
	if !p.Style.Color.Set || p.Style.Color.R != 255 || p.Style.Color.G != 0 || p.Style.Color.B != 0 {
		t.Fatalf("p color = %+v, want red", p.Style.Color)
	}
	if p.Style.FontWeight != 700 {
		t.Fatalf("p weight = %d, want 700", p.Style.FontWeight)
	}
	text := htmlText(p, "    Hello World\n")
	if text == nil {
		// The parser keeps the newline/indent inside the single text node;
		// check the text node that holds Hello World.
		var find func(*htmlcss.Node) *htmlcss.Node
		find = func(n *htmlcss.Node) *htmlcss.Node {
			if n.IsText() && stringsContains(n.Text, "Hello World") {
				return n
			}
			for _, c := range n.Children {
				if got := find(c); got != nil {
					return got
				}
			}
			return nil
		}
		text = find(p)
	}
	if text == nil || text.Style.Color.R != 255 || text.Style.FontWeight != 700 {
		t.Fatalf("text style = %+v, want inherited red bold", text)
	}
}

func stringsContains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

// Acceptance B: nested inline styles inherit color, override it on strong,
// and combine bold with del's strikethrough.
func TestHTMLCSSNestedStyleProjection(t *testing.T) {
	const src = "<div style=\"color: #333;\">\n    <strong style=\"color: red;\">\n        Hello\n        <del>World</del>\n    </strong>\n</div>\n"
	res := hiddenProjection(src)
	if len(res.HTMLBlocks) != 1 {
		t.Fatalf("HTML blocks = %d, want 1", len(res.HTMLBlocks))
	}
	div := htmlTag(res.HTMLBlocks[0].Root, "div")
	strong := htmlTag(res.HTMLBlocks[0].Root, "strong")
	del := htmlTag(res.HTMLBlocks[0].Root, "del")
	if div == nil || strong == nil || del == nil {
		t.Fatal("missing div/strong/del")
	}
	if div.Style.Color.R != 0x33 || div.Style.Color.G != 0x33 || div.Style.Color.B != 0x33 {
		t.Fatalf("div color = %+v, want #333", div.Style.Color)
	}
	if strong.Style.Color.R != 255 || strong.Style.Color.G != 0 || strong.Style.FontWeight != 700 {
		t.Fatalf("strong style = %+v", strong.Style)
	}
	if del.Style.Color.R != 255 || del.Style.FontWeight != 700 ||
		del.Style.TextDecoration&htmlcss.DecorationLineThrough == 0 {
		t.Fatalf("del style = %+v, want inherited red bold + line-through", del.Style)
	}
	world := htmlText(del, "World")
	if world == nil {
		var find func(*htmlcss.Node) *htmlcss.Node
		find = func(n *htmlcss.Node) *htmlcss.Node {
			if n.IsText() && stringsContains(n.Text, "World") {
				return n
			}
			for _, c := range n.Children {
				if got := find(c); got != nil {
					return got
				}
			}
			return nil
		}
		world = find(del)
	}
	if world == nil || world.Style.Color.R != 255 || world.Style.FontWeight != 700 ||
		world.Style.TextDecoration&htmlcss.DecorationLineThrough == 0 {
		t.Fatalf("World text style = %+v", world)
	}
}

// Acceptance C: a <style> element contributes rules but is not rendered as
// content; selectors and declarations style the native block tree.
func TestHTMLCSSStyleElementProjection(t *testing.T) {
	const src = "<style>\n.note {\n    background-color: #f5f5f5;\n    padding: 12px;\n    border-radius: 8px;\n}\n\n.note strong {\n    color: #d33;\n}\n</style>\n\n<div class=\"note\">\n    <strong>Important</strong>\n    <p>Notice content.</p>\n</div>\n"
	res := hiddenProjection(src)
	if len(res.HTMLBlocks) != 1 {
		t.Fatalf("HTML blocks = %d, want only the div", len(res.HTMLBlocks))
	}
	if len(res.Replacements) != 2 {
		t.Fatalf("replacements = %+v, want style and div hidden", res.Replacements)
	}
	hb := res.HTMLBlocks[0]
	note := htmlClass(hb.Root, "note")
	if note == nil {
		t.Fatal("no .note element")
	}
	if !note.Style.BackgroundColor.Set || note.Style.BackgroundColor.R != 0xf5 ||
		note.Style.BackgroundColor.G != 0xf5 || note.Style.BackgroundColor.B != 0xf5 {
		t.Fatalf("note background = %+v", note.Style.BackgroundColor)
	}
	if note.Style.Padding[0].Value != 12 || note.Style.Padding[0].Unit != htmlcss.UnitPx {
		t.Fatalf("note padding = %+v", note.Style.Padding)
	}
	if note.Style.BorderRadius.Value != 8 || note.Style.BorderRadius.Unit != htmlcss.UnitPx {
		t.Fatalf("note radius = %+v", note.Style.BorderRadius)
	}
	strong := htmlTag(note, "strong")
	if strong == nil || strong.Style.Color.R != 0xdd || strong.Style.Color.G != 0x33 || strong.Style.FontWeight != 700 {
		t.Fatalf("strong style = %+v", strong)
	}
	p := htmlTag(note, "p")
	if p == nil || !stringsContains(p.TextContent(), "Notice content.") {
		t.Fatalf("p = %+v", p)
	}
}

// Acceptance D: Markdown and styled HTML blocks coexist without disturbing
// Markdown runs or the source.
func TestHTMLCSSMarkdownMixProjection(t *testing.T) {
	const src = "# Document\n\n这是 **Markdown 粗体**。\n\n<div style=\"padding: 12px; background-color: #f5f5f5;\">\n    <strong>HTML 粗体</strong>\n</div>\n\n继续 Markdown，包含 ~~删除线~~。\n"
	res := hiddenProjection(src)
	if len(res.HTMLBlocks) != 1 {
		t.Fatalf("HTML blocks = %d, want 1", len(res.HTMLBlocks))
	}
	if len(res.Headings) == 0 || res.Headings[0].Line != 0 || res.Headings[0].Level != 1 {
		t.Fatalf("headings = %+v", res.Headings)
	}
	hasBold, hasStrike := false, false
	for _, r := range res.Runs {
		if r.Style&projection.Bold != 0 {
			hasBold = true
		}
		if r.Style&projection.Strikethrough != 0 {
			hasStrike = true
		}
	}
	if !hasBold || !hasStrike {
		t.Fatalf("Markdown runs = %+v, want bold and strikethrough", res.Runs)
	}
	div := htmlTag(res.HTMLBlocks[0].Root, "div")
	if div == nil || div.Style.Padding[0].Value != 12 || div.Style.BackgroundColor.R != 0xf5 {
		t.Fatalf("HTML div style = %+v", div)
	}
	if strong := htmlTag(div, "strong"); strong == nil || strong.Style.FontWeight != 700 {
		t.Fatalf("HTML strong = %+v", strong)
	}
	if got := markdown.Parse(src).Src(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Acceptance E: tag < class < id < inline style, with later same-specificity
// rules winning.
func TestHTMLCSSCascadeProjection(t *testing.T) {
	const src = "<style>\ndiv { color: green; }\n.cls { color: red; }\n#main { color: blue; }\n#main { color: teal; }\n</style>\n\n<div id=\"tag\">tag</div>\n<div class=\"cls\">class</div>\n<div id=\"main\" class=\"cls\">id</div>\n<div id=\"main\" class=\"cls\" style=\"color: purple;\">inline</div>\n"
	res := hiddenProjection(src)
	if len(res.HTMLBlocks) != 1 {
		t.Fatalf("HTML blocks = %d, want 1", len(res.HTMLBlocks))
	}
	var divs []*htmlcss.Node
	allTags(res.HTMLBlocks[0].Root, "div", &divs)
	if len(divs) != 4 {
		t.Fatalf("divs = %d, want 4", len(divs))
	}
	// tag -> green
	if divs[0].Style.Color.G != 128 || divs[0].Style.Color.R != 0 {
		t.Fatalf("tag color = %+v, want green", divs[0].Style.Color)
	}
	// class -> red
	if divs[1].Style.Color.R != 255 || divs[1].Style.Color.G != 0 {
		t.Fatalf("class color = %+v, want red", divs[1].Style.Color)
	}
	// id -> later teal (same specificity, later wins)
	if divs[2].Style.Color.G != 128 || divs[2].Style.Color.B != 128 || divs[2].Style.Color.R != 0 {
		t.Fatalf("id color = %+v, want teal", divs[2].Style.Color)
	}
	// inline -> purple
	if divs[3].Style.Color.R != 128 || divs[3].Style.Color.B != 128 || divs[3].Style.Color.G != 0 {
		t.Fatalf("inline color = %+v, want purple", divs[3].Style.Color)
	}
}
