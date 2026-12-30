// Package markdown turns Markdown source into the byte ranges a live preview
// hides.
//
// It is the only package that knows MyGo's parser: no type from MyGo leaves
// this package. Everything it returns is a byte range into the source it was
// given, so a caller can rebuild it from the editor buffer at any time and
// throw it away again.
package markdown

import (
	"sort"
	"strings"

	"github.com/egoist/mygo/ui/markdown/parser"
)

// Kind is what a node marks.
type Kind uint8

const (
	// Heading is an ATX or setext heading, its Level from 1 to 6.
	Heading Kind = iota + 1
	// Strong is **text** or __text__.
	Strong
	// Emphasis is *text* or _text_.
	Emphasis
	// Strikethrough is ~~text~~ or ~text~.
	Strikethrough
	// Underline is a simple paired inline <u>...</u> or <ins>...</ins> span.
	Underline
	// Code is a `code span`.
	Code
	// Link is [text](destination), its markers the brackets and destination.
	Link
	// Bullet is the marker of an unordered list item, such as "- ".
	Bullet
	// Definition is a link reference definition's line, which the parser
	// consumes without a block of its own.
	Definition
	// CodeBlock is a fenced code block, whose fences are hidden while the
	// code itself stays in the buffer.
	CodeBlock
	// TableBlock is a GFM table, shown as a grid in place of its source.
	TableBlock
	// Quote is a block quote. Its Markers are the ">" prefixes of the
	// quote's lines, one per line and nesting level.
	Quote
	// Task is a task list item's marker, "- [ ] " or "- [x] ".
	Task
	// ThematicBreak is a line of three or more "*", "-" or "_".
	ThematicBreak
	// Image is ![alt](destination "title"), or a complete inline raw HTML
	// <img ...> tag outside a source-only container. The projection draws a
	// block image in place of its line and an inline image as a measured
	// inline object; the source bytes stay authoritative either way.
	Image
	// InlineHTML is a raw HTML tag inside a paragraph, heading or table cell.
	// Its Text is the tag literal; its Markers hide the tag while it is not
	// being edited. A tag whose visible effect the preview cannot draw, as an
	// image or a line break, carries no marker and stays source.
	InlineHTML
	// HTMLComment is an HTML comment, inline or a block of lines of its own.
	// Block tells the two apart for reveal; a block comment's marker hides its
	// lines, an inline one's marker hides exactly the comment's bytes.
	HTMLComment
	// HTMLBlock is raw HTML on lines of its own. K2b has no HTML renderer, so
	// it stays source and carries no marker.
	HTMLBlock
	// HardBreak is a hard line break: two or more trailing spaces or a
	// backslash. Its one marker is those spaces or that backslash, never the
	// newline that makes the break.
	HardBreak
	// Entity is an HTML character reference such as &amp;. Text is the
	// character it stands for; its marker is the source spelling.
	Entity
	// Script is a paired inline <sup>...</sup> or <sub>...</sub> whose inner
	// text is simple (no tags, entities or line breaks). Text is the inner
	// text and Super tells which tag paired it; the two InlineHTML tag nodes
	// stay in the document so reveal and copy behave as before.
	Script
	// MathBlock is display TeX math on its own lines. Code holds the TeX
	// source with delimiters and container prefixes stripped; Open reports a
	// block still open at the end of the source.
	MathBlock
	// Math is TeX math within a line, including its delimiters in Start..End;
	// Code holds the TeX source between them and Display reports $$ or \[ \].
	Math
	// FootnoteRef is a [^label] footnote reference the document's footnote
	// definitions resolve. Label holds the label as written and Index its
	// 1-based number in export render order (body references in source order,
	// then referenced definition content); 0 inside an unreferenced or
	// duplicate definition.
	FootnoteRef
	// FootnoteDefinition is a [^label]: ... definition block, its children
	// parsed as ordinary blocks. Label holds its label, Index the number of
	// the footnote it defines when it is the first definition of a referenced
	// label (0 when unreferenced or a duplicate), and MarkerStart..MarkerEnd
	// its "[^label]: " prefix.
	FootnoteDefinition
	// Frontmatter is a document-leading YAML (---) or TOML (+++) front
	// matter block. Format is "yaml" or "toml"; its lines are metadata.
	Frontmatter
	// TOC is a standalone [TOC] or [toc] paragraph, rendered as a derived
	// table of contents from the document's headings.
	TOC
)

