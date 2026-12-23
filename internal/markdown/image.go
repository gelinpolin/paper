package markdown

import "github.com/egoist/mygo/ui/markdown/parser"

// image records an image inline: its exact source range, the alt text its
// description holds, its destination and its title. An image alone in its
// paragraph becomes a block (blockImage); any other image is an inline image
// the projection and shell draw as a measured inline object.
func (d *Doc) image(in parser.Inline, ins []parser.Inline, k, end int) Node {
	return Node{
		Kind:  Image,
		Start: in.Start,
		End:   in.End,
		Alt:   altText(ins, k+1, end),
		Dest:  in.Dest,
		Title: in.Title,
	}
}

// altText is the rendered text of an image's description: the text of its
// inlines, delimiters dropped, with a line break read as a space.
func altText(ins []parser.Inline, from, end int) string {
	if from >= end {
		return ""
	}
	var b []byte
	for k := from; k < end && k < len(ins); k++ {
		in := ins[k]
		switch in.Kind {
		case parser.Text, parser.Code, parser.HTML:
			b = append(b, in.Text...)
		case parser.SoftBreak, parser.LineBreak:
			b = append(b, ' ')
		}
	}
	return string(b)
}

// blockImage marks the image of a paragraph whose only content it is, after
// the paragraph's inlines are recorded. A caret on that line reveals the
// source exactly as written; everywhere else it is drawn as a picture.
//
// The candidate must be a one-line paragraph with nothing but container
// prefixes/indentation before its content: an image beside text, on a line of
// its own inside a multi-line paragraph, in a heading or in a table cell stays
// source, while a quote or list item holding only the picture is a block.
func (d *Doc) blockImage(p *parser.Document, i int, b *parser.Block) {
	first, last := d.LineOf(b.Start), d.LineOf(max(b.Start, b.End-1))
	if first != last {
		return
	}
	lineStart := d.LineStart(first)
	lineTextEnd := d.LineTextEnd(first)
	prefixEnd := lineStart
	if prefixes := quotePrefixes(d.src[lineStart:lineTextEnd]); len(prefixes) > 0 {
		prefixEnd = lineStart + prefixes[len(prefixes)-1].End
	}
	if it, ok := d.ItemAt(first); ok && it.ContentStart > prefixEnd {
		prefixEnd = it.ContentStart
	}
	if b.Start < prefixEnd || b.Start > lineTextEnd {
		return
	}
	if !onlySpace(d.src[prefixEnd:b.Start]) {
		return
	}
	ins := p.Inlines(i)
	if len(ins) == 0 || ins[0].Next != len(ins) {
		return
	}
	var img parser.Inline
	var link *parser.Inline
	switch top := ins[0]; top.Kind {
	case parser.Image:
		img = top
	case parser.Link:
		// The link's only content is the image: [![alt](src)](url).
		if len(ins) < 2 || ins[1].Kind != parser.Image || ins[1].Next != len(ins) {
			return
		}
		img, link = ins[1], &top
	default:
		return
	}
	if d.LineOf(img.Start) != d.LineOf(max(img.Start, img.End-1)) {
		return
	}
	k := d.imageNodeIndex(img)
	if k < 0 {
		return
	}
	n := &d.nodes[k]
	n.ImageBlock = true
	if link != nil {
		n.LinkStart, n.LinkEnd, n.LinkDest = link.Start, link.End, link.Dest
	}
}

// imageNodeIndex finds the node recorded for an image inline. Nodes are
// appended in document order, so the last match is the one this parse just
// made.
func (d *Doc) imageNodeIndex(in parser.Inline) int {
	for k := len(d.nodes) - 1; k >= 0; k-- {
		n := &d.nodes[k]
		if n.Kind == Image && n.Start == in.Start && n.End == in.End {
			return k
		}
	}
	return -1
}

// onlySpace reports whether s holds spaces or tabs alone, the indentation a
// block image may hide before its marker.
func onlySpace(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return true
}
