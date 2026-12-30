package editing

import (
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

// editOp is one replacement of source bytes [start, end) with text.
type editOp struct {
	start, end int
	text       string
}

// mapOffset maps a source offset through sorted, non-overlapping edits.
func mapOffset(off int, edits []editOp) int {
	delta := 0
	for _, e := range edits {
		if off < e.start {
			break
		}
		if off >= e.end {
			delta += len(e.text) - (e.end - e.start)
			continue
		}
		return e.start + len(e.text) + delta
	}
	return off + delta
}

// applyEdits applies edits in one transaction and maps sel through them.
// Edits are sorted and any overlapping or duplicate edit is dropped.
func applyEdits(buf *editor.Buffer, sel editor.Selection, edits []editOp) editor.Selection {
	if len(edits) == 0 {
		return sel
	}
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].start != edits[j].start {
			return edits[i].start < edits[j].start
		}
		return edits[i].end < edits[j].end
	})
	kept := edits[:0]
	lastEnd := -1
	for _, e := range edits {
		if e.start < 0 || e.end < e.start || e.end > buf.Len() {
			continue
		}
		if e.start < lastEnd {
			continue
		}
		if e.start == e.end && e.start == lastEnd {
			// An insertion at the same point as the previous edit is fine
			// only when the previous edit was also zero-width; keep both.
			if len(kept) > 0 && kept[len(kept)-1].start == e.start && kept[len(kept)-1].end == e.start {
				kept = append(kept, e)
				continue
			}
		}
		kept = append(kept, e)
		if e.end > lastEnd {
			lastEnd = e.end
		}
	}
	edits = kept
	if len(edits) == 0 {
		return sel
	}
	anchor, head := mapOffset(sel.Anchor, edits), mapOffset(sel.Head, edits)
	buf.Transact(func() {
		for i := len(edits) - 1; i >= 0; i-- {
			e := edits[i]
			if e.start == e.end && e.text == "" {
				continue
			}
			buf.Edit(editor.Edit{Start: e.start, End: e.end, Text: e.text})
		}
	})
	return editor.Selection{Anchor: anchor, Head: head}
}

// lineTextEnd is the end of the line's text at lineStart, excluding its CR/LF.
func lineTextEnd(s string, lineStart int) int {
	if lineStart > len(s) {
		lineStart = len(s)
	}
	i := strings.IndexByte(s[lineStart:], '\n')
	end := len(s)
	if i >= 0 {
		end = lineStart + i
	}
	if end > lineStart && s[end-1] == '\r' {
		end--
	}
	return end
}

func lineStartAt(s string, off int) int {
	if off > len(s) {
		off = len(s)
	}
	if off < 0 {
		off = 0
	}
	if i := strings.LastIndexByte(s[:off], '\n'); i >= 0 {
		return i + 1
	}
	return 0
}

// nextLineStart is the start of the line after lineStart, or false at the
// last line.
// afterQuotes returns the offset after any block quote markers on the line,
// each `>` plus one optional following space, leaving the markers themselves
// in place.
func afterQuotes(s string, ls, le int) int {
	p := ls
	for {
		q := p
		for q < le && q-p < 3 && s[q] == ' ' {
			q++
		}
		if q >= le || s[q] != '>' {
			return p
		}
		p = q + 1
		if p < le && s[p] == ' ' {
			p++
		}
	}
}

// contentStart is where a list marker goes: after block quote markers and the
// line's leading spaces and tabs.
func contentStart(s string, ls, le int) int {
	p := afterQuotes(s, ls, le)
	for p < le && (s[p] == ' ' || s[p] == '\t') {
		p++
	}
	return p
}

func nextLineStart(s string, lineStart int) (int, bool) {
	i := strings.IndexByte(s[lineStart:], '\n')
	if i < 0 {
		return 0, false
	}
	return lineStart + i + 1, true
}

