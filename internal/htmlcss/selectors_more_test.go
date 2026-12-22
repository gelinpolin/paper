package htmlcss

import "testing"

func mustSelector(t *testing.T, expr string) Selector {
	t.Helper()
	sel, ok := parseSelector(expr)
	if !ok {
		t.Fatalf("selector %q was rejected", expr)
	}
	return sel
}

func checkSelectorMatch(t *testing.T, root *Node, id, expr string, want bool) {
	t.Helper()
	n := findID(root, id)
	if n == nil {
		t.Fatalf("no element with id %q", id)
	}
	got := mustSelector(t, expr).matches(n)
	if got != want {
		t.Errorf("selector %q on #%s = %v, want %v", expr, id, got, want)
	}
}

func TestAttributeSelectors(t *testing.T) {
	root := ParseFragment(`<div id="d" data-role="note primary" lang="en-US" title="Hello, World" data-code="AbC" disabled class="a"><p id="p" data-tag="prefix-middle-suffix"></p></div>`)
	cases := []struct {
		expr, id string
		want     bool
	}{
		{`[disabled]`, "d", true},
		{`[data-missing]`, "d", false},
		{`div[disabled]`, "d", true},
		{`[disabled].a`, "d", true},
		{`[title="Hello, World"]`, "d", true},
		{`[title='Hello, World']`, "d", true},
		{`[title=Hello]`, "d", false},
		{`[data-role~=primary]`, "d", true},
		{`[data-role~="note"]`, "d", true},
		{`[data-role~=prim]`, "d", false},
		{`[data-role~=""]`, "d", false},
		{`[lang|=en]`, "d", true},
		{`[lang|="en-US"]`, "d", true},
		{`[lang|=e]`, "d", false},
		{`[title^="Hello"]`, "d", true},
		{`[title$="World"]`, "d", true},
		{`[title*=", "]`, "d", true},
		{`[title^=""]`, "d", false},
		{`[title*=""]`, "d", false},
		{`[data-code="abc"]`, "d", false},
		{`[data-code="abc" i]`, "d", true},
		{`[data-code="ABC" I]`, "d", true},
		{`[data-role~=PRIMARY i]`, "d", true},
		{`p[data-tag^="prefix-"]`, "p", true},
		{`p[data-tag$="-suffix"]`, "p", true},
		{`p[data-tag*="middle"]`, "p", true},
		{`p[data-tag|="prefix"]`, "p", true},
		{`p[data-tag|="pre"]`, "p", false},
	}
	for _, tc := range cases {
		checkSelectorMatch(t, root, tc.id, tc.expr, tc.want)
	}
	for _, expr := range []string{
		`[data-role=]`, `[=x]`, `[data-role~x]`, `[data-role="unterminated]`,
		`[*]`, `[data-role="x" s]`, `[data-role="x" ii]`, `[data-role=x y]`,
		`[data-role][]`, `[data-role!="x"]`, `[1bad]`,
	} {
		if _, ok := parseSelector(expr); ok {
			t.Errorf("unsupported selector %q was accepted", expr)
		}
	}
}

