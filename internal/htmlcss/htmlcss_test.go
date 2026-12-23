package htmlcss

import "testing"

func findID(n *Node, id string) *Node {
	if n == nil || n.IsText() {
		return nil
	}
	if n.ID == id {
		return n
	}
	for _, c := range n.Children {
		if got := findID(c, id); got != nil {
			return got
		}
	}
	return nil
}

func firstTag(n *Node, tag string) *Node {
	if n == nil || n.IsText() {
		return nil
	}
	if n.Tag == tag {
		return n
	}
	for _, c := range n.Children {
		if got := firstTag(c, tag); got != nil {
			return got
		}
	}
	return nil
}

func TestParseFragmentAndStyles(t *testing.T) {
	src := `<div id="main" class="note card" style="color: #333; padding: 12px 8px;">
  <strong style="color: red;">Hello <del>World</del></strong>
  <p>Notice &amp; content.</p>
</div>`
	root := ParseFragment(src)
	main := findID(root, "main")
	if main == nil || main.Tag != "div" || !main.HasClass("note") || !main.HasClass("card") {
		t.Fatalf("main node = %+v", main)
	}
	if got := main.TextContent(); got != "Hello World Notice & content." {
		// Whitespace between tags is preserved in text nodes; check the decoded entity.
		if !stringsContains(got, "Notice & content.") {
			t.Fatalf("text content = %q", got)
		}
	}
	strong := firstTag(main, "strong")
	if strong == nil || strong.Attr("style") == "" {
		t.Fatalf("strong = %+v", strong)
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

func TestCascadeSpecificityAndInline(t *testing.T) {
	root := ParseFragment(`<div id="main" class="note"><p id="p" class="note" style="color: blue;">x</p></div>`)
	rules := ParseStylesheet(`
		p { color: green; font-size: 12px; }
		.note { color: red; background-color: #f5f5f5; }
		#p { color: purple; }
		div p { font-weight: bold; }
		p { color: orange; }
	`)
	Compute(root, rules, DefaultFontSize)
	p := findID(root, "p")
	if p == nil {
		t.Fatal("no p")
	}
	if !p.Style.Color.Set || p.Style.Color.R != 0 || p.Style.Color.B != 255 {
		t.Fatalf("inline color = %+v, want blue", p.Style.Color)
	}
	if p.Style.FontSize.Value != 12 || p.Style.FontSize.Unit != UnitPx {
		t.Fatalf("font size = %+v, want 12px", p.Style.FontSize)
	}
	if p.Style.FontWeight != 700 {
		t.Fatalf("font weight = %d, want 700 from descendant selector", p.Style.FontWeight)
	}
	if !p.Style.BackgroundColor.Set || p.Style.BackgroundColor.R != 0xf5 {
		t.Fatalf("background = %+v", p.Style.BackgroundColor)
	}
}

func TestCascadeOrderWithinSameSpecificity(t *testing.T) {
	root := ParseFragment(`<div class="a" id="x">t</div>`)
	rules := ParseStylesheet(`.a { color: red; } .a { color: green; } #x { color: blue; } #x { color: purple; }`)
	Compute(root, rules, DefaultFontSize)
	d := findID(root, "x")
	if d.Style.Color.R != 128 || d.Style.Color.G != 0 || d.Style.Color.B != 128 {
		t.Fatalf("color = %+v, want later #id purple", d.Style.Color)
	}
	// Tag < class < id without inline.
	root2 := ParseFragment(`<div id="y" class="b">t</div>`)
	rules2 := ParseStylesheet(`div { color: red; } .b { color: green; } #y { color: blue; }`)
	Compute(root2, rules2, DefaultFontSize)
	d2 := findID(root2, "y")
	if d2.Style.Color.B != 255 || d2.Style.Color.R != 0 {
		t.Fatalf("color = %+v, want blue", d2.Style.Color)
	}
}

func TestInheritanceAndDefaults(t *testing.T) {
	root := ParseFragment(`<div id="outer" style="color: #333; font-size: 20px; font-weight: 600;"><span id="inner"><del id="del">x</del></span></div>`)
	rules := ParseStylesheet(`span { font-style: italic; }`)
	Compute(root, rules, DefaultFontSize)
	outer := findID(root, "outer")
	inner := findID(root, "inner")
	del := findID(root, "del")
	if inner.Style.Color != outer.Style.Color || inner.Style.FontSize.Value != 20 ||
		inner.Style.FontWeight != 600 || inner.Style.FontStyle != FontStyleItalic {
		t.Fatalf("inner style = %+v", inner.Style)
	}
	if del.Style.TextDecoration&DecorationLineThrough == 0 {
		t.Fatalf("del decoration = %v, want line-through", del.Style.TextDecoration)
	}
	if del.Style.Color != outer.Style.Color || del.Style.FontSize.Value != 20 {
		t.Fatalf("del inherited = %+v", del.Style)
	}
}

func TestSelectorsAndUnsupportedIgnored(t *testing.T) {
	root := ParseFragment(`<div class="note"><strong id="s">x</strong><p class="note" id="p">y</p></div>`)
	rules := ParseStylesheet(`
		/* comment */
		.note strong { color: #d33; }
		div.note, div#main { padding: 4px; }
		p:hover { color: red; }
		p { color: green; font-family: fantasy; bogus-prop: 1; width: 50%; }
		@media screen { p { color: blue; } }
	`)
	Compute(root, rules, DefaultFontSize)
	strong := findID(root, "s")
	if strong.Style.Color.R != 0xdd || strong.Style.Color.G != 0x33 {
		t.Fatalf("strong color = %+v", strong.Style.Color)
	}
	div := firstTag(root, "div")
	if got := div.Style.Padding[0]; got.Value != 4 || got.Unit != UnitPx {
		t.Fatalf("div padding = %+v", div.Style.Padding)
	}
	p := findID(root, "p")
	if p.Style.Color.R != 0 || p.Style.Color.G != 128 {
		t.Fatalf("p color = %+v, want green (hover and @media ignored)", p.Style.Color)
	}
	if p.Style.Width.Unit != UnitPercent || p.Style.Width.Value != 50 {
		t.Fatalf("p width = %+v, want 50%%", p.Style.Width)
	}
}

func TestUnsafeValuesIgnored(t *testing.T) {
	root := ParseFragment(`<div id="d" style="color: expression(alert(1)); background-color: red; width: url(x);">x</div>`)
	rules := ParseStylesheet(`div { color: red; color: expression(1); font-size: 20px; }`)
	Compute(root, rules, DefaultFontSize)
	d := findID(root, "d")
	if !d.Style.BackgroundColor.Set || d.Style.BackgroundColor.R != 255 {
		t.Fatalf("background = %+v", d.Style.BackgroundColor)
	}
	if d.Style.Color.R != 255 || d.Style.Color.G != 0 {
		t.Fatalf("color = %+v, want red from rule; inline expression ignored", d.Style.Color)
	}
	if d.Style.Width.IsSet() {
		t.Fatalf("width = %+v, want unset for url()", d.Style.Width)
	}
}

func TestStyleTextsAndBorderFlex(t *testing.T) {
	root := ParseFragment(`<style>.card { background-color: #f5f5f5; padding: 16px; border-radius: 8px; border: 1px solid #ccc; display: flex; flex-direction: row; justify-content: center; align-items: center; gap: 8px; }</style><div class="card">x</div>`)
	texts := StyleTexts(root)
	if len(texts) != 1 {
		t.Fatalf("style texts = %q", texts)
	}
	rules := ParseStylesheet(texts[0])
	Compute(root, rules, DefaultFontSize)
	card := firstTag(root, "div")
	if card == nil {
		t.Fatal("no div")
	}
	if card.Style.Display != DisplayFlex || card.Style.FlexDirection != FlexRow ||
		card.Style.JustifyContent != JustifyCenter || card.Style.AlignItems != AlignCenter ||
		card.Style.Gap.Value != 8 || card.Style.BorderRadius.Value != 8 {
		t.Fatalf("card style = %+v", card.Style)
	}
	if card.Style.Border.Width.Value != 1 || card.Style.Border.Style != BorderSolid || !card.Style.Border.Color.Set {
		t.Fatalf("border = %+v", card.Style.Border)
	}
	if card.Style.Padding[0].Value != 16 || card.Style.BackgroundColor.R != 0xf5 {
		t.Fatalf("padding/background = %+v / %+v", card.Style.Padding, card.Style.BackgroundColor)
	}
}

func TestFontRelativeUnits(t *testing.T) {
	root := ParseFragment(`<div id="a" style="font-size: 2em; width: 10em; margin: 1rem; border-radius: 50%;"><span id="b" style="font-size: 50%;">x</span></div>`)
	Compute(root, ParseStylesheet(""), DefaultFontSize)
	a := findID(root, "a")
	if a.Style.FontSize.Value != 32 || a.Style.Width.Value != 320 || a.Style.Margin[0].Value != 16 {
		t.Fatalf("a style = %+v", a.Style)
	}
	if a.Style.BorderRadius.Unit != UnitPercent || a.Style.BorderRadius.Value != 50 {
		t.Fatalf("radius = %+v", a.Style.BorderRadius)
	}
	b := findID(root, "b")
	if b.Style.FontSize.Value != 16 {
		t.Fatalf("b font size = %+v, want 16", b.Style.FontSize)
	}
}

// HTML align presentation attributes map to text/box alignment on block
// containers and to alignment hints on images; width/height attributes map to
// px/percent sizes, while CSS rules and inline style override them. max-width
// is parsed as a CSS length and resolves em/rem against the element font size.
func TestAlignAndImagePresentationAttributes(t *testing.T) {
	root := ParseFragment(`<div id="d" align="center"><p id="p" align="right">x</p><h1 id="h" align="center">H</h1><img id="i" src="a.png" width="120" height="50%" align="right" style="max-width: 25%; width: 150px"></div>`)
	Compute(root, nil, DefaultFontSize)
	d := findID(root, "d")
	p := findID(root, "p")
	h := findID(root, "h")
	i := findID(root, "i")
	if d.Style.TextAlign != TextAlignCenter || p.Style.TextAlign != TextAlignRight || h.Style.TextAlign != TextAlignCenter {
		t.Fatalf("container aligns = div %v p %v h1 %v", d.Style.TextAlign, p.Style.TextAlign, h.Style.TextAlign)
	}
	if !i.Style.Width.IsSet() || i.Style.Width.Unit != UnitPx || i.Style.Width.Value != 150 {
		t.Fatalf("img width = %+v, want inline style 150px over width attr", i.Style.Width)
	}
	if !i.Style.Height.IsSet() || i.Style.Height.Unit != UnitPercent || i.Style.Height.Value != 50 {
		t.Fatalf("img height = %+v, want attr 50%%", i.Style.Height)
	}
	if !i.Style.HasMaxWidth() || i.Style.MaxWidth.Unit != UnitPercent || i.Style.MaxWidth.Value != 25 {
		t.Fatalf("img max-width = %+v, want 25%%", i.Style.MaxWidth)
	}
	if i.Style.TextAlign != TextAlignRight {
		t.Fatalf("img align = %v, want right from align attr", i.Style.TextAlign)
	}

	root2 := ParseFragment(`<div id="a" align="center" style="text-align: left"><img id="i" width="50" height="20"></div>`)
	rules := ParseStylesheet(`img { width: 80px; height: 30%; max-width: 10em; }`)
	Compute(root2, rules, DefaultFontSize)
	a := findID(root2, "a")
	img := findID(root2, "i")
	if a.Style.TextAlign != TextAlignLeft {
		t.Fatalf("inline text-align did not override align attr: %v", a.Style.TextAlign)
	}
	if img.Style.Width.Unit != UnitPx || img.Style.Width.Value != 80 {
		t.Fatalf("stylesheet width did not override attr: %+v", img.Style.Width)
	}
	if img.Style.Height.Unit != UnitPercent || img.Style.Height.Value != 30 {
		t.Fatalf("stylesheet height = %+v, want 30%%", img.Style.Height)
	}
	if !img.Style.HasMaxWidth() || img.Style.MaxWidth.Unit != UnitPx || img.Style.MaxWidth.Value != 160 {
		t.Fatalf("max-width em resolution = %+v, want 160px", img.Style.MaxWidth)
	}
	// No align attribute leaves text-align unset (the shell's HTML default is
	// left) so a standalone raw HTML image can default to center.
	plain := ParseFragment(`<div id="plain">x</div>`)
	Compute(plain, nil, DefaultFontSize)
	if got := findID(plain, "plain").Style.TextAlign; got != 0 {
		t.Fatalf("unstyled div text-align = %v, want unset", got)
	}
	// Percent width/height attributes parse as percentages.
	pct := ParseFragment(`<img id="pct" width="50%" height="40%">`)
	Compute(pct, nil, DefaultFontSize)
	pi := findID(pct, "pct")
	if pi.Style.Width.Unit != UnitPercent || pi.Style.Width.Value != 50 ||
		pi.Style.Height.Unit != UnitPercent || pi.Style.Height.Value != 40 {
		t.Fatalf("percent attributes = %+v / %+v", pi.Style.Width, pi.Style.Height)
	}
}