// selectionLineStarts returns the start offsets of the lines the selection
// touches. A selection ending exactly at the next line's start does not touch
// that next line.
func selectionLineStarts(s string, sel editor.Selection) []int {
	a, b := sel.Start(), sel.End()
	if a < 0 {
		a = 0
	}
	if a > len(s) {
		a = len(s)
	}
	if b < a {
		b = a
	}
	if b > len(s) {
		b = len(s)
	}
	lastPos := b
	if b > a && b > 0 && s[b-1] == '\n' {
		lastPos = b - 1
		if lastPos > a && s[lastPos-1] == '\r' {
			lastPos--
		}
	}
	lastPos = max(a, lastPos)
	first := lineStartAt(s, a)
	last := lineStartAt(s, lastPos)
	var starts []int
	for ls := first; ; {
		starts = append(starts, ls)
		if ls >= last {
			break
		}
		next, ok := nextLineStart(s, ls)
		if !ok || next > last {
			break
		}
		ls = next
	}
	return starts
}

// leadingIndentEnd returns the byte after up to three leading spaces.
func leadingIndentEnd(s string, ls, le int) int {
	p := ls
	for p < le && p-ls < 3 && s[p] == ' ' {
		p++
	}
	return p
}

// atxHeading reports an ATX heading prefix on line ls: hashStart is the first
// '#', prefixEnd is after the prefix and its one following space/tab when
// present, and level is 1..6 (0 means the line is not an ATX heading).
func atxHeading(s string, ls, le int) (hashStart, prefixEnd, level int) {
	p := leadingIndentEnd(s, afterQuotes(s, ls, le), le)
	hashStart = p
	for p < le && s[p] == '#' && p-hashStart < 7 {
		p++
	}
	n := p - hashStart
	if n < 1 || n > 6 {
		return ls, ls, 0
	}
	if p < le && s[p] != ' ' && s[p] != '\t' {
		return ls, ls, 0
	}
	if p < le {
		p++
	}
	return hashStart, p, n
}

// SetHeading applies an ATX heading level (0 removes the heading marker) to
// every line the selection touches, as one undo step. Leading indentation is
// preserved.
func SetHeading(buf *editor.Buffer, sel editor.Selection, level int) editor.Selection {
	if level < 0 || level > 6 {
		return sel
	}
	s := buf.String()
	var edits []editOp
	for _, ls := range selectionLineStarts(s, sel) {
		le := lineTextEnd(s, ls)
		hashStart, prefixEnd, oldLevel := atxHeading(s, ls, le)
		if level == 0 {
			if oldLevel > 0 {
				edits = append(edits, editOp{hashStart, prefixEnd, ""})
			}
			continue
		}
		marker := strings.Repeat("#", level) + " "
		if oldLevel > 0 {
			edits = append(edits, editOp{hashStart, prefixEnd, marker})
		} else {
			at := leadingIndentEnd(s, afterQuotes(s, ls, le), le)
			edits = append(edits, editOp{at, at, marker})
		}
	}
	return applyEdits(buf, sel, edits)
}

// BackspaceHeadingPrefix removes an ATX heading's opening marker when the
// caret sits at the start of its content (right after "#"s and their optional
// space), so Backspace turns a heading back into a paragraph and clears an
// empty heading instead of getting stuck on hidden markers. doc must be the
// parse of buf; lines that are not ATX headings in that parse (including code
// and HTML blocks) are left alone.
func BackspaceHeadingPrefix(buf *editor.Buffer, doc *markdown.Doc, sel editor.Selection) (editor.Selection, bool) {
	if doc == nil || !sel.Empty() {
		return sel, false
	}
	s := doc.Src()
	pos := sel.Head
	if pos <= 0 || pos > len(s) {
		return sel, false
	}
	// Cheap reject for ordinary Backspaces: an ATX prefix ends with its
	// hashes or one space/tab after them, so anything else cannot be at
	// its content start.
	i := pos
	if s[i-1] == ' ' || s[i-1] == '\t' {
		i--
	}
	if i == 0 || s[i-1] != '#' {
		return sel, false
	}
	line := doc.LineOf(pos)
	ls, le := doc.LineStart(line), doc.LineTextEnd(line)
	if ls < 0 || ls > le || le > len(s) {
		return sel, false
	}
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Heading || n.Setext || n.Line != line || len(n.Markers) == 0 {
			continue
		}
		open := n.Markers[0]
		if open.Start < ls || open.End > le || pos != open.End {
			return sel, false
		}
		closingStart, closingEnd := 0, 0
		for _, m := range n.Markers[1:] {
			if m.Start < open.End || m.End > le || m.Start >= m.End {
				continue
			}
			closingStart, closingEnd = m.Start, m.End
			break
		}
		contentEnd := le
		if closingStart < closingEnd {
			contentEnd = closingStart
		}
		// An empty heading (including a closing run of hashes) loses its
		// whole heading source on the line, so no hashes remain and another
		// Backspace cannot get stuck. Container prefixes before open.Start
		// and the line ending stay as written.
		if strings.Trim(s[open.End:contentEnd], " \t") == "" &&
			(closingStart == closingEnd || strings.Trim(s[closingEnd:le], " \t") == "") {
			return applyEdits(buf, sel, []editOp{{open.Start, le, ""}}), true
		}
		return applyEdits(buf, sel, []editOp{{open.Start, open.End, ""}}), true
	}
	return sel, false
}

