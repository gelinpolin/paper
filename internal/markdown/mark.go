package markdown

// MarkRanges returns the text spans wrapped in paired inline <mark> tags,
// between the opening and closing tags. Tags stay hidden by the inline HTML
// projection as before; the shell paints these spans' background. A <mark>
// inside a source-only element, an unclosed tag or a self-closing one adds no
// range, and nested <mark> pairs are paired as a stack.
func (d *Doc) MarkRanges() []Range {
	var stack []int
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
			stack = append(stack, n.End)
			continue
		}
		if len(stack) == 0 {
			continue
		}
		start := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if n.Start > start {
			out = append(out, Range{Start: start, End: n.Start})
		}
	}
	return out
}
