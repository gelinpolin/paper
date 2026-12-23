package htmlcss

import (
	"sort"
	"strings"
)

// Compute computes the styles of root and all descendants from the ordered
// rules, including inline style attributes, inheritance and the small default
// stylesheet. It mutates each Node's Style field; no source text is changed.
func Compute(root *Node, rules []Rule, rootFontSize float32) {
	compute(root, rules, rootFontSize, true)
}

// ComputeInline computes styles for an inline HTML fragment that sits inside
// surrounding Markdown. Unlike a standalone block, it does not inject the
// block root's default 16px/400 typography: undeclared properties stay unset
// so the shell can inherit the surrounding heading or Markdown face.
func ComputeInline(root *Node, rules []Rule, rootFontSize float32) {
	compute(root, rules, rootFontSize, false)
}

func compute(root *Node, rules []Rule, rootFontSize float32, blockDefaults bool) {
	if root == nil {
		return
	}
	if rootFontSize <= 0 {
		rootFontSize = DefaultFontSize
	}
	rootStyle := Style{}
	if blockDefaults {
		rootStyle.FontSize = Px(rootFontSize)
		rootStyle.mark(propFontSize)
		rootStyle.FontWeight = 400
		rootStyle.mark(propFontWeight)
		rootStyle.FontStyle = FontStyleNormal
		rootStyle.mark(propFontStyle)
		rootStyle.TextDecoration = DecorationNone
		rootStyle.mark(propTextDecoration)
	}
	root.Style = rootStyle
	for _, c := range root.Children {
		computeNode(c, rootStyle, rules, rootFontSize, blockDefaults)
	}
}

// declCandidate orders one declaration in the cascade: !important beats
// normal, inline beats stylesheet at the same importance, then specificity
// and source order. This matches author-origin CSS: a stylesheet !important
// beats a normal inline style, and an inline !important beats both.
type declCandidate struct {
	decl      Decl
	important bool
	inline    bool
	spec      specificity
	order     int
}

func computeNode(n *Node, parent Style, rules []Rule, rootFontSize float32, blockDefaults bool) {
	if n == nil {
		return
	}
	if n.IsText() {
		n.Style = parent
		return
	}
	var st Style
	st.inherit(parent)
	var rawFontSize Length
	haveFontSize := false

	applyDefaults(&st, n, &rawFontSize, &haveFontSize)

	var cands []declCandidate
	order := 0
	for i := range rules {
		if !rules[i].Selector.matches(n) {
			continue
		}
		for _, d := range rules[i].Decls {
			cands = append(cands, declCandidate{
				decl: d, important: d.important, spec: rules[i].Selector.spec, order: order,
			})
			order++
		}
	}
	if inline := n.Attr("style"); inline != "" {
		for _, d := range parseDeclarations(inline) {
			cands = append(cands, declCandidate{
				decl: d, important: d.important, inline: true, order: order,
			})
			order++
		}
	}
	sort.SliceStable(cands, func(i, j int) bool {
		a, b := cands[i], cands[j]
		if a.important != b.important {
			return !a.important
		}
		if a.inline != b.inline {
			return !a.inline
		}
		if a.spec.less(b.spec) {
			return true
		}
		if b.spec.less(a.spec) {
			return false
		}
		return a.order < b.order
	})
	for _, c := range cands {
		applyDecl(&st, c.decl, &rawFontSize, &haveFontSize)
	}
	parentFS := rootFontSize
	if parent.has(propFontSize) && parent.FontSize.IsSet() {
		parentFS = parent.FontSize.Value
	}
	if haveFontSize {
		fs := resolveFontSize(rawFontSize, parentFS, rootFontSize)
		if fs <= 0 {
			fs = parentFS
		}
		st.FontSize = Px(fs)
		st.mark(propFontSize)
	}
	if blockDefaults && !st.has(propFontSize) {
		st.FontSize = Px(parentFS)
		st.mark(propFontSize)
	}
	emBase := parentFS
	if st.has(propFontSize) && st.FontSize.IsSet() {
		emBase = st.FontSize.Value
	}
	resolveLengths(&st, emBase, rootFontSize)
	n.Style = st
	for _, c := range n.Children {
		computeNode(c, st, rules, rootFontSize, blockDefaults)
	}
}

