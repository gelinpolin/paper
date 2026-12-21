package editing

import (
	"strings"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

// SanitizeCellText makes user input safe inside a GFM table cell: a pipe
// that is not already escaped becomes \|, a line break becomes <br>, and a
// cell ending in a backslash gets one trailing space. The trailing space is
// trimmed away when the cell is parsed, but it keeps a following structural
// pipe from being read as escaping that pipe (the parser treats any pipe
// immediately after a backslash as escaped, whatever precedes the backslash).
// The same body without that safe space is used for raw-slot edits, where
// finalizeRawTableRow adds the padding only when a structural pipe follows.
func SanitizeCellText(text string) string {
	out := sanitizeCellTextBody(text)
	if strings.HasSuffix(out, "\\") {
		out += " "
	}
	return out
}

// sanitizeCellTextBody is SanitizeCellText without the trailing-backslash
// structural-pipe safety space, for callers that manage cell padding
// themselves.
func sanitizeCellTextBody(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")
	var b strings.Builder
	b.Grow(len(text))
	slashes := 0
	for i := 0; i < len(text); i++ {
		c := text[i]
		switch c {
		case '\n':
			b.WriteString("<br>")
			slashes = 0
		case '|':
			// The table parser treats a pipe immediately after any backslash
			// as escaped, whatever precedes that backslash. Preserve an
			// existing run; only a bare pipe needs an escape added.
			if slashes == 0 {
				b.WriteByte('\\')
			}
			b.WriteByte(c)
			slashes = 0
		case '\\':
			b.WriteByte(c)
			slashes++
		default:
			b.WriteByte(c)
			slashes = 0
		}
	}
	return b.String()
}

// CellText returns a cell's source text, trimmed as the parser gives it.
func CellText(src string, t markdown.Table, row, col int) (string, bool) {
	c, ok := t.Cell(row, col)
	if !ok || c.Start < 0 || c.Start > c.End || c.End > len(src) {
		return "", false
	}
	return src[c.Start:c.End], true
}

// TableRowStyle returns the prefix and whether rows use outer pipes, from the
// table's header line, so a generated row fits a table in a quote or indented
// like the one it joins.
func TableRowStyle(doc *markdown.Doc, t markdown.Table) (prefix string, outer bool) {
	src := doc.Src()
	if t.First < 0 {
		return "", true
	}
	line := src[doc.LineStart(t.First):doc.LineTextEnd(t.First)]
	return tableLineStyle(line)
}

// delimiterRowStyle returns the delimiter row's container prefix
// (indentation, blockquote and list-continuation prefix) and outer-pipe
// style. Structural commands that generate a delimiter row or a continuation
// body row reuse it so a list marker on the header line is not repeated and
// quoted/indented prefixes are not lost.
func delimiterRowStyle(doc *markdown.Doc, t markdown.Table) (prefix string, outer bool) {
	delim := min(t.First+1, t.Last)
	if delim >= 0 {
		src := doc.Src()
		start, end := doc.LineStart(delim), doc.LineTextEnd(delim)
		if start >= 0 && end >= start && end <= len(src) {
			line := src[start:end]
			if raw, ok := rawDelimiterRow(line); ok {
				return raw.prefix, raw.leadPipe
			}
			return tableLineStyle(line)
		}
	}
	return TableRowStyle(doc, t)
}

// generatedTableRowStyle returns the container prefix and outer-pipe style
// for a row appended to a table. The delimiter row supplies the continuation
// prefix, so a list marker on a header line is not repeated on body rows.
// The header's raw row (not tableLineStyle alone) supplies the outer-pipe
// style, so a list-prefixed header with outer pipes keeps them on new rows.
func generatedTableRowStyle(doc *markdown.Doc, t markdown.Table) (prefix string, outer bool) {
	prefix, outer = TableRowStyle(doc, t)
	if raw, ok := rawTableRowFor(doc, t, 0); ok {
		outer = raw.leadPipe
	}
	prefix, _ = delimiterRowStyle(doc, t)
	return prefix, outer
}

// tableLineStyle splits a table line into its container prefix (indentation
// and blockquote markers) and whether its rows have outer pipes, so a
// generated row keeps a table inside a quote or an indented context.
func tableLineStyle(line string) (prefix string, outer bool) {
	i := 0
	for i < len(line) {
		j := i
		for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
			j++
		}
		if j < len(line) && line[j] == '>' {
			j++
			if j < len(line) && line[j] == ' ' {
				j++
			}
			i = j
			continue
		}
		i = j
		break
	}
	return line[:i], strings.HasPrefix(line[i:], "|")
}

func formatRow(prefix string, outer bool, cells []string) string {
	if outer {
		return prefix + "| " + strings.Join(cells, " | ") + " |"
	}
	return prefix + strings.Join(cells, " | ")
}

// formatGeneratedTableRow formats a newly appended table row. A row without
// outer pipes cannot express a leading empty cell (its leading pipe would be
// read as an outer pipe) or a bare trailing empty cell (read as trailing
// outer syntax and dropped), so that rare generated row falls back to full
// outer pipes to keep every cell addressable; ordinary pipeless rows keep
// their pipeless spelling.
func formatGeneratedTableRow(prefix string, outer bool, cells []string) string {
	if outer || len(cells) == 0 {
		return formatRow(prefix, outer, cells)
	}
	if cells[0] == "" || cells[len(cells)-1] == "" {
		return formatRow(prefix, true, cells)
	}
	return formatRow(prefix, false, cells)
}

func alignToken(a markdown.Align) string {
	switch a {
	case markdown.AlignLeft:
		return ":---"
	case markdown.AlignCenter:
		return ":---:"
	case markdown.AlignRight:
		return "---:"
	}
	return "---"
}

func formatDelimiter(prefix string, outer bool, aligns []markdown.Align) string {
	cells := make([]string, len(aligns))
	for i, a := range aligns {
		cells[i] = alignToken(a)
	}
	return formatRow(prefix, outer, cells)
}

