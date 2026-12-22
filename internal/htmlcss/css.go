package htmlcss

import (
	"strings"
)

// Rule is one selector with its declarations, in source order.
type Rule struct {
	Selector Selector
	Decls    []Decl
}

// Decl is a parsed, supported declaration. Only the field for its prop is set.
type Decl struct {
	prop          prop
	color         Color
	length        Length
	lengths       Edges
	border        Border
	weight        int
	fontStyle     FontStyle
	decoration    TextDecoration
	textAlign     TextAlign
	display       Display
	flexDirection FlexDirection
	justify       Justify
	alignItems    AlignItems
}

// ParseStylesheet parses the supported CSS subset. Malformed rules, unknown
// properties, unsupported selectors and invalid values are ignored without
// affecting the remaining rules or declarations.
func ParseStylesheet(css string) []Rule {
	css = stripComments(css)
	var rules []Rule
	i := 0
	for i < len(css) {
		for i < len(css) && isSpace(css[i]) {
			i++
		}
		if i >= len(css) {
			break
		}
		if css[i] == '@' {
			i = skipAtRule(css, i)
			continue
		}
		brace := findCharOutside(css, i, '{')
		if brace < 0 {
			break
		}
		close := matchingBrace(css, brace)
		if close < 0 {
			break
		}
		selText := strings.TrimSpace(css[i:brace])
		declText := css[brace+1 : close]
		decls := parseDeclarations(declText)
		if len(decls) > 0 {
			for _, part := range splitTopLevel(selText, ',') {
				sel, ok := parseSelector(part)
				if !ok {
					continue
				}
				rules = append(rules, Rule{Selector: sel, Decls: decls})
			}
		}
		i = close + 1
	}
	return rules
}

// parseDeclarations parses a declaration block or a style attribute.
func parseDeclarations(text string) []Decl {
	text = stripComments(text)
	var decls []Decl
	for _, part := range splitTopLevel(text, ';') {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		colon := findCharOutside(part, 0, ':')
		if colon < 0 {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(part[:colon]))
		value := strings.TrimSpace(part[colon+1:])
		value = stripImportant(value)
		if name == "" || value == "" || unsafeValue(value) {
			continue
		}
		if d, ok := parseDeclaration(name, value); ok {
			decls = append(decls, d)
		}
	}
	return decls
}

func stripImportant(v string) string {
	l := strings.ToLower(v)
	if strings.HasSuffix(l, "!important") {
		return strings.TrimSpace(v[:len(v)-len("!important")])
	}
	return v
}

