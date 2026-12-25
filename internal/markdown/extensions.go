package markdown

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// NormalizeLabel normalizes a footnote or link label as the parser matches
// them: whitespace collapsed and case folded.
func NormalizeLabel(s string) string { return parser.NormalizeLabel(s) }

// FrontMatter is a document-leading YAML or TOML metadata block. Its source
// stays authoritative: Lines are the raw lines between the fences, never
// normalized or rewritten, and Title is only a minimal convenience read for
// export document titles.
type FrontMatter struct {
	Format string   // "yaml" or "toml"
	Start  int      // the opening fence's first byte
	End    int      // the closing fence's last byte (exclusive), without its line ending
	First  int      // opening fence line, from 0
	Last   int      // closing fence line, from 0
	Lines  []string // metadata lines between the fences, as written
	Title  string   // a top-level title value when one is parsed, else empty
}

// FrontMatter returns the document-leading front matter block, if the parse
// found one (ExtFrontmatter requires a closing fence at the document start).
func (d *Doc) FrontMatter() (FrontMatter, bool) {
	if d.frontmatter == nil {
		return FrontMatter{}, false
	}
	return *d.frontmatter, true
}

// frontmatterBlock records a parser Frontmatter block as a Node and its
// document metadata. Its block range runs from the opening fence to the end of
// the closing fence's text; lines between them are read as written.
func (d *Doc) frontmatterBlock(p *parser.Document, i int, b *parser.Block) {
	first := d.LineOf(b.Start)
	last := d.LineOf(max(b.Start, b.End-1))
	fm := &FrontMatter{
		Format: b.Info(), Start: b.Start, End: b.End, First: first, Last: last,
	}
	for line := first + 1; line < last && line < len(d.lines); line++ {
		start, end := d.LineStart(line), d.LineTextEnd(line)
		if start >= 0 && end <= len(d.src) && start <= end {
			fm.Lines = append(fm.Lines, d.src[start:end])
		}
	}
	fm.Title = frontMatterTitle(fm.Format, fm.Lines)
	d.frontmatter = fm
	d.nodes = append(d.nodes, Node{
		Kind: Frontmatter, Start: b.Start, End: b.End, Format: fm.Format,
		Line: first, BlockStart: b.Start, BlockEnd: b.End,
	})
}

// frontMatterTitle reads a top-level title key from front matter with a
// deliberately small line parser: YAML "title: value" or TOML "title = value",
// with matching single or double quotes removed from the value and a trailing
// comment ignored. Block scalars, flow collections, triple-quoted strings,
// unterminated quotes, nested mappings and multiline values yield no Title;
// export then falls back to the first heading. Escapes beyond a
// backslash-escaped quote or backslash in a double-quoted string stay literal.
func frontMatterTitle(format string, lines []string) string {
	for _, raw := range lines {
		raw = strings.TrimSuffix(raw, "\r")
		if raw == "" || raw[0] == ' ' || raw[0] == '\t' {
			continue // blank or nested value, not a top-level key
		}
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		var key, value string
		if format == "toml" {
			eq := strings.IndexByte(line, '=')
			if eq <= 0 {
				continue
			}
			key, value = strings.TrimSpace(line[:eq]), strings.TrimSpace(line[eq+1:])
		} else {
			colon := strings.IndexByte(line, ':')
			if colon <= 0 {
				continue
			}
			key, value = strings.TrimSpace(line[:colon]), strings.TrimSpace(line[colon+1:])
		}
		if !strings.EqualFold(key, "title") {
			continue
		}
		title, ok := parseFrontMatterScalar(format, value)
		if !ok {
			return ""
		}
		return title
	}
	return ""
}

// parseFrontMatterScalar reads one single-line scalar value. Block scalars,
// flow collections, triple-quoted strings and unterminated quotes yield no
// title; a trailing comment after a quoted or unquoted value is ignored.
func parseFrontMatterScalar(format, value string) (string, bool) {
	if value == "" {
		return "", false
	}
	if strings.HasPrefix(value, ">") || strings.HasPrefix(value, "|") ||
		strings.HasPrefix(value, "[") || strings.HasPrefix(value, "{") ||
		strings.HasPrefix(value, "\"\"\"") || strings.HasPrefix(value, "'''") {
		return "", false
	}
	switch value[0] {
	case '"':
		var b strings.Builder
		for i := 1; i < len(value); {
			c := value[i]
			if c == '\\' && i+1 < len(value) {
				next := value[i+1]
				if next == '"' || next == '\\' {
					b.WriteByte(next)
					i += 2
					continue
				}
			}
			if c == '"' {
				if !trailingCommentOnly(format, value[i+1:]) {
					return "", false
				}
				return b.String(), true
			}
			b.WriteByte(c)
			i++
		}
		return "", false
	case '\'':
		var b strings.Builder
		for i := 1; i < len(value); {
			c := value[i]
			if c == '\'' {
				if i+1 < len(value) && value[i+1] == '\'' {
					b.WriteByte('\'')
					i += 2
					continue
				}
				if !trailingCommentOnly(format, value[i+1:]) {
					return "", false
				}
				return b.String(), true
			}
			b.WriteByte(c)
			i++
		}
		return "", false
	}
	if i := commentStart(format, value); i >= 0 {
		value = strings.TrimSpace(value[:i])
	}
	if value == "" {
		return "", false
	}
	return value, true
}

