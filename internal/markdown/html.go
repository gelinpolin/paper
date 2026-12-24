package markdown

import (
	stdhtml "html"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// htmlSourceTags are tags whose visible effect the preview cannot draw: an
// image, a line break, a control or embedded media. Hiding one of them would
// leave nothing where the source shows something, so both its opening and its
// closing tag stay source. Every other inline tag is syntax around text and
// hides while it is not being edited.
var htmlSourceTags = map[string]bool{
	"applet":   true,
	"area":     true,
	"audio":    true,
	"base":     true,
	"br":       true,
	"button":   true,
	"canvas":   true,
	"col":      true,
	"datalist": true,
	"embed":    true,
	"frame":    true,
	"frameset": true,
	"hr":       true,
	"iframe":   true,
	"img":      true,
	"input":    true,
	"link":     true,
	"map":      true,
	"math":     true,
	"meta":     true,
	"meter":    true,
	"noscript": true,
	"object":   true,
	"optgroup": true,
	"option":   true,
	"output":   true,
	"param":    true,
	"picture":  true,
	"progress": true,
	"script":   true,
	"select":   true,
	"slot":     true,
	"source":   true,
	"style":    true,
	"svg":      true,
	"template": true,
	"textarea": true,
	"title":    true,
	"track":    true,
	"video":    true,
	"wbr":      true,
}

// htmlVoidTags are the HTML elements with no closing tag. They never push the
// source-only context, even when they are one of htmlSourceTags.
var htmlVoidTags = map[string]bool{
	"area":   true,
	"base":   true,
	"br":     true,
	"col":    true,
	"embed":  true,
	"frame":  true,
	"hr":     true,
	"img":    true,
	"input":  true,
	"link":   true,
	"meta":   true,
	"param":  true,
	"source": true,
	"track":  true,
	"wbr":    true,
}

// inlineHTML records one raw HTML inline. A comment is its own kind and always
// hides exactly its bytes; a tag hides whole unless it is one whose visible
// effect this editor cannot draw, in which case its source stays as written.
// sourceOnly is the stack of open source-only elements in this block: while it
// is not empty every tag and comment stays source, so an SVG, picture or
// object keeps its whole embedded subtree.
func (d *Doc) inlineHTML(in parser.Inline, sourceOnly *[]string) Node {
	n := Node{Kind: InlineHTML, Start: in.Start, End: in.End, Text: in.Text}
	// A complete single <img ...> tag outside any source-only container is
	// recorded as a non-block image node: the projection and shell draw it
	// through the same inline image path as a Markdown image, with its exact
	// tag bytes as the source range. Empty-src, malformed and multi-line tags
	// are not parsed here and stay source as before.
	if len(*sourceOnly) == 0 && !strings.ContainsAny(in.Text, "\r\n") {
		if tag, ok := parseHTMLImageTag(in.Text); ok {
			return Node{
				Kind:   Image,
				Start:  in.Start,
				End:    in.End,
				Alt:    tag.alt,
				Dest:   tag.src,
				Title:  tag.title,
				Width:  tag.width,
				Height: tag.height,
				Align:  tag.align,
				Style:  tag.style,
			}
		}
	}
	if len(*sourceOnly) > 0 || isHTMLEmbedded(in.Text) {
		d.updateSourceOnly(in.Text, sourceOnly)
		return n
	}
	if isHTMLComment(in.Text) {
		n.Kind = HTMLComment
		n.Markers = []Range{{Start: in.Start, End: in.End}}
		return n
	}
	if !htmlTagStaysSource(in.Text) {
		n.Markers = []Range{{Start: in.Start, End: in.End}}
	}
	return n
}

// htmlBlock records a raw HTML block. K2b has no HTML renderer, so the block
// stays source. The one exception is a block that is nothing but a comment:
// that is metadata, not visible content, and its lines hide whole.
func (d *Doc) htmlBlock(p *parser.Document, i int, b *parser.Block) {
	first := d.LineOf(b.Start)
	last := d.LineOf(max(b.Start, b.End-1))
	text := p.Lines(i)
	if strings.HasPrefix(strings.TrimLeft(text, " \t"), "<!--") {
		start := d.blockCommentStart(first, b.Start)
		end := min(d.LineEnd(last)+1, len(d.src))
		d.nodes = append(d.nodes, Node{
			Kind:       HTMLComment,
			Block:      true,
			Start:      start,
			End:        end,
			Text:       text,
			Markers:    []Range{{Start: start, End: end}},
			Line:       first,
			BlockStart: b.Start,
			BlockEnd:   b.End,
		})
		return
	}
	// A single-line raw HTML block that is exactly one <img> tag is a block
	// image: the existing image path draws it, resolves its dest and reveals
	// the source on its line. Inline or mixed HTML images stay source.
	if first == last {
		lineEnd := d.LineTextEnd(first)
		start := max(b.Start, 0)
		if start < lineEnd && lineEnd <= len(d.src) {
			if tag, ok := parseHTMLImageTag(d.src[start:lineEnd]); ok {
				d.nodes = append(d.nodes, Node{
					Kind:       Image,
					Start:      start,
					End:        lineEnd,
					Alt:        tag.alt,
					Dest:       tag.src,
					Title:      tag.title,
					Width:      tag.width,
					Height:     tag.height,
					Align:      tag.align,
					Style:      tag.style,
					ImageBlock: true,
					Text:       text,
					Line:       first,
					BlockStart: b.Start,
					BlockEnd:   b.End,
				})
				return
			}
		}
	}
	d.nodes = append(d.nodes, Node{
		Kind:       HTMLBlock,
		Start:      b.Start,
		End:        b.End,
		Text:       text,
		Line:       first,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	})
}

// blockCommentStart is where a comment block's hide begins. It covers the
// line's indentation, but never a list item's bullet or a quote's prefix: those
// are constructs of their own and keep their marker or bar. When the parser
// starts the block after such a prefix, the block's own start is the first byte
// the comment owns.
func (d *Doc) blockCommentStart(line, blockStart int) int {
	start := d.LineStart(line)
	if blockStart <= start {
		return start
	}
	if _, ok := d.ItemAt(line); ok {
		return blockStart
	}
	if prefixes := quotePrefixes(d.src[start:d.LineEnd(line)]); len(prefixes) > 0 {
		return blockStart
	}
	return start
}

// isHTMLComment reports whether a raw inline's literal is a comment.
func isHTMLComment(text string) bool {
	return strings.HasPrefix(text, "<!--")
}

// htmlTagStaysSource reports whether an inline tag's source must stay visible.
// A comment is handled before this. A declaration, a processing instruction or
// a CDATA section has no tag name of its own; it stays source rather than
// being mistaken for formatting syntax.
func htmlTagStaysSource(tag string) bool {
	name, _, _, ok := htmlTagParts(tag)
	if !ok {
		return true
	}
	return htmlSourceTags[name]
}

// isHTMLEmbedded reports whether a tag opens or closes an element whose whole
// content must stay source.
func isHTMLEmbedded(tag string) bool {
	name, ok := htmlTagName(tag)
	return ok && htmlSourceTags[name]
}

// updateSourceOnly maintains the source-only element stack: an opening
// source-only element that has a closing tag pushes, and a closing tag of the
// element on top pops. A non-source tag inside the stack is left alone, so the
// stack stays matched to the source-only elements that opened it.
func (d *Doc) updateSourceOnly(tag string, stack *[]string) {
	name, closing, selfClosing, ok := htmlTagParts(tag)
	if !ok || !htmlSourceTags[name] {
		return
	}
	if closing {
		if n := len(*stack); n > 0 && (*stack)[n-1] == name {
			*stack = (*stack)[:n-1]
		}
		return
	}
	if selfClosing || htmlVoidTags[name] {
		return
	}
	*stack = append(*stack, name)
}

// htmlTagName reads the name of a raw open or close tag, lowercased.
func htmlTagName(tag string) (string, bool) {
	name, _, _, ok := htmlTagParts(tag)
	return name, ok
}

// htmlTagParts reads a raw tag's name, whether it closes and whether it closes
// itself. It reports false for a comment, declaration, processing instruction
// or CDATA section, which have no element name.
func htmlTagParts(tag string) (name string, closing, selfClosing, ok bool) {
	if len(tag) < 3 || tag[0] != '<' {
		return "", false, false, false
	}
	i := 1
	if tag[i] == '/' {
		closing = true
		i++
	}
	if i >= len(tag) || !isHTMLNameStart(tag[i]) {
		return "", false, false, false
	}
	j := i
	for j < len(tag) && isHTMLNameByte(tag[j]) {
		j++
	}
	selfClosing = strings.HasSuffix(strings.TrimSpace(tag), "/>")
	return strings.ToLower(tag[i:j]), closing, selfClosing, true
}

func isHTMLNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isHTMLNameByte(c byte) bool {
	return isHTMLNameStart(c) || c >= '0' && c <= '9' || c == '-' || c == ':'
}

// addScripts pairs inline <sup>/<sub> tags and <u>/<ins> underline tags in
// one block. A <sup>/<sub> pair whose content is simple plain text becomes a
// Script node over the whole span; a <u>/<ins> pair becomes an Underline node
// over its inner text. Both require no nested nodes, no markup characters and
// no line break. The tag nodes stay as they are, so reveal and copy keep their
// existing behavior; an unsupported pair simply falls back to hiding the tags
// and showing its text normally.
func (d *Doc) addScripts(first int) {
	if first >= len(d.nodes) {
		return
	}
	type openTag struct {
		name string
		node Node
	}
	var stack []openTag
	var extra []Node
	for idx := first; idx < len(d.nodes); idx++ {
		n := d.nodes[idx]
		if n.Kind != InlineHTML || len(n.Markers) == 0 {
			continue
		}
		name, closing, selfClosing, ok := htmlTagParts(n.Text)
		if !ok || selfClosing || (name != "sup" && name != "sub" && name != "u" && name != "ins") ||
			strings.ContainsAny(n.Text, "\r\n") {
			continue
		}
		if !closing {
			stack = append(stack, openTag{name: name, node: n})
			continue
		}
		if len(stack) == 0 || stack[len(stack)-1].name != name {
			continue
		}
		open := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		innerStart, innerEnd := open.node.End, n.Start
		if innerStart < 0 || innerEnd > len(d.src) || innerEnd <= innerStart {
			continue
		}
		inner := d.src[innerStart:innerEnd]
		if strings.TrimSpace(inner) == "" || strings.ContainsAny(inner, "<>\r\n") {
			continue
		}
		if d.nodeInside(first, innerStart, innerEnd) {
			continue
		}
		if name == "u" || name == "ins" {
			extra = append(extra, Node{
				Kind:       Underline,
				Start:      innerStart,
				End:        innerEnd,
				Text:       inner,
				Line:       open.node.Line,
				BlockStart: open.node.BlockStart,
				BlockEnd:   open.node.BlockEnd,
			})
			continue
		}
		extra = append(extra, Node{
			Kind:       Script,
			Start:      open.node.Start,
			End:        n.End,
			Text:       inner,
			Super:      name == "sup",
			Line:       open.node.Line,
			BlockStart: open.node.BlockStart,
			BlockEnd:   open.node.BlockEnd,
		})
	}
	if len(extra) == 0 {
		return
	}
	d.nodes = append(d.nodes, extra...)
	sort.SliceStable(d.nodes[first:], func(i, j int) bool {
		return d.nodes[first+i].Start < d.nodes[first+j].Start
	})
}

// nodeInside reports whether any node in the block lies entirely within
// start..end, which makes a <sup>/<sub> span too rich for a plain Script.
func (d *Doc) nodeInside(first, start, end int) bool {
	for _, n := range d.nodes[first:] {
		if n.Start >= start && n.End <= end && n.Start < n.End {
			return true
		}
	}
	return false
}

// htmlAnchorLink is one paired raw <a href="...">...</a> span. It is kept
// separately from Markdown Link nodes so export/projection consumers that
// iterate Nodes never see a synthetic link, while hover, click and F12
// navigation resolve it through LinkAt/LinkRangeAt.
type htmlAnchorLink struct {
	start, end           int
	innerStart, innerEnd int
	dest                 string
}

// collectHTMLAnchorLinks pairs hidden inline <a> tags within each Markdown
// block. Tags inside source-only elements (which have no Markers) and anchors
// without a non-empty href are ignored.
func (d *Doc) collectHTMLAnchorLinks() {
	type openAnchor struct {
		node Node
		dest string
	}
	stacks := make(map[[2]int][]openAnchor)
	for _, n := range d.nodes {
		if n.Kind != InlineHTML || len(n.Markers) == 0 {
			continue
		}
		name, closing, selfClosing, ok := htmlTagParts(n.Text)
		if !ok || name != "a" || selfClosing {
			continue
		}
		key := [2]int{n.BlockStart, n.BlockEnd}
		if !closing {
			href, has := htmlAttr(n.Text, "href")
			href = strings.TrimSpace(href)
			if !has || href == "" {
				// Keep the unlinked anchor on the stack so its closing tag
				// pairs here instead of turning an outer anchor into a link.
				href = ""
			}
			stacks[key] = append(stacks[key], openAnchor{node: n, dest: href})
			continue
		}
		st := stacks[key]
		if len(st) == 0 {
			continue
		}
		open := st[len(st)-1]
		stacks[key] = st[:len(st)-1]
		if open.dest == "" || open.node.End > n.Start {
			continue
		}
		d.htmlLinks = append(d.htmlLinks, htmlAnchorLink{
			start: open.node.Start, end: n.End,
			innerStart: open.node.End, innerEnd: n.Start,
			dest: open.dest,
		})
	}
}

// htmlAttr reads one attribute value from a raw open tag, decoding HTML
// character references in the value like the HTML parser does.
func htmlAttr(tag, want string) (string, bool) {
	if len(tag) < 3 || tag[0] != '<' || tag[1] == '/' || tag[1] == '!' || tag[1] == '?' {
		return "", false
	}
	i := 1
	for i < len(tag) && !isHTMLSpace(tag[i]) && tag[i] != '>' && tag[i] != '/' {
		i++
	}
	for i < len(tag) {
		for i < len(tag) && isHTMLSpace(tag[i]) {
			i++
		}
		if i >= len(tag) || tag[i] == '>' || tag[i] == '/' {
			break
		}
		start := i
		for i < len(tag) && !isHTMLSpace(tag[i]) && tag[i] != '=' && tag[i] != '>' && tag[i] != '/' {
			i++
		}
		name := strings.ToLower(tag[start:i])
		for i < len(tag) && isHTMLSpace(tag[i]) {
			i++
		}
		value := ""
		if i < len(tag) && tag[i] == '=' {
			i++
			for i < len(tag) && isHTMLSpace(tag[i]) {
				i++
			}
			if i < len(tag) {
				if tag[i] == '"' || tag[i] == 39 {
					quote := tag[i]
					i++
					vs := i
					for i < len(tag) && tag[i] != quote {
						i++
					}
					value = tag[vs:i]
					if i < len(tag) {
						i++
					}
				} else {
					vs := i
					for i < len(tag) && !isHTMLSpace(tag[i]) && tag[i] != '>' {
						i++
					}
					value = tag[vs:i]
				}
			}
		}
		if name == want {
			return stdhtml.UnescapeString(value), true
		}
	}
	return "", false
}
