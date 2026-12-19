package markdown

import "strings"

// definitions records the link reference definitions. The parser consumes them
// into its reference table and emits no block, so they would otherwise show as
// source text; here each complete definition becomes one node whose markers
// hide every line it occupies, title continuation lines included.
func (d *Doc) definitions() {
	if len(d.blocks) == 0 && len(d.lines) == 0 {
		return
	}
	// One pass over the leaf blocks marks every line they hold. Asking each
	// block about each definition-looking line instead is quadratic: a 1 MB
	// document with a reference per section spent 93% of its parse time here.
	covered := d.coveredLines()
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
		if fence != 0 {
			continue
		}
		contentStart := start
		if prefixes := quotePrefixes(text); len(prefixes) > 0 {
			contentStart = start + prefixes[len(prefixes)-1].End
		}
		itemLine := false
		if it, ok := d.ItemAt(line); ok {
			cs := listItemContentStart(d, it, end)
			if cs >= contentStart && cs <= end {
				contentStart = cs
				itemLine = true
			}
		}
		// A list item's first content line can still be a definition even
		// though the parser gave the item a covering block; other covered
		// lines are content.
		if covered[line] && !itemLine {
			continue
		}
		if contentStart >= end || d.src[contentStart] != '[' {
			continue
		}
		consumed := d.definitionLines(line, covered)
		if consumed == 0 {
			continue
		}
		last := min(line+consumed-1, len(d.lines)-1)
		defEnd := d.LineTextEnd(last)
		blockEnd := d.LineEnd(last)
		if blockEnd < len(d.src) && (d.src[blockEnd] == '\n' || d.src[blockEnd] == '\r') {
			blockEnd++
		}
		d.nodes = append(d.nodes, Node{
			Kind:       Definition,
			Start:      start,
			End:        defEnd,
			Markers:    []Range{{Start: start, End: blockEnd}},
			Line:       line,
			BlockStart: start,
			BlockEnd:   blockEnd,
		})
		line = last
	}
}

// definitionLines parses a reference definition starting at line, whose
// continuation lines are the following uncovered, non-blank lines with quote
// prefixes stripped. It returns how many source lines the definition consumes,
// or 0 when the lines are not a definition.
func (d *Doc) definitionLines(line int, covered []bool) int {
	var parts []string
	const maxDefinitionLines = 32
	fallback := 0
	for l := line; l < len(d.lines) && l-line < maxDefinitionLines; l++ {
		if l > line && (covered[l] || fenceMarker(d.src[d.LineStart(l):d.LineTextEnd(l)]) != 0) {
			break
		}
		textStart, textEnd := d.LineStart(l), d.LineTextEnd(l)
		text := d.src[textStart:textEnd]
		if prefixes := quotePrefixes(text); len(prefixes) > 0 {
			textStart += prefixes[len(prefixes)-1].End
		}
		if l == line {
			if it, ok := d.ItemAt(l); ok {
				cs := listItemContentStart(d, it, textEnd)
				if cs >= textStart && cs <= textEnd {
					textStart = cs
				}
			}
		}
		part := d.src[textStart:textEnd]
		if l > line && strings.TrimSpace(part) == "" {
			break
		}
		parts = append(parts, part)
		combined := strings.Join(parts, "\n") + "\n"
		if n, ok := parseDefinition(combined); ok && n > 0 {
			used := strings.Count(combined[:min(n, len(combined))], "\n")
			if used < 1 {
				used = 1
			}
			if used > len(parts) {
				used = len(parts)
			}
			if used < len(parts) {
				// The parser stopped before the last line added as a
				// lookahead; the definition is complete.
				return used
			}
			fallback = used
			// used == len(parts): a title may still sit on the next line,
			// so keep one line of lookahead until lines run out.
			continue
		}
		if fallback > 0 {
			return fallback
		}
	}
	return fallback
}