// trailingCommentOnly reports whether the bytes after a closing quote are
// empty or only whitespace and a comment. YAML needs whitespace before '#';
// TOML allows the comment directly after the value.
func trailingCommentOnly(format, rest string) bool {
	trimmed := strings.TrimLeft(rest, " \t")
	if trimmed == "" {
		return true
	}
	if trimmed[0] != '#' {
		return false
	}
	if format != "toml" && len(trimmed) == len(rest) {
		return false
	}
	return true
}

// commentStart returns the index of a trailing comment marker in an unquoted
// scalar, or -1. YAML needs whitespace before '#'; TOML starts at '#'.
func commentStart(format, value string) int {
	for i := 0; i < len(value); i++ {
		if value[i] != '#' {
			continue
		}
		if format == "toml" || i == 0 || value[i-1] == ' ' || value[i-1] == '\t' {
			return i
		}
	}
	return -1
}

// footnoteDef records a footnote definition block. Its "[^label]: " prefix is
// the marker hidden in preview and replaced when copied as rendered text.
func (d *Doc) footnoteDef(p *parser.Document, i int, b *parser.Block) {
	line := d.LineOf(b.Start)
	lineEnd := d.LineTextEnd(line)
	markerEnd := scanFootnoteMarker(d.src, b.Start, lineEnd)
	if markerEnd <= b.Start {
		markerEnd = min(max(b.Start, lineEnd), len(d.src))
	}
	// An empty definition ("[^a]:" with nothing after it) can report a parser
	// End before the marker's trailing spaces; keep the node covering its
	// marker so marker ranges stay inside the node.
	end := max(b.End, markerEnd)
	if end < b.Start {
		end = b.Start
	}
	blockEnd := max(b.End, end)
	d.nodes = append(d.nodes, Node{
		Kind: FootnoteDefinition, Start: b.Start, End: end,
		Label: b.Label(), Line: line,
		MarkerStart: b.Start, MarkerEnd: markerEnd,
		Markers:    []Range{{Start: b.Start, End: markerEnd}},
		BlockStart: b.Start, BlockEnd: blockEnd, Open: b.Open,
	})
}

// scanFootnoteMarker returns the byte after a "[^label]:" prefix and the
// spaces or tabs following its colon at offset start of line, or start when
// the bytes are not one.
func scanFootnoteMarker(src string, start, lineEnd int) int {
	if start < 0 || start >= lineEnd || lineEnd > len(src) || start+2 > lineEnd {
		return start
	}
	if src[start] != '[' || src[start+1] != '^' {
		return start
	}
	j := start + 2
	for j < lineEnd && src[j] != ']' {
		if src[j] == ' ' || src[j] == '\t' {
			return start
		}
		j++
	}
	if j == start+2 || j+1 >= lineEnd || src[j] != ']' || src[j+1] != ':' {
		return start
	}
	j += 2
	for j < lineEnd && (src[j] == ' ' || src[j] == '\t') {
		j++
	}
	return j
}

