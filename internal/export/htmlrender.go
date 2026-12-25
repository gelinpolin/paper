package export

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

// htmlInlineTagPair links a paired inline HTML open/close tag in Markdown text
// for the standalone HTML renderer. Both tags point at the same pair.
type htmlInlineTagPair struct {
	name                 string
	openRaw              string
	openStart, openEnd   int
	closeStart, closeEnd int
}

type htmlExportPending struct {
	name       string
	raw        string
	start, end int
}

var errUnsupportedHTML = errors.New("export: unsupported raw HTML element")

// safeInlineHTMLTags are inline tags the exporter is willing to emit. Tags
// outside this set (and the block whitelist below) are treated as source-only:
// their tags stay visible escaped text instead of being passed through.
var safeInlineHTMLTags = map[string]bool{
	"a": true, "abbr": true, "b": true, "bdi": true, "bdo": true,
	"big": true, "cite": true, "code": true, "del": true, "dfn": true,
	"em": true, "i": true, "ins": true, "kbd": true, "mark": true,
	"q": true, "s": true, "samp": true, "small": true, "span": true,
	"strike": true, "strong": true, "sub": true, "sup": true, "time": true,
	"tt": true, "u": true, "var": true,
}

// safeBlockHTMLTags are elements the raw HTML/CSS block serializer may emit.
// Active/embedded tags not listed here (script, iframe, object, embed, form,
// input, button, svg, audio, video, ...) degrade the whole block to escaped
// text, preserving the no-script/no-external-resource policy.
var safeBlockHTMLTags = map[string]bool{
	"a": true, "abbr": true, "address": true, "article": true, "aside": true,
	"b": true, "bdi": true, "bdo": true, "big": true, "blockquote": true,
	"br": true, "caption": true, "center": true, "cite": true, "code": true,
	"col": true, "colgroup": true, "dd": true, "del": true, "details": true,
	"dfn": true, "div": true, "dl": true, "dt": true, "em": true,
	"figcaption": true, "figure": true, "footer": true, "h1": true, "h2": true,
	"h3": true, "h4": true, "h5": true, "h6": true, "header": true,
	"hgroup": true, "hr": true, "i": true, "img": true, "ins": true,
	"kbd": true, "label": true, "li": true, "main": true, "mark": true,
	"nav": true, "ol": true, "p": true, "pre": true, "q": true, "s": true,
	"samp": true, "section": true, "small": true, "span": true,
	"strike": true, "strong": true, "sub": true, "summary": true,
	"sup": true, "table": true, "tbody": true, "td": true, "tfoot": true,
	"th": true, "thead": true, "time": true, "tr": true, "tt": true,
	"u": true, "ul": true, "var": true, "wbr": true,
}

// defaultBlockTags and defaultInlineTags mirror htmlcss's browser-like tag
// defaults. The serializer omits those redundant display values so browser
// layout for list items, tables and summaries is preserved, while a computed
// non-default display (flex, inline-block, block on span, inline on div) is
// emitted inline.
var defaultBlockTags = map[string]bool{
	"html": true, "body": true, "div": true, "p": true, "section": true,
	"article": true, "header": true, "footer": true, "main": true,
	"nav": true, "aside": true, "figure": true, "figcaption": true,
	"blockquote": true, "ul": true, "ol": true, "li": true, "dl": true,
	"dt": true, "dd": true, "pre": true, "table": true, "thead": true,
	"tbody": true, "tfoot": true, "tr": true, "td": true, "th": true,
	"fieldset": true, "legend": true, "details": true, "summary": true,
	"address": true, "center": true, "h1": true, "h2": true, "h3": true,
	"h4": true, "h5": true, "h6": true, "hr": true,
}

