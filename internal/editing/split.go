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
// fence line, a new empty paragraph is opened after the block.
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

	// A list item's line: split into two items with the same container/marker
	// prefix, advancing an ordered marker's number.
	if it, ok := doc.ItemAt(line); ok && caret >= it.ContentStart && caret <= it.LineEnd {
		prefix := src[lineStart:it.Start] + nextItemMarker(it)
		ins := "\n\n" + prefix
		edit := editor.Edit{Start: caret, End: caret, Text: ins}
		at := caret + len(ins)
		return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
	}

	quotePrefix := quotePrefixAt(doc, line)

	// The end of the line: open an empty paragraph line after this block's
	// line (the default block-end case for paragraphs and quotes).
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

	// A quote line splits into two quote blocks: blank line then the same
	// quote prefix for the second block.
	if quotePrefix != "" && caret >= lineStart+len(quotePrefix) {
		ins := "\n\n" + quotePrefix
		edit := editor.Edit{Start: caret, End: caret, Text: ins}
		at := caret + len(ins)
		return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
	}

	// An ATX heading keeps its hashes on both sides.
	if prefix, contentStart, ok := headingPrefixAt(doc, line); ok && caret >= contentStart {
		ins := "\n\n" + prefix
		edit := editor.Edit{Start: caret, End: caret, Text: ins}
		at := caret + len(ins)
		return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
	}

	if caret <= lineStart {
		return nil, sel, false
	}
	// A paragraph (or other plain block): a blank line separates the two
	// paragraphs.
	edit := editor.Edit{Start: caret, End: caret, Text: "\n\n"}
	at := caret + 2
	return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
}

func splitsHiddenBlock(doc *markdown.Doc, line int) bool {
	for _, n := range doc.Nodes() {
		switch n.Kind {
		case markdown.TableBlock, markdown.ThematicBreak, markdown.HTMLBlock:
			if doc.LineOf(n.Start) <= line && line <= doc.LineOf(max(n.Start, n.End-1)) {
				return true
			}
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
		last := first
		if len(n.Markers) > 1 {
			last = doc.LineOf(n.Markers[len(n.Markers)-1].Start)
		}
		start := doc.LineStart(first)
		end := len(doc.Src())
		if len(n.Markers) > 1 {
			end = min(doc.LineEnd(last)+1, len(doc.Src()))
		}
		if caret >= start && caret <= end {
			return n, true
		}
	}
	return markdown.Node{}, false
}

// paragraphAfter returns the edit that opens an empty paragraph line after
// the line starting at pos (or at the end of the source), leaving the caret
// where typing starts the new paragraph with blank lines on both sides where
// needed. If a blank separator already starts at pos, one more newline keeps
// the new paragraph separate from the text after it.
func paragraphAfter(pos int, src string) (editor.Edit, editor.Selection) {
	if pos == len(src) {
		if pos > 0 && src[pos-1] == '\n' {
			return editor.Edit{Start: pos, End: pos, Text: "\n"}, editor.Selection{Anchor: pos, Head: pos}
		}
		return editor.Edit{Start: pos, End: pos, Text: "\n\n"}, editor.Selection{Anchor: pos + 1, Head: pos + 1}
	}
	if src[pos] == '\n' {
		return editor.Edit{Start: pos, End: pos, Text: "\n"}, editor.Selection{Anchor: pos, Head: pos}
	}
	return editor.Edit{Start: pos, End: pos, Text: "\n\n"}, editor.Selection{Anchor: pos, Head: pos}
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
	line := doc.LineOf(caret)
	if line == openLine || (closed && line == closeLine) {
		e, s := paragraphAfter(blockEnd, src)
		return []editor.Edit{e}, s, true
	}
	if len(n.CodeLines) == 0 {
		e, s := paragraphAfter(blockEnd, src)
		return []editor.Edit{e}, s, true
	}
	firstContent := doc.LineOf(n.CodeLines[0])
	lastContent := firstContent + len(n.CodeLines) - 1
	if line < firstContent || line > lastContent {
		e, s := paragraphAfter(blockEnd, src)
		return []editor.Edit{e}, s, true
	}
	k := line - firstContent
	contentStart := n.CodeLines[k]
	lineStart, lineEnd := doc.LineStart(line), doc.LineTextEnd(line)
	if caret < contentStart || caret > lineEnd {
		return nil, editor.Selection{}, false
	}
	// At the end of the block's last content line, or its last line's end:
	// open a new paragraph after the whole code block.
	if caret == lineEnd && line == lastContent {
		e, s := paragraphAfter(blockEnd, src)
		return []editor.Edit{e}, s, true
	}
	// On a fence or at the very end, open an empty paragraph after.
	if caret >= blockEnd {
		e, s := paragraphAfter(blockEnd, src)
		return []editor.Edit{e}, s, true
	}
	if caret == contentStart || caret == lineEnd {
		return nil, editor.Selection{}, false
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
	fencePrefix := openText[:fenceIdx]
	openRest := openText[fenceIdx:]
	closeRest := strings.Repeat(string(fenceCh), run)
	contentPrefix := src[lineStart:contentStart]
	ins := "\n" + fencePrefix + closeRest + "\n" + fencePrefix + openRest + "\n" + contentPrefix
	edit := editor.Edit{Start: caret, End: caret, Text: ins}
	at := caret + len(ins)
	return []editor.Edit{edit}, editor.Selection{Anchor: at, Head: at}, true
}

func quotePrefixAt(doc *markdown.Doc, line int) string {
	lineStart, lineEnd := doc.LineStart(line), doc.LineTextEnd(line)
	end := lineStart
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Quote {
			continue
		}
		for _, m := range n.Markers {
			if doc.LineOf(m.Start) == line && m.End > end && m.End <= lineEnd {
				end = m.End
			}
		}
	}
	return doc.Src()[lineStart:end]
}

func headingPrefixAt(doc *markdown.Doc, line int) (prefix string, contentStart int, ok bool) {
	hasHeading := false
	for _, n := range doc.Nodes() {
		if n.Kind == markdown.Heading && n.Line == line && !n.Setext {
			hasHeading = true
			break
		}
	}
	if !hasHeading {
		return "", 0, false
	}
	start, end := doc.LineStart(line), doc.LineTextEnd(line)
	text := doc.Src()[start:end]
	i := 0
	for i < len(text) && text[i] == ' ' && i < 4 {
		i++
	}
	hashes := i
	for i < len(text) && text[i] == '#' {
		i++
	}
	if i-hashes < 1 || i-hashes > 6 {
		return "", 0, false
	}
	for i < len(text) && (text[i] == ' ' || text[i] == '\t') {
		i++
	}
	if i >= len(text) {
		return "", 0, false
	}
	return text[:i], start + i, true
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