// numberFootnotes assigns 1-based numbers in the same order export renders
// footnotes: first every reference in the document body (outside footnote
// definitions) in source order, then the first definition of each numbered
// label in that order, dynamically numbering references inside its content
// and appending newly seen labels. Cycles reuse the existing number and
// terminate. Only the first definition of a label is active; duplicate
// definitions, unreferenced definitions and references inside them keep
// Index 0 (the editor shows them unnumbered and export omits them).
//
// It also remembers the first definition and first reference line of each
// label for navigation; those keep their source-order semantics independent
// of numbering.
func (d *Doc) numberFootnotes() {
	type defRange struct {
		start, end, node int
	}
	var defs []defRange
	var refs []int
	for i, n := range d.nodes {
		switch n.Kind {
		case FootnoteRef:
			refs = append(refs, i)
		case FootnoteDefinition:
			defs = append(defs, defRange{start: n.Start, end: n.End, node: i})
		}
	}
	sort.SliceStable(refs, func(a, b int) bool {
		return d.nodes[refs[a]].Start < d.nodes[refs[b]].Start
	})
	sort.SliceStable(defs, func(i, j int) bool {
		if defs[i].start != defs[j].start {
			return defs[i].start < defs[j].start
		}
		return defs[i].end > defs[j].end
	})
	d.footnoteDefLines = make(map[string]int, len(defs))
	d.footnoteRefLines = make(map[string]int, len(refs))
	firstDef := make(map[string]int, len(defs))
	for _, dr := range defs {
		n := d.nodes[dr.node]
		key := parser.NormalizeLabel(n.Label)
		if _, seen := d.footnoteDefLines[key]; !seen {
			d.footnoteDefLines[key] = n.Line
			firstDef[key] = dr.node
		}
	}
	for _, idx := range refs {
		n := d.nodes[idx]
		key := parser.NormalizeLabel(n.Label)
		if _, seen := d.footnoteRefLines[key]; !seen {
			d.footnoteRefLines[key] = n.Line
		}
	}

	// Assign each reference to its innermost enclosing footnote definition
	// (or -1 for the document body). Definitions are sorted by start and
	// references by start, so a stack sweep is linear after sorting.
	byOwner := make(map[int][]int)
	var stack []defRange
	di := 0
	for _, idx := range refs {
		pos := d.nodes[idx].Start
		for len(stack) > 0 && stack[len(stack)-1].end <= pos {
			stack = stack[:len(stack)-1]
		}
		for di < len(defs) && defs[di].start <= pos {
			dr := defs[di]
			di++
			if dr.end <= pos {
				continue
			}
			stack = append(stack, dr)
		}
		owner := -1
		if len(stack) > 0 {
			owner = stack[len(stack)-1].node
		}
		byOwner[owner] = append(byOwner[owner], idx)
	}

	numbers := make(map[string]int, len(refs))
	var order []string
	assign := func(refIdx int) {
		n := &d.nodes[refIdx]
		key := parser.NormalizeLabel(n.Label)
		num, ok := numbers[key]
		if !ok {
			num = len(order) + 1
			numbers[key] = num
			order = append(order, key)
		}
		n.Index = num
	}
	for _, idx := range byOwner[-1] {
		assign(idx)
	}
	for i := 0; i < len(order); i++ {
		defIdx, ok := firstDef[order[i]]
		if !ok {
			continue
		}
		for _, idx := range byOwner[defIdx] {
			assign(idx)
		}
	}
	for i := range d.nodes {
		n := &d.nodes[i]
		if n.Kind != FootnoteDefinition {
			continue
		}
		key := parser.NormalizeLabel(n.Label)
		if firstDef[key] == i {
			n.Index = numbers[key]
		} else {
			n.Index = 0
		}
	}
	d.footnoteNumbers = numbers
}

// FootnoteNumber returns the document-wide 1-based number of label, or 0
// when the label is not referenced from the body or a referenced definition.
func (d *Doc) FootnoteNumber(label string) int {
	return d.footnoteNumbers[parser.NormalizeLabel(label)]
}

// ApplyFootnoteNumbersFrom replaces this fragment document's footnote indices
// and numbering map with src's document-wide numbering by label, keeping 0
// for labels src did not number. Export uses it for child fragments (quotes,
// lists, alert bodies and footnote content) so their outline labels, heading
// slugs and nested child fragments agree with the whole document's visible
// superscript numbers. The source map is copied, never shared mutably.
func (d *Doc) ApplyFootnoteNumbersFrom(src *Doc) {
	if src == nil {
		return
	}
	nums := make(map[string]int, len(src.footnoteNumbers))
	for key, num := range src.footnoteNumbers {
		nums[key] = num
	}
	d.footnoteNumbers = nums
	for i := range d.nodes {
		n := &d.nodes[i]
		switch n.Kind {
		case FootnoteRef, FootnoteDefinition:
			n.Index = nums[parser.NormalizeLabel(n.Label)]
		}
	}
}

// FootnoteLine returns the line of the first definition of label.
func (d *Doc) FootnoteLine(label string) (int, bool) {
	line, ok := d.footnoteDefLines[parser.NormalizeLabel(label)]
	return line, ok
}

// FootnoteRefLine returns the line of the first reference to label in source
// order (including references inside definitions), independent of numbering.
func (d *Doc) FootnoteRefLine(label string) (int, bool) {
	line, ok := d.footnoteRefLines[parser.NormalizeLabel(label)]
	return line, ok
}