// Range is a span of the source, in bytes: Start included, End excluded.
type Range struct {
	Start, End int
}

// Node is one construct of the source: where it is, which block holds it, and
// which ranges show its syntax rather than its content.
type Node struct {
	Kind       Kind
	Start      int // bytes, delimiters included
	End        int
	InnerStart int    // a code block's first code byte, after the fence
	InnerEnd   int    // a code block's last code byte, before the closing fence
	Lang       string // a code block's info string
	Code       string // a Mermaid block's source, container prefixes stripped
	// CodeLines holds, for each content line of a fenced code block, the
	// source byte offset where the line's code text starts, after the parser
	// strips container prefixes and fence indentation. It is nil for other
	// nodes and when a line could not be mapped back to the source exactly.
	CodeLines []int
	Open      bool   // a fence still open at the end of the source
	Text      string // an HTML tag or comment's literal, an entity's decoded text
	Level     int    // a heading's, 1 to 6
	Dest      string // a link's destination, as written
	Alt       string // an image's alt text, decoded
	Title     string // an image's title, decoded
	// Width, Height, Align and Style are a raw HTML <img> tag's display
	// attributes (block image or inline tag), decoded but unresolved;
	// Markdown images leave them empty. The projection/htmlcss layer turns
	// lengths and alignment into resolved descriptors.
	Width   string
	Height  string
	Align   string
	Style   string
	Checked bool    // a task item's box is checked
	Super   bool    // a Script's tag is <sup> (false for <sub>)
	Display bool    // an inline Math's $$ or \[ \] delimiters
	Setext  bool    // a heading's underline is one of its Markers
	Block   bool    // an HTMLComment covers whole lines of its own
	Markers []Range // the syntax to hide when the node is not being edited
	// LinkStart and LinkEnd span the one link wrapping an image that is the
	// link's only content, and LinkDest its destination: [![alt](src)](url).
	LinkStart int
	LinkEnd   int
	LinkDest  string
	// ImageBlock is set when the image is the only content of its paragraph,
	// so the preview may draw the picture in place of the source line.
	ImageBlock bool
	// BoxStart and BoxEnd are a task's check box, "[ ]" or "[x]", with the
	// space after it up to the item's content. Markers still spans the whole
	// marker, bullet included, for reveal and copy.
	BoxStart   int
	BoxEnd     int
	Line       int // the line Start is on, from 0
	BlockStart int // the block holding the node
	BlockEnd   int
	// Label is a footnote reference's or definition's label as written.
	Label string
	// Index is a footnote's 1-based number in export render order: body
	// references in source order, then referenced definition content. It is
	// 0 for unreferenced/duplicate definitions and references inside them.
	Index int
	// Alert is a GitHub alert quote's kind: "note", "tip", "important",
	// "warning" or "caution"; empty for a regular quote. AlertLine is the
	// line of its "[!KIND]" marker, AlertStart..AlertEnd that whole line
	// including its line ending when present, and AlertTextStart..AlertTextEnd
	// the "[!KIND]" token alone.
	Alert          string
	AlertLine      int
	AlertStart     int
	AlertEnd       int
	AlertTextStart int
	AlertTextEnd   int
	// Format is front matter's format, "yaml" or "toml".
	Format string
	// MarkerStart and MarkerEnd span a footnote definition's "[^label]: "
	// prefix, label, colon and following spaces or tabs included.
	MarkerStart int
	MarkerEnd   int
}

