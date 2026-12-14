package mermaid

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
)

// The renderer expresses its palette through CSS custom properties on the
// root <svg> element. That naming is private to this package: callers pass a
// Theme, and the API never exposes these names as values. The emitted SVG does
// contain them, so callers treat the payload as opaque.

const (
	lightBackground = "#ffffff"
	lightForeground = "#1f1f1f"
	lightMuted      = "#6e6e6e"
	lightLine       = "#1f1f1f"
	lightSurface    = "#f3f3f3"
	lightSurfaceAlt = "#e6e6e6"
	lightBorder     = "#8a8a8a"
	lightAccent     = "#5b7bd5"

	darkBackground = "#1b1b1f"
	darkForeground = "#e6e6e6"
	darkMuted      = "#a0a0a0"
	darkLine       = "#c9c9c9"
	darkSurface    = "#26262b"
	darkSurfaceAlt = "#303038"
	darkBorder     = "#4a4a55"
	darkAccent     = "#7aa2f7"
)

// resolvedTheme fills empty palette entries from the light or dark default.
func resolvedTheme(theme Theme) Theme {
	if theme.Dark {
		if theme.Background == "" {
			theme.Background = darkBackground
		}
		if theme.Foreground == "" {
			theme.Foreground = darkForeground
		}
		if theme.Muted == "" {
			theme.Muted = darkMuted
		}
		if theme.Line == "" {
			theme.Line = darkLine
		}
		if theme.Surface == "" {
			theme.Surface = darkSurface
		}
		if theme.SurfaceAlt == "" {
			theme.SurfaceAlt = darkSurfaceAlt
		}
		if theme.Border == "" {
			theme.Border = darkBorder
		}
		if theme.Accent == "" {
			theme.Accent = darkAccent
		}
		return theme
	}

	if theme.Background == "" {
		theme.Background = lightBackground
	}
	if theme.Foreground == "" {
		theme.Foreground = lightForeground
	}
	if theme.Muted == "" {
		theme.Muted = lightMuted
	}
	if theme.Line == "" {
		theme.Line = lightLine
	}
	if theme.Surface == "" {
		theme.Surface = lightSurface
	}
	if theme.SurfaceAlt == "" {
		theme.SurfaceAlt = lightSurfaceAlt
	}
	if theme.Border == "" {
		theme.Border = lightBorder
	}
	if theme.Accent == "" {
		theme.Accent = lightAccent
	}
	return theme
}

// themeDeclarations builds the CSS declaration list injected into the root.
// Invalid colors are skipped rather than failing a render.
func themeDeclarations(theme Theme, font string) string {
	theme = resolvedTheme(theme)
	var b strings.Builder
	add := func(name, value string) {
		if value = safeColor(value); value == "" {
			return
		}
		b.WriteString("--pele-")
		b.WriteString(name)
		b.WriteByte(':')
		b.WriteString(value)
		b.WriteByte(';')
	}
	add("bg", theme.Background)
	add("fg", theme.Foreground)
	add("muted", theme.Muted)
	add("line", theme.Line)
	add("surface", theme.Surface)
	add("surface-alt", theme.SurfaceAlt)
	add("border", theme.Border)
	add("accent", theme.Accent)
	if font = safeFontFamily(font); font != "" {
		b.WriteString("--pele-font:")
		b.WriteString(font)
		b.WriteByte(';')
	}
	return b.String()
}

// safeColor accepts the CSS color forms the application palette uses. Values
// outside the list are dropped instead of being interpolated into the SVG.
func safeColor(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	if value[0] == '#' {
		hex := value[1:]
		switch len(hex) {
		case 3, 4, 6, 8:
		default:
			return ""
		}
		for _, r := range hex {
			if !isHex(r) {
				return ""
			}
		}
		return value
	}

	lower := strings.ToLower(value)
	for _, fn := range []string{"rgb(", "rgba(", "hsl(", "hsla("} {
		if !strings.HasPrefix(lower, fn) || !strings.HasSuffix(value, ")") {
			continue
		}
		inner := value[len(fn) : len(value)-1]
		if inner == "" {
			return ""
		}
		for _, r := range inner {
			if !(unicode.IsDigit(r) || r == '.' || r == ',' || r == '%' ||
				r == ' ' || r == '/' || r == '+' || r == '-' || r == 'e' || r == 'E') {
				return ""
			}
		}
		return value
	}

	for _, r := range value {
		if !unicode.IsLetter(r) {
			return ""
		}
	}
	return value
}