// AdjustHeading changes the heading level of each touched line by one:
// increasing makes it more prominent (paragraph -> H1, H3 -> H2, H1 stays
// H1); decreasing makes it less prominent (H1 -> H2, H6 -> paragraph).
func AdjustHeading(buf *editor.Buffer, sel editor.Selection, increase bool) editor.Selection {
	s := buf.String()
	var edits []editOp
	for _, ls := range selectionLineStarts(s, sel) {
		le := lineTextEnd(s, ls)
		hashStart, prefixEnd, oldLevel := atxHeading(s, ls, le)
		level := oldLevel
		if increase {
			if oldLevel == 0 {
				level = 1
			} else if oldLevel > 1 {
				level = oldLevel - 1
			}
		} else {
			if oldLevel > 0 {
				if oldLevel < 6 {
					level = oldLevel + 1
				} else {
					level = 0
				}
			}
		}
		if level == oldLevel {
			continue
		}
		if level == 0 {
			edits = append(edits, editOp{hashStart, prefixEnd, ""})
			continue
		}
		marker := strings.Repeat("#", level) + " "
		if oldLevel > 0 {
			edits = append(edits, editOp{hashStart, prefixEnd, marker})
		} else {
			at := leadingIndentEnd(s, afterQuotes(s, ls, le), le)
			edits = append(edits, editOp{at, at, marker})
		}
	}
	return applyEdits(buf, sel, edits)
}

// quotePrefix reports a block quote marker on the line: its start (after up
// to three spaces) and length ("&gt; " or "&gt;").
func quotePrefix(s string, ls, le int) (int, int) {
	p := leadingIndentEnd(s, ls, le)
	if p >= le || s[p] != '>' {
		return -1, 0
	}
	if p+1 < le && s[p+1] == ' ' {
		return p, 2
	}
	return p, 1
}

// ToggleQuote adds a "> " prefix to every touched line, or removes one quote
// marker from each when every line already has one.
func ToggleQuote(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	s := buf.String()
	starts := selectionLineStarts(s, sel)
	allQuoted := len(starts) > 0
	for _, ls := range starts {
		if p, _ := quotePrefix(s, ls, lineTextEnd(s, ls)); p < 0 {
			allQuoted = false
			break
		}
	}
	var edits []editOp
	for _, ls := range starts {
		le := lineTextEnd(s, ls)
		p, n := quotePrefix(s, ls, le)
		if allQuoted {
			if p >= 0 {
				edits = append(edits, editOp{p, p + n, ""})
			}
			continue
		}
		if p < 0 {
			edits = append(edits, editOp{ls, ls, "> "})
		}
	}
	return applyEdits(buf, sel, edits)
}

// listPrefix reports a list marker on line ls: markerStart..markerEnd covers
// the marker and its following space/tab, ordered is true for "1. "/"1) " and
// false for "- "/"* "/"+ ".
func listPrefix(s string, ls, le int) (markerStart, markerEnd int, ordered, ok bool) {
	p := contentStart(s, ls, le)
	markerStart = p
	if p < le && (s[p] == '-' || s[p] == '*' || s[p] == '+') && p+1 < le && (s[p+1] == ' ' || s[p+1] == '\t') {
		return markerStart, p + 2, false, true
	}
	q := p
	for q < le && s[q] >= '0' && s[q] <= '9' && q-p < 9 {
		q++
	}
	if q > p && q < le && (s[q] == '.' || s[q] == ')') && q+1 < le && (s[q+1] == ' ' || s[q+1] == '\t') {
		return markerStart, q + 2, true, true
	}
	return 0, 0, false, false
}