// Doc is Markdown parsed into nodes, with the line index a projection needs to
// reveal what the caret is on.
type Doc struct {
	src       string
	lines     []int // byte offset of each line's first byte
	nodes     []Node
	htmlLinks []htmlAnchorLink // paired raw <a href> spans for link navigation
	items     []Item
	tables    []Table
	blocks    []Range // every true leaf block of the parse, for definition detection
	paras     []Range // top-level paragraph blocks, for floated HTML image layout
	quotes    []quoteBlock
	indented  []Range // indented code blocks, which have no Node

	frontmatter      *FrontMatter
	footnoteDefLines map[string]int // normalized label -> definition line
	footnoteRefLines map[string]int // normalized label -> first reference line
	footnoteNumbers  map[string]int // normalized label -> 1-based number
}

// Parse reads src as a document. It never fails: an incomplete construct is
// simply not a node, so its source shows as written.
func Parse(src string) *Doc { return parse(src, true) }

// ParseFragment reads src as a source fragment that is not a document — a
// table cell, list item body, quote body or footnote content. Front matter
// and a standalone [TOC] are document-level constructs, so a fragment that
// happens to start with a fence is not mistaken for metadata and a [TOC] in a
// container is not mistaken for a document table of contents. Everything else
// parses exactly as Parse does.
func ParseFragment(src string) *Doc { return parse(src, false) }

func parse(src string, document bool) *Doc {
	d := &Doc{src: src, lines: lineStarts(src)}
	ext := parser.Default | parser.ExtDollarMath
	if document {
		ext |= parser.ExtFrontmatter
	}
	p := parser.New(ext)
	p.Set(src)
	for i := 0; i < p.Len(); i++ {
		b := p.Block(i)
		// Only true leaf blocks: containers (Quote, List, Item,
		// FootnoteDefinition) and table sub-rows/cells are excluded. Table
		// is kept as one leaf unit because the projection draws it as one
		// grid and callers need its whole range.
		switch b.Kind {
		case parser.Paragraph, parser.Heading, parser.ThematicBreak, parser.CodeBlock,
			parser.HTMLBlock, parser.Table, parser.MathBlock, parser.Frontmatter:
			d.blocks = append(d.blocks, Range{Start: b.Start, End: b.End})
		}
		switch b.Kind {
		case parser.Heading:
			d.heading(p, i, b)
			d.inlines(p, i, b)
		case parser.MathBlock:
			d.mathBlock(p, i, b)
		case parser.Quote:
			d.quote(p, i, b)
		case parser.FootnoteDefinition:
			d.footnoteDef(p, i, b)
		case parser.Frontmatter:
			d.frontmatterBlock(p, i, b)
		case parser.ThematicBreak:
			d.thematicBreak(b)
		case parser.Item:
			d.bullet(p, i, b)
			d.task(p, i, b)
			d.addItem(p, i, b)
			d.inlines(p, i, b)
		case parser.CodeBlock:
			d.codeBlock(p, i, b)
		case parser.Table:
			d.table(p, i, b)
		case parser.Paragraph:
			if b.Parent < 0 || p.Block(b.Parent).Kind == parser.Root {
				d.paras = append(d.paras, Range{Start: b.Start, End: b.End})
				if document {
					d.tocNode(p, i, b)
				}
			}
			d.inlines(p, i, b)
			d.blockImage(p, i, b)
		case parser.TableCell:
			d.inlines(p, i, b)
		case parser.HTMLBlock:
			d.htmlBlock(p, i, b)
		}
	}
	d.definitions()
	d.numberFootnotes()
	d.quoteMarkers()
	d.collectHTMLAnchorLinks()
	return d
}

// Src returns the source the document was parsed from.
func (d *Doc) Src() string { return d.src }

// Nodes returns the constructs in document order.
func (d *Doc) Nodes() []Node { return d.nodes }

// LeafBlocks returns the source ranges of every leaf block in document order:
// paragraphs, headings, code blocks, tables (one range per table, not its rows
// or cells), math and raw HTML blocks, thematic breaks and front matter,
// including blocks nested in lists, quotes and footnote definitions. Containers
// themselves are not included. Each range is bytes into Src, so a caller may
// keep or rebuild it after any edit.
func (d *Doc) LeafBlocks() []Range { return d.blocks }