func applyDecl(s *Style, d Decl, rawFontSize *Length, haveFontSize *bool) {
	switch d.prop {
	case propColor:
		s.Color = d.color
		s.mark(propColor)
	case propFontSize:
		*rawFontSize = d.length
		*haveFontSize = true
	case propFontWeight:
		s.FontWeight = d.weight
		s.mark(propFontWeight)
	case propFontStyle:
		s.FontStyle = d.fontStyle
		s.mark(propFontStyle)
	case propTextDecoration:
		s.TextDecoration = d.decoration
		s.mark(propTextDecoration)
	case propTextAlign:
		s.TextAlign = d.textAlign
		s.mark(propTextAlign)
	case propBackgroundColor:
		s.BackgroundColor = d.color
		s.mark(propBackgroundColor)
	case propWidth:
		s.Width = d.length
		s.mark(propWidth)
	case propHeight:
		s.Height = d.length
		s.mark(propHeight)
	case propMaxWidth:
		s.MaxWidth = d.length
		s.mark(propMaxWidth)
	case propMarginTop:
		s.Margin = d.lengths
		for p := propMarginTop; p <= propMarginLeft; p++ {
			s.mark(p)
		}
	case propPaddingTop:
		s.Padding = d.lengths
		for p := propPaddingTop; p <= propPaddingLeft; p++ {
			s.mark(p)
		}
	case propBorderWidth:
		s.Border = d.border
		s.mark(propBorderWidth)
		s.mark(propBorderStyle)
		s.mark(propBorderColor)
	case propBorderRadius:
		s.BorderRadius = d.length
		s.mark(propBorderRadius)
	case propDisplay:
		s.Display = d.display
		s.mark(propDisplay)
	case propFlexDirection:
		s.FlexDirection = d.flexDirection
		s.mark(propFlexDirection)
	case propJustifyContent:
		s.JustifyContent = d.justify
		s.mark(propJustifyContent)
	case propAlignItems:
		s.AlignItems = d.alignItems
		s.mark(propAlignItems)
	case propGap:
		s.Gap = d.length
		s.mark(propGap)
	case propFontFamily:
		s.FontFamily = d.fontFamily
		s.mark(propFontFamily)
	}
}

// defaultDisplay is the browser-like display for an HTML tag.
func defaultDisplay(tag string) Display {
	switch tag {
	case "style", "script", "head", "title", "meta", "link", "template", "noscript", "base", "param", "source", "track":
		return DisplayNone
	case "span", "a", "strong", "b", "em", "i", "u", "ins", "del", "s", "strike",
		"mark", "small", "big", "code", "kbd", "samp", "var", "abbr", "cite", "q",
		"sub", "sup", "label", "time", "br", "img", "input", "button", "select", "textarea":
		return DisplayInline
	case "html", "body", "div", "p", "section", "article", "header", "footer", "main",
		"nav", "aside", "figure", "figcaption", "blockquote", "ul", "ol", "li", "dl",
		"dt", "dd", "pre", "table", "thead", "tbody", "tfoot", "tr", "td", "th",
		"form", "fieldset", "legend", "details", "summary", "address", "center",
		"menu", "dir", "h1", "h2", "h3", "h4", "h5", "h6", "hr":
		return DisplayBlock
	default:
		return DisplayInline
	}
}

func setDefaultDecoration(s *Style, d TextDecoration) {
	if s.has(propTextDecoration) && s.TextDecoration != 0 && s.TextDecoration&DecorationNone == 0 {
		s.TextDecoration |= d
	} else {
		s.TextDecoration = d
	}
	s.mark(propTextDecoration)
}