var defaultInlineTags = map[string]bool{
	"span": true, "a": true, "strong": true, "b": true, "em": true,
	"i": true, "u": true, "ins": true, "del": true, "s": true,
	"strike": true, "mark": true, "small": true, "big": true, "code": true,
	"kbd": true, "samp": true, "var": true, "abbr": true, "cite": true,
	"q": true, "sub": true, "sup": true, "label": true, "time": true,
	"br": true, "img": true, "wbr": true, "tt": true, "bdi": true,
	"bdo": true, "dfn": true, "col": true, "colgroup": true,
	"caption": true, "hgroup": true,
}

// semanticInlineHTMLTags are simple paired inline tags emitted as their own
// semantic element even without CSS (matching PDF export's semantic subset).
var semanticInlineHTMLTags = map[string]bool{
	"a": true, "abbr": true, "b": true, "big": true, "cite": true,
	"code": true, "del": true, "dfn": true, "em": true, "i": true,
	"ins": true, "kbd": true, "mark": true, "q": true, "s": true,
	"samp": true, "small": true, "strike": true, "strong": true,
	"sub": true, "sup": true, "time": true, "tt": true, "u": true,
	"var": true,
}

// collectHTMLRules gathers the supported CSS rules from every raw HTML block's
// <style> elements in document order, as the editor's projection does. The
// rules only affect computed styles; source is never changed and the CSS text
// itself is not embedded in the exported document.
func collectHTMLRules(doc *markdown.Doc) []htmlcss.Rule {
	if doc == nil {
		return nil
	}
	var rules []htmlcss.Rule
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.HTMLBlock {
			continue
		}
		root := htmlcss.ParseFragment(n.Text)
		for _, css := range htmlcss.StyleTexts(root) {
			// Keep document order and duplicates: a repeated identical
			// stylesheet after an intervening rule must win the cascade just
			// as it does in the editor/projection.
			rules = append(rules, htmlcss.ParseStylesheet(css)...)
		}
	}
	return rules
}

func (r *renderer) htmlRules() []htmlcss.Rule {
	if r.state == nil {
		return nil
	}
	return r.state.htmlRules
}

// buildExportHTMLPairs pairs hideable inline HTML tags per Markdown block once
// per renderer. Existing simple <u>/<ins> pairs stay on the older path so the
// underline node is not rendered twice.
func (r *renderer) buildExportHTMLPairs() {
	r.exportHTMLPairs = make(map[int]htmlInlineTagPair)
	stacks := make(map[[2]int][]htmlExportPending)
	for _, n := range r.inlineNodes {
		if n.Kind != markdown.InlineHTML || len(n.Markers) == 0 || n.Text == "" {
			continue
		}
		info := htmlcss.ParseTag(n.Text)
		if !info.OK || info.SelfClosing || isVoidHTMLTag(info.Name) {
			continue
		}
		if (info.Name == "u" || info.Name == "ins") && !info.Closing {
			if _, ok := r.pairs[n.Start]; ok {
				continue
			}
		}
		key := [2]int{n.BlockStart, n.BlockEnd}
		st := stacks[key]
		if !info.Closing {
			st = append(st, htmlExportPending{name: info.Name, raw: n.Text, start: n.Start, end: n.End})
			stacks[key] = st
			continue
		}
		idx := -1
		for i := len(st) - 1; i >= 0; i-- {
			if st[i].name == info.Name {
				idx = i
				break
			}
		}
		if idx < 0 {
			continue
		}
		op := st[idx]
		st = st[:idx]
		stacks[key] = st
		if op.start >= n.End || op.end > n.Start {
			continue
		}
		p := htmlInlineTagPair{
			name:       op.name,
			openRaw:    op.raw,
			openStart:  op.start,
			openEnd:    op.end,
			closeStart: n.Start,
			closeEnd:   n.End,
		}
		r.exportHTMLPairs[op.start] = p
		r.exportHTMLPairs[n.Start] = p
	}
}

func (r *renderer) exportHTMLPair(n markdown.Node) (htmlInlineTagPair, bool) {
	if r.exportHTMLPairs == nil {
		r.buildExportHTMLPairs()
	}
	p, ok := r.exportHTMLPairs[n.Start]
	if !ok || p.openStart != n.Start {
		return htmlInlineTagPair{}, false
	}
	return p, true
}

