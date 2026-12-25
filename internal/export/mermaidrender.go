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

const (
	svgNamespace = "http://www.w3.org/2000/svg"
	xmlNamespace = "http://www.w3.org/XML/1998/namespace"
)

type svgAttr struct {
	name  string
	value string
}

type svgNode struct {
	tag      string
	attrs    []svgAttr
	children []*svgNode
	text     string
	isText   bool
}

// svgAllowedTags is the strict SVG element allowlist. Active, embedded,
// HTML/MathML integration and animation elements are deliberately absent and
// therefore reject the payload (the caller falls back to escaped code).
var svgAllowedTags = map[string]bool{
	"svg": true, "g": true, "defs": true, "symbol": true, "use": true,
	"title": true, "desc": true,
	"path": true, "rect": true, "circle": true, "ellipse": true,
	"line": true, "polyline": true, "polygon": true,
	"text": true, "tspan": true, "textPath": true,
	"marker": true, "clipPath": true, "mask": true, "pattern": true,
	"linearGradient": true, "radialGradient": true, "stop": true,
	"filter": true, "feBlend": true, "feColorMatrix": true,
	"feComponentTransfer": true, "feComposite": true, "feConvolveMatrix": true,
	"feDiffuseLighting": true, "feDisplacementMap": true, "feDistantLight": true,
	"feDropShadow": true, "feFlood": true, "feFuncA": true, "feFuncB": true,
	"feFuncG": true, "feFuncR": true, "feGaussianBlur": true, "feMerge": true,
	"feMergeNode": true, "feMorphology": true, "feOffset": true,
	"fePointLight": true, "feSpecularLighting": true, "feSpotLight": true,
	"feTile": true, "feTurbulence": true,
}

func svgAttrSet(names ...string) map[string]bool {
	m := make(map[string]bool, len(names))
	for _, n := range names {
		m[n] = true
	}
	return m
}

func svgWith(base map[string]bool, extra ...string) map[string]bool {
	m := make(map[string]bool, len(base)+len(extra))
	for k, v := range base {
		m[k] = v
	}
	for _, e := range extra {
		m[e] = true
	}
	return m
}

func svgMerge(base, extra map[string]bool) map[string]bool {
	m := make(map[string]bool, len(base)+len(extra))
	for k, v := range base {
		m[k] = v
	}
	for k, v := range extra {
		if v {
			m[k] = true
		}
	}
	return m
}

var svgPaintAttrs = []string{
	"fill", "fill-opacity", "fill-rule", "stroke", "stroke-width",
	"stroke-opacity", "stroke-linecap", "stroke-linejoin", "stroke-dasharray",
	"stroke-dashoffset", "stroke-miterlimit", "opacity", "color",
	"display", "visibility", "vector-effect", "paint-order",
	"shape-rendering", "text-rendering", "pointer-events",
	"clip-path", "mask", "filter",
}

var svgTextAttrs = []string{
	"text-anchor", "dominant-baseline", "alignment-baseline", "baseline-shift",
	"font-family", "font-size", "font-weight", "font-style", "font-variant",
	"letter-spacing", "word-spacing", "text-decoration", "direction",
	"unicode-bidi", "xml:space",
}

var (
	svgBaseAttrs   = svgAttrSet("id", "class", "style", "role", "aria-label", "aria-hidden", "aria-roledescription")
	svgShapeBase   = svgWith(svgWith(svgBaseAttrs, svgPaintAttrs...), "transform")
	svgTextBase    = svgWith(svgWith(svgWith(svgBaseAttrs, svgPaintAttrs...), svgTextAttrs...), "transform")
	svgFilterAttrs = svgAttrSet(
		"in", "in2", "result", "mode", "type", "values", "tableValues",
		"slope", "intercept", "amplitude", "exponent", "k1", "k2", "k3", "k4",
		"operator", "radius", "scale", "x", "y", "width", "height", "dx", "dy",
		"stdDeviation", "seed", "numOctaves", "stitchTiles", "baseFrequency",
		"surfaceScale", "specularConstant", "specularExponent",
		"limitingConeAngle", "pointsAtX", "pointsAtY", "pointsAtZ", "z",
		"azimuth", "elevation", "diffuseConstant", "kernelMatrix", "order",
		"divisor", "bias", "targetX", "targetY", "edgeMode", "preserveAlpha",
		"flood-color", "flood-opacity", "lighting-color",
		"color-interpolation-filters", "xChannelSelector", "yChannelSelector",
	)
)

