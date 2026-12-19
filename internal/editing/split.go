package editing

import (
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

// SplitBlock implements Cmd/Ctrl+Enter inside the block holding an empty
// caret: it returns one source edit that splits the block at the caret and
// the selection for the start of the second block (or the new empty paragraph).
// Fenced code closes its old fence and reopens with the same fence and info
// string; paragraphs, quotes, headings and list items repeat their structural
// prefix so the second block keeps its type. At the end of a block or on a
// fence line, a new empty paragraph is opened after the block. A caret inside
// a structural marker, an underline, a closing hash run or a container prefix
// is refused rather than corrupting the source.
func SplitBlock(doc *markdown.Doc, sel editor.Selection) ([]editor.Edit, editor.Selection, bool) {
	if doc == nil || !sel.Empty() || sel.Head < 0 || sel.Head > len(doc.Src()) {
		return nil, sel, false
	}
	caret := sel.Head
	src := doc.Src()

	// A caret inside a fenced code block (fence lines or content).
	if n, ok := codeBlockAt(doc, caret); ok {
		return splitCodeBlock(doc, n, caret)
	}

	line := doc.LineOf(caret)
	lineStart, lineEnd := doc.LineStart(line), doc.LineTextEnd(line)
	if lineStart == lineEnd && caret == lineStart {
		// An empty line already is a paragraph gap; let the editor's default
		// newline behaviour handle it.
		return nil, sel, false
	}
	if splitsHiddenBlock(doc, line) {
		return nil, sel, false
	}

	// A setext heading spans its title line and its underline line: never
	// insert inside either half's markers.
	if _, _, ok := setextAt(doc, line); ok {
		return splitSetext(doc, caret)
	}

	// A list item's line: split into two items with the same container/marker
	// prefix, advancing an ordered marker's number and keeping an inner
	// heading's marker and container prefixes.
	if _, ok := doc.ItemAt(line); ok {
		ctx, ok := splitLineContext(doc, line)
		if !ok || caret < ctx.contentStart {
			return nil, sel, false
		}
		if caret > ctx.contentEnd && caret != lineEnd {
			return nil, sel, false
		}
		ins := "\n\n" + ctx.prefix
		edit := editor.Edit{Start: caret, End: caret, Text: ins}
		at := caret + len(ins)
		return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
	}

	// The end of a line: open an empty paragraph line after this block.
	if caret == lineEnd {
		pos := lineEnd
		ins := "\n\n"
		if pos < len(src) && src[pos] == '\n' {
			pos++
			ins = "\n"
		}
		edit := editor.Edit{Start: pos, End: pos, Text: ins}
		at := pos
		if ins == "\n\n" {
			at = pos + 1
		}
		return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
	}

	ctx, ok := splitLineContext(doc, line)
	if !ok || caret < ctx.contentStart {
		return nil, sel, false
	}
	if caret > ctx.contentEnd {
		return nil, sel, false
	}
	if ctx.contentStart == lineStart && caret == lineStart {
		return nil, sel, false
	}
	// A paragraph, quote or heading: a blank line separates the two blocks
	// and the second block repeats the structural prefix before the content.
	ins := "\n\n" + ctx.prefix
	edit := editor.Edit{Start: caret, End: caret, Text: ins}
	at := caret + len(ins)
	return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
}

func splitsHiddenBlock(doc *markdown.Doc, line int) bool {
	for _, n := range doc.Nodes() {
		switch n.Kind {
		case markdown.TableBlock, markdown.ThematicBreak, markdown.HTMLBlock:
			if doc.LineOf(n.Start) <= line && line <= doc.LineOf(max(n.Start, n.End-1)) {
				return true
			}
		case markdown.Definition:
			if doc.LineOf(n.Start) <= line && line <= doc.LineOf(max(n.Start, n.End-1)) {
				return true
			}
		case markdown.HTMLComment:
			if n.Block && doc.LineOf(n.Start) <= line && line <= doc.LineOf(max(n.Start, n.End-1)) {
				return true
			}
		}
	}
	for _, r := range doc.IndentedCodeRanges() {
		if doc.LineOf(r.Start) <= line && line <= doc.LineOf(max(r.Start, r.End-1)) {
			return true
		}
	}
	return false
}

func codeBlockAt(doc *markdown.Doc, caret int) (markdown.Node, bool) {
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.CodeBlock || len(n.Markers) == 0 {
			continue
		}
		first := doc.LineOf(n.Markers[0].Start)
		start := doc.LineStart(first)
		closed := len(n.Markers) > 1
		if !closed {
			if caret >= start && caret <= len(doc.Src()) {
				return n, true
			}
			continue
		}
		last := doc.LineOf(n.Markers[len(n.Markers)-1].Start)
		if caret >= start && doc.LineOf(caret) <= last {
			return n, true
		}
	}
	return markdown.Node{}, false
}