// ToggleList adds an unordered ("- ") or ordered ("1. ", "2. ", ...) marker to
// every non-empty touched line, converting existing list markers; when all
// non-empty touched lines already have the requested marker, it removes it.
func ToggleList(buf *editor.Buffer, sel editor.Selection, ordered bool) editor.Selection {
	s := buf.String()
	starts := selectionLineStarts(s, sel)
	allTarget := true
	nonEmpty := 0
	for _, ls := range starts {
		le := lineTextEnd(s, ls)
		if le == ls {
			continue
		}
		nonEmpty++
		_, _, isOrd, ok := listPrefix(s, ls, le)
		if !ok || isOrd != ordered {
			allTarget = false
		}
	}
	if nonEmpty == 0 {
		allTarget = false
	}
	var edits []editOp
	number := 0
	for _, ls := range starts {
		le := lineTextEnd(s, ls)
		ms, me, isOrd, ok := listPrefix(s, ls, le)
		empty := le == ls
		if empty && len(starts) > 1 {
			continue
		}
		if allTarget {
			if ok && isOrd == ordered {
				edits = append(edits, editOp{ms, me, ""})
			}
			continue
		}
		number++
		marker := "- "
		if ordered {
			marker = itoa(number) + ". "
		}
		if ok {
			edits = append(edits, editOp{ms, me, marker})
		} else {
			at := ls
			if !empty {
				at = contentStart(s, ls, le)
			}
			edits = append(edits, editOp{at, at, marker})
		}
	}
	return applyEdits(buf, sel, edits)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// fencedBlock returns the fenced block of kind (CodeBlock or MathBlock)
// holding off, when any.
func fencedBlock(s string, off int, kind markdown.Kind) (markdown.Node, bool) {
	doc := markdown.Parse(s)
	var best markdown.Node
	found := false
	for _, n := range doc.Nodes() {
		if n.Kind != kind {
			continue
		}
		end := n.End
		if end < len(s) && end == n.Start {
			end++
		}
		if off >= n.Start && off <= end {
			if !found || n.End-n.Start < best.End-best.Start {
				best, found = n, true
			}
		}
	}
	return best, found
}

// ToggleFence wraps the touched lines in fence lines (for example "```" or
// "$$"), or removes the fences when the caret/selection is already inside a
// code/math block with the same fence kind, as one undo step.
func ToggleFence(buf *editor.Buffer, sel editor.Selection, fence string) editor.Selection {
	s := buf.String()
	kind := markdown.CodeBlock
	if fence == "$$" {
		kind = markdown.MathBlock
	}
	a := sel.Start()
	if n, ok := fencedBlock(s, a, kind); ok {
		var edits []editOp
		if kind == markdown.CodeBlock && len(n.Markers) > 0 {
			for _, m := range n.Markers {
				edits = append(edits, editOp{m.Start, m.End, ""})
			}
			return applyEdits(buf, sel, edits)
		}
		// MathBlock has no marker ranges in the node: strip the first/last
		// delimiter lines when they are $$ / \[ / \].
		first := lineStartAt(s, n.Start)
		last := lineStartAt(s, max(n.Start, n.End-1))
		firstEnd := lineTextEnd(s, first)
		lastEnd := lineTextEnd(s, last)
		if strings.TrimSpace(s[first:firstEnd]) == fence {
			if next, ok := nextLineStart(s, first); ok {
				edits = append(edits, editOp{first, next, ""})
			} else {
				edits = append(edits, editOp{first, firstEnd, ""})
			}
		}
		if last != first && strings.TrimSpace(s[last:lastEnd]) == fence {
			end := lastEnd
			if end < len(s) && s[end] == '\r' {
				end++
			}
			if end < len(s) && s[end] == '\n' {
				end++
			}
			edits = append(edits, editOp{last, end, ""})
		}
		return applyEdits(buf, sel, edits)
	}
	starts := selectionLineStarts(s, sel)
	if len(starts) == 0 {
		return sel
	}
	first := starts[0]
	last := starts[len(starts)-1]
	lastEnd := lineTextEnd(s, last)
	var edits []editOp
	edits = append(edits, editOp{first, first, fence + "\n"})
	if next, ok := nextLineStart(s, last); ok {
		edits = append(edits, editOp{next, next, fence + "\n"})
	} else {
		edits = append(edits, editOp{lastEnd, lastEnd, "\n" + fence + "\n"})
	}
	return applyEdits(buf, sel, edits)
}

// ToggleWrap wraps or unwraps the selection in an asymmetric pair of markers,
// such as <u> and </u>, as one undo step.
func ToggleWrap(buf *editor.Buffer, sel editor.Selection, open, close string) editor.Selection {
	if open == "" || close == "" {
		return sel
	}
	s := buf.String()
	a, b := sel.Start(), sel.End()
	lo, lc := len(open), len(close)
	if a >= lo && b+lc <= len(s) && s[a-lo:a] == open && s[b:b+lc] == close {
		return applyEdits(buf, sel, []editOp{{a - lo, a, ""}, {b, b + lc, ""}})
	}
	if b-a >= lo+lc && strings.HasPrefix(s[a:b], open) && strings.HasSuffix(s[a:b], close) {
		return applyEdits(buf, sel, []editOp{{a, a + lo, ""}, {b - lc, b, ""}})
	}
	if a == b {
		applyEdits(buf, sel, []editOp{{a, a, open}, {a, a, close}})
		return editor.Selection{Anchor: a + lo, Head: a + lo}
	}
	applyEdits(buf, sel, []editOp{{a, a, open}, {b, b, close}})
	return editor.Selection{Anchor: a + lo, Head: b + lo}
}

// maxBacktickRun returns the longest run of backticks in text.
func maxBacktickRun(text string) int {
	best, run := 0, 0
	for i := 0; i < len(text); i++ {
		if text[i] == '`' {
			run++
			if run > best {
				best = run
			}
		} else {
			run = 0
		}
	}
	return best
}

// ToggleCode wraps or unwraps the selection in a backtick code span, choosing
// a delimiter longer than any backtick run inside the selection. A selection
// inside one code span (or exactly that span) removes the span's delimiters;
// a selection touching several spans gets a new span around it.
func ToggleCode(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	s := buf.String()
	a, b := sel.Start(), sel.End()
	if a < 0 {
		a = 0
	}
	if b < a {
		b = a
	}
	if b > len(s) {
		b = len(s)
	}
	if a > len(s) {
		a = len(s)
	}
	text := s[a:b]
	doc := markdown.Parse(s)
	var span markdown.Node
	found := false
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Code {
			continue
		}
		inside := false
		if a == b {
			inside = n.Start < a && a < n.End
		} else {
			inside = n.Start <= a && b <= n.End
		}
		if inside && (!found || n.End-n.Start < span.End-span.Start) {
			span, found = n, true
		}
	}
	if found && len(span.Markers) > 0 {
		var edits []editOp
		for _, m := range span.Markers {
			edits = append(edits, editOp{m.Start, m.End, ""})
		}
		// A padded code span as CommonMark reads it strips one space from
		// each side of its content; toggling it off removes that padding
		// together with the delimiters.
		if len(span.Markers) == 2 {
			open, close := span.Markers[0], span.Markers[1]
			innerStart, innerEnd := open.End, close.Start
			if innerStart < innerEnd && s[innerStart] == ' ' && s[innerEnd-1] == ' ' &&
				strings.TrimSpace(s[innerStart:innerEnd]) != "" {
				edits = []editOp{{open.Start, open.End + 1, ""}, {close.Start - 1, close.End, ""}}
			}
		}
		return applyEdits(buf, sel, edits)
	}
	run := maxBacktickRun(text) + 1
	marker := strings.Repeat("`", run)
	pad := ""
	if text != "" && (strings.HasPrefix(text, "`") || strings.HasSuffix(text, "`") ||
		((strings.HasPrefix(text, " ") || strings.HasSuffix(text, " ")) && strings.TrimSpace(text) != "")) {
		pad = " "
	}
	open, close := marker+pad, pad+marker
	applyEdits(buf, sel, []editOp{{a, a, open}, {b, b, close}})
	if a == b {
		pos := a + len(open)
		return editor.Selection{Anchor: pos, Head: pos}
	}
	return editor.Selection{Anchor: a + len(open), Head: b + len(open)}
}