func parseDeclaration(name, value string) (Decl, bool) {
	lv := strings.ToLower(value)
	switch name {
	case "color":
		c, ok := parseColor(value)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propColor, color: c}, true
	case "background-color":
		c, ok := parseColor(value)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propBackgroundColor, color: c}, true
	case "font-size":
		l, ok := parseFontSize(lv)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propFontSize, length: l}, true
	case "font-weight":
		w, ok := parseFontWeight(lv)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propFontWeight, weight: w}, true
	case "font-style":
		switch lv {
		case "normal":
			return Decl{prop: propFontStyle, fontStyle: FontStyleNormal}, true
		case "italic":
			return Decl{prop: propFontStyle, fontStyle: FontStyleItalic}, true
		case "oblique":
			return Decl{prop: propFontStyle, fontStyle: FontStyleOblique}, true
		}
		return Decl{}, false
	case "text-decoration":
		d, ok := parseTextDecoration(lv)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propTextDecoration, decoration: d}, true
	case "text-align":
		a, ok := parseTextAlign(lv)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propTextAlign, textAlign: a}, true
	case "width":
		l, ok := parseLength(lv, true, true, false)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propWidth, length: l}, true
	case "height":
		l, ok := parseLength(lv, true, true, false)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propHeight, length: l}, true
	case "margin":
		es, ok := parseLengths(lv, true, true, true)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propMarginTop, lengths: es}, true
	case "padding":
		es, ok := parseLengths(lv, false, true, false)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propPaddingTop, lengths: es}, true
	case "border":
		b, ok := parseBorder(value)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propBorderWidth, border: b}, true
	case "border-radius":
		fields := strings.Fields(lv)
		if len(fields) == 0 {
			return Decl{}, false
		}
		l, ok := parseLength(fields[0], false, true, false)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propBorderRadius, length: l}, true
	case "display":
		switch lv {
		case "block", "flow-root":
			return Decl{prop: propDisplay, display: DisplayBlock}, true
		case "inline":
			return Decl{prop: propDisplay, display: DisplayInline}, true
		case "inline-block":
			return Decl{prop: propDisplay, display: DisplayInlineBlock}, true
		case "flex":
			return Decl{prop: propDisplay, display: DisplayFlex}, true
		case "none":
			return Decl{prop: propDisplay, display: DisplayNone}, true
		}
		return Decl{}, false
	case "flex-direction":
		switch lv {
		case "row":
			return Decl{prop: propFlexDirection, flexDirection: FlexRow}, true
		case "column":
			return Decl{prop: propFlexDirection, flexDirection: FlexColumn}, true
		case "row-reverse":
			return Decl{prop: propFlexDirection, flexDirection: FlexRowReverse}, true
		case "column-reverse":
			return Decl{prop: propFlexDirection, flexDirection: FlexColumnReverse}, true
		}
		return Decl{}, false
	case "justify-content":
		switch lv {
		case "flex-start", "start", "left":
			return Decl{prop: propJustifyContent, justify: JustifyStart}, true
		case "center":
			return Decl{prop: propJustifyContent, justify: JustifyCenter}, true
		case "flex-end", "end", "right":
			return Decl{prop: propJustifyContent, justify: JustifyEnd}, true
		case "space-between":
			return Decl{prop: propJustifyContent, justify: JustifySpaceBetween}, true
		case "space-around":
			return Decl{prop: propJustifyContent, justify: JustifySpaceAround}, true
		case "space-evenly":
			return Decl{prop: propJustifyContent, justify: JustifySpaceEvenly}, true
		}
		return Decl{}, false
	case "align-items":
		switch lv {
		case "flex-start", "start":
			return Decl{prop: propAlignItems, alignItems: AlignStart}, true
		case "center":
			return Decl{prop: propAlignItems, alignItems: AlignCenter}, true
		case "flex-end", "end":
			return Decl{prop: propAlignItems, alignItems: AlignEnd}, true
		case "stretch":
			return Decl{prop: propAlignItems, alignItems: AlignStretch}, true
		case "baseline":
			return Decl{prop: propAlignItems, alignItems: AlignBaseline}, true
		}
		return Decl{}, false
	case "gap":
		fields := strings.Fields(lv)
		if len(fields) == 0 {
			return Decl{}, false
		}
		l, ok := parseLength(fields[0], false, true, false)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propGap, length: l}, true
	}
	return Decl{}, false
}

func parseFontSize(v string) (Length, bool) {
	switch v {
	case "xx-small":
		return Px(9), true
	case "x-small":
		return Px(10), true
	case "small":
		return Px(13), true
	case "medium":
		return Px(16), true
	case "large":
		return Px(18), true
	case "x-large":
		return Px(24), true
	case "xx-large":
		return Px(32), true
	case "smaller":
		return Em(0.8), true
	case "larger":
		return Em(1.2), true
	}
	return parseLength(v, false, true, false)
}

func parseFontWeight(v string) (int, bool) {
	switch v {
	case "normal":
		return 400, true
	case "bold":
		return 700, true
	case "bolder":
		return 700, true
	case "lighter":
		return 300, true
	}
	n, ok := parseFloat(v)
	if !ok || n < 1 || n > 1000 {
		return 0, false
	}
	return int(n + 0.5), true
}