func TestSiblingAndChildCombinators(t *testing.T) {
	root := ParseFragment(`<div id="box">
		<h1 id="h">title</h1>
		text between
		<p id="p1" class="x">one</p>
		<span id="s1"></span>
		<p id="p2" class="x"></p>
		<em id="em"></em>
	</div>`)
	cases := []struct {
		expr, id string
		want     bool
	}{
		{`h1 + p`, "p1", true},
		{`h1 + p`, "p2", false},
		{`h1 + p.x`, "p1", true},
		{`h1 ~ p`, "p1", true},
		{`h1 ~ p`, "p2", true},
		{`h1 ~ em`, "em", true},
		{`p + span`, "s1", true},
		{`span + p`, "p2", true},
		{`span + p`, "p1", false},
		{`p.x ~ em`, "em", true},
		{`div > p`, "p1", true},
		{`div > p`, "p2", true},
		{`div > span`, "s1", true},
		{`div p`, "p1", true},
		{`div h1`, "h", true},
		{`body h1`, "h", false},
		{`h1 + p.x + span`, "s1", true},
		{`h1 ~ p.x + span`, "s1", true},
		{`div > h1 + p + span`, "s1", true},
	}
	for _, tc := range cases {
		checkSelectorMatch(t, root, tc.id, tc.expr, tc.want)
	}
	// Top-level siblings under the fragment root work too.
	top := ParseFragment(`<h1 id="top"></h1><p id="next"></p><p id="later"></p>`)
	checkSelectorMatch(t, top, "next", `h1 + p`, true)
	checkSelectorMatch(t, top, "later", `h1 + p`, false)
	checkSelectorMatch(t, top, "later", `h1 ~ p`, true)
	for _, expr := range []string{`h1 +`, `> p`, `h1 ++ p`, `h1 ~ ~ p`, `div >`, `p + > span`, `div > > p`} {
		if _, ok := parseSelector(expr); ok {
			t.Errorf("malformed combinatorial selector %q was accepted", expr)
		}
	}
}

func TestStructuralPseudoClasses(t *testing.T) {
	root := ParseFragment(`<ul id="list"><li id="a">a</li><li id="b">b</li><li id="c">c</li><li id="d">d</li></ul>
		<div id="single"><span id="only"></span></div>
		<div id="mixed"><span id="first"></span><b id="mid"></b><span id="last"></span></div>
		<div id="text">text<span id="pre"></span> tail <span id="post"></span></div>`)
	cases := []struct {
		expr, id string
		want     bool
	}{
		{`li:first-child`, "a", true},
		{`li:first-child`, "b", false},
		{`li:last-child`, "d", true},
		{`li:last-child`, "c", false},
		{`li:only-child`, "a", false},
		{`#only:only-child`, "only", true},
		{`#only:first-child`, "only", true},
		{`#only:last-child`, "only", true},
		{`#first:first-child`, "first", true},
		{`#first:last-child`, "first", false},
		{`#last:last-child`, "last", true},
		{`#mid:first-child`, "mid", false},
		{`#pre:first-child`, "pre", true},
		{`#post:first-child`, "post", false},
		{`#post:last-child`, "post", true},
		{`#pre:last-child`, "pre", false},
		{`li:nth-child(2)`, "b", true},
		{`li:nth-child(2)`, "a", false},
		{`li:nth-child(odd)`, "a", true},
		{`li:nth-child(odd)`, "b", false},
		{`li:nth-child(odd)`, "c", true},
		{`li:nth-child(even)`, "b", true},
		{`li:nth-child(even)`, "d", true},
		{`li:nth-child(2n+1)`, "a", true},
		{`li:nth-child(2n + 1)`, "c", true},
		{`li:nth-child(3n)`, "c", true},
		{`li:nth-child(3n)`, "a", false},
		{`li:nth-child(n)`, "d", true},
		{`li:nth-child(+n)`, "a", true},
		{`li:nth-child(-n+2)`, "a", true},
		{`li:nth-child(-n+2)`, "b", true},
		{`li:nth-child(-n+2)`, "c", false},
		{`li:nth-child(2n+0)`, "b", true},
		{`li:nth-child(0n+3)`, "c", true},
		{`li:nth-child(-2n+4)`, "b", true},
		{`li:nth-child(-2n+4)`, "d", true},
		{`li:nth-child(-2n+4)`, "a", false},
		{`li:not(.x)`, "a", true},
		{`li:not(#b)`, "a", true},
		{`li:not(#b)`, "b", false},
		{`li:not([id="b"])`, "b", false},
		{`li:not(li:nth-child(2))`, "a", true},
		{`li:not(li:nth-child(2))`, "b", false},
		{`li:not(:not(#a))`, "a", true},
		{`li:not(:not(#a))`, "b", false},
	}
	for _, tc := range cases {
		checkSelectorMatch(t, root, tc.id, tc.expr, tc.want)
	}
	bad := []string{
		`li:hover`, `li::before`, `li:first-line`, `li:nth-child(foo)`,
		`li:nth-child()`, `li:nth-child(2n+)`, `li:nth-child(2 of li)`,
		`li:not()`, `li:not(ul li)`, `li:not(.a > .b)`, `li:empty`, `li:first-child()`,
	}
	for _, expr := range bad {
		if _, ok := parseSelector(expr); ok {
			t.Errorf("unsupported selector %q was accepted", expr)
		}
	}
	rules := ParseStylesheet(`li:hover { color: red; } li:first-child { color: blue; } @media screen { li { color: green; } } li:nth-child(bad) { color: purple; }`)
	if len(rules) != 1 {
		t.Fatalf("rules = %+v, want only the supported first-child rule", rules)
	}
}