var svgElementAttrs = map[string]map[string]bool{
	"svg":            svgWith(svgWith(svgBaseAttrs, svgTextAttrs...), "viewBox", "width", "height", "preserveAspectRatio", "fill", "xml:space", "overflow"),
	"g":              svgWith(svgShapeBase, svgTextAttrs...),
	"defs":           svgAttrSet("id", "class", "style"),
	"symbol":         svgWith(svgBaseAttrs, "viewBox", "preserveAspectRatio", "overflow"),
	"use":            svgWith(svgShapeBase, "href", "x", "y", "width", "height"),
	"title":          svgAttrSet("id", "class"),
	"desc":           svgAttrSet("id", "class"),
	"path":           svgWith(svgShapeBase, "d", "marker-start", "marker-mid", "marker-end"),
	"rect":           svgWith(svgShapeBase, "x", "y", "width", "height", "rx", "ry"),
	"circle":         svgWith(svgShapeBase, "cx", "cy", "r"),
	"ellipse":        svgWith(svgShapeBase, "cx", "cy", "rx", "ry"),
	"line":           svgWith(svgShapeBase, "x1", "y1", "x2", "y2"),
	"polyline":       svgWith(svgShapeBase, "points"),
	"polygon":        svgWith(svgShapeBase, "points"),
	"text":           svgWith(svgTextBase, "x", "y", "dx", "dy", "rotate", "textLength", "lengthAdjust", "xml:space"),
	"tspan":          svgWith(svgTextBase, "x", "y", "dx", "dy", "rotate", "textLength", "lengthAdjust", "xml:space"),
	"textPath":       svgWith(svgTextBase, "href", "startOffset", "method", "spacing", "xml:space"),
	"marker":         svgWith(svgBaseAttrs, "markerWidth", "markerHeight", "refX", "refY", "orient", "markerUnits", "viewBox", "preserveAspectRatio", "overflow"),
	"clipPath":       svgWith(svgBaseAttrs, "clipPathUnits"),
	"mask":           svgWith(svgBaseAttrs, "maskUnits", "maskContentUnits", "x", "y", "width", "height"),
	"pattern":        svgWith(svgBaseAttrs, "x", "y", "width", "height", "patternUnits", "patternContentUnits", "patternTransform", "viewBox", "preserveAspectRatio", "href"),
	"linearGradient": svgWith(svgBaseAttrs, "x1", "y1", "x2", "y2", "gradientUnits", "gradientTransform", "spreadMethod", "href"),
	"radialGradient": svgWith(svgBaseAttrs, "cx", "cy", "r", "fx", "fy", "gradientUnits", "gradientTransform", "spreadMethod", "href"),
	"stop":           svgWith(svgBaseAttrs, "offset", "stop-color", "stop-opacity"),
	"filter":         svgWith(svgBaseAttrs, "x", "y", "width", "height", "filterUnits", "primitiveUnits", "color-interpolation-filters"),
}

func init() {
	for tag := range svgAllowedTags {
		if strings.HasPrefix(tag, "fe") {
			svgElementAttrs[tag] = svgMerge(svgBaseAttrs, svgFilterAttrs)
		}
	}
}