// LineOf returns the line holding the byte offset.
func (d *Doc) LineOf(offset int) int {
	if offset < 0 {
		return 0
	}
	return sort.Search(len(d.lines), func(i int) bool { return d.lines[i] > offset }) - 1
}

// LineStart returns the byte offset of the first byte of line.
func (d *Doc) LineStart(line int) int {
	if line < 0 {
		return 0
	}
	if line >= len(d.lines) {
		return len(d.src)
	}
	return d.lines[line]
}

// LineEnd returns the byte offset of the line's newline, or the end of the
// source for the last line.
func (d *Doc) LineEnd(line int) int {
	if line < 0 {
		return 0
	}
	if line+1 >= len(d.lines) {
		return len(d.src)
	}
	return d.lines[line+1] - 1
}

// LineTextEnd returns where a line's text ends, before its line ending. A CR
// before the newline is part of a CRLF line ending, not text, so CRLF and LF
// sources read alike.
func (d *Doc) LineTextEnd(line int) int {
	end := d.LineEnd(line)
	if end > d.LineStart(line) && d.src[end-1] == '\r' {
		return end - 1
	}
	return end
}

func lineStarts(src string) []int {
	starts := []int{0}
	for i := 0; i < len(src); i++ {
		switch src[i] {
		case '\n':
			starts = append(starts, i+1)
		case '\r':
			// CommonMark's third line ending is a carriage return not
			// followed by a line feed. MyGo's parser reads it as one too, so
			// the line index must agree or a node lands on the wrong line.
			if i+1 < len(src) && src[i+1] == '\n' {
				i++
			}
			starts = append(starts, i+1)
		}
	}
	return starts
}

// heading records an ATX heading's "#" prefix and its closing "#"s, or a
// setext heading's underline line.
func (d *Doc) heading(p *parser.Document, i int, b *parser.Block) {
	line := d.LineOf(b.Start)
	n := Node{Kind: Heading, Start: b.Start, End: b.End, Level: b.Level,
		Line: line, BlockStart: b.Start, BlockEnd: b.End}
	// The first byte alone does not tell ATX from setext: a setext heading's
	// text can start with "#", because "#text" without a space is a paragraph
	// to CommonMark and can then be underlined.
	lineEnd := d.LineTextEnd(line)
	atx := atxOpening(d.src, b.Start, lineEnd)
	openEnd := b.Start
	if atx {
		hashes := 0
		for b.Start+hashes < len(d.src) && d.src[b.Start+hashes] == '#' {
			hashes++
		}
		end := b.Start + hashes
		if end < len(d.src) && (d.src[end] == ' ' || d.src[end] == '\t') {
			end++
		}
		openEnd = end
		n.Markers = append(n.Markers, Range{Start: b.Start, End: end})
	}
	// A closing run of "#"s, as in "## Title ##", is not part of the block.
	// Empty headings have b.End before their opening marker, so never treat
	// the opening prefix itself as a closing run.
	if restStart := max(b.End, openEnd); atx && restStart < lineEnd {
		rest := d.src[restStart:lineEnd]
		if strings.Contains(rest, "#") && strings.TrimSpace(rest) != "" && strings.Trim(rest, " \t#") == "" {
			n.Markers = append(n.Markers, Range{Start: restStart, End: restStart + len(rest)})
		}
	}
	if !atx {
		d.setext(&n, b)
	}
	d.nodes = append(d.nodes, n)
}

// atxOpening reports whether the bytes at start begin an ATX heading: one to
// six "#" followed by a space, a tab or the end of the line. CommonMark lets
// "#text" stay a paragraph, which a setext underline can then turn into a
// heading whose text keeps its "#".
func atxOpening(src string, start, lineEnd int) bool {
	if start < 0 || start >= lineEnd || start >= len(src) || src[start] != '#' {
		return false
	}
	n := 0
	for start+n < lineEnd && src[start+n] == '#' {
		n++
	}
	if n > 6 {
		return false
	}
	if start+n == lineEnd {
		return true
	}
	return src[start+n] == ' ' || src[start+n] == '\t'
}