// FootnoteRefRange returns the source range of the first reference to label.
func (d *Doc) FootnoteRefRange(label string) (Range, bool) {
	key := parser.NormalizeLabel(label)
	best := -1
	for i, n := range d.nodes {
		if n.Kind != FootnoteRef || parser.NormalizeLabel(n.Label) != key {
			continue
		}
		if best < 0 || n.Start < d.nodes[best].Start {
			best = i
		}
	}
	if best < 0 {
		return Range{}, false
	}
	n := d.nodes[best]
	return Range{Start: n.Start, End: n.End}, true
}

// FootnoteDef returns the first definition node of label.
func (d *Doc) FootnoteDef(label string) (Node, bool) {
	key := parser.NormalizeLabel(label)
	for _, n := range d.nodes {
		if n.Kind == FootnoteDefinition && parser.NormalizeLabel(n.Label) == key {
			return n, true
		}
	}
	return Node{}, false
}

// FootnotesText returns the raw source lines of every footnote definition
// (the first definition of each label) in source order, with container quote
// prefixes stripped and continuation indentation normalized, for a synthetic
// parse that must resolve the same references as the document. Empty
// definitions are emitted as "[^label]:" so references to them resolve too.
func (d *Doc) FootnotesText() string {
	if len(d.footnoteDefLines) == 0 {
		return ""
	}
	seen := make(map[string]bool, len(d.footnoteDefLines))
	var b strings.Builder
	for _, n := range d.nodes {
		if n.Kind != FootnoteDefinition {
			continue
		}
		key := parser.NormalizeLabel(n.Label)
		if seen[key] {
			continue
		}
		seen[key] = true
		fmtLabel := "[" + "^" + n.Label + "]:"
		content := d.FootnoteContent(n)
		if content == "" {
			b.WriteString(fmtLabel)
			b.WriteByte('\n')
			continue
		}
		b.WriteString(fmtLabel)
		b.WriteByte(' ')
		b.WriteString(strings.ReplaceAll(strings.TrimSuffix(content, "\n"), "\n", "\n    "))
		b.WriteByte('\n')
	}
	return b.String()
}

// FootnoteContent returns a definition's content as standalone Markdown: the
// first line after its "[^label]: " prefix, then continuation lines with quote
// prefixes and up to four columns of definition indentation removed. Tabs
// advance to the next multiple of four columns and are consumed only when
// they fall within those four columns; bytes beyond four columns (including a
// second tab or extra spaces) stay as content. Bytes are only sliced, never
// normalized.
func (d *Doc) FootnoteContent(n Node) string {
	if n.Kind != FootnoteDefinition || n.Start < 0 || n.End > len(d.src) {
		return ""
	}
	first := d.LineOf(n.Start)
	last := d.LineOf(max(n.Start, n.End-1))
	var lines []string
	for line := first; line <= last && line < len(d.lines); line++ {
		start, end := d.LineStart(line), d.LineTextEnd(line)
		if start < 0 || end > len(d.src) || start > end {
			continue
		}
		if line == first {
			at := max(start, n.MarkerEnd)
			if at > end {
				at = end
			}
			lines = append(lines, d.src[at:end])
			continue
		}
		text := d.src[start:end]
		at := 0
		if prefixes := quotePrefixes(text); len(prefixes) > 0 {
			at = prefixes[len(prefixes)-1].End
		}
		at = stripFootnoteIndent(text, at)
		lines = append(lines, text[at:])
	}
	return strings.Join(lines, "\n")
}

// stripFootnoteIndent returns the byte index after up to four columns of
// leading spaces and tabs from text[at:], expanding a tab to the next
// multiple of four columns. A tab encountered before four columns always
// reaches column four and is consumed whole; anything after four columns is
// left untouched.
func stripFootnoteIndent(text string, at int) int {
	cols := 0
	i := at
	for i < len(text) && cols < 4 {
		switch text[i] {
		case ' ':
			cols++
			i++
		case '\t':
			cols = (cols/4 + 1) * 4
			i++
		default:
			return i
		}
	}
	return i
}

// tocNode records a standalone top-level paragraph that is only [TOC] or
// [toc], with surrounding spaces allowed. Inside a fence, quote or list item
// the parser's block is not a root paragraph and no TOC node is made.
func (d *Doc) tocNode(p *parser.Document, i int, b *parser.Block) bool {
	if b.Start < 0 || b.End > len(d.src) || b.End <= b.Start {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(d.src[b.Start:b.End]), "[TOC]") {
		return false
	}
	d.nodes = append(d.nodes, Node{
		Kind: TOC, Start: b.Start, End: b.End,
		Line: d.LineOf(b.Start), BlockStart: b.Start, BlockEnd: b.End,
	})
	return true
}