// parseDefinition parses one link reference definition at the start of s and
// returns the bytes it consumes (its final line's newline included when
// present), following CommonMark's label, destination, optional title and
// spnl rules closely enough to match MyGo's parser for source hiding.
func parseDefinition(s string) (int, bool) {
	i := 0
	for i < len(s) && i < 3 && s[i] == ' ' {
		i++
	}
	if i >= len(s) || s[i] != '[' {
		return 0, false
	}
	j := i + 1
	for j < len(s) {
		c := s[j]
		if c == '\\' && j+1 < len(s) {
			j += 2
			continue
		}
		if c == '[' || c == '\n' || c == ']' {
			break
		}
		j++
	}
	if j >= len(s) || s[j] != ']' || j == i+1 || j+1 >= len(s) || s[j+1] != ':' {
		return 0, false
	}
	j += 2
	j = skipSpnl(s, j)
	destStart := j
	if j >= len(s) || s[j] == '\n' {
		return 0, false
	}
	if s[j] == '<' {
		j++
		for j < len(s) && s[j] != '>' {
			if s[j] == '\n' || s[j] == '<' {
				return 0, false
			}
			if s[j] == '\\' && j+1 < len(s) {
				j += 2
				continue
			}
			j++
		}
		if j >= len(s) || s[j] != '>' {
			return 0, false
		}
		j++
	} else {
		depth := 0
		for j < len(s) {
			c := s[j]
			if c == '\\' && j+1 < len(s) {
				j += 2
				continue
			}
			if c == ' ' || c == '\t' || c == '\n' {
				break
			}
			if c == '(' {
				depth++
				if depth > 32 {
					return 0, false
				}
			} else if c == ')' {
				if depth == 0 {
					return 0, false
				}
				depth--
			}
			j++
		}
		if depth != 0 || j == destStart {
			return 0, false
		}
	}
	afterDest := j
	if titlePos, moved := skipSpnlMoved(s, afterDest); moved {
		if titleEnd, ok := parseLinkTitle(s, titlePos); ok {
			k := titleEnd
			for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
				k++
			}
			if k >= len(s) {
				return k, true
			}
			if s[k] == '\n' {
				return k + 1, true
			}
		}
	}
	k := afterDest
	for k < len(s) && (s[k] == ' ' || s[k] == '\t') {
		k++
	}
	if k >= len(s) {
		return k, true
	}
	if s[k] == '\n' {
		return k + 1, true
	}
	return 0, false
}

func skipSpnl(s string, i int) int {
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
	}
	if i < len(s) && s[i] == '\n' {
		i++
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
	}
	return i
}

func skipSpnlMoved(s string, i int) (int, bool) {
	j := skipSpnl(s, i)
	return j, j != i
}

func parseLinkTitle(s string, i int) (int, bool) {
	if i >= len(s) {
		return 0, false
	}
	open := s[i]
	var close byte
	switch open {
	case '"', '\'':
		close = open
	case '(':
		close = ')'
	default:
		return 0, false
	}
	j := i + 1
	for j < len(s) {
		c := s[j]
		if c == '\\' && j+1 < len(s) {
			j += 2
			continue
		}
		if open == '(' && c == '(' {
			return 0, false
		}
		if c == close {
			return j + 1, true
		}
		j++
	}
	return 0, false
}

// coveredLines marks the lines a leaf block of the parse holds. A reference
// definition line is consumed by the parser and has no block of its own, so a
// line a block already covers is content, not a definition. Marking whole
// lines is conservative: a list item's leaf block starts after its marker,
// but definition detection rejects a marker, and a definition cannot share a
// line with other content.
func (d *Doc) coveredLines() []bool {
	covered := make([]bool, len(d.lines))
	for _, b := range d.blocks {
		if b.End <= b.Start {
			continue
		}
		first := d.LineOf(b.Start)
		last := d.LineOf(max(b.Start, b.End-1))
		for line := first; line <= last && line < len(covered); line++ {
			covered[line] = true
		}
	}
	return covered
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

// listItemContentStart returns the byte after the list item's marker on its
// first line. The parser only reports ContentStart from a child block, so an
// item holding only a reference definition has no child and its marker must
// be scanned from the source to find where the definition starts.
func listItemContentStart(d *Doc, it Item, lineEnd int) int {
	if it.ContentStart > it.Start && it.ContentStart < lineEnd {
		return it.ContentStart
	}
	if it.Start < 0 || it.Start >= lineEnd || lineEnd > len(d.src) {
		return it.ContentStart
	}
	s := d.src[it.Start:lineEnd]
	i := 0
	if i >= len(s) {
		return it.ContentStart
	}
	if s[i] == '-' || s[i] == '*' || s[i] == '+' {
		i++
	} else {
		j := i
		for j < len(s) && s[j] >= '0' && s[j] <= '9' {
			j++
		}
		if j == i || j >= len(s) || (s[j] != '.' && s[j] != ')') {
			return it.ContentStart
		}
		i = j + 1
	}
	ws := 0
	for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
		i++
		ws++
	}
	if ws == 0 {
		return it.ContentStart
	}
	if i+3 < len(s) && s[i] == '[' && (s[i+1] == ' ' || s[i+1] == 'x' || s[i+1] == 'X') &&
		s[i+2] == ']' && (s[i+3] == ' ' || s[i+3] == '\t') {
		i += 3
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
	}
	return it.Start + i
}