// setext hides the underline of a setext heading, the line after the heading's
// text. The line is hidden whole, its newline included, so the preview shows
// the heading text alone; a container prefix before it hides with it, and the
// quote projection therefore leaves no bar on that line.
func (d *Doc) setext(n *Node, b *parser.Block) {
	line := d.LineOf(b.End) + 1
	if line >= len(d.lines) {
		return
	}
	start, end := d.LineStart(line), d.LineTextEnd(line)
	// The underline sits after the heading's container prefix, the same
	// bytes that precede the heading's own text, as in "> Title\n> ---".
	prefix := b.Start - d.LineStart(d.LineOf(b.Start))
	if prefix < 0 || start+prefix > end || !setextUnderline(d.src[start+prefix:end]) {
		return
	}
	n.Setext = true
	n.Markers = append(n.Markers, Range{Start: start, End: min(d.LineEnd(line)+1, len(d.src))})
	// A selection on the underline counts as being in the heading block.
	n.End = end
	n.BlockEnd = end
}

// setextUnderline reports whether a line is a setext heading's underline: one
// or more "=" or "-", and nothing else but spaces, tabs or a trailing CR.
func setextUnderline(line string) bool {
	line = strings.Trim(line, "\r \t")
	if line == "" || (line[0] != '=' && line[0] != '-') {
		return false
	}
	for i := 1; i < len(line); i++ {
		if line[i] != line[0] {
			return false
		}
	}
	return true
}

// bullet records the marker of an item, up to its first block. A task item
// draws a check box instead, so it gets a Task node rather than a bullet; an
// item that looks like a task but is not one yet, as "- [ ]" at the end of the
// source, keeps its source rather than becoming a bullet.
func (d *Doc) bullet(p *parser.Document, i int, b *parser.Block) {
	if b.Task != parser.NoTask || b.Start >= len(d.src) {
		return
	}
	switch d.src[b.Start] {
	case '-', '*', '+':
	default:
		return
	}
	end := b.Start
	for c := range p.Children(i) {
		if cb := p.Block(c); cb.Start > end {
			end = cb.Start
		}
		break
	}
	if end <= b.Start {
		return
	}
	if taskMarker(d.src, end, d.LineTextEnd(d.LineOf(b.Start))) {
		return
	}
	d.nodes = append(d.nodes, Node{Kind: Bullet, Start: b.Start, End: b.End,
		Markers: []Range{{Start: b.Start, End: end}},
		Line:    d.LineOf(b.Start), BlockStart: b.Start, BlockEnd: b.End})
}

// inlines records the emphasis, strong, code and link inlines of a block,
// innermost delimiters included.
func (d *Doc) inlines(p *parser.Document, i int, b *parser.Block) {
	firstNode := len(d.nodes)
	ins := p.Inlines(i)
	var sourceOnly []string
	autolink := autolinkText(ins)
	for k := 0; k < len(ins); k++ {
		in := ins[k]
		end := in.Next
		if end <= k {
			end = k + 1
		}
		var node Node
		switch in.Kind {
		case parser.Emphasis, parser.Strong, parser.Strikethrough, parser.Link:
			node = d.inlineWithChildren(in, ins, k, end)
		case parser.Code:
			node = d.code(in)
		case parser.Image:
			node = d.image(in, ins, k, end)
		case parser.HTML:
			node = d.inlineHTML(in, &sourceOnly)
		case parser.Math:
			node = d.mathInline(in)
		case parser.FootnoteRef:
			node = Node{
				Kind: FootnoteRef, Start: in.Start, End: in.End, Label: in.Text,
				Markers: []Range{{Start: in.Start, End: in.End}},
			}
		case parser.LineBreak:
			node = d.hardBreak(in, b)
		case parser.Text:
			if len(sourceOnly) == 0 && !autolink[k] {
				d.entities(in, b)
			}
		default:
		}
		if node.Kind != 0 {
			node.Line = d.LineOf(node.Start)
			node.BlockStart, node.BlockEnd = b.Start, b.End
			d.nodes = append(d.nodes, node)
		}
	}
	d.addScripts(firstNode)
}

