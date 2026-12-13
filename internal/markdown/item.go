package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Item is a list item's line: its marker, how far it is indented, and where
// its content starts. It is what list continuation needs, and nothing more.
type Item struct {
	Line         int
	Start        int // the marker's first byte, "-" or "1"
	Indent       int // spaces before the marker
	ContentStart int // the first byte of the item's content, after the marker
	LineEnd      int // the line's newline, or the end of the source
	Marker       string
	Ordered      bool
	Number       int
	Delim        byte // '.' or ')' of an ordered marker
	Task         bool
	Empty        bool // nothing but spaces after the marker
}

// LineStart returns the byte offset of the line's first byte, indentation
// included.
func (it Item) LineStart() int { return it.Start - it.Indent }

// addItem records an item's line for ItemAt.
func (d *Doc) addItem(p *parser.Document, i int, b *parser.Block) {
	line := d.LineOf(b.Start)
	lineEnd := d.LineEnd(line)
	content := b.End
	for c := range p.Children(i) {
		if cb := p.Block(c); cb.Start > b.Start {
			content = cb.Start
		}
		break
	}
	if content <= b.Start || content > lineEnd {
		content = lineEnd
	}
	it := Item{
		Line:         line,
		Start:        b.Start,
		Indent:       b.Start - d.LineStart(line),
		ContentStart: content,
		LineEnd:      lineEnd,
		Marker:       d.src[b.Start:content],
		Ordered:      b.Ordered,
		Number:       b.Number,
		Task:         b.Task != parser.NoTask,
	}
	if b.Ordered {
		it.Delim = b.Marker
	}
	it.Empty = strings.TrimSpace(d.src[content:lineEnd]) == ""
	d.items = append(d.items, it)
}

// ItemAt returns the list item whose marker is on the line, or false for a
// line that is not an item's first line.
func (d *Doc) ItemAt(line int) (Item, bool) {
	for _, it := range d.items {
		if it.Line == line {
			return it, true
		}
	}
	return Item{}, false
}