// sanitizeMermaidSVG validates the engine's opaque SVG payload and rebuilds a
// canonical, self-contained inline SVG from a strict element/attribute
// allowlist. Comments, processing instructions and CDATA are never emitted;
// doctypes/directives, foreign namespaces, active/embedded elements, event
// handlers, external/relative URLs and unsafe CSS reject the payload so the
// caller falls back to escaped fenced code. An escaped <title> and aria-label
// are added for accessibility.
func sanitizeMermaidSVG(data []byte, kind string) (string, bool) {
	if len(data) == 0 {
		return "", false
	}
	raw := string(data)
	if strings.Contains(raw, "<![CDATA[") {
		return "", false
	}
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.Strict = true
	var root *svgNode
	var stack []*svgNode
	depth := 0
	sawRoot := false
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
			if !sawRoot {
				if depth != 0 || t.Name.Local != "svg" {
					return "", false
				}
				if t.Name.Space != "" && t.Name.Space != svgNamespace {
					return "", false
				}
				sawRoot = true
			} else {
				if depth == 0 {
					return "", false
				}
				if t.Name.Space != "" && t.Name.Space != svgNamespace {
					return "", false
				}
			}
			tag := t.Name.Local
			if !svgAllowedTags[tag] {
				return "", false
			}
			attrs, ok := sanitizeSVGAttrs(tag, t.Attr)
			if !ok {
				return "", false
			}
			node := &svgNode{tag: tag, attrs: attrs}
			if len(stack) == 0 {
				root = node
			} else {
				parent := stack[len(stack)-1]
				parent.children = append(parent.children, node)
			}
			stack = append(stack, node)
			depth++
		case xml.EndElement:
			if depth == 0 || len(stack) == 0 {
				return "", false
			}
			top := stack[len(stack)-1]
			if t.Name.Local != top.tag {
				return "", false
			}
			stack = stack[:len(stack)-1]
			depth--
		case xml.CharData:
			if depth == 0 {
				if strings.TrimSpace(string(t)) != "" {
					return "", false
				}
				continue
			}
			text := string(t)
			if !validSVGText(text) {
				return "", false
			}
			if text == "" {
				continue
			}
			parent := stack[len(stack)-1]
			if n := len(parent.children); n > 0 && parent.children[n-1].isText {
				parent.children[n-1].text += text
			} else {
				parent.children = append(parent.children, &svgNode{isText: true, text: text})
			}
		case xml.Comment, xml.ProcInst:
			// Dropped: comments and processing instructions (including
			// xml-stylesheet) are never emitted.
		case xml.Directive:
			return "", false
		}
	}
	if !sawRoot || depth != 0 || root == nil {
		return "", false
	}
	title := "Mermaid diagram"
	if k := sanitizeSVGKind(kind); k != "" {
		title += " (" + k + ")"
	}
	hasTitle := false
	for _, c := range root.children {
		if !c.isText && c.tag == "title" {
			hasTitle = true
			break
		}
	}
	if !hasTitle {
		titleNode := &svgNode{tag: "title", children: []*svgNode{{isText: true, text: title}}}
		root.children = append([]*svgNode{titleNode}, root.children...)
	}
	if !svgNodeHasAttr(root, "aria-label") {
		root.attrs = append(root.attrs, svgAttr{name: "aria-label", value: title})
	}
	var b strings.Builder
	b.Grow(len(raw) + len(title) + 32)
	writeSVGNode(&b, root)
	return b.String(), true
}

func svgNodeHasAttr(n *svgNode, name string) bool {
	for _, a := range n.attrs {
		if a.name == name {
			return true
		}
	}
	return false
}

func writeSVGNode(b *strings.Builder, n *svgNode) {
	if n == nil {
		return
	}
	if n.isText {
		b.WriteString(escapeText(n.text))
		return
	}
	b.WriteString("<")
	b.WriteString(n.tag)
	for _, a := range n.attrs {
		b.WriteString(" ")
		b.WriteString(a.name)
		b.WriteString("=\"")
		b.WriteString(escapeAttr(a.value))
		b.WriteByte('"')
	}
	b.WriteString(">")
	for _, c := range n.children {
		writeSVGNode(b, c)
	}
	b.WriteString("</")
	b.WriteString(n.tag)
	b.WriteString(">")
}