// paragraphAfter returns the edit that opens an empty paragraph line after
// the line starting at pos (or at the end of the source), leaving the caret
// where typing starts the new paragraph with blank lines on both sides where
// needed. prefix is the container prefix repeated on the new line, so a block
// inside a quote or list keeps its container; empty for a top-level block.
func paragraphAfter(pos int, src, prefix string) (editor.Edit, editor.Selection) {
	if pos == len(src) {
		if pos > 0 && src[pos-1] == '\n' {
			return editor.Edit{Start: pos, End: pos, Text: prefix + "\n"},
				editor.Selection{Anchor: pos + len(prefix), Head: pos + len(prefix)}
		}
		at := pos + 1 + len(prefix)
		return editor.Edit{Start: pos, End: pos, Text: "\n" + prefix + "\n"},
			editor.Selection{Anchor: at, Head: at}
	}
	if src[pos] == '\n' {
		at := pos + len(prefix)
		return editor.Edit{Start: pos, End: pos, Text: prefix + "\n"},
			editor.Selection{Anchor: at, Head: at}
	}
	at := pos + len(prefix)
	return editor.Edit{Start: pos, End: pos, Text: prefix + "\n" + prefix + "\n"},
		editor.Selection{Anchor: at, Head: at}
}

func splitCodeBlock(doc *markdown.Doc, n markdown.Node, caret int) ([]editor.Edit, editor.Selection, bool) {
	src := doc.Src()
	openLine := doc.LineOf(n.Markers[0].Start)
	openStart, openEnd := doc.LineStart(openLine), doc.LineTextEnd(openLine)
	closed := len(n.Markers) > 1
	closeLine := -1
	blockEnd := len(src)
	if closed {
		closeLine = doc.LineOf(n.Markers[len(n.Markers)-1].Start)
		blockEnd = min(doc.LineEnd(closeLine)+1, len(src))
	}
	openText := src[openStart:openEnd]
	fenceIdx := strings.IndexAny(openText, "`~")
	if fenceIdx < 0 {
		return nil, editor.Selection{}, false
	}
	fenceCh := openText[fenceIdx]
	run := 0
	for fenceIdx+run < len(openText) && openText[fenceIdx+run] == fenceCh {
		run++
	}
	if run < 3 {
		return nil, editor.Selection{}, false
	}
	openRest := openText[fenceIdx:]
	closeRest := strings.Repeat(string(fenceCh), run)
	containerPrefix := codeBlockContainerPrefix(doc, n, closed, openLine, closeLine)

	line := doc.LineOf(caret)
	if line == openLine || (closed && line == closeLine) {
		if !closed {
			return openCodeParagraph(src, containerPrefix, closeRest)
		}
		e, s := paragraphAfter(blockEnd, src, containerPrefix)
		return []editor.Edit{e}, s, true
	}
	if len(n.CodeLines) == 0 {
		if !closed {
			return openCodeParagraph(src, containerPrefix, closeRest)
		}
		e, s := paragraphAfter(blockEnd, src, containerPrefix)
		return []editor.Edit{e}, s, true
	}
	firstContent := doc.LineOf(n.CodeLines[0])
	lastContent := firstContent + len(n.CodeLines) - 1
	if line < firstContent || line > lastContent {
		if !closed {
			return openCodeParagraph(src, containerPrefix, closeRest)
		}
		e, s := paragraphAfter(blockEnd, src, containerPrefix)
		return []editor.Edit{e}, s, true
	}
	k := line - firstContent
	contentStart := n.CodeLines[k]
	lineEnd := doc.LineTextEnd(line)
	if caret < contentStart || caret > lineEnd {
		return nil, editor.Selection{}, false
	}
	// At the end of the block's last content line, or its last line's end:
	// open a new paragraph after the whole code block.
	if caret == lineEnd && line == lastContent {
		if !closed {
			return openCodeParagraph(src, containerPrefix, closeRest)
		}
		e, s := paragraphAfter(blockEnd, src, containerPrefix)
		return []editor.Edit{e}, s, true
	}
	if caret == contentStart || caret == lineEnd {
		return nil, editor.Selection{}, false
	}
	// The continuation prefix of the content line aligns the closing and
	// reopening fences inside the same quote or list item.
	lineStart := doc.LineStart(line)
	contentPrefix := src[lineStart:contentStart]
	ins := "\n" + contentPrefix + closeRest + "\n" + contentPrefix + openRest + "\n" + contentPrefix
	edit := editor.Edit{Start: caret, End: caret, Text: ins}
	at := caret + len(ins)
	return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
}