func parseTextDecoration(v string) (TextDecoration, bool) {
	var d TextDecoration
	known := false
	for _, f := range strings.Fields(v) {
		switch f {
		case "none":
			d |= DecorationNone
			known = true
		case "underline":
			d |= DecorationUnderline
			known = true
		case "line-through", "linethrough":
			d |= DecorationLineThrough
			known = true
		}
	}
	if !known {
		return 0, false
	}
	if d&DecorationNone != 0 {
		return DecorationNone, true
	}
	return d, true
}

func parseTextAlign(v string) (TextAlign, bool) {
	switch v {
	case "left", "start":
		return TextAlignLeft, true
	case "center":
		return TextAlignCenter, true
	case "right", "end":
		return TextAlignRight, true
	case "justify":
		return TextAlignJustify, true
	}
	return 0, false
}

func parseBorder(v string) (Border, bool) {
	var b Border
	styleSet := false
	for _, tok := range strings.Fields(v) {
		lt := strings.ToLower(tok)
		switch lt {
		case "none", "hidden":
			b.Style = BorderNone
			styleSet = true
			continue
		case "solid":
			b.Style = BorderSolid
			styleSet = true
			continue
		case "dashed", "dotted", "double", "groove", "ridge", "inset", "outset":
			if lt == "dashed" {
				b.Style = BorderDashed
			} else {
				b.Style = BorderSolid
			}
			styleSet = true
			continue
		case "thin":
			b.Width = Px(1)
			continue
		case "medium":
			b.Width = Px(3)
			continue
		case "thick":
			b.Width = Px(5)
			continue
		}
		if c, ok := parseColor(tok); ok {
			b.Color = c
			continue
		}
		if l, ok := parseLength(lt, false, false, false); ok {
			b.Width = l
			continue
		}
		return Border{}, false
	}
	if !styleSet {
		b.Style = BorderSolid
	}
	if b.Style == BorderNone {
		b.Width = Px(0)
		return b, true
	}
	if !b.Width.IsSet() {
		b.Width = Px(1)
	}
	return b, true
}

// Selector is a parsed supported selector: a chain of compound selectors with
// descendant or child combinators.
type Selector struct {
	parts []compound
	combs []combinator
	spec  specificity
}

type combinator uint8

const (
	combDescendant combinator = iota + 1
	combChild
)

type compound struct {
	tag     string
	id      string
	classes []string
}

type specificity struct {
	ids, classes, tags int
}

func (a specificity) less(b specificity) bool {
	if a.ids != b.ids {
		return a.ids < b.ids
	}
	if a.classes != b.classes {
		return a.classes < b.classes
	}
	return a.tags < b.tags
}

func parseSelector(s string) (Selector, bool) {
	s = strings.TrimSpace(s)
	if s == "" || strings.ContainsAny(s, ":[]+~*()\"'\\") {
		return Selector{}, false
	}
	// Normalize child combinators so they tokenize like whitespace-separated
	// parts.
	s = strings.ReplaceAll(s, ">", " > ")
	fields := strings.Fields(s)
	var sel Selector
	pendingChild := false
	for _, f := range fields {
		if f == ">" {
			if len(sel.parts) == 0 || pendingChild {
				return Selector{}, false
			}
			pendingChild = true
			continue
		}
		c, ok := parseCompound(f)
		if !ok {
			return Selector{}, false
		}
		if len(sel.parts) > 0 {
			if pendingChild {
				sel.combs = append(sel.combs, combChild)
			} else {
				sel.combs = append(sel.combs, combDescendant)
			}
		}
		pendingChild = false
		sel.parts = append(sel.parts, c)
		if c.id != "" {
			sel.spec.ids++
		}
		sel.spec.classes += len(c.classes)
		if c.tag != "" {
			sel.spec.tags++
		}
	}
	if len(sel.parts) == 0 || pendingChild {
		return Selector{}, false
	}
	return sel, true
}