func isHex(r rune) bool {
	return (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')
}

// safeFontFamily rejects characters that could terminate the declaration or
// the containing style attribute. It accepts ordinary CSS family lists,
// including quoted names.
func safeFontFamily(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ""
	}
	for _, r := range value {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r), unicode.IsSpace(r):
		case r == ',', r == '-', r == '_', r == '.', r == '\'', r == '"':
		default:
			return ""
		}
	}
	return value
}

// applyTheme injects the palette into the root <svg> style attribute. It
// handles a missing style attribute, single- or double-quoted values and
// unquoted values, and returns an error for an unusable root element.
func applyTheme(svg string, theme Theme, font string) (string, error) {
	declarations := themeDeclarations(theme, font)
	if declarations == "" {
		return svg, nil
	}

	start, err := rootSVGStart(svg)
	if err != nil {
		return "", err
	}
	nameEnd := start + len("<svg")
	if nameEnd < len(svg) && !isTagSpace(svg[nameEnd]) && svg[nameEnd] != '>' && svg[nameEnd] != '/' {
		return "", errors.New("unexpected root element name")
	}
	end := startTagEnd(svg, nameEnd)
	if end < 0 {
		return "", errors.New("unterminated root svg element")
	}
	tag := svg[start:end]

	valueStart, valueEnd, quote, found, err := findStyleAttribute(tag, len("<svg"))
	if err != nil {
		return "", err
	}
	if found {
		value := declarations + tag[valueStart:valueEnd]
		if quote == 0 {
			// An unquoted value cannot carry spaces or quotes from a font
			// family, so rewrite it as a quoted attribute.
			tag = tag[:valueStart] + `"` + escapeAttribute(value, '"') + `"` + tag[valueEnd:]
		} else {
			tag = tag[:valueStart] + escapeAttribute(value, quote) + tag[valueEnd:]
		}
	} else {
		at := len(tag)
		for at > len("<svg") && isTagSpace(tag[at-1]) {
			at--
		}
		if at > len("<svg") && tag[at-1] == '/' {
			at--
		}
		style := ` style="` + escapeAttribute(declarations, '"') + `"`
		tag = tag[:at] + style + tag[at:]
	}

	return svg[:start] + tag + svg[end:], nil
}

// startTagEnd returns the index of the '>' that ends the root start tag,
// ignoring '>' inside quoted attribute values.
func startTagEnd(svg string, from int) int {
	var quote byte
	for i := from; i < len(svg); i++ {
		c := svg[i]
		if quote != 0 {
			if c == quote {
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '>':
			return i
		}
	}
	return -1
}

// findStyleAttribute returns the value range of the first style attribute in
// tag, relative to tag. A boolean style attribute (no '=') is reported as an
// error because its value cannot be extended safely.
func findStyleAttribute(tag string, from int) (start, end int, quote byte, found bool, err error) {
	i := from
	for i < len(tag) {
		for i < len(tag) && isTagSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] == '/' || tag[i] == '>' {
			break
		}

		nameStart := i
		for i < len(tag) && !isTagSpace(tag[i]) && tag[i] != '=' && tag[i] != '/' && tag[i] != '>' {
			i++
		}
		name := tag[nameStart:i]
		for i < len(tag) && isTagSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] != '=' {
			if strings.EqualFold(name, "style") {
				return 0, 0, 0, false, fmt.Errorf("style attribute has no value")
			}
			continue
		}
		i++
		for i < len(tag) && isTagSpace(tag[i]) {
			i++
		}
		if i >= len(tag) {
			break
		}

		if tag[i] == '"' || tag[i] == '\'' {
			q := tag[i]
			i++
			valueStart := i
			for i < len(tag) && tag[i] != q {
				i++
			}
			if i >= len(tag) {
				return 0, 0, 0, false, fmt.Errorf("unterminated style attribute")
			}
			if strings.EqualFold(name, "style") {
				return valueStart, i, q, true, nil
			}
			i++
			continue
		}

		valueStart := i
		for i < len(tag) && !isTagSpace(tag[i]) && tag[i] != '>' {
			i++
		}
		if strings.EqualFold(name, "style") {
			return valueStart, i, 0, true, nil
		}
	}
	return 0, 0, 0, false, nil
}

func isTagSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// escapeAttribute escapes a raw CSS value for an XML attribute that uses
// quote as its delimiter. Existing XML entities are preserved so re-injecting
// into a style value does not double-escape "&amp;" into "&amp;amp;".
func escapeAttribute(value string, quote byte) string {
	var b strings.Builder
	b.Grow(len(value))
	for i := 0; i < len(value); i++ {
		switch c := value[i]; c {
		case '&':
			if end := existingEntity(value, i); end > i {
				b.WriteString(value[i:end])
				i = end - 1
				continue
			}
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '"':
			if quote == '"' {
				b.WriteString("&quot;")
			} else {
				b.WriteByte('"')
			}
		case '\'':
			if quote == '\'' {
				b.WriteString("&#39;")
			} else {
				b.WriteByte('\'')
			}
		case '\n', '\r', '\t':
			b.WriteByte(' ')
		default:
			b.WriteByte(c)
		}
	}
	return b.String()
}

// existingEntity returns the end offset of a known XML entity starting at i,
// or i when the ampersand is not part of one.
func existingEntity(value string, i int) int {
	if i >= len(value) || value[i] != '&' {
		return i
	}
	for _, name := range []string{"amp;", "lt;", "gt;", "quot;", "apos;"} {
		if strings.HasPrefix(value[i+1:], name) {
			return i + 1 + len(name)
		}
	}
	j := i + 1
	if j >= len(value) || value[j] != '#' {
		return i
	}
	j++
	if j < len(value) && (value[j] == 'x' || value[j] == 'X') {
		j++
		start := j
		for j < len(value) && isHex(rune(value[j])) {
			j++
		}
		if j > start && j < len(value) && value[j] == ';' {
			return j + 1
		}
		return i
	}
	start := j
	for j < len(value) && value[j] >= '0' && value[j] <= '9' {
		j++
	}
	if j > start && j < len(value) && value[j] == ';' {
		return j + 1
	}
	return i
}

// rootSVGStart finds the real root <svg> after optional whitespace, XML
// comments, processing instructions and a simple declaration. It prevents a
// future backend's prolog from being mistaken for the root element.
func rootSVGStart(svg string) (int, error) {
	i := 0
	for {
		for i < len(svg) && isTagSpace(svg[i]) {
			i++
		}
		switch {
		case strings.HasPrefix(svg[i:], "<!--"):
			end := strings.Index(svg[i+4:], "-->")
			if end < 0 {
				return 0, errors.New("unterminated XML comment before root svg")
			}
			i += 4 + end + 3
		case strings.HasPrefix(svg[i:], "<?"):
			end := strings.Index(svg[i+2:], "?>")
			if end < 0 {
				return 0, errors.New("unterminated processing instruction before root svg")
			}
			i += 2 + end + 2
		case strings.HasPrefix(svg[i:], "<!"):
			end := strings.IndexByte(svg[i:], '>')
			if end < 0 {
				return 0, errors.New("unterminated declaration before root svg")
			}
			i += end + 1
		case strings.HasPrefix(svg[i:], "<svg"):
			return i, nil
		default:
			return 0, errors.New("root svg element not found")
		}
	}
}