func sanitizeSVGAttrs(tag string, attrs []xml.Attr) ([]svgAttr, bool) {
	allowed := svgElementAttrs[tag]
	if allowed == nil {
		return nil, false
	}
	out := make([]svgAttr, 0, len(attrs))
	for _, a := range attrs {
		name := a.Name.Local
		space := a.Name.Space
		if space == "xmlns" || name == "xmlns" {
			if a.Value != svgNamespace {
				return nil, false
			}
			// Default SVG namespace is dropped for inline HTML embedding;
			// prefixed namespace declarations (xmlns:xlink, ...) are rejected.
			if space == "xmlns" && name != "" {
				return nil, false
			}
			continue
		}
		if space == "xlink" {
			return nil, false
		}
		if space == "xml" || space == xmlNamespace {
			if name != "space" {
				return nil, false
			}
			name = "xml:space"
		} else if space != "" {
			return nil, false
		}
		if strings.HasPrefix(name, "data-") {
			if !validDataAttrName(name) {
				return nil, false
			}
		} else if !allowed[name] {
			return nil, false
		}
		if a.Value == "" {
			if name == "class" || name == "style" || name == "id" {
				continue
			}
			return nil, false
		}
		if !validSVGAttrValue(name, a.Value) {
			return nil, false
		}
		out = append(out, svgAttr{name: name, value: a.Value})
	}
	return out, true
}

func validDataAttrName(name string) bool {
	if !strings.HasPrefix(name, "data-") || len(name) <= 5 {
		return false
	}
	for i := 5; i < len(name); i++ {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.' || c == ':' {
			continue
		}
		return false
	}
	return true
}

func validSVGText(s string) bool {
	for _, r := range s {
		if r < 0x20 && r != '\t' && r != '\n' && r != '\r' {
			return false
		}
		if r == 0x7f {
			return false
		}
	}
	return true
}