// emptyRow formats a generated row. It always uses outer pipes: an all-empty
// row written without them would begin with a pipe after its leading spaces,
// which GFM reads as an empty line rather than a table row.
func emptyRow(cols int, prefix string) string {
	if cols < 1 {
		cols = 1
	}
	cells := make([]string, cols)
	return formatRow(prefix, true, cells)
}

const defaultLineEnding = "\n"

// lineEndingAt returns the exact line-ending bytes of line (LF, CRLF or CR),
// or "" for an unterminated final line. LineTextEnd excludes a CRLF's CR and
// LineStart of the next line is after the complete ending, so the slice is
// the source's own ending spelling.
func lineEndingAt(doc *markdown.Doc, line int) string {
	if line < 0 {
		return ""
	}
	src := doc.Src()
	textEnd := doc.LineTextEnd(line)
	next := doc.LineStart(line + 1)
	if textEnd < 0 || next < textEnd || next > len(src) {
		return ""
	}
	return src[textEnd:next]
}

// lineEndingStyle returns the line ending to give lines inserted around line:
// the anchor line's own ending when it has one, otherwise the nearest
// preceding line's ending, falling back to LF when the source has none.
func lineEndingStyle(doc *markdown.Doc, line int) string {
	for l := line; l >= 0; l-- {
		if eol := lineEndingAt(doc, l); eol != "" {
			return eol
		}
	}
	return defaultLineEnding
}

// insertBeforeLine inserts a line's text before line using that line's line
// ending style (or the nearest preceding style for an unterminated final
// line), leaving the anchored line's own bytes and ending untouched.
func insertBeforeLine(doc *markdown.Doc, line int, text string) editor.Edit {
	at := doc.LineStart(line)
	return editor.Edit{Start: at, End: at, Text: text + lineEndingStyle(doc, line)}
}

// insertAfterLine inserts a line's text after line using that line's exact
// line-ending bytes. If line is an unterminated final line, the new line is
// separated with the nearest preceding ending (LF when none) and itself stays
// unterminated at EOF, without adding an extra trailing newline.
func insertAfterLine(doc *markdown.Doc, line int, text string) editor.Edit {
	if eol := lineEndingAt(doc, line); eol != "" {
		at := doc.LineStart(line + 1)
		return editor.Edit{Start: at, End: at, Text: text + eol}
	}
	at := len(doc.Src())
	return editor.Edit{Start: at, End: at, Text: lineEndingStyle(doc, line-1) + text}
}

// insertLinesAfter inserts several generated lines after line, separating
// them and terminating the block with the anchor's detected line ending
// style. An unterminated EOF anchor leaves the final inserted line
// unterminated.
func insertLinesAfter(doc *markdown.Doc, line int, lines []string) editor.Edit {
	if len(lines) == 0 {
		return editor.Edit{}
	}
	eol := lineEndingStyle(doc, line)
	return insertAfterLine(doc, line, strings.Join(lines, eol))
}

// InsertTableRow inserts an empty body row above or below row, row 0 being
// the header. It returns the edits and the new row's index. A row cannot be
// inserted above the header, which GFM requires to stay first.
func InsertTableRow(doc *markdown.Doc, t markdown.Table, row int, below bool) ([]editor.Edit, int, bool) {
	if row < 0 || row >= len(t.Rows) {
		return nil, 0, false
	}
	prefix, _ := delimiterRowStyle(doc, t)
	newRow := emptyRow(t.Columns(), prefix)
	if below {
		if row == 0 {
			if len(t.Rows) > 1 {
				return []editor.Edit{insertBeforeLine(doc, t.RowLines[1], newRow)}, 1, true
			}
			line := min(t.First+1, t.Last)
			return []editor.Edit{insertAfterLine(doc, line, newRow)}, 1, true
		}
		return []editor.Edit{insertAfterLine(doc, t.RowLines[row], newRow)}, row + 1, true
	}
	if row == 0 {
		return nil, 0, false
	}
	return []editor.Edit{insertBeforeLine(doc, t.RowLines[row], newRow)}, row, true
}

// DeleteTableRow deletes a body row, keeping the header and at least one
// body row, as a GFM table needs.
func DeleteTableRow(doc *markdown.Doc, t markdown.Table, row int) ([]editor.Edit, bool) {
	if row <= 0 || row >= len(t.Rows) || len(t.Rows) <= 2 {
		return nil, false
	}
	line := t.RowLines[row]
	start, end := doc.LineStart(line), doc.LineEnd(line)
	src := doc.Src()
	if end < len(src) {
		end++
	} else if line > 0 {
		// EOF without a trailing line ending: remove the previous line's
		// complete ending (LF/CRLF/CR) together with this final line so the
		// previous line stays intact and remains unterminated at EOF.
		if prevEnd := doc.LineTextEnd(line - 1); prevEnd >= 0 && prevEnd <= start {
			start = prevEnd
		}
	}
	return []editor.Edit{{Start: start, End: end, Text: ""}}, true
}

// DeleteTable deletes every line of the table.
func DeleteTable(doc *markdown.Doc, t markdown.Table) ([]editor.Edit, bool) {
	if t.Last < t.First {
		return nil, false
	}
	start, end := doc.LineStart(t.First), doc.LineEnd(t.Last)
	src := doc.Src()
	if end < len(src) {
		end++
		// Take the blank line that separated the table from what follows, so
		// deleting a table between paragraphs leaves one blank line, not two.
		if next := t.Last + 1; doc.LineStart(next) == end && next < doc.LineOf(len(src)) &&
			doc.LineStart(next) == doc.LineTextEnd(next) {
			end = min(doc.LineEnd(next)+1, len(src))
		}
	} else if t.First > 0 {
		// EOF without a trailing line ending: remove the previous line's
		// complete ending (LF/CRLF/CR) with the table block, keeping the
		// previous line text intact and unterminated at EOF.
		if prevEnd := doc.LineTextEnd(t.First - 1); prevEnd >= 0 && prevEnd <= start {
			start = prevEnd
		}
	}
	return []editor.Edit{{Start: start, End: end, Text: ""}}, true
}

