package markdown

// MarkRanges returns the text spans wrapped in paired inline <mark> tags,
// between the opening and closing tags. Tags stay hidden by the inline HTML
// projection as before; the shell paints these spans' background. A <mark>
// inside a source-only element, an unclosed tag or a self-closing one adds no
// range, and nested <mark> pairs are paired as a stack.
func (d *Doc) MarkRanges() []Range {
	type openMark struct {
		end                  int
		blockStart, blockEnd int
	}
	var stack []openMark
	var out []Range
	for _, n := range d.nodes {
		if n.Kind != InlineHTML || len(n.Markers) == 0 {
			continue
		}
		name, closing, selfClosing, ok := htmlTagParts(n.Text)
		if !ok || name != "mark" || selfClosing {
			continue
		}
		if !closing {
			stack = append(stack, openMark{n.End, n.BlockStart, n.BlockEnd})
			continue
		}
		if len(stack) == 0 {
			continue
		}
		top := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if top.blockStart != n.BlockStart || top.blockEnd != n.BlockEnd {
			// An open <mark> in another block cannot pair across a block
			// boundary; drop the stale entry.
			stack = stack[:0]
			continue
		}
		if n.Start > top.end {
			out = append(out, Range{Start: top.end, End: n.Start})
		}
	}
	return out
}
