// Package projection decides how Markdown source should look in the editor
// without ever changing it.
//
// Build takes the parsed document and the editor's selections and returns the
// syntax ranges to hide and the lines to style. It is a pure function: the
// same source and selections always produce the same result, so the caller may
// throw it away and rebuild it after every edit.
package projection

import (
	"sort"
	"strings"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

// Mode is how much of a construct is revealed when the caret is near it.
type Mode uint8

const (
	// RevealLine reveals every mark on a line the caret or selection is on,
	// as Obsidian's live preview does.
	RevealLine Mode = iota
	// RevealBlock reveals every mark of the block the caret is in.
	RevealBlock
	// RevealSpan reveals only the construct the caret is in or beside, as
	// editing one word of a paragraph shows that word's syntax alone.
	RevealSpan
)

// String names the mode, for reports and tests.
func (m Mode) String() string {
	switch m {
	case RevealLine:
		return "line"
	case RevealBlock:
		return "block"
	case RevealSpan:
		return "span"
	}
	return "unknown"
}

// Selection is a selection in the editor, in source bytes: Anchor to Head,
// with Anchor == Head for a caret.
type Selection struct {
	Anchor, Head int
}

// Start and End return the selection's edges in order.
func (s Selection) Start() int {
	if s.Anchor < s.Head {
		return s.Anchor
	}
	return s.Head
}

// End returns the later edge.
func (s Selection) End() int {
	if s.Anchor > s.Head {
		return s.Anchor
	}
	return s.Head
}

// Heading is a line to draw as a heading, its Level 1 to 6.
type Heading struct {
	Line, Level int
}

// Replacement is a range of source hidden from the preview, and the text drawn
// in its place: a bullet's dot, or nothing for a delimiter.
type Replacement struct {
	Start, End int
	Text       string
	// Invisible draws Text only to hold its width: the shell paints it in the
	// window background. A quote continued inside a list item uses it to put
	// the list marker's width before a bar on the item's continuation lines.
	Invisible bool
}

// QuoteBar is a block quote prefix hidden from the preview and drawn as a
// continuous left border. One bar is emitted per source prefix, so a nested
// quote draws one bar per level.
type QuoteBar struct {
	Start, End int
	// Alert is the kind of a GitHub alert quote this bar belongs to, empty
	// for a regular quote. The shell colours the bar by kind.
	Alert string
}

// Alert is a GitHub alert callout: a block quote whose first line is
// "[!NOTE]", "[!TIP]", "[!IMPORTANT]", "[!WARNING]" or "[!CAUTION]". Start..End
// hides the marker line (its quote prefix included and its line ending when
// present) while the quote is not revealed; the shell draws a styled callout
// title there. Line is the marker line, First..Last the quote's lines.
type Alert struct {
	Line, First, Last int
	Kind, Title       string
	Start, End        int
}

// FootnoteRef is a resolved "[^label]" reference drawn as a superscript,
// link-styled number in place of its source while no selection touches it.
type FootnoteRef struct {
	Start, End int
	Label      string
	Number     int
}

// Footnote is a "[^label]: ..." definition block given a distinct footnote
// block style. MarkerStart..MarkerEnd spans the "[^label]: " prefix, which
// hidden (when !Revealed) is replaced by the shell with a numbered badge.
type Footnote struct {
	Label                  string
	Number                 int
	First, Last            int
	MarkerStart, MarkerEnd int
	Revealed               bool
}

// Frontmatter is a document-leading YAML/TOML metadata block drawn as a
// distinct metadata block in place of its hidden source lines while no
// selection touches them.
type Frontmatter struct {
	Line, First, Last int
	Start, End        int
	Format, Title     string
	Revealed          bool
}

// TOCEntry is one heading as an in-place table of contents lists it.
type TOCEntry struct {
	Line  int
	Level int
	Text  string
}

// TOC is a standalone "[TOC]" paragraph replaced by a derived table of
// contents built from the document's current headings.
type TOC struct {
	Line, First, Last int
	Start, End        int
	Entries           []TOCEntry
	Revealed          bool
}

// TaskBox is a task item's check box hidden from the preview and drawn as an
// interactive control. Checked is the state the source gives it; the source
// byte between the brackets is what a click toggles.
type TaskBox struct {
	Start, End int
	Checked    bool
}

// Style is the set of inline faces a Run draws. All faces compose, so
// `~~**text**~~` is both bold and struck and `**\`code\`**` is bold code.
type Style uint8

const (
	Bold Style = 1 << iota
	Italic
	Strikethrough
	Code
	Underline
	// Link marks a link label's text so the editor and table cells can
	// colour it; it composes with the other faces without adding tokens.
	Link
)

// String names the style's faces in a stable order, for reports and tests.
func (s Style) String() string {
	if s == 0 {
		return "none"
	}
	var parts []string
	if s&Bold != 0 {
		parts = append(parts, "bold")
	}
	if s&Italic != 0 {
		parts = append(parts, "italic")
	}
	if s&Strikethrough != 0 {
		parts = append(parts, "strikethrough")
	}
	if s&Underline != 0 {
		parts = append(parts, "underline")
	}
	if s&Code != 0 {
		parts = append(parts, "code")
	}
	if s&Link != 0 {
		parts = append(parts, "link")
	}
	return strings.Join(parts, "+")
}

// Run is a span of source text drawn in the combined faces of Style. Its
// ranges are source bytes, delimiters included, so the editor can map them
// onto the text it shows once markers are hidden.
type Run struct {
	Start, End int
	Style      Style
}

// CodeSpan is a fenced code block's own lines, which the preview draws in a
// monospace face between hidden fences.
type CodeSpan struct {
	First, Last int
}

// Rule is a thematic break drawn in place of its hidden line.
type Rule struct {
	Line int
}

// Image is a picture drawn in place of its hidden source line, the one whose
// only content is the image. Src is the destination as the source writes it;
// resolving it belongs to the shell, which is the only place that knows the
// document's directory and the UI's image types. Link is the destination of
// the one link wrapping the image, empty when it has none.
type Image struct {
	Line       int
	Start, End int // the hidden line, its newline included when it has one
	Alt        string
	Src        string
	Title      string
	Link       string
	// Width, Height and MaxWidth are a standalone raw HTML image's computed
	// sizing (from width/height attributes and inline style); Align is its
	// horizontal alignment (align attribute or style text-align). They are
	// unset for Markdown images, which keep the default natural-size centered
	// block image behavior.
	Width    htmlcss.Length
	Height   htmlcss.Length
	MaxWidth htmlcss.Length
	Align    htmlcss.TextAlign
	// Float is set for a right-aligned standalone raw HTML image followed
	// by a top-level paragraph: Start..End hides the image line together
	// with the paragraph's lines, and TextStart..TextEnd is that paragraph's
	// source for the shell to flow to the left of the picture. The entire
	// region reveals together when a selection touches any of its lines.
	Float     bool
	TextStart int
	TextEnd   int
}

// ImageInline is an image in an inline context: mixed with text, inside a
// heading, list item, quote, emphasis or link (or a raw HTML <img> tag in the
// same positions). Start..End covers the exact source form and is hidden only
// while the shell draws the measured inline object; a selection touching the
// range reveals the source as written. Alt, Src and Title are decoded; Link is
// the destination of the enclosing link when the image is inside one. Width,
// Height and MaxWidth are a raw HTML image's resolved width/height/max-width
// bounds (unset for Markdown images), which the shell treats as maximums and
// caps to the line's row height.
type ImageInline struct {
	Start, End int
	Line       int
	Alt        string
	Src        string
	Title      string
	Link       string
	Width      htmlcss.Length
	Height     htmlcss.Length
	MaxWidth   htmlcss.Length
}

// Script is a paired inline <sup> or <sub> span drawn with a shifted,
// smaller native text object in place of the exact source. Start..End covers
// both tags and the inner text; the shell owns the font size, baseline shift
// and measured object width. Revealed means no Script is emitted and the
// ordinary inline HTML behavior applies instead.
type Script struct {
	Start, End int
	Text       string
	Super      bool
}

// MathBlock is display TeX math drawn as a block in place of its hidden
// source lines. Start..End spans the whole block including line endings;
// Code is the TeX input with delimiters and container prefixes stripped.
// Revealed means a selection touches any line of the block, so the source
// shows below the still-visible block.
type MathBlock struct {
	Line        int
	First, Last int
	Start, End  int
	Code        string
	Revealed    bool
}

// MathInline is a TeX formula within a line. Start..End covers the delimiters
// and the body; Code is the TeX body and Display reports $$ or \[ \]. The
// shell draws it as a measured inline object while no selection touches it.
type MathInline struct {
	Start, End int
	Code       string
	Display    bool
}

// Diagram is a fenced Mermaid code block drawn as a diagram in place of its
// hidden source. The shell owns rendering: this descriptor only says which
// bytes the block covers, which bytes are its code and whether the source is
// showing.
//
// Start..End is the whole fenced block, the closing fence's line ending
// included: it is hidden only while no selection touches the block. Code is
// the renderer's input, with the container prefixes a quote or list item puts
// before each line stripped; CodeStart..CodeEnd is the same span in the
// source, so it contains those prefixes between its first and last line.
// Last is the block's last content line; Revealed is true when a selection
// touches any line of the block. The shell shows the editable source in place
// of a ready diagram preview (in-place reveal); loading/error cards may remain.
type Diagram struct {
	Line               int
	First, Last        int
	Start, End         int
	CodeStart, CodeEnd int
	Lang               string
	Code               string
	Revealed           bool
}

// Result is what a frame shows: the ranges to hide, in document order, the
// headings to style, the runs to draw in another face, and the code to draw in
// a monospace one.
type Result struct {
	Replacements []Replacement
	QuoteBars    []QuoteBar
	TaskBoxes    []TaskBox
	Headings     []Heading
	Runs         []Run
	Code         []CodeSpan
	Tables       []markdown.Table
	Rules        []Rule
	Images       []Image
	ImageInlines []ImageInline
	Diagrams     []Diagram
	Scripts      []Script
	MathBlocks   []MathBlock
	MathInline   []MathInline
	HTMLBlocks   []HTMLBlock
	HTMLInlines  []HTMLInline
	Alerts       []Alert
	FootnoteRefs []FootnoteRef
	Footnotes    []Footnote
	Frontmatter  []Frontmatter
	TOCs         []TOC
}

// Build projects doc under the given selections. A construct is revealed, and
// its markers kept visible, when a selection touches it as mode says; every
// other construct's markers are hidden.
func Build(doc *markdown.Doc, sels []Selection, mode Mode, baseFontSize ...float32) Result {
	base := float32(htmlcss.DefaultFontSize)
	if len(baseFontSize) > 0 && baseFontSize[0] > 0 {
		base = baseFontSize[0]
	}
	var res Result
	htmlInfos, htmlRules := prepareHTMLBlocks(doc, base)
	headings := make(map[int]bool)
	tables := make(map[int]markdown.Table)
	tableRanges := make([]markdown.Range, 0, len(doc.Tables()))
	for _, t := range doc.Tables() {
		tables[t.Start] = t
		tableRanges = append(tableRanges, markdown.Range{Start: t.Start, End: t.End})
	}
	// imageEnds is the stack of enclosing Image node ranges while walking
	// nodes in source order. A node inside another image (for instance a raw
	// HTML tag in a Markdown image's description) is part of that image's
	// source and never becomes a descriptor of its own.
	var imageEnds []int
	var tocEntries []TOCEntry
	tocReady := false
	for _, n := range doc.Nodes() {
		for len(imageEnds) > 0 && n.Start >= imageEnds[len(imageEnds)-1] {
			imageEnds = imageEnds[:len(imageEnds)-1]
		}
		insideImage := len(imageEnds) > 0 && n.End <= imageEnds[len(imageEnds)-1]
		if n.Kind == markdown.Image {
			if insideImage {
				continue
			}
			imageEnds = append(imageEnds, n.End)
		}
		if n.Kind == markdown.FootnoteDefinition {
			first := doc.LineOf(n.Start)
			last := doc.LineOf(max(n.Start, n.End-1))
			revealed := linesRevealed(doc, first, last, sels)
			res.Footnotes = append(res.Footnotes, Footnote{
				Label: n.Label, Number: n.Index, First: first, Last: last,
				MarkerStart: n.MarkerStart, MarkerEnd: n.MarkerEnd, Revealed: revealed,
			})
			if !revealed && n.MarkerEnd > n.MarkerStart {
				res.Replacements = append(res.Replacements, Replacement{Start: n.MarkerStart, End: n.MarkerEnd})
			}
			continue
		}
		if n.Kind == markdown.FootnoteRef {
			// A table cell keeps its own inline/source editing; like inline
			// math and images, a reference inside a table stays source.
			if overlapsAny(tableRanges, n.Start, n.End) {
				continue
			}
			if revealed(doc, n, sels, mode) {
				continue
			}
			res.FootnoteRefs = append(res.FootnoteRefs, FootnoteRef{
				Start: n.Start, End: n.End, Label: n.Label, Number: n.Index,
			})
			res.Replacements = append(res.Replacements, Replacement{Start: n.Start, End: n.End})
			continue
		}
		if n.Kind == markdown.Frontmatter {
			first := doc.LineOf(n.Start)
			last := doc.LineOf(max(n.Start, n.End-1))
			start := doc.LineStart(first)
			end := min(doc.LineEnd(last)+1, len(doc.Src()))
			// An unterminated final line cannot be hidden by an empty
			// replacement, so front matter at EOF without a line ending
			// stays as source (as a Mermaid or math block does).
			if end <= doc.LineEnd(last) || end <= start {
				continue
			}
			if linesRevealed(doc, first, last, sels) {
				continue
			}
			title := ""
			if fm, ok := doc.FrontMatter(); ok {
				title = fm.Title
			}
			res.Frontmatter = append(res.Frontmatter, Frontmatter{
				Line: first, First: first, Last: last, Start: start, End: end,
				Format: n.Format, Title: title,
			})
			res.Replacements = append(res.Replacements, Replacement{Start: start, End: end})
			continue
		}
		if n.Kind == markdown.TOC {
			first := doc.LineOf(n.Start)
			last := doc.LineOf(max(n.Start, n.End-1))
			start := doc.LineStart(first)
			end := min(doc.LineEnd(last)+1, len(doc.Src()))
			if end <= doc.LineEnd(last) || end <= start {
				continue
			}
			if linesRevealed(doc, first, last, sels) {
				continue
			}
			if !tocReady {
				for _, e := range doc.Outline() {
					tocEntries = append(tocEntries, TOCEntry{Line: e.Line, Level: e.Level, Text: e.Text})
				}
				tocReady = true
			}
			res.TOCs = append(res.TOCs, TOC{
				Line: first, First: first, Last: last, Start: start, End: end,
				Entries: tocEntries,
			})
			res.Replacements = append(res.Replacements, Replacement{Start: start, End: end})
			continue
		}
		if n.Kind == markdown.Heading && !headings[n.Line] {
			headings[n.Line] = true
			res.Headings = append(res.Headings, Heading{Line: n.Line, Level: n.Level})
		}
		if n.IsMermaid() {
			// A Mermaid block stands in for its whole source while the
			// selection is outside it; while revealed, the shell shows the
			// source in place of a ready preview. The block stays source when
			// a diagram cannot be drawn: no code yet, or a closing fence
			// with no line ending, which MyGo cannot hide.
			if d, ok := diagramBlock(doc, n, sels); ok {
				if n.InnerEnd > n.InnerStart {
					res.Code = append(res.Code, CodeSpan{
						First: doc.LineOf(n.InnerStart),
						Last:  doc.LineOf(max(n.InnerStart, n.InnerEnd-1)),
					})
				}
				res.Diagrams = append(res.Diagrams, d)
				if !d.Revealed {
					res.Replacements = append(res.Replacements, Replacement{Start: d.Start, End: d.End})
				}
				continue
			}
		}
		if n.Kind == markdown.CodeBlock && n.InnerEnd > n.InnerStart {
			res.Code = append(res.Code, CodeSpan{
				First: doc.LineOf(n.InnerStart),
				Last:  doc.LineOf(n.InnerEnd - 1),
			})
		}
		if n.Kind == markdown.Image && n.ImageBlock {
			start := doc.LineStart(n.Line)
			end := min(doc.LineEnd(n.Line)+1, len(doc.Src()))
			img := Image{
				Line: n.Line, Start: start, End: end,
				Alt: n.Alt, Src: n.Dest, Title: n.Title, Link: n.LinkDest,
			}
			if raw := strings.TrimSpace(doc.Src()[n.Start:n.End]); strings.HasPrefix(raw, "<") {
				if st, ok := htmlImageStyleBase(raw, base); ok {
					img.Width, img.Height, img.MaxWidth, img.Align =
						st.Width, st.Height, st.MaxWidth, st.TextAlign
				}
			}
			// A right-aligned raw HTML picture flows the following top-level
			// paragraph to its left. The block then stands in for the image
			// line and that paragraph together; a selection touching any of
			// those lines reveals their exact source.
			if img.Align == htmlcss.TextAlignRight {
				if para, ok := doc.ParagraphAfterLine(n.Line); ok && !paragraphIsBlockImage(doc, para) {
					floatEnd := min(doc.LineEnd(para.Last)+1, len(doc.Src()))
					if floatEnd > start {
						if linesRevealed(doc, n.Line, para.Last, sels) {
							continue
						}
						img.Start, img.End = start, floatEnd
						img.Float = true
						img.TextStart, img.TextEnd = para.Start, para.End
						res.Replacements = append(res.Replacements, Replacement{Start: start, End: floatEnd})
						res.Images = append(res.Images, img)
						continue
					}
				}
			}
			// A picture stands in for the line the image is alone on, so a
			// caret anywhere on that line reveals the source to edit, and
			// nowhere else does.
			if lineRevealed(doc, n.Line, sels) {
				continue
			}
			res.Replacements = append(res.Replacements, Replacement{Start: start, End: end})
			res.Images = append(res.Images, img)
			continue
		}
		if n.Kind == markdown.Image {
			// An inline image has no block of its own: the shell replaces
			// its exact source bytes with a measured one-row inline object
			// while no selection touches the range. Table cells keep their
			// own inline rendering and active-cell source editing.
			if overlapsAny(tableRanges, n.Start, n.End) {
				continue
			}
			if revealed(doc, n, sels, mode) {
				continue
			}
			link := ""
			if dest, ok := doc.LinkAt(n.Start); ok {
				link = dest
			}
			inline := ImageInline{
				Start: n.Start, End: n.End, Line: n.Line,
				Alt: n.Alt, Src: n.Dest, Title: n.Title, Link: link,
			}
			if raw := strings.TrimSpace(doc.Src()[n.Start:n.End]); strings.HasPrefix(raw, "<") {
				if st, ok := htmlImageStyleBase(raw, base); ok {
					inline.Width, inline.Height, inline.MaxWidth = st.Width, st.Height, st.MaxWidth
				}
			}
			res.ImageInlines = append(res.ImageInlines, inline)
			res.Replacements = append(res.Replacements, Replacement{Start: n.Start, End: n.End})
			continue
		}
		if n.Kind == markdown.HardBreak {
			// A hard break is a line construct: the two spaces or the
			// backslash show while the caret is on that line, and hide
			// otherwise. The newline stays, so the break itself is untouched.
			if lineRevealed(doc, n.Line, sels) {
				continue
			}
			for _, m := range n.Markers {
				res.Replacements = append(res.Replacements, Replacement{Start: m.Start, End: m.End})
			}
			continue
		}
		if n.Kind == markdown.HTMLBlock {
			if info := htmlInfos[n.Start]; info != nil {
				first := doc.LineOf(n.Start)
				last := doc.LineOf(max(n.Start, n.End-1))
				start := doc.LineStart(first)
				end := min(doc.LineEnd(last)+1, len(doc.Src()))
				if end > doc.LineEnd(last) && end > start {
					revealed := linesRevealed(doc, first, last, sels)
					if info.renderable {
						res.HTMLBlocks = append(res.HTMLBlocks, HTMLBlock{
							Line: first, First: first, Last: last, Start: start, End: end,
							Revealed: revealed, Root: info.root,
						})
						if !revealed {
							res.Replacements = append(res.Replacements, Replacement{Start: start, End: end})
						}
					} else if info.styleOnly && !revealed {
						res.Replacements = append(res.Replacements, Replacement{Start: start, End: end})
					}
				}
			}
			continue
		}
		if n.Kind == markdown.HTMLComment && n.Block {
			// A comment block is metadata, not content: its lines hide whole
			// while the caret is outside it. A caret on any of its lines
			// reveals the source, as a block image does.
			first, last := doc.LineOf(n.Start), doc.LineOf(max(n.Start, n.End-1))
			if linesRevealed(doc, first, last, sels) {
				continue
			}
			for _, m := range n.Markers {
				res.Replacements = append(res.Replacements, Replacement{Start: m.Start, End: m.End})
			}
			continue
		}
		if n.Kind == markdown.MathBlock {
			// A table cell has no formula typesetting of its own; its source
			// stays readable and editable.
			if overlapsAny(tableRanges, n.Start, n.End) {
				continue
			}
			if mb, ok := mathBlock(doc, n, sels); ok {
				res.MathBlocks = append(res.MathBlocks, mb)
				if !mb.Revealed {
					res.Replacements = append(res.Replacements, Replacement{Start: mb.Start, End: mb.End})
				}
			}
			continue
		}
		if n.Kind == markdown.Math {
			if overlapsAny(tableRanges, n.Start, n.End) {
				continue
			}
			if !revealed(doc, n, sels, mode) {
				res.MathInline = append(res.MathInline, MathInline{
					Start: n.Start, End: n.End, Code: n.Code, Display: n.Display,
				})
				res.Replacements = append(res.Replacements, Replacement{Start: n.Start, End: n.End})
			}
			continue
		}
		if n.Kind == markdown.Script {
			// Outside the span's selection, the whole <sup>/<sub> source is
			// replaced by the shell's measured, baseline-shifted text object.
			// While the caret/selection touches it, the ordinary inline HTML
			// markers and plain editable text apply instead.
			if revealed(doc, n, sels, mode) {
				continue
			}
			res.Scripts = append(res.Scripts, Script{Start: n.Start, End: n.End, Text: n.Text, Super: n.Super})
			res.Replacements = append(res.Replacements, Replacement{Start: n.Start, End: n.End})
			continue
		}
		if st := styleOf(n.Kind); st != 0 {
			res.Runs = append(res.Runs, Run{Start: n.Start, End: n.End, Style: st})
		}
		if n.Kind == markdown.Link {
			if r, ok := linkLabelRange(n); ok {
				res.Runs = append(res.Runs, Run{Start: r.Start, End: r.End, Style: Link})
			}
		}
		if revealed(doc, n, sels, mode) {
			continue
		}
		if n.Kind == markdown.Quote {
			if n.Alert != "" && n.AlertEnd > n.AlertStart {
				first, last := doc.LineOf(n.Start), doc.LineOf(max(n.Start, n.End-1))
				res.Alerts = append(res.Alerts, Alert{
					Line: n.AlertLine, First: first, Last: last,
					Kind: n.Alert, Title: markdown.AlertTitle(n.Alert),
					Start: n.AlertStart, End: n.AlertEnd,
				})
				res.Replacements = append(res.Replacements, Replacement{Start: n.AlertStart, End: n.AlertEnd})
			}
			res.quoteBars(doc, n)
			continue
		}
		// A task draws a control in place of its box; an unordered item's
		// bullet before the box hides with an empty replacement, so the box
		// starts where the item's content does. An ordered item keeps its
		// number, which already renders as written.
		if n.Kind == markdown.Task && n.BoxEnd > n.BoxStart {
			if n.Start < n.BoxStart {
				res.Replacements = append(res.Replacements, Replacement{Start: n.Start, End: n.BoxStart})
			}
			res.TaskBoxes = append(res.TaskBoxes, TaskBox{
				Start: n.BoxStart, End: n.BoxEnd, Checked: n.Checked,
			})
			continue
		}
		if n.Kind == markdown.TableBlock {
			if t, ok := tables[n.Start]; ok {
				res.Tables = append(res.Tables, t)
			}
		}
		if n.Kind == markdown.ThematicBreak {
			res.Rules = append(res.Rules, Rule{Line: n.Line})
		}
		text := replacementText(n)
		for _, m := range n.Markers {
			res.Replacements = append(res.Replacements, Replacement{Start: m.Start, End: m.End, Text: text})
		}
	}
	for _, r := range doc.HTMLAnchorLabels() {
		res.Runs = append(res.Runs, Run{Start: r.Start, End: r.End, Style: Link})
	}
	res.Runs = resolveRuns(res.Runs)
	res.HTMLInlines = prepareHTMLInlines(doc, htmlRules, tableRanges, sels, mode, res.Runs, base)
	res.filterImageHTMLOverlaps()
	for _, hi := range res.HTMLInlines {
		res.Replacements = append(res.Replacements, Replacement{Start: hi.Start, End: hi.End})
	}
	sort.SliceStable(res.Replacements, func(i, j int) bool {
		if res.Replacements[i].Start != res.Replacements[j].Start {
			return res.Replacements[i].Start < res.Replacements[j].Start
		}
		// A construct that hides a whole line comes before the item,
		// task or quote marker it contains when both start together.
		return res.Replacements[i].End > res.Replacements[j].End
	})
	// The editor drops a replacement that starts inside another one, so drop
	// it here: a rule's whole-line marker wins over a bullet, task box or
	// quote bar on the same line instead of leaving the source visible.
	kept := res.Replacements[:0]
	for _, r := range res.Replacements {
		if n := len(kept); n > 0 && r.Start < kept[n-1].End {
			continue
		}
		kept = append(kept, r)
	}
	res.Replacements = kept
	res.filterDescriptors()
	res.suppressRevealedDiagramMarks()
	return res
}

// filterImageHTMLOverlaps keeps an inline image and a styled inline HTML
// descriptor from claiming the same bytes. A styled inline HTML span that
// contains Markdown image syntax owns that source (the span's renderer draws
// its text), and a raw HTML tag inside a Markdown image's description belongs
// to the outer image. Dropping the inner descriptor (and its replacement) keeps
// replacements apart and the source unchanged.
func (res *Result) filterImageHTMLOverlaps() {
	if len(res.ImageInlines) == 0 || len(res.HTMLInlines) == 0 {
		return
	}
	keptHTML := res.HTMLInlines[:0]
	for _, hi := range res.HTMLInlines {
		insideImage := false
		for _, ii := range res.ImageInlines {
			if ii.Start <= hi.Start && hi.End <= ii.End {
				insideImage = true
				break
			}
		}
		if !insideImage {
			keptHTML = append(keptHTML, hi)
		}
	}
	res.HTMLInlines = keptHTML
	dropped := make(map[markdown.Range]bool)
	keptImage := res.ImageInlines[:0]
	for _, ii := range res.ImageInlines {
		insideHTML := false
		for _, hi := range res.HTMLInlines {
			if hi.Start <= ii.Start && ii.End <= hi.End {
				insideHTML = true
				break
			}
		}
		if insideHTML {
			dropped[markdown.Range{Start: ii.Start, End: ii.End}] = true
			continue
		}
		keptImage = append(keptImage, ii)
	}
	res.ImageInlines = keptImage
	if len(dropped) == 0 {
		return
	}
	kept := res.Replacements[:0]
	for _, r := range res.Replacements {
		if dropped[markdown.Range{Start: r.Start, End: r.End}] {
			continue
		}
		kept = append(kept, r)
	}
	res.Replacements = kept
}

// suppressRevealedDiagramMarks drops the parent constructs a revealed Mermaid
// block contains. While the block's source shows, a quote's bar, a list
// bullet's dot or a task's check box drawn over its fence would contradict the
// bytes exactly as written; the projection must hand the block back untouched.
// A hidden block needs no such pass: its whole-range replacement already
// wins over the markers it covers.
func (res *Result) suppressRevealedDiagramMarks() {
	var revealed []markdown.Range
	for _, d := range res.Diagrams {
		if d.Revealed {
			revealed = append(revealed, markdown.Range{Start: d.Start, End: d.End})
		}
	}
	if len(revealed) == 0 {
		return
	}
	kept := res.Replacements[:0]
	for _, r := range res.Replacements {
		if !overlapsAny(revealed, r.Start, r.End) {
			kept = append(kept, r)
		}
	}
	res.Replacements = kept
	bars := res.QuoteBars[:0]
	for _, b := range res.QuoteBars {
		if !overlapsAny(revealed, b.Start, b.End) {
			bars = append(bars, b)
		}
	}
	res.QuoteBars = bars
	boxes := res.TaskBoxes[:0]
	for _, b := range res.TaskBoxes {
		if !overlapsAny(revealed, b.Start, b.End) {
			boxes = append(boxes, b)
		}
	}
	res.TaskBoxes = boxes
}

// overlapsAny reports whether start..end meets any of the ranges.
func overlapsAny(ranges []markdown.Range, start, end int) bool {
	for _, r := range ranges {
		if start < r.End && end > r.Start {
			return true
		}
	}
	return false
}

// mathBlock describes a display math block, and reports false when it must
// stay source: an empty formula, an unclosed block, or a closing line at EOF
// with no trailing newline (MyGo cannot hide an unterminated final line, and
// appending one would rewrite the source).
func mathBlock(doc *markdown.Doc, n markdown.Node, sels []Selection) (MathBlock, bool) {
	if n.Open || strings.TrimSpace(n.Code) == "" {
		return MathBlock{}, false
	}
	first := doc.LineOf(n.Start)
	last := doc.LineOf(max(n.Start, n.End-1))
	if n.End <= doc.LineEnd(last) {
		return MathBlock{}, false
	}
	start := doc.LineStart(first)
	end := min(doc.LineEnd(last)+1, len(doc.Src()))
	if end <= start {
		return MathBlock{}, false
	}
	return MathBlock{
		Line:     first,
		First:    first,
		Last:     last,
		Start:    start,
		End:      end,
		Code:     n.Code,
		Revealed: linesRevealed(doc, first, last, sels),
	}, true
}

// diagramBlock describes a Mermaid block, and reports false when the block
// must stay source. An empty block has nothing to draw. A block whose last
// line has no line ending cannot be hidden by an empty replacement: MyGo's
// editor (ui/editor/replace.go replacedLines, v1.0.0-beta.14) hides lines up
// to LineOf(End)-1, and LineOf(len(src)) on an unterminated final line is that
// line itself, so the closing fence would stay visible below the diagram.
// The parser wrapper does parse the block (Node.Open false); only the editor
// line-hiding rule blocks the preview. MyGo exposes no public API to hide an
// unterminated final line, and appending a newline to the source to make it
// hideable is forbidden, so the block stays source instead. See the projection
// and shell EOF tests and the ADR 0018 amendment.
func diagramBlock(doc *markdown.Doc, n markdown.Node, sels []Selection) (Diagram, bool) {
	if strings.TrimSpace(n.Code) == "" {
		return Diagram{}, false
	}
	src := doc.Src()
	first := doc.LineOf(n.Start)
	last := doc.LineOf(max(n.Start, n.End-1))
	revealLast := last
	end := min(doc.LineEnd(last)+1, len(src))
	if n.Open {
		// An open fence owns every line to the end of the source. Its last
		// code line must end with a line ending for the whole range to hide.
		if doc.LineEnd(last) >= len(src) {
			return Diagram{}, false
		}
		end = len(src)
		revealLast = doc.LineOf(len(src))
	} else if end <= doc.LineEnd(last) {
		return Diagram{}, false
	}
	start := doc.LineStart(first)
	if end <= start {
		return Diagram{}, false
	}
	return Diagram{
		Line:      first,
		First:     first,
		Last:      last,
		Start:     start,
		End:       end,
		CodeStart: n.InnerStart,
		CodeEnd:   n.InnerEnd,
		Lang:      n.Lang,
		Code:      n.Code,
		Revealed:  linesRevealed(doc, first, revealLast, sels),
	}, true
}

// quoteBars appends one bar per prefix of a quote. All bars of one quote share
// the leftmost prefix column: a line whose prefix is indented further hides
// the extra spaces with its bar, so the bars line up. A bar on a list item's
// continuation line also pads the spaces before it to the displayed width of
// the item's marker, so the bullet and the continuation line put their bars at
// the same x.
func (res *Result) quoteBars(doc *markdown.Doc, n markdown.Node) {
	first := doc.LineOf(n.Start)
	canonical := -1
	for _, m := range n.Markers {
		line := doc.LineOf(m.Start)
		col := m.Start - doc.LineStart(line)
		if canonical < 0 || col < canonical {
			canonical = col
		}
	}
	pad := quotePad(doc, n, first)
	for _, m := range n.Markers {
		line := doc.LineOf(m.Start)
		lineStart := doc.LineStart(line)
		prefix := doc.Src()[lineStart:m.Start]
		start := m.Start
		// A prefix that is only indentation may be shortened from the left
		// to the quote's leftmost column. A list item's marker stays as it
		// is: its bullet replacement is a construct of its own.
		if onlySpaces(prefix) {
			if c := lineStart + canonical; c < start {
				start = c
			}
		}
		if line != first && pad != "" && start > lineStart &&
			onlySpaces(doc.Src()[lineStart:start]) {
			res.Replacements = append(res.Replacements, Replacement{
				Start: lineStart, End: start, Text: pad, Invisible: true,
			})
		}
		res.QuoteBars = append(res.QuoteBars, QuoteBar{Start: start, End: m.End, Alert: n.Alert})
	}
}

// quotePad is the text that holds the width of a list item's marker before a
// quote bar on the item's continuation lines: the item's leading spaces, its
// marker as the preview draws it, and any spaces between the marker and the
// quote. It is empty for a quote that does not start a list item, or starts
// one with a check box, whose displayed width needs its own control.
func quotePad(doc *markdown.Doc, n markdown.Node, first int) string {
	it, ok := doc.ItemAt(first)
	if !ok || it.Task {
		return ""
	}
	lineStart := doc.LineStart(first)
	marker := -1
	for _, m := range n.Markers {
		if doc.LineOf(m.Start) == first {
			marker = m.Start
			break
		}
	}
	if marker < lineStart {
		return ""
	}
	prefix := doc.Src()[lineStart:marker]
	rel, end := it.Start-lineStart, it.ContentStart-lineStart
	if rel < 0 || rel >= end || end > len(prefix) {
		return ""
	}
	display := "• "
	if it.Ordered {
		display = it.Marker
	}
	return prefix[:rel] + display + prefix[end:]
}

// onlySpaces reports whether s holds spaces or tabs alone.
func onlySpaces(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] != ' ' && s[i] != '\t' {
			return false
		}
	}
	return true
}