func validCell(c markdown.Cell) bool { return c.Start >= 0 && c.End >= c.Start }

// insertRawTableSlot inserts slot at at, clamped to the row's current slot
// bounds.
func insertRawTableSlot(row *rawTableRow, at int, slot rawCellSlot) {
	if at < 0 {
		at = 0
	} else if at > len(row.slots) {
		at = len(row.slots)
	}
	slots := make([]rawCellSlot, 0, len(row.slots)+1)
	slots = append(slots, row.slots[:at]...)
	slots = append(slots, slot)
	slots = append(slots, row.slots[at:]...)
	row.slots = slots
}

// InsertTableColumn inserts an empty column to the left or right of col and
// returns the new column's index. Each existing row is rewritten through its
// raw slots: a standard single-space-padded empty slot is inserted at newCol,
// existing slot bytes and container/quote/list/task prefixes stay exact, and
// finalizeRawTableRow adds a leading/trailing outer pipe when the new edge
// cell would otherwise be lost (pipeless rows included). The delimiter row
// gains a default-aligned --- column; its raw alignment spelling is kept when
// recoverable, with generated delimiter syntax as the safe fallback.
func InsertTableColumn(doc *markdown.Doc, t markdown.Table, col int, right bool) ([]editor.Edit, int, bool) {
	cols := t.Columns()
	if cols == 0 || col < 0 || col >= cols {
		return nil, 0, false
	}
	newCol := col
	if right {
		newCol = col + 1
	}
	src := doc.Src()
	var edits []editor.Edit
	for r := 0; r < len(t.Rows); r++ {
		lineIdx := t.RowLines[r]
		lineStart, lineEnd := doc.LineStart(lineIdx), doc.LineTextEnd(lineIdx)
		if lineStart < 0 || lineEnd < lineStart || lineEnd > len(src) {
			return nil, 0, false
		}
		line := src[lineStart:lineEnd]
		raw, ok := rawTableRowFor(doc, t, r)
		if ok {
			insertRawTableSlot(&raw, newCol, rawCellSlot{left: " ", content: "", right: " "})
			finalizeRawTableRow(&raw)
			if text := reconstructRawTableRow(raw); text != line {
				edits = append(edits, editor.Edit{Start: lineStart, End: lineEnd, Text: text})
			}
			continue
		}
		// Safe canonical fallback when the raw row cannot be recovered.
		cells := make([]string, cols+1)
		for c := 0; c < cols; c++ {
			if r < len(t.Rows) && c < len(t.Rows[r]) {
				cells[c] = t.Rows[r][c]
			}
		}
		copy(cells[newCol+1:], cells[newCol:cols])
		cells[newCol] = ""
		prefix, outer := tableLineAt(doc, lineIdx)
		if text := formatGeneratedTableRow(prefix, outer, cells); text != line {
			edits = append(edits, editor.Edit{Start: lineStart, End: lineEnd, Text: text})
		}
	}
	delim := min(t.First+1, t.Last)
	dstart, dend := doc.LineStart(delim), doc.LineTextEnd(delim)
	if dstart < 0 || dend < dstart || dend > len(src) {
		return nil, 0, false
	}
	dline := src[dstart:dend]
	var dtext string
	if rawD, ok := rawDelimiterRow(dline); ok {
		at := min(newCol, len(rawD.slots))
		left, rightPad := " ", " "
		if at == 0 && !rawD.leadPipe {
			left = ""
		}
		if at == len(rawD.slots) && rawD.trailing == "" {
			rightPad = ""
		}
		insertRawTableSlot(&rawD, at, rawCellSlot{left: left, content: "---", right: rightPad})
		finalizeRawTableRow(&rawD)
		dtext = reconstructRawTableRow(rawD)
	} else {
		prefix, outer := delimiterRowStyle(doc, t)
		aligns := make([]markdown.Align, 0, cols+1)
		aligns = append(aligns, t.Align[:newCol]...)
		aligns = append(aligns, markdown.AlignNone)
		aligns = append(aligns, t.Align[newCol:]...)
		dtext = formatDelimiter(prefix, outer, aligns)
	}
	if dtext != dline {
		edits = append(edits, editor.Edit{Start: dstart, End: dend, Text: dtext})
	}
	return edits, newCol, true
}

// DeleteTableColumn deletes a column from the delimiter row and every row
// that has a source cell for it, keeping at least one column.
func DeleteTableColumn(doc *markdown.Doc, t markdown.Table, col int) ([]editor.Edit, bool) {
	cols := t.Columns()
	if cols <= 1 || col < 0 || col >= cols {
		return nil, false
	}
	var edits []editor.Edit
	prefix, outer := delimiterRowStyle(doc, t)
	aligns := make([]markdown.Align, 0, cols-1)
	aligns = append(aligns, t.Align[:col]...)
	aligns = append(aligns, t.Align[col+1:]...)
	delim := min(t.First+1, t.Last)
	edits = append(edits, editor.Edit{
		Start: doc.LineStart(delim), End: doc.LineTextEnd(delim),
		Text: formatDelimiter(prefix, outer, aligns),
	})
	for _, cells := range t.Cells {
		if col >= len(cells) || !validCell(cells[col]) {
			continue
		}
		if col == 0 {
			if len(cells) > 1 && validCell(cells[1]) {
				edits = append(edits, editor.Edit{Start: cells[0].Start, End: cells[1].Start})
			} else {
				edits = append(edits, editor.Edit{Start: cells[0].Start, End: cells[0].End})
			}
			continue
		}
		if !validCell(cells[col-1]) {
			continue
		}
		edits = append(edits, editor.Edit{Start: cells[col-1].End, End: cells[col].End})
	}
	return edits, true
}

