package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// entities records the HTML character references in a decoded text inline.
// The parser has already decoded the text, but it reports one range for the
// whole run; the projection needs one range per reference to show the decoded
// character in place of its source spelling. The reference reader is the
// parser's own, so this package never grows a second entity table.
func (d *Doc) entities(in parser.Inline, b *parser.Block) {
	if in.Start < 0 || in.End > len(d.src) || in.Start >= in.End {
		return
	}
	raw := d.src[in.Start:in.End]
	if in.Text == raw {
		// The parser built this text from the raw bytes without decoding
		// anything, as it does for an autolink's label. Scanning it would
		// hide part of a URL the parser still uses as written, so there is
		// nothing here that the parser decoded.
		return
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] != '&' || d.escapedAt(in.Start+i) {
			continue
		}
		n, text := parser.Entity(raw[i:])
		if n <= 0 {
			continue
		}
		if raw[i:i+n] == text {
			i += n - 1
			continue
		}
		// A replacement is text on one line; a reference that decodes to a
		// line ending cannot be shown without inventing a source line, so
		// its spelling stays visible.
		if strings.ContainsAny(text, "\r\n") {
			i += n - 1
			continue
		}
		d.nodes = append(d.nodes, Node{
			Kind:       Entity,
			Start:      in.Start + i,
			End:        in.Start + i + n,
			Text:       text,
			Markers:    []Range{{Start: in.Start + i, End: in.Start + i + n}},
			Line:       d.LineOf(in.Start + i),
			BlockStart: b.Start,
			BlockEnd:   b.End,
		})
		i += n - 1
	}
}

// escapedAt reports whether the byte at off is escaped by an odd run of
// backslashes before it, as "\&amp;" is: the parser keeps that ampersand
// literal, so it is no entity the preview should replace.
func (d *Doc) escapedAt(off int) bool {
	n := 0
	for i := off - 1; i >= 0 && d.src[i] == '\\'; i-- {
		n++
	}
	return n%2 == 1
}