// ToggleLink wraps the selection in [text](), putting the caret in the
// destination; with a caret it inserts []() with the caret inside the label.
// Removing an exact [text](dest) selection removes the link syntax.
func ToggleLink(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	s := buf.String()
	a, b := sel.Start(), sel.End()
	doc := markdown.Parse(s)
	if a < b {
		for _, n := range doc.Nodes() {
			if n.Kind == markdown.Link && n.Start == a && n.End == b && len(n.Markers) > 0 {
				var edits []editOp
				for _, m := range n.Markers {
					edits = append(edits, editOp{m.Start, m.End, ""})
				}
				return applyEdits(buf, sel, edits)
			}
		}
	}
	if a == b {
		buf.Transact(func() { buf.Edit(editor.Edit{Start: a, End: a, Text: "[]()"}) })
		return editor.Selection{Anchor: a + 1, Head: a + 1}
	}
	applyEdits(buf, sel, []editOp{{a, a, "["}, {b, b, "]()"}})
	pos := b + 3
	return editor.Selection{Anchor: pos, Head: pos}
}

// InsertImage wraps the selection as image alt text and puts the caret in
// the destination; with a caret it inserts ![]() with the caret in the alt.
func InsertImage(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	a, b := sel.Start(), sel.End()
	if a == b {
		buf.Transact(func() { buf.Edit(editor.Edit{Start: a, End: a, Text: "![]()"}) })
		return editor.Selection{Anchor: a + 2, Head: a + 2}
	}
	applyEdits(buf, sel, []editOp{{a, a, "!["}, {b, b, "]()"}})
	pos := b + 4
	return editor.Selection{Anchor: pos, Head: pos}
}