// SetTableColumnAlign sets one column's alignment by rewriting its token in
// the delimiter row. It returns false when the alignment is already that.
func SetTableColumnAlign(doc *markdown.Doc, t markdown.Table, col int, align markdown.Align) ([]editor.Edit, bool) {
	if col < 0 || col >= t.Columns() || t.Align[col] == align {
		return nil, false
	}
	prefix, outer := delimiterRowStyle(doc, t)
	aligns := append([]markdown.Align(nil), t.Align...)
	aligns[col] = align
	delim := min(t.First+1, t.Last)
	return []editor.Edit{{
		Start: doc.LineStart(delim), End: doc.LineTextEnd(delim),
		Text: formatDelimiter(prefix, outer, aligns),
	}}, true
}

// tableLineAt returns a row line's container prefix and outer-pipe style, so
// a rewritten row keeps the quote/indent context and pipe shape it had.
func tableLineAt(doc *markdown.Doc, line int) (string, bool) {
	src := doc.Src()
	if line < 0 {
		return "", false
	}
	start, end := doc.LineStart(line), doc.LineTextEnd(line)
	if start < 0 || end < start || end > len(src) {
		return "", false
	}
	return tableLineStyle(src[start:end])
}

// MoveTableRow moves a body row to another body-row index, keeping the header
// and delimiter row in place. The affected source lines are reordered whole;
// their text and the original line-ending bytes between them are kept exactly
// (CRLF/CR/mixed endings and an unterminated EOF line included). It returns
// false when the source is not one contiguous row block or either row is the
// header.
func MoveTableRow(doc *markdown.Doc, t markdown.Table, row, target int) ([]editor.Edit, bool) {
	rows := len(t.Rows)
	if rows < 3 || row <= 0 || target <= 0 || row >= rows || target >= rows || row == target ||
		len(t.RowLines) < rows {
		return nil, false
	}
	lo, hi := min(row, target), max(row, target)
	firstLine, lastLine := t.RowLines[lo], t.RowLines[hi]
	if firstLine < 0 || lastLine < firstLine {
		return nil, false
	}
	src := doc.Src()
	texts := make([]string, hi-lo+1)
	for i := lo; i <= hi; i++ {
		line := t.RowLines[i]
		if line < 0 || (i < hi && t.RowLines[i+1] != line+1) {
			return nil, false
		}
		start, end := doc.LineStart(line), doc.LineTextEnd(line)
		if start < 0 || end < start || end > len(src) {
			return nil, false
		}
		texts[i-lo] = src[start:end]
	}
	// Keep each positional line ending exactly as written (LF, CRLF, CR or a
	// mix), so a row move never normalizes the file's line endings.
	seps := make([]string, hi-lo)
	for i := lo; i < hi; i++ {
		end := doc.LineTextEnd(t.RowLines[i])
		next := doc.LineStart(t.RowLines[i+1])
		if end < 0 || next < end || next > len(src) {
			return nil, false
		}
		seps[i-lo] = src[end:next]
	}
	start, end := doc.LineStart(firstLine), doc.LineTextEnd(lastLine)
	if start < 0 || end < start || end > len(src) {
		return nil, false
	}
	moved := texts[row-lo]
	if target < row {
		copy(texts[target-lo+1:row-lo+1], texts[target-lo:row-lo])
		texts[target-lo] = moved
	} else {
		copy(texts[row-lo:target-lo], texts[row-lo+1:target-lo+1])
		texts[target-lo] = moved
	}
	var b strings.Builder
	for i, text := range texts {
		b.WriteString(text)
		if i < len(seps) {
			b.WriteString(seps[i])
		}
	}
	return []editor.Edit{{Start: start, End: end, Text: b.String()}}, true
}

// moveColumn moves one entry of a slice while keeping every other entry in
// its relative order.
func moveColumn[S any](items []S, from, to int) []S {
	out := append([]S(nil), items...)
	moved := out[from]
	if to < from {
		copy(out[to+1:from+1], out[to:from])
		out[to] = moved
	} else {
		copy(out[from:to], out[from+1:to+1])
		out[to] = moved
	}
	return out
}

// rawTableRow is one source row split into its exact pieces: the container
// prefix, an optional leading outer pipe, each source cell's raw slice between
// unescaped pipes (padding spaces/tabs included), and an optional trailing
// outer pipe plus trailing whitespace.
type rawTableRow struct {
	prefix   string
	leadPipe bool
	slots    []rawCellSlot
	trailing string
}

// rawCellSlot keeps one cell position's original left/right padding and its
// trimmed content bytes separately. Moving a column swaps contents into the
// target positions: every pipe and every padding byte stays where it was, so
// column moves never add, drop or shift spacing.
type rawCellSlot struct {
	left, content, right string
}

// rawTablePrefixCandidates lists the byte offsets in line where the table's
// own row body may begin, after any indentation, blockquote markers or list
// markers. Parser cell ranges then select the exact one.
func rawTablePrefixCandidates(line string) []int {
	out := make([]int, 0, 4)
	seen := make(map[int]bool, 4)
	add := func(p int) {
		if p >= 0 && p <= len(line) && !seen[p] {
			seen[p] = true
			out = append(out, p)
		}
	}
	add(0)
	i := 0
	for {
		j := i
		for j < len(line) && (line[j] == ' ' || line[j] == '\t') {
			j++
		}
		add(j)
		if j >= len(line) {
			break
		}
		if line[j] == '>' {
			i = j + 1
			if i < len(line) && (line[i] == ' ' || line[i] == '\t') {
				i++
			}
			add(i)
			continue
		}
		if next, ok := rawListMarkerEnd(line, j); ok {
			i = next
			add(i)
			if taskEnd, ok := rawTaskMarkerEnd(line, i); ok {
				add(taskEnd)
				k := taskEnd
				for k < len(line) && (line[k] == ' ' || line[k] == '\t') {
					k++
				}
				add(k)
				break
			}
			continue
		}
		break
	}
	return out
}