func isVoidHTMLTag(tag string) bool {
	switch strings.ToLower(tag) {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return true
	}
	return false
}

// excludedStyledInlineTag mirrors the editor projection's excludedInlineTag
// list for tags that never become styled inline descriptors: mark, sup, sub,
// u and ins keep their semantic/underline/script path without computed CSS.
func excludedStyledInlineTag(name string) bool {
	switch name {
	case "mark", "sup", "sub", "u", "ins":
		return true
	}
	return false
}

// renderHTMLInlinePair renders a paired inline HTML element. A styled element
// (inline style attribute or a matching document CSS rule) emits a wrapper
// with the computed style inline, except for the editor-excluded tags above;
// an unstyled semantic tag emits its semantic element; other paired tags hide
// like the editor's markup. Inner Markdown is still rendered, and all
// attributes and URLs go through the export allowlist.
func (r *renderer) renderHTMLInlinePair(p htmlInlineTagPair) string {
	name := strings.ToLower(p.name)
	info := htmlcss.ParseTag(p.openRaw)
	inner := r.renderInline(p.openEnd, p.closeStart)
	if !safeInlineHTMLTags[name] && !safeBlockHTMLTags[name] {
		return inner
	}

	var st htmlcss.Style
	styled := !excludedStyledInlineTag(name) && strings.TrimSpace(info.Attrs["style"]) != ""
	if !excludedStyledInlineTag(name) && (safeInlineHTMLTags[name] || safeBlockHTMLTags[name]) {
		root := htmlcss.ParseFragment(p.openRaw + "</" + name + ">")
		htmlcss.ComputeInline(root, r.htmlRules(), htmlcss.DefaultFontSize)
		if elem := firstHTMLElement(root); elem != nil {
			st = elem.Style
			if !styled && len(htmlcss.MatchRules(root, r.htmlRules())) > 0 {
				styled = true
			}
		}
	}

	emitTag := name
	if !safeInlineHTMLTags[name] {
		// A block-level tag used inline is kept as an inline span when styled;
		// otherwise only its inner content is exposed.
		if !styled && info.Attrs["title"] == "" && info.Attrs["id"] == "" {
			return inner
		}
		emitTag = "span"
	}
	if !styled && !semanticInlineHTMLTags[name] && info.Attrs["title"] == "" && info.Attrs["id"] == "" {
		return inner
	}

	var b strings.Builder
	b.WriteString("<")
	b.WriteString(emitTag)
	writeHTMLCommonAttrs(&b, info.Attrs)
	if emitTag == "a" {
		if href, ok := safeURL(info.Attrs["href"]); ok && href != "" {
			b.WriteString(" href=\"")
			b.WriteString(escapeAttr(href))
			b.WriteByte('"')
		}
	}
	if styled {
		appendStyleAttr(&b, st, htmlcss.Style{}, emitTag)
	}
	b.WriteString(">")
	if isVoidHTMLTag(emitTag) {
		return b.String()
	}
	b.WriteString(inner)
	b.WriteString("</")
	b.WriteString(emitTag)
	b.WriteString(">")
	return b.String()
}

