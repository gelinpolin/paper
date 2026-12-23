package markdown

import (
	stdhtml "html"
	"strings"
)

// htmlImageTag is the decoded attribute set of a standalone raw HTML image
// block. The display attributes stay plain strings here: resolving lengths
// and CSS is the projection/htmlcss layer's job, so the parser remains
// independent of the UI.
type htmlImageTag struct {
	src, alt, title             string
	width, height, align, style string
}

// parseHTMLImageTag parses a source slice that is exactly one HTML `<img>`
// tag, with optional surrounding spaces. It reads src, alt, title and the
// display attributes width, height, align and style the way HTML does for
// simple quoted or unquoted values, decodes character references, and
// ignores other attributes.
func parseHTMLImageTag(s string) (htmlImageTag, bool) {
	s = strings.TrimSpace(s)
	if len(s) < 5 || s[0] != '<' || !strings.EqualFold(s[1:4], "img") {
		return htmlImageTag{}, false
	}
	i := 4
	if i >= len(s) || !(s[i] == '>' || s[i] == '/' || isHTMLSpace(s[i])) {
		return htmlImageTag{}, false
	}
	var out htmlImageTag
	var hasSrc bool
	for i < len(s) {
		for i < len(s) && isHTMLSpace(s[i]) {
			i++
		}
		if i >= len(s) {
			return htmlImageTag{}, false
		}
		if s[i] == '>' {
			if i != len(s)-1 || !hasSrc || strings.TrimSpace(out.src) == "" {
				return htmlImageTag{}, false
			}
			return out, true
		}
		if s[i] == '/' {
			if i+1 >= len(s) || s[i+1] != '>' || i+2 != len(s) || !hasSrc || strings.TrimSpace(out.src) == "" {
				return htmlImageTag{}, false
			}
			return out, true
		}
		start := i
		for i < len(s) && !isHTMLSpace(s[i]) && s[i] != '=' && s[i] != '>' && s[i] != '/' {
			i++
		}
		if i == start {
			return htmlImageTag{}, false
		}
		name := strings.ToLower(s[start:i])
		for i < len(s) && isHTMLSpace(s[i]) {
			i++
		}
		value := ""
		if i < len(s) && s[i] == '=' {
			i++
			for i < len(s) && isHTMLSpace(s[i]) {
				i++
			}
			if i >= len(s) {
				return htmlImageTag{}, false
			}
			if s[i] == '"' || s[i] == '\'' {
				quote := s[i]
				i++
				vstart := i
				for i < len(s) && s[i] != quote {
					i++
				}
				if i >= len(s) {
					return htmlImageTag{}, false
				}
				value = s[vstart:i]
				i++
			} else {
				vstart := i
				for i < len(s) && !isHTMLSpace(s[i]) && s[i] != '>' &&
					!(s[i] == '/' && i+1 < len(s) && s[i+1] == '>') {
					i++
				}
				if i == vstart {
					return htmlImageTag{}, false
				}
				value = s[vstart:i]
			}
			value = stdhtml.UnescapeString(value)
		}
		switch name {
		case "src":
			if !hasSrc {
				out.src, hasSrc = value, true
			}
		case "alt":
			if out.alt == "" {
				out.alt = value
			}
		case "title":
			if out.title == "" {
				out.title = value
			}
		case "width":
			if out.width == "" {
				out.width = value
			}
		case "height":
			if out.height == "" {
				out.height = value
			}
		case "align":
			if out.align == "" {
				out.align = value
			}
		case "style":
			if out.style == "" {
				out.style = value
			}
		}
	}
	return htmlImageTag{}, false
}

func isHTMLSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '\f'
}
