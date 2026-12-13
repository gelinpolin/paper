package markdown

// definitions records the link reference definitions. The parser consumes them
// into its reference table and emits no block, so they would otherwise show as
// source text; here each line becomes a node the projection hides.
func (d *Doc) definitions() {
	if len(d.blocks) == 0 && len(d.lines) == 0 {
		return
	}
	fence := byte(0)
	for line := 0; line < len(d.lines); line++ {
		start, end := d.LineStart(line), d.LineTextEnd(line)
		text := d.src[start:end]
		if f := fenceMarker(text); f != 0 {
			if fence == 0 {
				fence = f
			} else if f == fence {
				fence = 0
			}
			continue
		}
		// A definition inside a quote starts after its ">" prefixes. The
		// parser consumes it into its reference table and emits no leaf
		// block for the line, so the prefixes are what keeps it from
		// looking like a definition in the first place.
		content := start
		if prefixes := quotePrefixes(text); len(prefixes) > 0 {
			content = start + prefixes[len(prefixes)-1].End
		}
		if fence != 0 || d.covered(content) || !looksDefined(d.src[content:end]) {
			continue
		}
		blockEnd := d.LineEnd(line)
		if blockEnd < len(d.src) && d.src[blockEnd] == '\n' {
			blockEnd++
		}
		d.nodes = append(d.nodes, Node{
			Kind:       Definition,
			Start:      start,
			End:        end,
			Markers:    []Range{{Start: start, End: blockEnd}},
			Line:       line,
			BlockStart: start,
			BlockEnd:   blockEnd,
		})
	}
}

// covered reports whether a leaf block of the parse holds the byte offset.
func (d *Doc) covered(off int) bool {
	for _, b := range d.blocks {
		if off >= b.Start && off < b.End {
			return true
		}
	}
	return false
}

// fenceMarker returns the byte of a fenced code block's opening or closing
// line, or 0 when the line is not a fence.
func fenceMarker(line string) byte {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 4 {
		i++
	}
	if i > 3 || i+3 > len(line) {
		return 0
	}
	c := line[i]
	if c != '`' && c != '~' {
		return 0
	}
	for j := i; j < len(line) && line[j] == c; j++ {
		if j-i >= 2 {
			return c
		}
	}
	return 0
}

// looksDefined reports whether a line is a link reference definition:
// up to three spaces, a bracketed label, a colon, and a destination.
func looksDefined(line string) bool {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 4 {
		i++
	}
	if i > 3 || i >= len(line) || line[i] != '[' {
		return false
	}
	j := i + 1
	for j < len(line) && line[j] != ']' {
		j++
	}
	if j >= len(line) || j == i+1 || j+1 >= len(line) || line[j+1] != ':' {
		return false
	}
	k := j + 2
	for k < len(line) && line[k] == ' ' {
		k++
	}
	return k < len(line)
}