// rawListMarkerEnd scans a bullet or ordered list marker at j, followed by
// its spacing, and returns where that marker's content begins.
func rawListMarkerEnd(line string, j int) (int, bool) {
	if j >= len(line) {
		return 0, false
	}
	k := j
	switch line[k] {
	case '-', '+', '*':
		k++
	default:
		for k < len(line) && line[k] >= '0' && line[k] <= '9' {
			k++
		}
		if k == j || k >= len(line) || (line[k] != '.' && line[k] != ')') {
			return 0, false
		}
		k++
	}
	if k >= len(line) || (line[k] != ' ' && line[k] != '\t') {
		return 0, false
	}
	for k < len(line) && (line[k] == ' ' || line[k] == '\t') {
		k++
	}
	return k, true
}

// rawTaskMarkerEnd scans a GFM task marker at j: [ ] or [x]/[X] followed
// by a space/tab with text (not line end) after any further spacing. It
// mirrors MyGo's taskMarker rule, which advances exactly four bytes (the
// three-byte box plus its first following whitespace byte). It returns the
// offset just after that whitespace byte.
func rawTaskMarkerEnd(line string, j int) (int, bool) {
	if j < 0 || j+3 >= len(line) {
		return 0, false
	}
	if line[j] != '[' || line[j+2] != ']' {
		return 0, false
	}
	c := line[j+1]
	if c != ' ' && c != 'x' && c != 'X' {
		return 0, false
	}
	if line[j+3] != ' ' && line[j+3] != '\t' {
		return 0, false
	}
	rest := j + 3
	for rest < len(line) && (line[rest] == ' ' || line[rest] == '\t') {
		rest++
	}
	if rest >= len(line) {
		return 0, false
	}
	return j + 4, true
}

// splitRawTableLine splits line at prefixLen into raw cell slots, mirroring
// the parser's splitRow rule: a pipe immediately after a backslash does not
// split, spaces/tabs trim each cell, a leading pipe and a trailing pipe plus
// trailing whitespace are outer syntax rather than cells. It also returns each
// slot's trimmed content range relative to line, for matching parser cells.
func splitRawTableLine(line string, prefixLen int) (rawTableRow, [][2]int, bool) {
	if prefixLen < 0 || prefixLen > len(line) {
		return rawTableRow{}, nil, false
	}
	body := line[prefixLen:]
	if body == "" {
		return rawTableRow{}, nil, false
	}
	var pipes []int
	for i := 0; i < len(body); i++ {
		if body[i] == '|' && !(i > 0 && body[i-1] == '\\') {
			pipes = append(pipes, i)
		}
	}
	parts := make([]string, 0, len(pipes)+1)
	starts := make([]int, 0, len(pipes)+1)
	last := 0
	for _, p := range pipes {
		parts = append(parts, body[last:p])
		starts = append(starts, last)
		last = p + 1
	}
	parts = append(parts, body[last:])
	starts = append(starts, last)
	lead := len(pipes) > 0 && pipes[0] == 0
	first, rem := 0, len(pipes)
	if lead {
		first = 1
		rem--
	}
	end := len(parts)
	trailing := ""
	if rem > 0 {
		lastPart := parts[len(parts)-1]
		if strings.Trim(lastPart, " \t") == "" {
			trailing = "|" + lastPart
			end--
		}
	}
	if first > end {
		return rawTableRow{}, nil, false
	}
	ranges := make([][2]int, 0, end-first)
	slots := make([]rawCellSlot, 0, end-first)
	for i := first; i < end; i++ {
		part := parts[i]
		a, b := 0, len(part)
		for a < b && (part[a] == ' ' || part[a] == '\t') {
			a++
		}
		for b > a && (part[b-1] == ' ' || part[b-1] == '\t') {
			b--
		}
		ranges = append(ranges, [2]int{prefixLen + starts[i] + a, prefixLen + starts[i] + b})
		if a == len(part) {
			// A whitespace-only cell has no distinguished content position.
			// Keep its exact bytes as positional padding, split evenly so an
			// incoming value still sits inside the cell's original width.
			mid := len(part) / 2
			slots = append(slots, rawCellSlot{left: part[:mid], right: part[mid:]})
			continue
		}
		slots = append(slots, rawCellSlot{left: part[:a], content: part[a:b], right: part[b:]})
	}
	return rawTableRow{
		prefix:   line[:prefixLen],
		leadPipe: lead,
		slots:    slots,
		trailing: trailing,
	}, ranges, true
}

// reconstructRawTableRow writes a raw row back from its exact pieces.
func reconstructRawTableRow(row rawTableRow) string {
	var b strings.Builder
	b.WriteString(row.prefix)
	if row.leadPipe {
		b.WriteByte('|')
	}
	for i, slot := range row.slots {
		if i > 0 {
			b.WriteByte('|')
		}
		b.WriteString(slot.left)
		b.WriteString(slot.content)
		b.WriteString(slot.right)
	}
	b.WriteString(row.trailing)
	return b.String()
}

// appendRawTableSlots grows row to n slots, preserving every existing slot's
// exact bytes. Newly materialized slots use standard single-space padding:
// intermediate cells (and a final cell before a trailing outer pipe) get
// right padding, while a final cell without a trailing pipe gets none so the
// row keeps its outer-pipe style. A row with outer pipe syntax already has a
// pipe after its old last slot, so that slot's spacing stays byte-exact; a
// row without one gets a single space before the newly inserted separator,
// matching ADR 0031's breathing room for a newly materialized separator.
func appendRawTableSlots(row *rawTableRow, n int, contentAt func(index int) string) {
	if n <= len(row.slots) {
		return
	}
	if last := len(row.slots) - 1; last >= 0 && row.trailing == "" && row.slots[last].right == "" {
		row.slots[last].right = " "
	}
	for len(row.slots) < n {
		idx := len(row.slots)
		right := " "
		if idx == n-1 && row.trailing == "" {
			right = ""
		}
		content := ""
		if contentAt != nil {
			content = contentAt(idx)
		}
		row.slots = append(row.slots, rawCellSlot{left: " ", content: content, right: right})
	}
}