// validSVGAttrValue applies the strict per-attribute value policy. Every
// attribute rejects control characters, backslashes (CSS escape vectors),
// angle brackets, external/executable schemes and non-local url() references.
func validSVGAttrValue(name, value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f || r == '\\' || r == '<' || r == '>' {
			return false
		}
	}
	lower := strings.ToLower(value)
	for _, bad := range []string{"javascript:", "vbscript:", "data:", "http://", "https://", "//"} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	if strings.Contains(lower, "url(") && name != "style" && name != "fill" && name != "stroke" &&
		name != "color" && name != "stop-color" && name != "flood-color" && name != "lighting-color" &&
		name != "clip-path" && name != "mask" && name != "filter" &&
		name != "marker-start" && name != "marker-mid" && name != "marker-end" {
		return false
	}
	switch name {
	case "style":
		return validSVGStyle(value)
	case "d":
		return validPathData(value)
	case "points", "viewBox":
		return validNumberList(value)
	case "transform", "gradientTransform", "patternTransform":
		return validTransform(value)
	case "fill", "stroke", "color", "stop-color", "flood-color", "lighting-color":
		return validPaint(value, 0)
	case "href":
		return validLocalRef(value)
	case "clip-path", "mask", "filter", "marker-start", "marker-mid", "marker-end":
		return validLocalURLRef(value)
	case "fill-opacity", "stroke-opacity", "opacity", "stop-opacity", "flood-opacity",
		"stroke-width", "stroke-dashoffset", "stroke-miterlimit", "offset",
		"x", "y", "x1", "y1", "x2", "y2", "cx", "cy", "r", "rx", "ry",
		"width", "height", "dx", "dy", "rotate", "textLength", "startOffset",
		"markerWidth", "markerHeight", "refX", "refY", "stdDeviation",
		"slope", "intercept", "amplitude", "exponent", "k1", "k2", "k3", "k4",
		"radius", "scale", "seed", "numOctaves", "baseFrequency", "surfaceScale",
		"specularConstant", "specularExponent", "limitingConeAngle",
		"pointsAtX", "pointsAtY", "pointsAtZ", "z", "azimuth", "elevation",
		"diffuseConstant", "kernelMatrix", "order", "divisor", "bias",
		"targetX", "targetY", "tableValues", "values":
		return validVarRef(value) || validNumberList(value)
	case "stroke-dasharray":
		return validVarRef(value) || strings.EqualFold(strings.TrimSpace(value), "none") || validNumberList(value)
	case "fill-rule":
		return value == "nonzero" || value == "evenodd"
	case "stroke-linecap":
		return value == "butt" || value == "round" || value == "square"
	case "stroke-linejoin":
		return value == "miter" || value == "round" || value == "bevel"
	case "text-anchor":
		return value == "start" || value == "middle" || value == "end"
	case "dominant-baseline", "alignment-baseline":
		return validEnum(value, "auto", "alphabetic", "central", "middle", "hanging",
			"ideographic", "mathematical", "text-before-edge", "text-after-edge",
			"text-top", "text-bottom", "before-edge", "after-edge", "baseline")
	case "baseline-shift":
		return value == "baseline" || value == "sub" || value == "super" || validNumberList(value)
	case "font-weight":
		return validVarRef(value) || value == "normal" || value == "bold" || value == "bolder" || value == "lighter" || validNumberList(value)
	case "font-style":
		return validVarRef(value) || value == "normal" || value == "italic" || value == "oblique"
	case "font-family":
		return validVarRef(value) || validFontFamily(value)
	case "font-size", "letter-spacing", "word-spacing":
		return validVarRef(value) || value == "normal" || validLength(value)
	case "text-decoration":
		return validEnum(value, "none", "underline", "overline", "line-through")
	case "direction":
		return value == "ltr" || value == "rtl"
	case "unicode-bidi":
		return validEnum(value, "normal", "embed", "bidi-override", "isolate", "isolate-override", "plaintext")
	case "xml:space":
		return value == "preserve" || value == "default"
	case "class":
		return validTokenList(value, true)
	case "id":
		return validID(value)
	case "role":
		return validTokenList(value, true)
	case "aria-label", "aria-roledescription":
		return validSafeText(value)
	case "aria-hidden":
		return value == "true" || value == "false"
	case "display":
		return validEnum(value, "inline", "block", "none")
	case "visibility":
		return validEnum(value, "visible", "hidden", "collapse")
	case "vector-effect":
		return validEnum(value, "none", "non-scaling-stroke")
	case "paint-order":
		return validTokenList(value, true)
	case "shape-rendering":
		return validEnum(value, "auto", "optimizeSpeed", "crispEdges", "geometricPrecision")
	case "text-rendering":
		return validEnum(value, "auto", "optimizeSpeed", "optimizeLegibility", "geometricPrecision")
	case "pointer-events":
		return validEnum(value, "visiblePainted", "visibleFill", "visibleStroke", "visible",
			"painted", "fill", "stroke", "all", "none")
	case "gradientUnits", "patternUnits", "patternContentUnits", "clipPathUnits",
		"maskUnits", "maskContentUnits", "filterUnits", "primitiveUnits":
		return validEnum(value, "userSpaceOnUse", "objectBoundingBox")
	case "spreadMethod":
		return validEnum(value, "pad", "reflect", "repeat")
	case "markerUnits":
		return validEnum(value, "strokeWidth", "userSpaceOnUse")
	case "orient":
		return value == "auto" || validNumberList(value)
	case "preserveAspectRatio":
		return validTokenList(value, true)
	case "overflow":
		return validEnum(value, "visible", "hidden", "scroll", "auto")
	case "method":
		return validEnum(value, "align", "stretch")
	case "spacing":
		return validEnum(value, "auto", "exact")
	case "mode":
		return validEnum(value, "normal", "multiply", "screen", "darken", "lighten")
	case "operator":
		return validEnum(value, "over", "in", "out", "atop", "xor", "arithmetic")
	case "type":
		return validEnum(value, "matrix", "saturate", "hueRotate", "luminanceToAlpha",
			"translate", "scale", "rotate", "skewX", "skewY")
	case "edgeMode":
		return validEnum(value, "duplicate", "wrap", "none")
	case "stitchTiles":
		return validEnum(value, "stitch", "noStitch")
	case "color-interpolation-filters":
		return validEnum(value, "auto", "sRGB", "linearRGB")
	case "in", "in2", "result":
		return validTokenList(value, false)
	case "xChannelSelector", "yChannelSelector":
		return validEnum(value, "R", "G", "B", "A")
	case "preserveAlpha":
		return value == "true" || value == "false"
	}
	if strings.HasPrefix(name, "data-") {
		return validSafeText(value)
	}
	return false
}

