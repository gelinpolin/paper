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
}

// Run is a span of source text drawn in a face of its own: bold, italic or
// code. Its ranges are source bytes, delimiters included, so the editor can map
// them onto the text it shows once markers are hidden.
type Run struct {
	Start, End int
	Kind       markdown.Kind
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

// Result is what a frame shows: the ranges to hide, in document order, the
// headings to style, the runs to draw in another face, and the code to draw in
// a monospace one.
type Result struct {
	Replacements []Replacement
	Headings     []Heading
	Runs         []Run
	Code         []CodeSpan
	Tables       []markdown.Table
	Rules        []Rule
}

// Build projects doc under the given selections. A construct is revealed, and
// its markers kept visible, when a selection touches it as mode says; every
// other construct's markers are hidden.
func Build(doc *markdown.Doc, sels []Selection, mode Mode) Result {
	var res Result
	headings := make(map[int]bool)
	tables := make(map[int]markdown.Table)
	for _, t := range doc.Tables() {
		tables[t.Start] = t
	}
	for _, n := range doc.Nodes() {
		if n.Kind == markdown.Heading && !headings[n.Line] {
			headings[n.Line] = true
			res.Headings = append(res.Headings, Heading{Line: n.Line, Level: n.Level})
		}
		if n.Kind == markdown.CodeBlock && n.InnerEnd > n.InnerStart {
			res.Code = append(res.Code, CodeSpan{
				First: doc.LineOf(n.InnerStart),
				Last:  doc.LineOf(n.InnerEnd - 1),
			})
		}
		if styled(n.Kind) {
			res.Runs = append(res.Runs, Run{Start: n.Start, End: n.End, Kind: n.Kind})
		}
		if revealed(doc, n, sels, mode) {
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
	res.Runs = resolveRuns(res.Runs)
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
	return res
}

// replacementText is what a construct shows in place of its markers: a
// bullet, a task's box or a quote's bar. A heading, a setext underline, a
// fence and a table draw nothing; the callers draw them another way.
func replacementText(n markdown.Node) string {
	switch n.Kind {
	case markdown.Bullet:
		return "• "
	case markdown.Task:
		if n.Checked {
			return "☑ "
		}
		return "☐ "
	case markdown.Quote:
		return "│ "
	}
	return ""
}

// styled reports whether a kind is drawn in a face of its own. A heading is
// drawn by its line's style instead, and a bullet has no face.
func styled(k markdown.Kind) bool {
	switch k {
	case markdown.Strong, markdown.Emphasis, markdown.Code:
		return true
	}
	return false
}

// resolveRuns cuts overlapping runs into non-overlapping ones, the innermost
// winning: "***a***" is a strong inside an emphasis, and the text within it is
// bold, while the outer delimiters are italic.
func resolveRuns(runs []Run) []Run {
	if len(runs) == 0 {
		return nil
	}
	bounds := make([]int, 0, len(runs)*2)
	for _, r := range runs {
		bounds = append(bounds, r.Start, r.End)
	}
	sort.Ints(bounds)
	var out []Run
	for i := 0; i+1 < len(bounds); i++ {
		a, b := bounds[i], bounds[i+1]
		if a == b {
			continue
		}
		best := -1
		for k, r := range runs {
			if r.Start > a || r.End < b {
				continue
			}
			if best < 0 || r.End-r.Start < runs[best].End-runs[best].Start {
				best = k
			}
		}
		if best < 0 {
			continue
		}
		kind := runs[best].Kind
		if n := len(out); n > 0 && out[n-1].End == a && out[n-1].Kind == kind {
			out[n-1].End = b
			continue
		}
		out = append(out, Run{Start: a, End: b, Kind: kind})
	}
	return out
}

func revealed(doc *markdown.Doc, n markdown.Node, sels []Selection, mode Mode) bool {
	for _, s := range sels {
		switch mode {
		case RevealSpan:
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