// renderRawHTMLImage renders a raw inline <img ...> tag (parsed by markdown as
// an Image node) with the same safe URL policy and computed inline style as
// other raw HTML; event handlers and unknown attributes are never emitted.
func (r *renderer) renderRawHTMLImage(n markdown.Node) string {
	raw := r.src[n.Start:n.End]
	root := htmlcss.ParseFragment(raw)
	htmlcss.ComputeInline(root, r.htmlRules(), htmlcss.DefaultFontSize)
	var elem *htmlcss.Node
	var walk func(*htmlcss.Node)
	walk = func(x *htmlcss.Node) {
		if x == nil || elem != nil || x.IsText() {
			return
		}
		if strings.EqualFold(x.Tag, "img") {
			elem = x
			return
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(root)
	var b strings.Builder
	b.WriteString("<img")
	if src, ok := safeURL(n.Dest); ok && src != "" {
		b.WriteString(" src=\"")
		b.WriteString(escapeAttr(src))
		b.WriteByte('"')
	}
	b.WriteString(" alt=\"")
	b.WriteString(escapeAttr(n.Alt))
	b.WriteByte('"')
	if n.Title != "" {
		b.WriteString(" title=\"")
		b.WriteString(escapeAttr(n.Title))
		b.WriteByte('"')
	}
	if elem != nil {
		appendImageStyleAttr(&b, elem.Style, htmlcss.Style{}, elem)
	}
	b.WriteString(">")
	return b.String()
}

// renderHTMLBlock renders one raw HTML block through the shared htmlcss parser
// and style cascade. Style-only blocks are consumed silently; unsupported or
// unsafe trees degrade to the escaped raw source.
func (r *renderer) renderHTMLBlock(n markdown.Node, out *strings.Builder) int {
	raw := htmlBlockText(r, n)
	root := htmlcss.ParseFragment(raw)
	htmlcss.Compute(root, r.htmlRules(), htmlcss.DefaultFontSize)
	last := r.nodeLastLine(n) + 1
	if !htmlRenderableHTML(root) {
		if htmlStyleOnly(root) {
			return last
		}
		writeRawHTMLFallback(out, raw)
		return last
	}
	var body strings.Builder
	if err := serializeHTMLChildren(&body, root, root.Style); err != nil {
		writeRawHTMLFallback(out, raw)
		return last
	}
	out.WriteString(body.String())
	if body.Len() > 0 && !strings.HasSuffix(body.String(), "\n") {
		out.WriteByte('\n')
	}
	return last
}

func writeRawHTMLFallback(out *strings.Builder, raw string) {
	out.WriteString("<pre class=\"raw-html\">")
	out.WriteString(escapeText(raw))
	out.WriteString("</pre>\n")
}

func serializeHTMLChildren(out *strings.Builder, parent *htmlcss.Node, parentStyle htmlcss.Style) error {
	if parent == nil {
		return nil
	}
	for _, c := range parent.Children {
		if err := serializeHTMLNode(out, c, parentStyle); err != nil {
			return err
		}
	}
	return nil
}

func serializeHTMLNode(out *strings.Builder, n *htmlcss.Node, parentStyle htmlcss.Style) error {
	if n == nil {
		return nil
	}
	if n.IsText() {
		out.WriteString(escapeText(n.Text))
		return nil
	}
	if n.Tag == "#root" {
		return serializeHTMLChildren(out, n, n.Style)
	}
	if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
		return nil
	}
	tag := strings.ToLower(n.Tag)
	if !safeBlockHTMLTags[tag] {
		return errUnsupportedHTML
	}
	switch tag {
	case "br":
		out.WriteString("<br")
		appendStyleAttr(out, n.Style, parentStyle, tag)
		out.WriteString(">")
		return nil
	case "hr":
		out.WriteString("<hr")
		appendStyleAttr(out, n.Style, parentStyle, tag)
		out.WriteString(">")
		return nil
	case "wbr":
		out.WriteString("<wbr>")
		return nil
	case "img":
		out.WriteString("<img")
		writeHTMLImageAttrs(out, n)
		appendImageStyleAttr(out, n.Style, parentStyle, n)
		out.WriteString(">")
		return nil
	}
	out.WriteString("<")
	out.WriteString(tag)
	writeHTMLCommonAttrs(out, n.Attrs)
	if tag == "a" {
		if href, ok := safeURL(n.Attr("href")); ok && href != "" {
			out.WriteString(" href=\"")
			out.WriteString(escapeAttr(href))
			out.WriteByte('"')
		}
	}
	if tag == "td" || tag == "th" {
		writeSpanAttrs(out, n.Attrs)
	}
	appendStyleAttr(out, n.Style, parentStyle, tag)
	out.WriteString(">")
	if isVoidHTMLTag(tag) {
		return nil
	}
	if err := serializeHTMLChildren(out, n, n.Style); err != nil {
		return err
	}
	out.WriteString("</")
	out.WriteString(tag)
	out.WriteString(">")
	return nil
}

func writeHTMLImageAttrs(out *strings.Builder, n *htmlcss.Node) {
	if src, ok := safeURL(n.Attr("src")); ok && src != "" {
		out.WriteString(" src=\"")
		out.WriteString(escapeAttr(src))
		out.WriteByte('"')
	}
	out.WriteString(" alt=\"")
	out.WriteString(escapeAttr(n.Attr("alt")))
	out.WriteByte('"')
	if title := n.Attr("title"); title != "" {
		out.WriteString(" title=\"")
		out.WriteString(escapeAttr(title))
		out.WriteByte('"')
	}
}

func writeHTMLCommonAttrs(out *strings.Builder, attrs map[string]string) {
	if id := strings.TrimSpace(attrs["id"]); id != "" {
		out.WriteString(" id=\"")
		out.WriteString(escapeAttr(id))
		out.WriteByte('"')
	}
	if title := attrs["title"]; title != "" {
		out.WriteString(" title=\"")
		out.WriteString(escapeAttr(title))
		out.WriteByte('"')
	}
}

func writeSpanAttrs(out *strings.Builder, attrs map[string]string) {
	for _, name := range []string{"colspan", "rowspan"} {
		v := strings.TrimSpace(attrs[name])
		if v == "" {
			continue
		}
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 || n > 1000 {
			continue
		}
		out.WriteString(" ")
		out.WriteString(name)
		out.WriteString("=\"")
		out.WriteString(strconv.Itoa(n))
		out.WriteByte('"')
	}
}

// appendStyleAttr serializes the computed htmlcss style as an inline style
// attribute. Only supported properties and values derived from htmlcss are
// written, so no user CSS text reaches the output and no external URL can be
// loaded.
func appendStyleAttr(b *strings.Builder, st, parent htmlcss.Style, tag string) {
	decls := styleDecls(st, parent, tag)
	if len(decls) == 0 {
		return
	}
	b.WriteString(" style=\"")
	b.WriteString(escapeAttr(strings.Join(decls, "; ")))
	b.WriteByte('"')
}

// appendImageStyleAttr serializes an image's computed style and maps an
// explicit align attribute (or explicit text-align style) to effective block
// alignment, since text-align on an inline <img> itself does not move it.
func appendImageStyleAttr(b *strings.Builder, st, parent htmlcss.Style, n *htmlcss.Node) {
	decls := styleDecls(st, parent, "img")
	decls = append(decls, imageAlignDecls(n)...)
	if len(decls) == 0 {
		return
	}
	b.WriteString(" style=\"")
	b.WriteString(escapeAttr(strings.Join(decls, "; ")))
	b.WriteByte('"')
}

func imageAlignDecls(n *htmlcss.Node) []string {
	if n == nil {
		return nil
	}
	align := strings.ToLower(strings.TrimSpace(n.Attr("align")))
	if align == "" && strings.Contains(strings.ToLower(n.Attr("style")), "text-align") {
		switch n.Style.TextAlign {
		case htmlcss.TextAlignRight:
			align = "right"
		case htmlcss.TextAlignCenter:
			align = "center"
		case htmlcss.TextAlignLeft, htmlcss.TextAlignJustify:
			align = "left"
		}
	}
	switch align {
	case "right":
		return []string{"display: block", "margin-left: auto", "margin-right: 0"}
	case "center":
		return []string{"display: block", "margin-left: auto", "margin-right: auto"}
	case "left", "justify":
		return []string{"display: block", "margin-left: 0", "margin-right: auto"}
	}
	return nil
}

func styleDecls(st, parent htmlcss.Style, tag string) []string {
	var d []string
	add := func(prop, val string) {
		if val != "" {
			d = append(d, prop+": "+val)
		}
	}
	if st.HasColor() && st.Color.Set && (!parent.HasColor() || parent.Color != st.Color) {
		add("color", cssColorValue(st.Color))
	}
	if st.HasBackgroundColor() && st.BackgroundColor.Set {
		add("background-color", cssColorValue(st.BackgroundColor))
	}
	if st.HasFontSize() && st.FontSize.IsSet() && (!parent.HasFontSize() || parent.FontSize != st.FontSize) {
		if v, ok := cssLengthValue(st.FontSize, false); ok {
			add("font-size", v)
		}
	}
	if st.HasFontWeight() && (!parent.HasFontWeight() || parent.FontWeight != st.FontWeight) && st.FontWeight > 0 {
		add("font-weight", strconv.Itoa(st.FontWeight))
	}
	if st.HasFontStyle() && st.FontStyle != 0 && (!parent.HasFontStyle() || parent.FontStyle != st.FontStyle) {
		switch st.FontStyle {
		case htmlcss.FontStyleItalic:
			add("font-style", "italic")
		case htmlcss.FontStyleOblique:
			add("font-style", "oblique")
		case htmlcss.FontStyleNormal:
			add("font-style", "normal")
		}
	}
	if st.HasTextDecoration() && st.TextDecoration != 0 && (!parent.HasTextDecoration() || parent.TextDecoration != st.TextDecoration) {
		add("text-decoration", cssTextDecoration(st.TextDecoration))
	}
	if tag != "img" && st.HasTextAlign() && st.TextAlign != 0 && (!parent.HasTextAlign() || parent.TextAlign != st.TextAlign) {
		switch st.TextAlign {
		case htmlcss.TextAlignLeft:
			add("text-align", "left")
		case htmlcss.TextAlignCenter:
			add("text-align", "center")
		case htmlcss.TextAlignRight:
			add("text-align", "right")
		case htmlcss.TextAlignJustify:
			add("text-align", "justify")
		}
	}
	if st.HasFontFamily() && st.FontFamily != "" && (!parent.HasFontFamily() || parent.FontFamily != st.FontFamily) {
		add("font-family", cssFontFamily(st.FontFamily))
	}
	if st.HasWidth() && st.Width.IsSet() && !st.Width.IsAuto() {
		if v, ok := cssLengthValue(st.Width, false); ok {
			add("width", v)
		}
	}
	if st.HasHeight() && st.Height.IsSet() && !st.Height.IsAuto() {
		if v, ok := cssLengthValue(st.Height, false); ok {
			add("height", v)
		}
	}
	if st.HasMaxWidth() && st.MaxWidth.IsSet() && !st.MaxWidth.IsAuto() {
		if v, ok := cssLengthValue(st.MaxWidth, false); ok {
			add("max-width", v)
		}
	}
	if st.HasMargin() {
		if v, ok := cssEdgesValue(st.Margin); ok {
			add("margin", v)
		}
	}
	if st.HasPadding() {
		if v, ok := cssEdgesValue(st.Padding); ok {
			add("padding", v)
		}
	}
	if st.HasBorder() && st.Border.Style != htmlcss.BorderUnset && st.Border.Style != htmlcss.BorderNone {
		if w, ok := cssLengthValue(st.Border.Width, false); ok {
			s := "solid"
			if st.Border.Style == htmlcss.BorderDashed {
				s = "dashed"
			}
			c := "currentColor"
			if st.Border.Color.Set {
				c = cssColorValue(st.Border.Color)
			}
			add("border", w+" "+s+" "+c)
		}
	}
	if st.HasBorderRadius() && st.BorderRadius.IsSet() && !st.BorderRadius.IsAuto() {
		if v, ok := cssLengthValue(st.BorderRadius, false); ok {
			add("border-radius", v)
		}
	}
	if st.HasGap() && st.Gap.IsSet() && !st.Gap.IsAuto() {
		if v, ok := cssLengthValue(st.Gap, false); ok {
			add("gap", v)
		}
	}
	switch st.Display {
	case htmlcss.DisplayNone:
		add("display", "none")
	case htmlcss.DisplayFlex:
		add("display", "flex")
	case htmlcss.DisplayInlineBlock:
		add("display", "inline-block")
	case htmlcss.DisplayBlock:
		if !defaultBlockTags[tag] {
			add("display", "block")
		}
	case htmlcss.DisplayInline:
		if !defaultInlineTags[tag] {
			add("display", "inline")
		}
	}
	if st.FlexDirection != 0 {
		switch st.FlexDirection {
		case htmlcss.FlexRow:
			add("flex-direction", "row")
		case htmlcss.FlexColumn:
			add("flex-direction", "column")
		case htmlcss.FlexRowReverse:
			add("flex-direction", "row-reverse")
		case htmlcss.FlexColumnReverse:
			add("flex-direction", "column-reverse")
		}
	}
	if st.JustifyContent != 0 {
		switch st.JustifyContent {
		case htmlcss.JustifyStart:
			add("justify-content", "flex-start")
		case htmlcss.JustifyCenter:
			add("justify-content", "center")
		case htmlcss.JustifyEnd:
			add("justify-content", "flex-end")
		case htmlcss.JustifySpaceBetween:
			add("justify-content", "space-between")
		case htmlcss.JustifySpaceAround:
			add("justify-content", "space-around")
		case htmlcss.JustifySpaceEvenly:
			add("justify-content", "space-evenly")
		}
	}
	if st.AlignItems != 0 {
		switch st.AlignItems {
		case htmlcss.AlignStart:
			add("align-items", "flex-start")
		case htmlcss.AlignCenter:
			add("align-items", "center")
		case htmlcss.AlignEnd:
			add("align-items", "flex-end")
		case htmlcss.AlignStretch:
			add("align-items", "stretch")
		case htmlcss.AlignBaseline:
			add("align-items", "baseline")
		}
	}
	return d
}

func cssColorValue(c htmlcss.Color) string {
	if c.A == 255 {
		return "#" + hex2(c.R) + hex2(c.G) + hex2(c.B)
	}
	if c.A == 0 {
		return "transparent"
	}
	return "rgba(" + strconv.Itoa(int(c.R)) + ", " + strconv.Itoa(int(c.G)) + ", " +
		strconv.Itoa(int(c.B)) + ", " + fmtFloat(float64(c.A)/255) + ")"
}

func cssLengthValue(l htmlcss.Length, allowAuto bool) (string, bool) {
	switch l.Unit {
	case htmlcss.UnitPx:
		return fmtFloat(float64(l.Value)) + "px", true
	case htmlcss.UnitPercent:
		return fmtFloat(float64(l.Value)) + "%", true
	case htmlcss.UnitAuto:
		if allowAuto {
			return "auto", true
		}
	}
	return "", false
}

func cssEdgesValue(e htmlcss.Edges) (string, bool) {
	var vals [4]string
	any := false
	for i, l := range e {
		if v, ok := cssLengthValue(l, true); ok {
			vals[i] = v
			any = true
		} else {
			vals[i] = "0"
		}
	}
	if !any {
		return "", false
	}
	return strings.Join(vals[:], " "), true
}

func cssTextDecoration(d htmlcss.TextDecoration) string {
	if d&htmlcss.DecorationNone != 0 {
		return "none"
	}
	var parts []string
	if d&htmlcss.DecorationUnderline != 0 {
		parts = append(parts, "underline")
	}
	if d&htmlcss.DecorationLineThrough != 0 {
		parts = append(parts, "line-through")
	}
	if len(parts) == 0 {
		return "none"
	}
	return strings.Join(parts, " ")
}

func cssFontFamily(family string) string {
	var b strings.Builder
	b.WriteByte('"')
	for i := 0; i < len(family); i++ {
		c := family[i]
		if c == '"' || c == '\\' || c == '\n' || c == '\r' {
			continue
		}
		b.WriteByte(c)
	}
	b.WriteByte('"')
	return b.String()
}