// openCodeParagraph appends a closing fence for an open block and then opens
// an empty paragraph inside the same container.
func openCodeParagraph(src, prefix, closeRest string) ([]editor.Edit, editor.Selection, bool) {
	lead := ""
	if len(src) == 0 || src[len(src)-1] != '\n' {
		lead = "\n"
	}
	closeLine := prefix + closeRest + "\n"
	text := lead + closeLine + prefix + "\n"
	at := len(src) + len(lead) + len(closeLine) + len(prefix)
	return []editor.Edit{{Start: len(src), End: len(src), Text: text}},
		editor.Selection{Anchor: at, Head: at}, true
}

// codeBlockContainerPrefix repeats the quote/list prefix of the code block's
// fence or code lines, without the fence itself.
func codeBlockContainerPrefix(doc *markdown.Doc, n markdown.Node, closed bool, openLine, closeLine int) string {
	src := doc.Src()
	if closed && closeLine >= 0 {
		lineStart, lineEnd := doc.LineStart(closeLine), doc.LineTextEnd(closeLine)
		text := src[lineStart:lineEnd]
		if i := strings.IndexAny(text, "`~"); i >= 0 {
			return text[:i]
		}
		return ""
	}
	if len(n.CodeLines) > 0 {
		off := n.CodeLines[0]
		line := doc.LineOf(off)
		lineStart := doc.LineStart(line)
		if off >= lineStart && off <= len(src) {
			return src[lineStart:off]
		}
	}
	openStart, openEnd := doc.LineStart(openLine), doc.LineTextEnd(openLine)
	text := src[openStart:openEnd]
	I := strings.IndexAny(text, "`~")
	if I < 0 {
		I = len(text)
	}
	prefix := text[:I]
	if it, ok := doc.ItemAt(openLine); ok {
		rs, re := it.Start-openStart, it.ContentStart-openStart
		if rs >= 0 && rs <= re && re <= len(prefix) {
			prefix = prefix[:rs] + strings.Repeat(" ", re-rs) + prefix[re:]
		}
	}
	return prefix
}

func setextAt(doc *markdown.Doc, line int) (markdown.Node, int, bool) {
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Heading || !n.Setext || len(n.Markers) == 0 {
			continue
		}
		ul := doc.LineOf(n.Markers[len(n.Markers)-1].Start)
		if line >= n.Line && line <= ul {
			return n, ul, true
		}
	}
	return markdown.Node{}, 0, false
}

func splitSetext(doc *markdown.Doc, caret int) ([]editor.Edit, editor.Selection, bool) {
	src := doc.Src()
	line := doc.LineOf(caret)
	n, ul, ok := setextAt(doc, line)
	if !ok {
		return nil, editor.Selection{}, false
	}
	titleLine := n.Line
	titleStart, titleEnd := doc.LineStart(titleLine), doc.LineTextEnd(titleLine)
	ulStart, ulEnd := doc.LineStart(ul), doc.LineTextEnd(ul)
	ulLineEnd := doc.LineEnd(ul)
	blockEnd := min(ulLineEnd+1, len(src))
	prefix := setextContainerPrefix(src, ulStart, ulEnd)

	if line == ul {
		if caret == ulEnd {
			e, s := paragraphAfter(blockEnd, src, prefix)
			return []editor.Edit{e}, s, true
		}
		return nil, editor.Selection{}, false
	}
	if caret < n.Start || caret > titleEnd {
		return nil, editor.Selection{}, false
	}
	if ul != titleLine+1 {
		// A multi-line title: only its last line's end can open the
		// paragraph after the whole heading without cutting its marker.
		if line == ul-1 && caret == titleEnd {
			e, s := paragraphAfter(blockEnd, src, prefix)
			return []editor.Edit{e}, s, true
		}
		return nil, editor.Selection{}, false
	}
	if caret == titleEnd {
		e, s := paragraphAfter(blockEnd, src, prefix)
		return []editor.Edit{e}, s, true
	}
	if caret <= n.Start {
		return nil, editor.Selection{}, false
	}
	ulText := src[ulStart:ulEnd]
	second := src[titleStart:n.Start]
	if it, ok := doc.ItemAt(titleLine); ok {
		relStart, relEnd := it.Start-titleStart, it.ContentStart-titleStart
		if relStart < 0 || relStart > relEnd || relEnd > len(second) {
			return nil, editor.Selection{}, false
		}
		next := nextItemMarker(it)
		if len(next) != relEnd-relStart {
			return nil, editor.Selection{}, false
		}
		second = second[:relStart] + next + second[relEnd:]
	}
	ins := "\n" + ulText + "\n\n" + second
	edit := editor.Edit{Start: caret, End: caret, Text: ins}
	at := caret + len(ins)
	return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
}