// validVarRef accepts a simple CSS custom-property reference such as
// var(--_tw) or var(--pele-font,sans-serif), which Pele uses in SVG
// presentation attributes. The name and fallback are restricted to inert
// token characters; external URLs and CSS escapes are rejected elsewhere.
func validVarRef(value string) bool {
	v := strings.TrimSpace(value)
	lower := strings.ToLower(v)
	if !strings.HasPrefix(lower, "var(") || !strings.HasSuffix(v, ")") {
		return false
	}
	inner := strings.TrimSpace(v[4 : len(v)-1])
	name, fallback, hasFallback := strings.Cut(inner, ",")
	name = strings.TrimSpace(name)
	if !strings.HasPrefix(name, "--") || len(name) < 3 {
		return false
	}
	for i := 2; i < len(name); i++ {
		c := name[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' {
			continue
		}
		return false
	}
	if !hasFallback {
		return true
	}
	fb := strings.TrimSpace(fallback)
	if fb == "" || len(fb) > 128 {
		return false
	}
	for i := 0; i < len(fb); i++ {
		c := fb[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == ' ' || c == '-' || c == '_' || c == '.' || c == ',' || c == '#' ||
			c == '%' || c == '+' || c == '\'' || c == '"' {
			continue
		}
		return false
	}
	return true
}

func validEnum(value string, allowed ...string) bool {
	for _, a := range allowed {
		if value == a {
			return true
		}
	}
	return false
}

func validTokenList(value string, allowSpace bool) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '-', c == '_', c == '.', c == ':':
		case c == ' ' && allowSpace:
		default:
			return false
		}
	}
	return true
}

func validID(value string) bool {
	if value == "" || len(value) > 256 {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '-' || c == '_' || c == '.' || c == ':' {
			continue
		}
		return false
	}
	return true
}

func validSafeText(value string) bool {
	if len(value) > 4096 {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f || r == '\\' || r == '<' || r == '>' {
			return false
		}
	}
	lower := strings.ToLower(value)
	for _, bad := range []string{"javascript:", "vbscript:", "data:", "http://", "https://", "//", "url("} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return true
}

func validFontFamily(value string) bool {
	if value == "" || len(value) > 256 {
		return false
	}
	for _, r := range value {
		if r >= 0x80 {
			continue
		}
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == ' ' || r == '-' || r == '_' || r == ',' || r == '\'' || r == '"' || r == '.' {
			continue
		}
		return false
	}
	return true
}

func validLength(value string) bool {
	v := strings.TrimSpace(value)
	if v == "" {
		return false
	}
	i := 0
	for i < len(v) && (v[i] >= '0' && v[i] <= '9' || v[i] == '+' || v[i] == '-' || v[i] == '.' || v[i] == 'e' || v[i] == 'E') {
		i++
	}
	if i == 0 {
		return false
	}
	unit := v[i:]
	return unit == "" || unit == "%" || unit == "px" || unit == "em" || unit == "rem" || unit == "pt"
}

func validNumberList(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.' || c == 'e' || c == 'E' ||
			c == ',' || c == ' ' || c == '%' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		return false
	}
	return true
}

func validPathData(value string) bool {
	if value == "" {
		return false
	}
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.' || c == 'e' || c == 'E' ||
			c == ',' || c == ' ' || c == '\t' || c == '\n' || c == '\r' {
			continue
		}
		switch c {
		case 'M', 'm', 'L', 'l', 'H', 'h', 'V', 'v', 'C', 'c', 'S', 's',
			'Q', 'q', 'T', 't', 'A', 'a', 'Z', 'z':
			continue
		}
		return false
	}
	return true
}

func validTransform(value string) bool {
	if value == "" {
		return false
	}
	depth := 0
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9',
			c == '+', c == '-', c == '.', c == 'e', c == 'E', c == ',', c == ' ', c == '\t', c == '\n', c == '\r':
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth < 0 {
				return false
			}
		default:
			return false
		}
	}
	return depth == 0
}

func validLocalRef(value string) bool {
	if !strings.HasPrefix(value, "#") || len(value) < 2 {
		return false
	}
	return validID(value[1:])
}

func validLocalURLRef(value string) bool {
	v := strings.TrimSpace(value)
	if v == "none" {
		return true
	}
	lower := strings.ToLower(v)
	if !strings.HasPrefix(lower, "url(") || !strings.HasSuffix(v, ")") {
		return false
	}
	inner := strings.TrimSpace(v[4 : len(v)-1])
	if len(inner) >= 2 && (inner[0] == '"' && inner[len(inner)-1] == '"' || inner[0] == '\'' && inner[len(inner)-1] == '\'') {
		inner = inner[1 : len(inner)-1]
	}
	return validLocalRef(inner)
}