// finalizeRawTableRow repairs a raw row after its slots are edited so that it
// still parses as the same number of cells. Rows that are already valid are
// left byte-for-byte untouched:
//   - an empty first slot without a leading outer pipe would make the parser
//     read the first separator as an outer pipe and lose that cell, so a
//     leading pipe is added;
//   - an empty last slot without a trailing outer pipe would be read as
//     trailing outer syntax and dropped, so a trailing pipe is added;
//   - a slot whose content ends with a backslash and has no right padding
//     immediately before a structural pipe (a slot separator or a trailing
//     pipe) would make the parser treat that pipe as escaped, so one safe
//     padding space is added; the parser trims it from the cell text.
func finalizeRawTableRow(row *rawTableRow) {
	if len(row.slots) == 0 {
		return
	}
	if !row.leadPipe && row.slots[0].content == "" {
		row.leadPipe = true
	}
	last := &row.slots[len(row.slots)-1]
	if row.trailing == "" && last.content == "" {
		row.trailing = "|"
	}
	for i := range row.slots {
		slot := &row.slots[i]
		if slot.right != "" || !strings.HasSuffix(slot.content, "\\") {
			continue
		}
		followedByPipe := i < len(row.slots)-1 || (i == len(row.slots)-1 && strings.HasPrefix(row.trailing, "|"))
		if followedByPipe {
			slot.right = " "
		}
	}
}

// rawTableRowFor recovers a rendered row's exact raw slots by matching the
// parser's recorded cell ranges against candidate prefixes (container and
// list markers on a header line included).
func rawTableRowFor(doc *markdown.Doc, t markdown.Table, row int) (rawTableRow, bool) {
	if row < 0 || row >= len(t.RowLines) {
		return rawTableRow{}, false
	}
	lineIdx := t.RowLines[row]
	lineStart, lineEnd := doc.LineStart(lineIdx), doc.LineTextEnd(lineIdx)
	src := doc.Src()
	if lineStart < 0 || lineEnd < lineStart || lineEnd > len(src) {
		return rawTableRow{}, false
	}
	line := src[lineStart:lineEnd]
	var expected [][2]int
	if row < len(t.Cells) {
		for _, c := range t.Cells[row] {
			if c.Start < lineStart || c.End < c.Start || c.End > lineEnd {
				continue
			}
			expected = append(expected, [2]int{c.Start - lineStart, c.End - lineStart})
		}
	}
	if len(expected) == 0 {
		return rawTableRow{}, false
	}
	for _, p := range rawTablePrefixCandidates(line) {
		raw, ranges, ok := splitRawTableLine(line, p)
		if !ok || len(ranges) < len(expected) {
			continue
		}
		// The parser keeps at most the table's column count; a source
		// row with excess cells still validates on its first cells.
		match := true
		for i := range expected {
			if ranges[i] != expected[i] {
				match = false
				break
			}
		}
		if match {
			return raw, true
		}
	}
	// Never hand back slots split from an unvalidated prefix: that would
	// reinterpret container/task markers as cells and corrupt the row. The
	// caller falls back to rebuilding from the parser's cell values.
	return rawTableRow{}, false
}

// rawDelimiterRow splits the delimiter row, whose whitespace belongs to each
// alignment token slot, using its container/indentation prefix.
func rawDelimiterRow(line string) (rawTableRow, bool) {
	prefix, _ := tableLineStyle(line)
	raw, _, ok := splitRawTableLine(line, len(prefix))
	return raw, ok
}

// rawColumnMoveMap returns, for each new column position, the old column it
// receives when old column from moves to target.
func rawColumnMoveMap(cols, from, to int) []int {
	idx := make([]int, cols)
	for i := range idx {
		idx[i] = i
	}
	return moveColumn(idx, from, to)
}

// moveRawTableRow moves trimmed cell contents between their original
// positional slots, leaving every pipe and padding byte at its position. Full
// rows therefore change only cell content (and delimiter alignment tokens);
// a short row whose moved cell would need a newly materialized position
// returns false so the caller can fall back to generated formatting for it.
func moveRawTableRow(row rawTableRow, cols, from, to int) (string, bool) {
	if cols <= 0 || from < 0 || to < 0 || from >= cols || to >= cols || from == to || len(row.slots) == 0 {
		return "", false
	}
	order := rawColumnMoveMap(cols, from, to)
	k := len(row.slots)
	var slots []rawCellSlot
	switch {
	case k >= cols:
		slots = make([]rawCellSlot, k)
		for j := 0; j < cols; j++ {
			pos := row.slots[j]
			pos.content = row.slots[order[j]].content
			slots[j] = pos
		}
		copy(slots[cols:], row.slots[cols:])
	default:
		last := -1
		for j := 0; j < cols; j++ {
			if order[j] < k {
				last = j
			}
		}
		if last < 0 || (last >= k && !row.leadPipe) {
			// Extending a bare (no outer pipe) short row could need a
			// leading empty cell that pipeless syntax cannot express;
			// let the caller generate that rare row instead.
			return "", false
		}
		slots = make([]rawCellSlot, last+1)
		for j := 0; j <= last; j++ {
			pos := rawCellSlot{left: " ", right: " "}
			if j < k {
				pos = row.slots[j]
			} else if !row.leadPipe {
				return "", false
			}
			if order[j] < k {
				pos.content = row.slots[order[j]].content
			} else {
				pos.content = ""
			}
			if last >= k && j == k-1 && pos.right == "" {
				// The row's formerly final cell now sits before a newly
				// materialized separator; give it conventional breathing
				// room. Moving only among existing slots keeps every
				// padding byte untouched.
				pos.right = " "
			}
			slots[j] = pos
		}
	}
	out := rawTableRow{
		prefix:   row.prefix,
		leadPipe: row.leadPipe,
		slots:    slots,
		trailing: row.trailing,
	}
	finalizeRawTableRow(&out)
	return reconstructRawTableRow(out), true
}

