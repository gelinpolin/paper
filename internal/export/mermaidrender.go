package export

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/gelinpolin/paper/internal/mermaid"
)

// mermaidRenderTimeout bounds one Mermaid render, including goja runtime
// recovery. It matches the engine's own default limit and is a variable so
// tests can exercise the timeout fallback without waiting seconds.
var mermaidRenderTimeout = 2 * time.Second

// newMermaidEngine is mermaid.New, replaceable in tests to simulate an engine
// construction failure. Production code always uses the real engine.
var newMermaidEngine = mermaid.New

type htmlMermaidCacheEntry struct {
	svg string
	ok  bool
	err error
}

type htmlMermaidState struct {
	engine mermaid.Engine
	failed bool
	cache  map[string]htmlMermaidCacheEntry
}

// exportMermaidTheme maps the standalone document's light palette onto the
// Mermaid theme boundary so diagrams sit consistently inside exported pages.
// The exported SVG is static; it does not switch palettes with
// prefers-color-scheme (documented limit).
func exportMermaidTheme() mermaid.Theme {
	return mermaid.Theme{
		Background: "#ffffff",
		Foreground: "#1f2328",
		Muted:      "#5c6670",
		Line:       "#1f2328",
		Surface:    "#f6f8fa",
		SurfaceAlt: "#eaeef2",
		Border:     "#d0d7de",
		Accent:     "#0969da",
	}
}

// renderMermaidSVG renders one closed Mermaid fence to static inline SVG. An
// engine load error, timeout, syntax error, unsupported diagram or unsafe SVG
// all return false so the caller falls back to escaped fenced code.
func (r *renderer) renderMermaidSVG(source string) (string, bool) {
	if strings.TrimSpace(source) == "" {
		return "", false
	}
	st := r.state.mermaidState()
	if st == nil {
		return "", false
	}
	key := source
	if e, ok := st.cache[key]; ok {
		return e.svg, e.ok
	}
	if st.cache == nil {
		st.cache = make(map[string]htmlMermaidCacheEntry)
	}
	if st.failed {
		return "", false
	}
	if st.engine == nil {
		engine, err := newMermaidEngine()
		if err != nil {
			st.failed = true
			st.cache[key] = htmlMermaidCacheEntry{err: err}
			return "", false
		}
		st.engine = engine
	}
	timeout := mermaidRenderTimeout
	if timeout <= 0 {
		timeout = 2 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	res, err := st.engine.Render(ctx, mermaid.Request{
		Source:   source,
		Theme:    exportMermaidTheme(),
		MaxWidth: 0, // engine default (640), matching the editor column cap
		Format:   mermaid.SVG,
	})
	if err != nil {
		st.cache[key] = htmlMermaidCacheEntry{err: err}
		return "", false
	}
	svg, ok := sanitizeMermaidSVG(res.Data, res.Kind)
	st.cache[key] = htmlMermaidCacheEntry{svg: svg, ok: ok}
	return svg, ok
}

// sanitizeMermaidSVG validates the engine's opaque SVG payload and embeds it
// as a self-contained HTML fragment: it accepts only XML with an <svg> root,
// rejects executable/external elements and attributes, strips the XML prolog
// and default namespace, and adds an escaped <title> for accessibility.
func sanitizeMermaidSVG(data []byte, kind string) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	raw := string(data)
	rootStart, ok := findSVGRootStart(raw)
	if !ok {
		return "", false
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	depth := 0
	sawRoot := false
	rootTagEnd := -1
	rootEnd := -1
	hasTitle := false
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", false
		}
		switch t := tok.(type) {
		case xml.StartElement:
			depth++
			name := strings.ToLower(t.Name.Local)
			if depth == 1 {
				if sawRoot || name != "svg" {
					return "", false
				}
				if t.Name.Space != "" && t.Name.Space != "http://www.w3.org/2000/svg" {
					return "", false
				}
				sawRoot = true
				if !safeSVGAttrs(t.Attr, true) {
					return "", false
				}
				rootTagEnd = int(dec.InputOffset())
				continue
			}
			switch name {
			case "script", "foreignobject", "image", "iframe", "object", "embed", "style", "link",
				"audio", "video", "canvas", "use", "animate", "animatetransform", "set", "handler":
				return "", false
			}
			if depth == 2 && name == "title" {
				hasTitle = true
			}
			if !safeSVGAttrs(t.Attr, false) {
				return "", false
			}
		case xml.EndElement:
			if depth <= 0 {
				return "", false
			}
			depth--
			if depth == 0 {
				if !strings.EqualFold(t.Name.Local, "svg") {
					return "", false
				}
				rootEnd = int(dec.InputOffset())
			}
		case xml.CharData:
			if strings.TrimSpace(string(t)) == "" {
				continue
			}
			if !sawRoot || rootEnd >= 0 {
				return "", false
			}
		case xml.Directive:
			return "", false
		case xml.Comment, xml.ProcInst:
			if rootEnd >= 0 {
				// Trailing comments/processing instructions are allowed only
				// before the root; trailing content after </svg> is dropped
				// with the slice below, so reject nothing extra here.
				continue
			}
		}
	}
	if !sawRoot || depth != 0 || rootTagEnd < 0 || rootEnd < 0 || rootEnd > len(data) {
		return "", false
	}
	if rootStart >= rootTagEnd || rootTagEnd > rootEnd {
		return "", false
	}
	svg := raw[rootStart:rootEnd]
	relEnd := rootTagEnd - rootStart
	if relEnd <= 0 || relEnd > len(svg) || svg[relEnd-1] != '>' || (relEnd >= 2 && svg[relEnd-2] == '/') {
		return "", false
	}
	rootTag := svg[:relEnd]
	rootTag = strings.Replace(rootTag, ` xmlns="http://www.w3.org/2000/svg"`, "", 1)
	rootTag = strings.Replace(rootTag, ` xmlns='http://www.w3.org/2000/svg'`, "", 1)
	title := "Mermaid diagram"
	if k := sanitizeSVGKind(kind); k != "" {
		title += " (" + k + ")"
	}
	var b strings.Builder
	b.Grow(len(svg) + len(title) + 32)
	b.WriteString(rootTag)
	if !hasTitle {
		b.WriteString("<title>")
		b.WriteString(escapeText(title))
		b.WriteString("</title>")
	}
	b.WriteString(svg[relEnd:])
	return b.String(), true
}