func validPaint(value string, depth int) bool {
	if depth > 4 {
		return false
	}
	v := strings.TrimSpace(value)
	if v == "" {
		return false
	}
	lower := strings.ToLower(v)
	switch lower {
	case "none", "currentcolor", "transparent":
		return true
	}
	if strings.HasPrefix(lower, "color-mix(") && strings.HasSuffix(v, ")") {
		return validColorMix(v, depth)
	}
	if strings.HasPrefix(lower, "url(") {
		return validLocalURLRef(v)
	}
	if strings.HasPrefix(lower, "var(") && strings.HasSuffix(v, ")") {
		inner := strings.TrimSpace(v[4 : len(v)-1])
		name, fallback, hasFallback := strings.Cut(inner, ",")
		name = strings.TrimSpace(name)
		if !strings.HasPrefix(name, "--") || len(name) < 3 {
			return false
		}
		for i := 2; i < len(name); i++ {
			c := name[i]
			if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' {
				continue
			}
			return false
		}
		if hasFallback {
			return validPaint(strings.TrimSpace(fallback), depth+1)
		}
		return true
	}
	if strings.HasPrefix(v, "#") {
		hex := v[1:]
		switch len(hex) {
		case 3, 4, 6, 8:
		default:
			return false
		}
		for i := 0; i < len(hex); i++ {
			c := hex[i]
			if c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F' {
				continue
			}
			return false
		}
		return true
	}
	for _, fn := range []string{"rgb(", "rgba(", "hsl(", "hsla("} {
		if strings.HasPrefix(lower, fn) && strings.HasSuffix(v, ")") {
			inner := v[len(fn) : len(v)-1]
			if inner == "" {
				return false
			}
			for i := 0; i < len(inner); i++ {
				c := inner[i]
				if c >= '0' && c <= '9' || c == '.' || c == ',' || c == '%' || c == ' ' ||
					c == '/' || c == '+' || c == '-' || c == 'e' || c == 'E' {
					continue
				}
				return false
			}
			return true
		}
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' {
			continue
		}
		return false
	}
	return len(v) <= 32
}

// validColorMix accepts the CSS color-mix() grammar Pele emits for subgraph
// title strokes: color-mix(in <space>, <color> [percent], <color> [percent]).
// Only interpolation spaces matching the supported color syntax are allowed
// (srgb, srgb-linear, hsl). Each component is split at top-level whitespace
// into exactly one safe color token and an optional percentage token in either
// order; URLs, comments, escapes, control chars, unsupported functions/spaces
// and extra or malformed tokens are rejected recursively.
func validColorMix(value string, depth int) bool {
	if depth > 4 {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f || r == '\\' || r == '<' || r == '>' || r == '{' || r == '}' || r == '@' {
			return false
		}
	}
	if !strings.HasPrefix(strings.ToLower(value), "color-mix(") || !strings.HasSuffix(value, ")") {
		return false
	}
	inner := value[len("color-mix(") : len(value)-1]
	parts, ok := splitTopLevelCSS(inner)
	if !ok || len(parts) != 3 {
		return false
	}
	spec := strings.Fields(strings.ToLower(strings.TrimSpace(parts[0])))
	if len(spec) != 2 || spec[0] != "in" || !validColorSpace(spec[1]) {
		return false
	}
	for _, part := range parts[1:] {
		if !validColorMixComponent(part, depth) {
			return false
		}
	}
	return true
}

func validColorSpace(space string) bool {
	switch space {
	case "srgb", "srgb-linear", "hsl":
		return true
	}
	return false
}

func splitTopLevelCSS(s string) ([]string, bool) {
	var parts []string
	depth := 0
	start := 0
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return nil, false
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	if depth != 0 {
		return nil, false
	}
	return append(parts, s[start:]), true
}

