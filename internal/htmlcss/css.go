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
	fontFamily    string
	important     bool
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
		value, important := splitImportant(value)
		if name == "" || value == "" || unsafeValue(value) {
			continue
		}
		if d, ok := parseDeclaration(name, value); ok {
			d.important = important
			decls = append(decls, d)
		}
	}
	return decls
}

// splitImportant removes a trailing !important flag, allowing whitespace
// between ! and important as CSS does. Anything else stays as the value.
func splitImportant(v string) (string, bool) {
	s := strings.TrimSpace(v)
	i := strings.LastIndexByte(s, '!')
	if i < 0 {
		return v, false
	}
	if !strings.EqualFold(strings.TrimSpace(s[i+1:]), "important") {
		return v, false
	}
	return strings.TrimSpace(s[:i]), true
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
	case "max-width":
		l, ok := parseLength(lv, true, true, false)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propMaxWidth, length: l}, true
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
	case "font-family":
		family, ok := parseFontFamily(value)
		if !ok {
			return Decl{}, false
		}
		return Decl{prop: propFontFamily, fontFamily: family}, true
	}
	return Decl{}, false
}

// parseFontFamily takes the first family from a CSS font-family list. The
// name is bounded to simple family names and quoted names without escapes.
func parseFontFamily(v string) (string, bool) {
	parts := splitTopLevel(v, ',')
	if len(parts) == 0 {
		return "", false
	}
	first := strings.TrimSpace(parts[0])
	if first == "" {
		return "", false
	}
	if first[0] == '"' || first[0] == '\'' {
		q := first[0]
		if len(first) < 2 || first[len(first)-1] != q {
			return "", false
		}
		inner := first[1 : len(first)-1]
		if inner == "" || strings.ContainsRune(inner, rune(q)) || strings.ContainsAny(inner, "\\\r\n") {
			return "", false
		}
		first = inner
	} else if strings.ContainsAny(first, "\"'()\\;{}") {
		return "", false
	}
	if first == "" || len(first) > 128 {
		return "", false
	}
	switch strings.ToLower(first) {
	case "inherit", "initial", "unset", "revert", "revert-layer":
		return "", false
	}
	for _, r := range first {
		if r < 0x20 || r == 0x7f {
			return "", false
		}
		if r >= 0x80 {
			continue
		}
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == ' ' || r == '-' || r == '_' {
			continue
		}
		return "", false
	}
	return first, true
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