// replacementText is what a construct shows in place of its markers: a
// bullet's dot. A heading, a setext underline, a fence, a table, a task's box
// and a quote's bar draw nothing here; the shell draws those another way.
func replacementText(n markdown.Node) string {
	switch n.Kind {
	case markdown.Bullet:
		return "• "
	case markdown.Entity:
		return n.Text
	}
	return ""
}

// filterDescriptors drops the quote bars and task boxes that overlap a text
// replacement or one another, so a construct that hides a whole line, as a
// rule, a table, a fence, a setext underline or a definition does, still wins
// and the editor never receives two entries for the same bytes.
func (res *Result) filterDescriptors() {
	if len(res.QuoteBars) == 0 && len(res.TaskBoxes) == 0 {
		return
	}
	type descriptor struct {
		start, end int
		bar, box   int // the index in QuoteBars or TaskBoxes, -1 for the other
	}
	ds := make([]descriptor, 0, len(res.QuoteBars)+len(res.TaskBoxes))
	for i, b := range res.QuoteBars {
		ds = append(ds, descriptor{start: b.Start, end: b.End, bar: i, box: -1})
	}
	for i, b := range res.TaskBoxes {
		ds = append(ds, descriptor{start: b.Start, end: b.End, bar: -1, box: i})
	}
	sort.SliceStable(ds, func(i, j int) bool {
		if ds[i].start != ds[j].start {
			return ds[i].start < ds[j].start
		}
		return ds[i].end > ds[j].end
	})
	bars := make([]QuoteBar, 0, len(res.QuoteBars))
	boxes := make([]TaskBox, 0, len(res.TaskBoxes))
	keptEnd := -1
	for _, d := range ds {
		if d.start >= d.end || d.start < keptEnd {
			continue
		}
		if overlapsReplacement(res.Replacements, d.start, d.end) {
			continue
		}
		keptEnd = d.end
		if d.bar >= 0 {
			bars = append(bars, res.QuoteBars[d.bar])
		} else {
			boxes = append(boxes, res.TaskBoxes[d.box])
		}
	}
	res.QuoteBars, res.TaskBoxes = bars, boxes
}