// ToggleUnderline wraps or unwraps the selection in <u>...</u> as one undo
// step.
func ToggleUnderline(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	return ToggleWrap(buf, sel, "<u>", "</u>")
}

// SelectWord returns the word around the caret (letters, digits, marks and
// underscore) or sel unchanged when it is not empty or no word is there.
func SelectWord(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	if sel.Start() != sel.End() {
		return sel
	}
	s := buf.String()
	c := sel.Head
	if c < 0 {
		c = 0
	}
	if c > len(s) {
		c = len(s)
	}
	isWord := func(r rune) bool {
		return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) || unicode.IsMark(r)
	}
	start := c
	for start > 0 {
		r, size := utf8.DecodeLastRuneInString(s[:start])
		if !isWord(r) {
			break
		}
		start -= size
	}
	end := c
	for end < len(s) {
		r, size := utf8.DecodeRuneInString(s[end:])
		if !isWord(r) {
			break
		}
		end += size
	}
	if start == end {
		return sel
	}
	return editor.Selection{Anchor: start, Head: end}
}

// DeleteWord deletes the selection, or the word around the caret when the
// selection is empty.
func DeleteWord(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	a, b := sel.Start(), sel.End()
	if a == b {
		w := SelectWord(buf, sel)
		if w.Start() == w.End() {
			return sel
		}
		a, b = w.Start(), w.End()
	}
	if b <= a {
		return sel
	}
	buf.Transact(func() { buf.Edit(editor.Edit{Start: a, End: b, Text: ""}) })
	return editor.Selection{Anchor: a, Head: a}
}

// InsertHardBreak replaces the selection with a Markdown hard line break, a
// backslash before the line break, as one undo step, and puts the caret on
// the next line.
func InsertHardBreak(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	a, b := sel.Start(), sel.End()
	if a < 0 {
		a = 0
	}
	if b < a {
		b = a
	}
	if b > buf.Len() {
		b = buf.Len()
	}
	if a > buf.Len() {
		a = buf.Len()
	}
	buf.Transact(func() { buf.Edit(editor.Edit{Start: a, End: b, Text: "\\\n"}) })
	pos := a + 2
	return editor.Selection{Anchor: pos, Head: pos}
}