func applyDefaults(s *Style, n *Node, rawFontSize *Length, haveFontSize *bool) {
	tag := n.Tag
	if d := defaultDisplay(tag); d != 0 {
		s.Display = d
		s.mark(propDisplay)
	}
	setFont := func(l Length) {
		*rawFontSize = l
		*haveFontSize = true
	}
	apply := func(d Decl) { applyDecl(s, d, rawFontSize, haveFontSize) }
	margin := func(v Length) {
		apply(Decl{prop: propMarginTop, lengths: Edges{v, v, v, v}})
	}
	switch tag {
	case "strong", "b":
		apply(Decl{prop: propFontWeight, weight: 700})
	case "em", "i", "cite", "var", "dfn":
		apply(Decl{prop: propFontStyle, fontStyle: FontStyleItalic})
	case "del", "s", "strike":
		setDefaultDecoration(s, DecorationLineThrough)
	case "u", "ins":
		setDefaultDecoration(s, DecorationUnderline)
	case "h1":
		setFont(Em(2))
		apply(Decl{prop: propFontWeight, weight: 700})
		margin(Em(0.67))
	case "h2":
		setFont(Em(1.5))
		apply(Decl{prop: propFontWeight, weight: 700})
		margin(Em(0.83))
	case "h3":
		setFont(Em(1.17))
		apply(Decl{prop: propFontWeight, weight: 700})
		margin(Em(1))
	case "h4":
		setFont(Em(1))
		apply(Decl{prop: propFontWeight, weight: 700})
		margin(Em(1.33))
	case "h5":
		setFont(Em(0.83))
		apply(Decl{prop: propFontWeight, weight: 700})
		margin(Em(1.67))
	case "h6":
		setFont(Em(0.67))
		apply(Decl{prop: propFontWeight, weight: 700})
		margin(Em(2.33))
	case "p":
		margin(Em(1))
	case "ul", "ol":
		apply(Decl{prop: propPaddingTop, lengths: Edges{Px(0), Px(0), Px(0), Px(24)}})
		margin(Em(1))
	case "blockquote":
		apply(Decl{prop: propPaddingTop, lengths: Edges{Px(0), Px(0), Px(0), Px(12)}})
		apply(Decl{prop: propMarginTop, lengths: Edges{Px(0), Px(24), Px(0), Px(24)}})
	case "mark":
		s.BackgroundColor = Color{255, 245, 157, 255, true}
		s.mark(propBackgroundColor)
	case "center":
		apply(Decl{prop: propTextAlign, textAlign: TextAlignCenter})
	}
	// HTML presentation attributes are author-level hints: they override the
	// browser-like defaults above and are overridden by stylesheet rules and
	// inline style declarations later in the cascade.
	switch strings.ToLower(strings.TrimSpace(n.Attr("align"))) {
	case "left":
		apply(Decl{prop: propTextAlign, textAlign: TextAlignLeft})
	case "center":
		apply(Decl{prop: propTextAlign, textAlign: TextAlignCenter})
	case "right":
		apply(Decl{prop: propTextAlign, textAlign: TextAlignRight})
	case "justify":
		apply(Decl{prop: propTextAlign, textAlign: TextAlignJustify})
	}
	if tag == "img" {
		if l, ok := parseHTMLAttrLength(n.Attr("width")); ok {
			apply(Decl{prop: propWidth, length: l})
		}
		if l, ok := parseHTMLAttrLength(n.Attr("height")); ok {
			apply(Decl{prop: propHeight, length: l})
		}
	}
}

// parseHTMLAttrLength reads an HTML width/height attribute: a bare number is
// pixels, as HTML defines it, and a percentage stays relative to the
// containing width. Other units are not part of the HTML attribute grammar.
func parseHTMLAttrLength(v string) (Length, bool) {
	t := strings.ToLower(strings.TrimSpace(v))
	if t == "" {
		return Length{}, false
	}
	if strings.HasSuffix(t, "%") {
		return parseLength(t, false, true, false)
	}
	if strings.HasSuffix(t, "px") {
		return parseLength(t, false, false, false)
	}
	f, ok := parseFloat(t)
	if !ok || f < 0 {
		return Length{}, false
	}
	return Px(f), true
}

// MatchRules returns the rules that match n, for tests and diagnostics.
func MatchRules(root *Node, rules []Rule) map[*Node][]Rule {
	out := map[*Node][]Rule{}
	var walk func(*Node)
	walk = func(n *Node) {
		if n == nil || n.IsText() {
			return
		}
		for _, r := range rules {
			if r.Selector.matches(n) {
				out[n] = append(out[n], r)
			}
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return out
}