// overlapsReplacement reports whether start..end meets any text replacement.
// The replacements are sorted and do not overlap one another.
func overlapsReplacement(rs []Replacement, start, end int) bool {
	i := sort.Search(len(rs), func(i int) bool { return rs[i].End > start })
	return i < len(rs) && rs[i].Start < end
}

// paragraphIsBlockImage reports whether a paragraph is itself a block image,
// so a right-aligned image never flows another picture beside itself.
func paragraphIsBlockImage(doc *markdown.Doc, p markdown.Paragraph) bool {
	for _, n := range doc.Nodes() {
		if n.Kind == markdown.Image && n.ImageBlock && n.Line == p.First {
			return true
		}
	}
	return false
}

// linkLabelRange returns the link node's visible label bytes, excluding the
// hidden delimiters and destination. Autolinks and bare URLs carry their own
// markers or none; a marker touching the node boundary is its delimiter.
func linkLabelRange(n markdown.Node) (markdown.Range, bool) {
	start, end := n.Start, n.End
	for _, m := range n.Markers {
		if m.Start <= start && m.End > start {
			start = m.End
		}
		if m.End >= end && m.Start < end {
			end = m.Start
		}
	}
	if start < end {
		return markdown.Range{Start: start, End: end}, true
	}
	return markdown.Range{}, false
}