func setextContainerPrefix(src string, start, end int) string {
	if start < 0 || end > len(src) || start > end {
		return ""
	}
	text := src[start:end]
	if i := strings.IndexAny(text, "=-"); i >= 0 {
		return text[:i]
	}
	return ""
}

type splitLineInfo struct {
	prefix       string
	contentStart int
	contentEnd   int
}

func splitLineContext(doc *markdown.Doc, line int) (splitLineInfo, bool) {
	src := doc.Src()
	lineStart, lineEnd := doc.LineStart(line), doc.LineTextEnd(line)
	if lineStart < 0 || lineEnd < lineStart || lineEnd > len(src) {
		return splitLineInfo{}, false
	}
	var heading *markdown.Node
	for _, n := range doc.Nodes() {
		if n.Kind == markdown.Heading && !n.Setext && n.Line == line {
			copy := n
			heading = &copy
			break
		}
	}
	quoteEnd := lineStart
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Quote {
			continue
		}
		for _, m := range n.Markers {
			if doc.LineOf(m.Start) == line && m.End > quoteEnd && m.End <= lineEnd {
				quoteEnd = m.End
			}
		}
	}
	contentStart := lineStart
	contentEnd := lineEnd
	if heading != nil {
		if len(heading.Markers) == 0 {
			return splitLineInfo{}, false
		}
		open := heading.Markers[0]
		if open.Start < lineStart || open.End > lineEnd {
			return splitLineInfo{}, false
		}
		contentStart = open.End
		if len(heading.Markers) > 1 {
			closing := heading.Markers[len(heading.Markers)-1]
			if closing.Start >= contentStart && closing.Start <= lineEnd {
				contentEnd = closing.Start
			}
		}
	} else if quoteEnd > lineStart {
		contentStart = quoteEnd
	}
	if it, ok := doc.ItemAt(line); ok {
		if it.Start < lineStart || it.ContentStart < it.Start || it.ContentStart > lineEnd {
			return splitLineInfo{}, false
		}
		if it.ContentStart > contentStart {
			contentStart = it.ContentStart
		}
	}
	if contentStart < lineStart || contentStart > lineEnd || contentEnd < contentStart {
		return splitLineInfo{}, false
	}
	rawPrefix := src[lineStart:contentStart]
	prefix := rawPrefix
	if it, ok := doc.ItemAt(line); ok {
		relStart, relEnd := it.Start-lineStart, it.ContentStart-lineStart
		if relStart < 0 || relStart > relEnd || relEnd > len(rawPrefix) {
			return splitLineInfo{}, false
		}
		prefix = rawPrefix[:relStart] + nextItemMarker(it) + rawPrefix[relEnd:]
	}
	return splitLineInfo{prefix: prefix, contentStart: contentStart, contentEnd: contentEnd}, true
}

func nextItemMarker(it markdown.Item) string {
	if !it.Ordered || it.Number <= 0 {
		return it.Marker
	}
	i := 0
	for i < len(it.Marker) && it.Marker[i] >= '0' && it.Marker[i] <= '9' {
		i++
	}
	if i == 0 {
		return it.Marker
	}
	return strconv.Itoa(it.Number+1) + it.Marker[i:]
}
