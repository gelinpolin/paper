package markdown

import (
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// IndentedCodeRanges returns the source ranges of indented code blocks,
// which stay source and have no CodeBlock node.
func (d *Doc) IndentedCodeRanges() []Range { return d.indented }

// IsMermaidLanguage reports whether a fenced code block's info string names
// Mermaid: the first word, trimmed and matched without case. It is the only
// Mermaid semantics this package adds; the diagram source is never parsed
// here, and the projection only hides or reveals the block as a whole.
func IsMermaidLanguage(lang string) bool {
	return strings.EqualFold(strings.TrimSpace(lang), "mermaid")
}

// IsMermaid reports whether the node is a fenced code block whose language is
// Mermaid.
func (n Node) IsMermaid() bool {
	return n.Kind == CodeBlock && IsMermaidLanguage(n.Lang)
}

// codeBlock records a fenced code block: the fence lines are what the preview
// hides, and the bytes between them are the code.
func (d *Doc) codeBlock(p *parser.Document, i int, b *parser.Block) {
	if !b.Fenced {
		first := d.LineOf(b.Start)
		last := d.LineOf(max(b.Start, b.End-1))
		d.indented = append(d.indented, Range{
			Start: d.LineStart(first),
			End:   min(d.LineEnd(last)+1, len(d.src)),
		})
		return
	}
	first := d.LineOf(b.Start)
	openEnd := min(d.LineEnd(first)+1, len(d.src))
	markers := []Range{{Start: d.LineStart(first), End: openEnd}}
	innerStart, innerEnd := openEnd, b.End
	if b.Open {
		// An open fence has no closing line yet, so every line after the
		// opening fence is code, the last one included: the parser's End stops
		// at the last line's text, not at a fence.
		innerEnd = len(d.src)
	} else if last := d.LineOf(max(b.Start, b.End-1)); last > first {
		closeStart := d.LineStart(last)
		closeEnd := min(d.LineEnd(last)+1, len(d.src))
		markers = append(markers, Range{Start: closeStart, End: closeEnd})
		innerEnd = closeStart
	}
	if innerEnd < innerStart {
		innerEnd = innerStart
	}
	// A Mermaid block's code is kept with its containers' prefixes stripped,
	// which is what the renderer takes. Other languages are not copied: the
	// inner range is enough for their projection, and a large code block must
	// not be duplicated on every parse.
	code := ""
	if IsMermaidLanguage(b.Language()) {
		code = p.Lines(i)
	}
	// Record where each content line's code starts in the source, so the
	// shell can tokenize the source slice without copying code bytes into
	// the node. Lines the parser padded or otherwise cannot map exactly to
	// the source leave the whole block unhighlighted rather than misaligned.
	var codeLines []int
	if n := p.LineCount(i); n > 0 {
		starts := make([]int, 0, n)
		for k := 0; k < n; k++ {
			line, off := p.Line(i, k)
			end := off + len(line)
			if off < 0 || end > len(d.src) || d.src[off:end] != line {
				starts = nil
				break
			}
			starts = append(starts, off)
		}
		codeLines = starts
	}
	d.nodes = append(d.nodes, Node{
		Kind:       CodeBlock,
		Start:      b.Start,
		End:        b.End,
		InnerStart: innerStart,
		InnerEnd:   innerEnd,
		Lang:       b.Language(),
		Code:       code,
		CodeLines:  codeLines,
		Open:       b.Open,
		Markers:    markers,
		Line:       first,
		BlockStart: b.Start,
		BlockEnd:   b.End,
	})
}