func sanitizeSVGKind(kind string) string {
	kind = strings.TrimSpace(kind)
	var b strings.Builder
	for i := 0; i < len(kind); i++ {
		c := kind[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

func safeSVGAttrs(attrs []xml.Attr, root bool) bool {
	for _, a := range attrs {
		local := strings.ToLower(a.Name.Local)
		space := strings.ToLower(a.Name.Space)
		if local == "href" || local == "src" || strings.HasPrefix(local, "on") {
			return false
		}
		if space == "xlink" {
			return false
		}
		if space != "" && space != "xml" && space != "xmlns" && space != "http://www.w3.org/2000/svg" {
			return false
		}
		v := strings.TrimSpace(a.Value)
		lower := strings.ToLower(v)
		if strings.Contains(lower, "javascript:") || strings.Contains(lower, "vbscript:") || strings.Contains(lower, "data:") {
			return false
		}
		if strings.Contains(lower, "http://") || strings.Contains(lower, "https://") {
			if local == "xmlns" && v == "http://www.w3.org/2000/svg" {
				continue
			}
			if space == "xmlns" && v == "http://www.w3.org/2000/svg" {
				continue
			}
			return false
		}
		if strings.Contains(lower, "url(") &&
			(strings.Contains(lower, "http") || strings.Contains(lower, "//") ||
				strings.Contains(lower, "data:") || strings.Contains(lower, "javascript:")) {
			return false
		}
		if local == "style" {
			if strings.Contains(lower, "expression(") || strings.Contains(lower, "@import") ||
				strings.Contains(lower, "behavior:") || strings.Contains(lower, "-moz-binding") {
				return false
			}
		}
		if root && local == "xmlns" && v != "http://www.w3.org/2000/svg" {
			return false
		}
	}
	return true
}

// findSVGRootStart skips whitespace, XML comments, processing instructions and
// declarations to locate the root <svg> tag in a payload.
func findSVGRootStart(s string) (int, bool) {
	i := 0
	for {
		for i < len(s) && (s[i] == ' ' || s[i] == '\t' || s[i] == '\n' || s[i] == '\r') {
			i++
		}
		switch {
		case strings.HasPrefix(s[i:], "<!--"):
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				return 0, false
			}
			i += 4 + end + 3
		case strings.HasPrefix(s[i:], "<?"):
			end := strings.Index(s[i+2:], "?>")
			if end < 0 {
				return 0, false
			}
			i += 2 + end + 2
		case strings.HasPrefix(s[i:], "<!"):
			end := strings.IndexByte(s[i:], '>')
			if end < 0 {
				return 0, false
			}
			i += end + 1
		case strings.HasPrefix(s[i:], "<svg"):
			if i+4 < len(s) && !isSVGTagBreak(s[i+4]) {
				return 0, false
			}
			return i, true
		default:
			return 0, false
		}
	}
}

func isSVGTagBreak(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == '>' || c == '/'
}