func TestSelectorSpecificityWithAttrsAndPseudos(t *testing.T) {
	root := ParseFragment(`<div id="x" class="a"><p id="p1"></p><p id="p2"></p></div>`)
	rules := ParseStylesheet(`
		p { color: red; }
		[id] { color: green; }
		p:first-child { color: blue; }
		p:nth-child(2) { color: purple; }
		di[v] { color: orange; }
	`)
	Compute(root, rules, DefaultFontSize)
	p1 := findID(root, "p1")
	p2 := findID(root, "p2")
	// p:first-child has tag+pseudo specificity over [id] (attribute only),
	// so blue wins on p1. On p2, nth-child purple beats attribute green.
	if p1.Style.Color.R != 0 || p1.Style.Color.G != 0 || p1.Style.Color.B != 255 {
		t.Fatalf("p1 color = %+v, want blue", p1.Style.Color)
	}
	if p2.Style.Color.R != 128 || p2.Style.Color.B != 128 || p2.Style.Color.G != 0 {
		t.Fatalf("p2 color = %+v, want purple", p2.Style.Color)
	}
	// :not(#other) has id specificity and beats a class rule.
	root2 := ParseFragment(`<p id="p1" class="c">x</p>`)
	rules2 := ParseStylesheet(`.c { color: red; } :not(#other) { color: green; } p { color: blue; }`)
	Compute(root2, rules2, DefaultFontSize)
	if got := findID(root2, "p1").Style.Color; got.R != 0 || got.G != 128 || got.B != 0 {
		t.Fatalf("color = %+v, want green from :not(#other)", got)
	}
}