// styleOf maps an inline node kind to the face it draws, or 0 when the kind
// has no face. A heading is drawn by its line's style instead, and a bullet
// has no face.
func styleOf(k markdown.Kind) Style {
	switch k {
	case markdown.Strong:
		return Bold
	case markdown.Emphasis:
		return Italic
	case markdown.Strikethrough:
		return Strikethrough
	case markdown.Underline:
		return Underline
	case markdown.Code:
		return Code
	}
	return 0
}

// resolveRuns cuts overlapping runs into non-overlapping ones and combines
// the faces of every run covering an interval, so "***a***" is bold and
// italic, "~~**a**~~" is bold and struck and bold/italic/strikethrough compose
// with a code span too.
func resolveRuns(runs []Run) []Run {
	if len(runs) == 0 {
		return nil
	}
	bounds := make([]int, 0, len(runs)*2)
	for _, r := range runs {
		bounds = append(bounds, r.Start, r.End)
	}
	sort.Ints(bounds)
	// Sweep the boundaries with the runs that cover the current interval
	// active, instead of scanning every run per interval: a 1 MB document
	// with a face per paragraph made the old scan quadratic.
	byStart := make([]int, len(runs))
	for i := range byStart {
		byStart[i] = i
	}
	sort.SliceStable(byStart, func(i, j int) bool {
		return runs[byStart[i]].Start < runs[byStart[j]].Start
	})
	var out []Run
	var active []int
	next := 0
	for i := 0; i+1 < len(bounds); i++ {
		a, b := bounds[i], bounds[i+1]
		if a == b {
			continue
		}
		for next < len(byStart) && runs[byStart[next]].Start <= a {
			active = append(active, byStart[next])
			next++
		}
		kept := active[:0]
		for _, r := range active {
			if runs[r].End > a {
				kept = append(kept, r)
			}
		}
		active = kept
		var style Style
		for _, r := range active {
			if runs[r].Start <= a && runs[r].End >= b {
				style |= runs[r].Style
			}
		}
		if style == 0 {
			continue
		}
		if n := len(out); n > 0 && out[n-1].End == a && out[n-1].Style == style {
			out[n-1].End = b
			continue
		}
		out = append(out, Run{Start: a, End: b, Style: style})
	}
	return out
}