// MoveTableColumn moves a column to another index by moving each row's raw
// cell slices (padding, pipes and alignment token spelling included) rather
// than rebuilding rows in a canonical format. The delimiter row's raw
// alignment slots move with the cells, so extra spaces, dash counts, mixed
// outer-pipe row styles and quoted/list prefixes stay byte-exact outside the
// reordered columns. A short row that would need a newly generated inner slot
// falls back to generated formatting for that row only.
func MoveTableColumn(doc *markdown.Doc, t markdown.Table, col, target int) ([]editor.Edit, bool) {
	cols := t.Columns()
	if cols <= 1 || col < 0 || target < 0 || col >= cols || target >= cols || col == target ||
		len(t.RowLines) < len(t.Rows) {
		return nil, false
	}
	src := doc.Src()
	edits := make([]editor.Edit, 0, len(t.Rows)+1)
	fallbackRow := func(row int, old rawTableRow, haveRaw bool) string {
		cells := make([]string, cols)
		for c := 0; c < cols; c++ {
			cells[c], _ = CellText(src, t, row, c)
		}
		cells = moveColumn(cells, col, target)
		prefix, outer := tableLineAt(doc, t.RowLines[row])
		if haveRaw {
			prefix, outer = old.prefix, old.leadPipe
		}
		return formatGeneratedTableRow(prefix, outer, cells)
	}
	for r := range t.Rows {
		line := t.RowLines[r]
		start, end := doc.LineStart(line), doc.LineTextEnd(line)
		if start < 0 || end < start || end > len(src) {
			return nil, false
		}
		raw, haveRaw := rawTableRowFor(doc, t, r)
		text, ok := "", false
		if haveRaw {
			text, ok = moveRawTableRow(raw, cols, col, target)
		}
		if !ok {
			text = fallbackRow(r, raw, haveRaw)
		}
		edits = append(edits, editor.Edit{Start: start, End: end, Text: text})
	}
	delim := min(t.First+1, t.Last)
	dstart, dend := doc.LineStart(delim), doc.LineTextEnd(delim)
	if dstart < 0 || dend < dstart || dend > len(src) {
		return nil, false
	}
	dline := src[dstart:dend]
	rawD, haveRawD := rawDelimiterRow(dline)
	text, ok := "", false
	if haveRawD {
		text, ok = moveRawTableRow(rawD, cols, col, target)
	}
	if !ok {
		dprefix, douter := delimiterRowStyle(doc, t)
		if haveRawD {
			dprefix, douter = rawD.prefix, rawD.leadPipe
		}
		text = formatDelimiter(dprefix, douter, moveColumn(t.Align, col, target))
	}
	edits = append(edits, editor.Edit{Start: dstart, End: dend, Text: text})
	return edits, true
}

// PasteTableCells writes a ragged rectangular grid of cell texts starting at
// row,col (row 0 is the header). Existing cells are replaced in place,
// preserving container prefixes, each row's outer-pipe/padding/escaped-pipe
// spelling and every cell outside the pasted rectangle. A grid row may be
// shorter than the widest row: a missing trailing element means "not
// provided" and leaves existing source cells untouched, while an explicit ""
// is a provided empty value that clears/writes the cell. Columns past the
// current width are appended to existing rows with standard single-space
// padding and default-aligned delimiter cells, keeping existing delimiter
// spelling intact. A short row that displays a column but lacks its source
// cell is materialized when a provided grid element targets that column,
// filling intermediate missing cells with standard single-space padding on
// that row only. Whole rows past the current height are appended with enough
// cells for the new column count (provided values written, the rest empty),
// using the table's container prefix and outer-pipe style. Generated lines use
// the table's detected line-ending style (LF/CRLF/CR). Cell text is sanitized
// like active-cell input, so pasted pipes and line breaks keep valid GFM.
func PasteTableCells(doc *markdown.Doc, t markdown.Table, row, col int, grid [][]string) ([]editor.Edit, bool) {
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 || len(grid) == 0 || row < 0 || col < 0 || row >= rows || col >= cols {
		return nil, false
	}
	width := 0
	for _, r := range grid {
		if len(r) > width {
			width = len(r)
		}
	}
	if width == 0 {
		return nil, false
	}
	newRows := max(rows, row+len(grid))
	newCols := max(cols, col+width)
	extended := newCols > cols
	var edits []editor.Edit
	src := doc.Src()
	for r := 0; r < rows; r++ {
		dr := r - row
		targetRow := dr >= 0 && dr < len(grid)
		if !targetRow && !extended {
			continue
		}
		lineIdx := t.RowLines[r]
		lineStart, lineEnd := doc.LineStart(lineIdx), doc.LineTextEnd(lineIdx)
		if lineStart < 0 || lineEnd < lineStart || lineEnd > len(src) {
			return nil, false
		}
		line := src[lineStart:lineEnd]
		raw, ok := rawTableRowFor(doc, t, r)
		if !ok {
			// Safe canonical fallback when the raw row cannot be recovered:
			// rebuild from the parser's cells and the provided grid values.
			cells := make([]string, newCols)
			for c, text := range t.Rows[r] {
				if c < len(cells) {
					cells[c] = text
				}
			}
			if targetRow {
				for dc, value := range grid[dr] {
					c := col + dc
					if c >= 0 && c < len(cells) {
						cells[c] = sanitizeCellTextBody(value)
					}
				}
			}
			prefix, outer := tableLineAt(doc, lineIdx)
			if text := formatGeneratedTableRow(prefix, outer, cells); text != line {
				edits = append(edits, editor.Edit{Start: lineStart, End: lineEnd, Text: text})
			}
			continue
		}
		// Column extension grows every existing row to newCols; a provided
		// grid element targeting a column a short row lacks materializes
		// slots up to that column. Missing ragged grid elements never grow
		// or touch their cells.
		need := len(raw.slots)
		if extended && need < newCols {
			need = newCols
		}
		if targetRow {
			for dc := range grid[dr] {
				if c := col + dc; c+1 > need {
					need = c + 1
				}
			}
		}
		origSlots := len(raw.slots)
		appendRawTableSlots(&raw, need, nil)
		changed := len(raw.slots) != origSlots
		if targetRow {
			for dc, value := range grid[dr] {
				c := col + dc
				if c < 0 || c >= len(raw.slots) {
					continue
				}
				text := sanitizeCellTextBody(value)
				if raw.slots[c].content != text {
					raw.slots[c].content = text
					changed = true
				}
			}
		}
		if changed {
			if len(raw.slots) > origSlots && raw.trailing == "" {
				// A newly materialized empty final cell gets standard single-space
				// padding before finalize adds the required trailing pipe; a
				// nonempty final cell keeps the row without a trailing pipe.
				if last := &raw.slots[len(raw.slots)-1]; last.content == "" && last.right == "" {
					last.right = " "
				}
			}
			finalizeRawTableRow(&raw)
		}
		if text := reconstructRawTableRow(raw); text != line {
			edits = append(edits, editor.Edit{Start: lineStart, End: lineEnd, Text: text})
		}
	}
	if extended {
		delim := min(t.First+1, t.Last)
		dstart, dend := doc.LineStart(delim), doc.LineTextEnd(delim)
		if dstart < 0 || dend < dstart || dend > len(src) {
			return nil, false
		}
		dline := src[dstart:dend]
		var dtext string
		if rawD, ok := rawDelimiterRow(dline); ok {
			appendRawTableSlots(&rawD, newCols, func(int) string { return "---" })
			finalizeRawTableRow(&rawD)
			dtext = reconstructRawTableRow(rawD)
		} else {
			aligns := append([]markdown.Align(nil), t.Align...)
			for len(aligns) < newCols {
				aligns = append(aligns, markdown.AlignNone)
			}
			dprefix, douter := delimiterRowStyle(doc, t)
			dtext = formatDelimiter(dprefix, douter, aligns)
		}
		if dtext != dline {
			edits = append(edits, editor.Edit{Start: dstart, End: dend, Text: dtext})
		}
	}
	if newRows > rows {
		prefix, outer := generatedTableRowStyle(doc, t)
		lines := make([]string, 0, newRows-rows)
		for r := rows; r < newRows; r++ {
			cells := make([]string, newCols)
			dr := r - row
			if dr >= 0 && dr < len(grid) {
				for dc, value := range grid[dr] {
					c := col + dc
					if c >= 0 && c < newCols {
						cells[c] = sanitizeCellTextBody(value)
					}
				}
			}
			lines = append(lines, formatGeneratedTableRow(prefix, outer, cells))
		}
		edits = append(edits, insertLinesAfter(doc, t.Last, lines))
	}
	if len(edits) == 0 {
		return nil, false
	}
	return edits, true
}