// autolinkText marks the label inlines of an autolink. MyGo builds an
// autolink's label from the raw URL bytes rather than decoding them, so an
// entity in a URL must not become an Entity node: the link's destination and
// the text the user copies have to agree with the source.
func autolinkText(ins []parser.Inline) []bool {
	out := make([]bool, len(ins))
	for k, in := range ins {
		if in.Kind != parser.Link || !in.Auto {
			continue
		}
		for c := k + 1; c < in.Next && c < len(out); c++ {
			out[c] = true
		}
	}
	return out
}

func (d *Doc) inlineWithChildren(in parser.Inline, ins []parser.Inline, k, end int) Node {
	n := Node{Start: in.Start, End: in.End}
	switch in.Kind {
	case parser.Emphasis:
		n.Kind = Emphasis
	case parser.Strong:
		n.Kind = Strong
	case parser.Strikethrough:
		n.Kind = Strikethrough
	case parser.Link:
		n.Kind = Link
		n.Dest = in.Dest
	}
	if end > k+1 {
		first := ins[k+1]
		last := first
		// The children of this inline, not their descendants: each child's
		// Next skips its own.
		for c := k + 1; c < end; {
			last = ins[c]
			next := ins[c].Next
			if next <= c {
				break
			}
			c = next
		}
		if first.Start > n.Start {
			n.Markers = append(n.Markers, Range{Start: n.Start, End: first.Start})
		}
		if last.End < n.End {
			n.Markers = append(n.Markers, Range{Start: last.End, End: n.End})
		}
		return n
	}
	// No children: fall back to the delimiter run the source shows.
	n.Markers = d.delimiters(n.Start, n.End)
	return n
}

// Paragraph is one top-level paragraph block in source bytes and lines.
type Paragraph struct {
	First, Last int // source lines, inclusive
	Start, End  int // paragraph content bytes
}

// ParagraphAfterLine returns the next top-level paragraph when only blank
// lines separate it from afterLine. A heading, list, quote, table, fence or
// HTML block in between means there is no following paragraph to flow around
// a floated image.
func (d *Doc) ParagraphAfterLine(afterLine int) (Paragraph, bool) {
	for _, r := range d.paras {
		if r.End <= r.Start || r.Start < 0 || r.End > len(d.src) {
			continue
		}
		first := d.LineOf(r.Start)
		if first <= afterLine {
			continue
		}
		blank := true
		for line := afterLine + 1; line < first; line++ {
			if strings.TrimSpace(d.src[d.LineStart(line):d.LineTextEnd(line)]) != "" {
				blank = false
				break
			}
		}
		if !blank {
			return Paragraph{}, false
		}
		last := d.LineOf(max(r.Start, r.End-1))
		if last < first {
			continue
		}
		return Paragraph{First: first, Last: last, Start: r.Start, End: r.End}, true
	}
	return Paragraph{}, false
}

// HTMLAnchorLabels returns the inner text ranges of paired raw <a href>
// anchors, for link-label styling. The tag bytes themselves stay excluded.
func (d *Doc) HTMLAnchorLabels() []Range {
	var out []Range
	for _, l := range d.htmlLinks {
		if l.innerEnd > l.innerStart {
			out = append(out, Range{Start: l.innerStart, End: l.innerEnd})
		}
	}
	return out
}

// LinkAt returns the destination of the innermost link holding the byte
// offset, or false when no link does.
func (d *Doc) LinkAt(offset int) (string, bool) {
	_, dest, ok := d.LinkRangeAt(offset)
	return dest, ok
}