func revealed(doc *markdown.Doc, n markdown.Node, sels []Selection, mode Mode) bool {
	// A heading prefix is a line construct (ADR 0004): reveal it with the
	// caret anywhere on its line, including after the trailing space of an
	// empty heading, which the parsed node's End does not include.
	if n.Kind == markdown.Heading && lineRevealed(doc, n.Line, sels) {
		return true
	}
	for _, s := range sels {
		switch mode {
		case RevealSpan:
			if n.Kind == markdown.TableBlock {
				// A table is edited cell by cell in its grid, not by turning
				// into source: a caret resting at its start or end (as the
				// initial caret of a document that begins with a table) does
				// not reveal it.
				if s.Start() < n.End && s.End() > n.Start {
					return true
				}
				continue
			}
			if s.Start() <= n.End && s.End() >= n.Start {
				return true
			}
		case RevealBlock:
			if s.Start() <= n.BlockEnd && s.End() >= n.BlockStart {
				return true
			}
		case RevealLine:
			first, last := doc.LineOf(s.Start()), doc.LineOf(s.End())
			if n.Line >= first && n.Line <= last {
				return true
			}
		}
	}
	return false
}

// lineRevealed reports whether a selection touches a line: a block image is a
// line construct, revealed from anywhere on its line as a heading is.
func lineRevealed(doc *markdown.Doc, line int, sels []Selection) bool {
	for _, s := range sels {
		if line >= doc.LineOf(s.Start()) && line <= doc.LineOf(s.End()) {
			return true
		}
	}
	return false
}

// linesRevealed reports whether a selection touches any line from first to
// last, boundaries included. A comment block hides whole lines, so its reveal
// is line-granular like a block image's.
func linesRevealed(doc *markdown.Doc, first, last int, sels []Selection) bool {
	if last < first {
		return false
	}
	start, end := doc.LineStart(first), doc.LineEnd(last)
	for _, s := range sels {
		if s.Start() <= end && s.End() >= start {
			return true
		}
	}
	return false
}