// ClearTableCells empties every valid non-empty source cell in the inclusive
// rectangle of rows and columns, leaving pipes, alignment, padding and table
// structure intact. Each affected row is rewritten through its raw slots and
// finalized, so clearing a leading or trailing cell of a pipeless/compact row
// cannot drop a column or lose an empty cell. It returns false when the
// rectangle is invalid or no source cell changes.
func ClearTableCells(doc *markdown.Doc, t markdown.Table, row0, col0, row1, col1 int) ([]editor.Edit, bool) {
	rows, cols := len(t.Rows), t.Columns()
	if rows == 0 || cols == 0 {
		return nil, false
	}
	src := doc.Src()
	r0, r1 := min(row0, row1), max(row0, row1)
	c0, c1 := min(col0, col1), max(col0, col1)
	r0, c0 = max(r0, 0), max(c0, 0)
	r1, c1 = min(r1, rows-1), min(c1, cols-1)
	if r0 > r1 || c0 > c1 {
		return nil, false
	}
	var edits []editor.Edit
	for r := r0; r <= r1; r++ {
		lineIdx := t.RowLines[r]
		lineStart, lineEnd := doc.LineStart(lineIdx), doc.LineTextEnd(lineIdx)
		if lineStart < 0 || lineEnd < lineStart || lineEnd > len(src) {
			return nil, false
		}
		line := src[lineStart:lineEnd]
		raw, ok := rawTableRowFor(doc, t, r)
		if !ok {
			// Safe canonical fallback when the raw row cannot be recovered.
			cells := make([]string, cols)
			for c, text := range t.Rows[r] {
				if c < len(cells) {
					cells[c] = text
				}
			}
			changed := false
			for c := c0; c <= c1; c++ {
				cell, ok := t.Cell(r, c)
				if !ok || cell.Start < 0 || cell.End <= cell.Start || cell.End > len(src) {
					continue
				}
				if c < len(cells) && cells[c] != "" {
					cells[c] = ""
					changed = true
				}
			}
			if !changed {
				continue
			}
			prefix, outer := tableLineAt(doc, lineIdx)
			if text := formatGeneratedTableRow(prefix, outer, cells); text != line {
				edits = append(edits, editor.Edit{Start: lineStart, End: lineEnd, Text: text})
			}
			continue
		}
		changed := false
		for c := c0; c <= c1; c++ {
			cell, ok := t.Cell(r, c)
			if !ok || cell.Start < 0 || cell.End <= cell.Start || cell.End > len(src) || c >= len(raw.slots) {
				continue
			}
			if raw.slots[c].content != "" {
				raw.slots[c].content = ""
				changed = true
			}
		}
		if !changed {
			continue
		}
		finalizeRawTableRow(&raw)
		if text := reconstructRawTableRow(raw); text != line {
			edits = append(edits, editor.Edit{Start: lineStart, End: lineEnd, Text: text})
		}
	}
	if len(edits) == 0 {
		return nil, false
	}
	return edits, true
}