// splitTopLevelTokens splits on top-level spaces/tabs only; whitespace inside
// parentheses stays part of the token so rgb(1, 2, 3) validates as one color.
func splitTopLevelTokens(s string) ([]string, bool) {
	var tokens []string
	depth := 0
	start := -1
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return nil, false
			}
		case ' ', '\t':
			if depth == 0 {
				if start >= 0 {
					tokens = append(tokens, s[start:i])
					start = -1
				}
				continue
			}
		}
		if start < 0 {
			start = i
		}
	}
	if depth != 0 {
		return nil, false
	}
	if start >= 0 {
		tokens = append(tokens, s[start:])
	}
	return tokens, true
}

func validColorMixComponent(part string, depth int) bool {
	tokens, ok := splitTopLevelTokens(part)
	if !ok || len(tokens) == 0 || len(tokens) > 2 {
		return false
	}
	color := tokens[0]
	if len(tokens) == 2 {
		firstPct := validMixPercent(tokens[0])
		secondPct := validMixPercent(tokens[1])
		switch {
		case secondPct && !firstPct:
			color = tokens[0]
		case firstPct && !secondPct:
			color = tokens[1]
		default:
			return false
		}
	}
	return validColorMixColor(color, depth)
}

func validColorMixColor(token string, depth int) bool {
	if token == "" || validMixPercent(token) {
		return false
	}
	for _, r := range token {
		if r < 0x20 || r == 0x7f || r == '\\' || r == '<' || r == '>' || r == '{' || r == '}' ||
			r == '@' || r == ';' || r == ':' || r == '*' {
			return false
		}
	}
	lower := strings.ToLower(token)
	for _, bad := range []string{
		"/*", "*/", "url(", "expression(", "behavior", "javascript:", "vbscript:", "data:",
		"http://", "https://", "//", "attr(", "image-set(", "cross-fade(", "element(",
	} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	return validPaint(token, depth+1)
}

func validMixPercent(s string) bool {
	if !strings.HasSuffix(s, "%") {
		return false
	}
	s = s[:len(s)-1]
	if s == "" || s[len(s)-1] == '.' {
		return false
	}
	dot := false
	digits := 0
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			digits++
			continue
		}
		if c == '.' && !dot {
			dot = true
			continue
		}
		return false
	}
	return digits > 0
}

func matchingCSSParen(value string, open int) (int, bool) {
	depth := 0
	for i := open; i < len(value); i++ {
		switch value[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i, true
			}
		}
	}
	return 0, false
}

func validSVGStyle(value string) bool {
	if value == "" || len(value) > 8192 {
		return false
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f || r == '\\' || r == '<' || r == '>' || r == '{' || r == '}' || r == '@' {
			return false
		}
	}
	depth := 0
	for i := 0; i < len(value); i++ {
		switch value[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		}
	}
	if depth != 0 {
		return false
	}
	lower := strings.ToLower(value)
	for _, bad := range []string{
		"expression(", "javascript:", "vbscript:", "data:", "http://", "https://", "//",
		"behavior:", "-moz-binding", "image-set(", "cross-fade(", "element(",
		"/*", "*/", "@import", "@font-face",
	} {
		if strings.Contains(lower, bad) {
			return false
		}
	}
	// Only safe CSS functions are allowed: var(), local url(#id), and color
	// functions. Any other function name (including CSS escape tricks) is
	// rejected; backslashes were already rejected above.
	for i := 0; i < len(lower); i++ {
		if lower[i] != '(' {
			continue
		}
		start := i
		for start > 0 {
			c := lower[start-1]
			if c >= 'a' && c <= 'z' || c == '-' {
				start--
				continue
			}
			break
		}
		fn := lower[start:i]
		switch fn {
		case "var", "rgb", "rgba", "hsl", "hsla", "calc", "min", "max", "clamp":
		case "color-mix":
			end, ok := matchingCSSParen(value, i)
			if !ok || !validColorMix(value[start:end+1], 0) {
				return false
			}
		case "url":
			end := strings.IndexByte(value[i+1:], ')')
			if end < 0 {
				return false
			}
			inner := strings.TrimSpace(value[i+1 : i+1+end])
			if len(inner) >= 2 && (inner[0] == '"' && inner[len(inner)-1] == '"' || inner[0] == '\'' && inner[len(inner)-1] == '\'') {
				inner = inner[1 : len(inner)-1]
			}
			if !validLocalRef(inner) {
				return false
			}
		default:
			return false
		}
	}
	return true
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
