package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// htmlSourceTags are tags whose visible effect the preview cannot draw: an
// image, a line break, a control or embedded media. Hiding one of them would
// leave nothing where the source shows something, so both its opening and its
// closing tag stay source. Every other inline tag is syntax around text and
// hides while it is not being edited.
var htmlSourceTags = map[string]bool{
	"audio":    true,
	"br":       true,
	"canvas":   true,
	"embed":    true,
	"hr":       true,
	"iframe":   true,
	"img":      true,
	"input":    true,
	"object":   true,
	"script":   true,
	"source":   true,
	"style":    true,
	"svg":      true,
	"textarea": true,
	"title":    true,
	"track":    true,
	"video":    true,
	"wbr":      true,
}

// inlineHTML records one raw HTML inline. A comment is its own kind and always
// hides exactly its bytes; a tag hides whole unless it is one whose visible
// effect this editor cannot draw, in which case its source stays as written.
func (d *Doc) inlineHTML(in parser.Inline) Node {
	n := Node{Kind: InlineHTML, Start: in.Start, End: in.End, Text: in.Text}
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
		start := d.LineStart(first)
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

// isHTMLComment reports whether a raw inline's literal is a comment.
func isHTMLComment(text string) bool {
	return strings.HasPrefix(text, "<!--")
}

// htmlTagStaysSource reports whether an inline tag's source must stay visible.
// A comment is handled before this; a declaration or processing instruction
// has no visible content and hides like a formatting tag.
func htmlTagStaysSource(tag string) bool {
	name, ok := htmlTagName(tag)
	return ok && htmlSourceTags[name]
}

// htmlTagName reads the name of a raw opening or closing tag, lowercased. It
// reports false for a comment, a declaration or a processing instruction,
// which have no tag name of their own.
func htmlTagName(tag string) (string, bool) {
	if len(tag) < 3 || tag[0] != '<' {
		return "", false
	}
	i := 1
	if tag[i] == '/' {
		i++
	}
	if i >= len(tag) || !isHTMLNameStart(tag[i]) {
		return "", false
	}
	j := i
	for j < len(tag) && isHTMLNameByte(tag[j]) {
		j++
	}
	return strings.ToLower(tag[i:j]), true
}

func isHTMLNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isHTMLNameByte(c byte) bool {
	return isHTMLNameStart(c) || c >= '0' && c <= '9' || c == '-' || c == ':'
}