// LinkRangeAt returns the span of the innermost link holding the byte offset,
// its bytes as the source writes them, and its destination.
func (d *Doc) LinkRangeAt(offset int) (Range, string, bool) {
	bestStart, bestEnd, bestDest := 0, 0, ""
	bestWidth := -1
	for _, n := range d.nodes {
		if n.Kind != Link || offset < n.Start || offset >= n.End {
			continue
		}
		if w := n.End - n.Start; bestWidth < 0 || w < bestWidth {
			bestStart, bestEnd, bestDest, bestWidth = n.Start, n.End, n.Dest, w
		}
	}
	for _, l := range d.htmlLinks {
		if offset < l.start || offset >= l.end {
			continue
		}
		if w := l.end - l.start; bestWidth < 0 || w < bestWidth {
			bestStart, bestEnd, bestDest, bestWidth = l.start, l.end, l.dest, w
		}
	}
	if bestWidth < 0 {
		return Range{}, "", false
	}
	return Range{Start: bestStart, End: bestEnd}, bestDest, true
}

// code records a code span's backticks, which the parser reports without
// children.
func (d *Doc) code(in parser.Inline) Node {
	n := Node{Kind: Code, Start: in.Start, End: in.End}
	n.Markers = d.delimiters(n.Start, n.End)
	return n
}

// delimiters returns the runs of the same byte at both ends of a span.
func (d *Doc) delimiters(start, end int) []Range {
	if start < 0 || end > len(d.src) || end-start < 2 {
		return nil
	}
	c := d.src[start]
	if c != '*' && c != '_' && c != '`' && c != '~' {
		return nil
	}
	open := 0
	for start+open < end && d.src[start+open] == c {
		open++
	}
	close := 0
	for end-close > start && d.src[end-close-1] == c {
		close++
	}
	if open == 0 || close == 0 || start+open > end-close {
		return nil
	}
	return []Range{{Start: start, End: start + open}, {Start: end - close, End: end}}
}

// String names the kind, for reports and tests.
func (k Kind) String() string {
	switch k {
	case Heading:
		return "heading"
	case Strong:
		return "strong"
	case Emphasis:
		return "emphasis"
	case Strikethrough:
		return "strikethrough"
	case Underline:
		return "underline"
	case Code:
		return "code"
	case Link:
		return "link"
	case Bullet:
		return "bullet"
	case Definition:
		return "definition"
	case CodeBlock:
		return "codeblock"
	case TableBlock:
		return "table"
	case Quote:
		return "quote"
	case Task:
		return "task"
	case ThematicBreak:
		return "thematic break"
	case Image:
		return "image"
	case InlineHTML:
		return "inline html"
	case HTMLComment:
		return "html comment"
	case HTMLBlock:
		return "html block"
	case HardBreak:
		return "hard break"
	case Entity:
		return "entity"
	case Script:
		return "script"
	case MathBlock:
		return "math block"
	case Math:
		return "math"
	case FootnoteRef:
		return "footnote reference"
	case FootnoteDefinition:
		return "footnote definition"
	case Frontmatter:
		return "frontmatter"
	case TOC:
		return "toc"
	}
	return "unknown"
}

// DefinitionsText returns the source lines of the document's reference
// definitions (container quote prefixes stripped), one per line, for a
// synthetic parse that must resolve the same references as the document.
func (d *Doc) DefinitionsText() string {
	if len(d.nodes) == 0 {
		return ""
	}
	var b strings.Builder
	for _, n := range d.nodes {
		if n.Kind != Definition {
			continue
		}
		first := d.LineOf(n.Start)
		last := d.LineOf(max(n.Start, n.End-1))
		for line := first; line <= last; line++ {
			start, end := d.LineStart(line), d.LineTextEnd(line)
			if start < 0 || end > len(d.src) || start > end {
				continue
			}
			content := start
			if prefixes := quotePrefixes(d.src[start:end]); len(prefixes) > 0 {
				content = start + prefixes[len(prefixes)-1].End
			}
			if line == first {
				if it, ok := d.ItemAt(line); ok {
					cs := listItemContentStart(d, it, end)
					if cs >= content && cs <= end {
						content = cs
					}
				}
			}
			if content < start || content > end {
				continue
			}
			b.WriteString(d.src[content:end])
			b.WriteByte('\n')
		}
	}
	return b.String()
}