// ClearInlineFormat removes the markers of inline formatting nodes overlapping
// the selection: strong, emphasis, strikethrough, code, links and <u>/<ins>
// underline tags. With a caret it clears the word around the caret.
func ClearInlineFormat(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	s := buf.String()
	a, b := sel.Start(), sel.End()
	if a < 0 {
		a = 0
	}
	if b < a {
		b = a
	}
	if b > len(s) {
		b = len(s)
	}
	if a == b {
		w := SelectWord(buf, sel)
		if w.Start() == w.End() {
			return sel
		}
		a, b = w.Start(), w.End()
		sel = w
	}
	doc := markdown.Parse(s)
	type tagEntry struct {
		name    string
		start   int
		end     int
		markers []markdown.Range
	}
	var stack []tagEntry
	var dels []editOp
	removeMarkers := func(markers []markdown.Range) {
		for _, m := range markers {
			dels = append(dels, editOp{m.Start, m.End, ""})
		}
	}
	for _, n := range doc.Nodes() {
		overlap := n.Start < b && n.End > a
		switch n.Kind {
		case markdown.Strong, markdown.Emphasis, markdown.Strikethrough, markdown.Code, markdown.Link:
			if overlap {
				removeMarkers(n.Markers)
			}
		case markdown.InlineHTML:
			if len(n.Markers) == 0 {
				continue
			}
			name, closing, selfClosing, ok := htmlTag(n.Text)
			if !ok || selfClosing || (name != "u" && name != "ins") {
				continue
			}
			if !closing {
				stack = append(stack, tagEntry{name: name, start: n.Start, end: n.End, markers: n.Markers})
				continue
			}
			idx := -1
			for i := len(stack) - 1; i >= 0; i-- {
				if stack[i].name == name {
					idx = i
					break
				}
			}
			if idx < 0 {
				continue
			}
			open := stack[idx]
			stack = stack[:idx]
			innerStart, innerEnd := open.end, n.Start
			contentHit := innerStart < b && innerEnd > a
			tagsHit := open.start < b && n.End > a
			if contentHit || tagsHit {
				removeMarkers(open.markers)
				removeMarkers(n.Markers)
			}
		}
	}
	if len(dels) == 0 {
		return sel
	}
	sort.SliceStable(dels, func(i, j int) bool {
		if dels[i].start != dels[j].start {
			return dels[i].start < dels[j].start
		}
		return dels[i].end < dels[j].end
	})
	merged := dels[:0]
	for _, e := range dels {
		if e.end <= e.start {
			continue
		}
		if n := len(merged); n > 0 && e.start <= merged[n-1].end {
			if e.end > merged[n-1].end {
				merged[n-1].end = e.end
			}
			continue
		}
		merged = append(merged, e)
	}
	return applyEdits(buf, sel, merged)
}

// htmlTag extracts a tag name and whether it closes from a raw inline HTML
// tag literal, matching the parser boundary's simple tag shape.
func htmlTag(text string) (name string, closing, selfClosing, ok bool) {
	open := strings.IndexByte(text, '<')
	if open < 0 {
		return "", false, false, false
	}
	i := open + 1
	selfClosing = strings.HasSuffix(strings.TrimSpace(text), "/>")
	if i < len(text) && text[i] == '/' {
		closing = true
		i++
	}
	j := i
	for j < len(text) && (text[j] >= 'a' && text[j] <= 'z' || text[j] >= 'A' && text[j] <= 'Z' || text[j] >= '0' && text[j] <= '9' || text[j] == '-' || text[j] == ':') {
		j++
	}
	if j == i || j >= len(text) {
		return "", false, false, false
	}
	return strings.ToLower(text[i:j]), closing, selfClosing, true
}

// InsertTable replaces the selection with a 2x2 Markdown table block on its
// own lines and places the caret in the first cell. New lines match the
// document's existing line ending.
func InsertTable(buf *editor.Buffer, sel editor.Selection) editor.Selection {
	s := buf.String()
	a, b := sel.Start(), sel.End()
	if a < 0 {
		a = 0
	}
	if b < a {
		b = a
	}
	if b > len(s) {
		b = len(s)
	}
	if a > len(s) {
		a = len(s)
	}
	core := "|  |  |" + "\n" + "| --- | --- |" + "\n" + "|  |  |"
	prefix := ""
	if a > 0 && s[a-1] != '\n' {
		prefix = "\n"
	}
	suffix := ""
	if b == len(s) || s[b] != '\n' {
		suffix = "\n"
	}
	text := prefix + core + suffix
	sel = applyEdits(buf, sel, []editOp{{a, b, text}})
	pos := a + len(prefix) + 2
	return editor.Selection{Anchor: pos, Head: pos}
}