func parseCompound(s string) (compound, bool) {
	var c compound
	i := 0
	// Optional tag at the start.
	if i < len(s) && isNameStart(s[i]) {
		j := i
		for j < len(s) && isTagByte(s[j]) {
			j++
		}
		c.tag = strings.ToLower(s[i:j])
		i = j
	}
	for i < len(s) {
		switch s[i] {
		case '.', '#':
			kind := s[i]
			i++
			j := i
			for j < len(s) && isNameByte(s[j]) {
				j++
			}
			if j == i {
				return compound{}, false
			}
			name := s[i:j]
			if kind == '.' {
				c.classes = append(c.classes, name)
			} else {
				if c.id != "" {
					return compound{}, false
				}
				c.id = name
			}
			i = j
		default:
			return compound{}, false
		}
	}
	if c.tag == "" && c.id == "" && len(c.classes) == 0 {
		return compound{}, false
	}
	return c, true
}

func isNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '_'
}

func isNameByte(c byte) bool {
	return isNameStart(c) || c >= '0' && c <= '9' || c == '-'
}

func isTagByte(c byte) bool {
	return isNameByte(c)
}

func (c compound) matches(n *Node) bool {
	if n == nil || n.IsText() {
		return false
	}
	if c.tag != "" && !strings.EqualFold(c.tag, n.Tag) {
		return false
	}
	if c.id != "" && c.id != n.ID {
		return false
	}
	for _, want := range c.classes {
		if !n.HasClass(want) {
			return false
		}
	}
	return true
}

// matches reports whether n matches the selector.
func (s Selector) matches(n *Node) bool {
	if len(s.parts) == 0 || n == nil || n.IsText() {
		return false
	}
	return matchSelectorAt(s.parts, s.combs, len(s.parts)-1, n)
}

func matchSelectorAt(parts []compound, combs []combinator, idx int, n *Node) bool {
	if !parts[idx].matches(n) {
		return false
	}
	if idx == 0 {
		return true
	}
	comb := combs[idx-1]
	if comb == combChild {
		p := n.Parent
		if p == nil || p.Tag == "#root" {
			return false
		}
		return matchSelectorAt(parts, combs, idx-1, p)
	}
	for p := n.Parent; p != nil && p.Tag != "#root"; p = p.Parent {
		if matchSelectorAt(parts, combs, idx-1, p) {
			return true
		}
	}
	return false
}

func stripComments(css string) string {
	var b strings.Builder
	for i := 0; i < len(css); {
		if i+1 < len(css) && css[i] == '/' && css[i+1] == '*' {
			end := strings.Index(css[i+2:], "*/")
			if end < 0 {
				break
			}
			i += 2 + end + 2
			b.WriteByte(' ')
			continue
		}
		b.WriteByte(css[i])
		i++
	}
	return b.String()
}

func isSpace(c byte) bool {
	return c == ' ' || c == 9 || c == 10 || c == 13 || c == 12
}

func skipAtRule(css string, i int) int {
	for i < len(css) {
		c := css[i]
		if c == ';' {
			return i + 1
		}
		if c == '{' {
			if close := matchingBrace(css, i); close >= 0 {
				return close + 1
			}
			return len(css)
		}
		i++
	}
	return len(css)
}

func findCharOutside(s string, start int, want byte) int {
	var quote byte
	paren := 0
	for i := start; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case 39, '"':
			quote = c
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		default:
			if c == want && paren == 0 {
				return i
			}
		}
	}
	return -1
}

func matchingBrace(css string, open int) int {
	depth := 0
	var quote byte
	for i := open; i < len(css); i++ {
		c := css[i]
		if quote != 0 {
			if c == '\\' && i+1 < len(css) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case 39, '"':
			quote = c
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func splitTopLevel(s string, sep byte) []string {
	var out []string
	start := 0
	var quote byte
	paren := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			if c == '\\' && i+1 < len(s) {
				i++
				continue
			}
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case 39, '"':
			quote = c
		case '(':
			paren++
		case ')':
			if paren > 0 {
				paren--
			}
		default:
			if c == sep && paren == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	out = append(out, s[start:])
	return out
}