func TestImportantCascade(t *testing.T) {
	cases := []struct {
		name string
		html string
		css  string
		want Color
	}{
		{
			name: "normal specificity and inline",
			html: `<p id="p" class="c" style="color: blue">x</p>`,
			css:  `.c { color: red; } #p { color: green; }`,
			want: Color{0, 0, 255, 255, true},
		},
		{
			name: "important stylesheet beats normal inline",
			html: `<p id="p" class="c" style="color: blue">x</p>`,
			css:  `p { color: red !important; } #p { color: green; }`,
			want: Color{255, 0, 0, 255, true},
		},
		{
			name: "important stylesheet beats higher specificity normal",
			html: `<p id="p">x</p>`,
			css:  `p { color: red !important; } #p { color: green; }`,
			want: Color{255, 0, 0, 255, true},
		},
		{
			name: "inline important beats stylesheet important",
			html: `<p id="p" style="color: blue !important">x</p>`,
			css:  `#p { color: green !important; }`,
			want: Color{0, 0, 255, 255, true},
		},
		{
			name: "later important same specificity wins",
			html: `<p id="p">x</p>`,
			css:  `p { color: red !important; } p { color: green !important; }`,
			want: Color{0, 128, 0, 255, true},
		},
		{
			name: "important does not affect other properties",
			html: `<p id="p">x</p>`,
			css:  `p { color: red !important; font-size: 12px; } p { color: green; font-size: 20px; }`,
			want: Color{255, 0, 0, 255, true},
		},
		{
			name: "whitespace between bang and important",
			html: `<p id="p">x</p>`,
			css:  `p { color: red ! important; } p { color: blue; }`,
			want: Color{255, 0, 0, 255, true},
		},
		{
			name: "inline important later overrides inline normal",
			html: `<p id="p" style="color: red !important; color: blue">x</p>`,
			css:  `p { color: green; }`,
			want: Color{255, 0, 0, 255, true},
		},
		{
			name: "inline normal after inline important stays important",
			html: `<p id="p" style="color: red !important; color: blue !important; color: green">x</p>`,
			css:  ``,
			want: Color{0, 0, 255, 255, true},
		},
		{
			name: "malformed important suffix is ignored as invalid value",
			html: `<p id="p">x</p>`,
			css:  `p { color: red; color: green !importantly; }`,
			want: Color{255, 0, 0, 255, true},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := ParseFragment(tc.html)
			Compute(root, ParseStylesheet(tc.css), DefaultFontSize)
			got := findID(root, "p").Style.Color
			if got.Set != tc.want.Set || got.R != tc.want.R || got.G != tc.want.G || got.B != tc.want.B || got.A != tc.want.A {
				t.Fatalf("color = %+v, want %+v", got, tc.want)
			}
		})
	}
	// Font size still resolves and important beats normal inline across props.
	root := ParseFragment(`<p id="p" style="font-size: 12px">x</p>`)
	Compute(root, ParseStylesheet(`p { font-size: 20px !important; color: red; } #p { color: blue; }`), DefaultFontSize)
	p := findID(root, "p")
	if p.Style.FontSize.Value != 20 || p.Style.Color.B != 255 {
		t.Fatalf("style = %+v, want 20px blue", p.Style)
	}
}

func TestFontFamilyParsingAndInheritance(t *testing.T) {
	root := ParseFragment(`<div id="d" style="font-family: 'Noto Sans', sans-serif"><span id="s">x</span><span id="o" style="font-family: Menlo">y</span></div>`)
	rules := ParseStylesheet(`div { font-family: Georgia; } .mono { font-family: Menlo, monospace; }`)
	Compute(root, rules, DefaultFontSize)
	d := findID(root, "d")
	if !d.Style.HasFontFamily() || d.Style.FontFamily != "Noto Sans" {
		t.Fatalf("d family = %q (has=%v), want Noto Sans from inline style", d.Style.FontFamily, d.Style.HasFontFamily())
	}
	if got := findID(root, "s").Style.FontFamily; got != "Noto Sans" {
		t.Fatalf("child family = %q, want inherited Noto Sans", got)
	}
	if got := findID(root, "o").Style.FontFamily; got != "Menlo" {
		t.Fatalf("override family = %q, want Menlo", got)
	}
	root2 := ParseFragment(`<p id="a">x</p><p id="b" style="font-family: 'Fira Code'">y</p><p id="c" style='font-family: "Bad;Name"'>z</p><p id="d" style="font-family: url(x)">w</p><p id="e" style="font-family: inherit">v</p><p id="f" style='font-family: Bad(Name)'>u</p>`)
	Compute(root2, ParseStylesheet(`p { font-family: Georgia; }`), DefaultFontSize)
	if got := findID(root2, "a").Style.FontFamily; got != "Georgia" {
		t.Fatalf("a family = %q, want Georgia", got)
	}
	if got := findID(root2, "b").Style.FontFamily; got != "Fira Code" {
		t.Fatalf("b family = %q, want Fira Code", got)
	}
	for _, id := range []string{"c", "d", "e", "f"} {
		if got := findID(root2, id).Style.FontFamily; got != "Georgia" {
			t.Errorf("%s family = %q, want fallback Georgia for rejected value", id, got)
		}
	}
}
