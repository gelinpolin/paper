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

// Result is what a frame shows: the ranges to hide, in document order, and the
// headings to style.
type Result struct {
	Hidden   []markdown.Range
	Headings []Heading
}

// Build projects doc under the given selections. A construct is revealed, and
// its markers kept visible, when a selection touches it as mode says; every
// other construct's markers are hidden.
func Build(doc *markdown.Doc, sels []Selection, mode Mode) Result {
	var res Result
	headings := make(map[int]bool)
	for _, n := range doc.Nodes() {
		if n.Kind == markdown.Heading && !headings[n.Line] {
			headings[n.Line] = true
			res.Headings = append(res.Headings, Heading{Line: n.Line, Level: n.Level})
		}
		if revealed(doc, n, sels, mode) {
			continue
		}
		res.Hidden = append(res.Hidden, n.Markers...)
	}
	sort.SliceStable(res.Hidden, func(i, j int) bool {
		if res.Hidden[i].Start != res.Hidden[j].Start {
			return res.Hidden[i].Start < res.Hidden[j].Start
		}
		return res.Hidden[i].End < res.Hidden[j].End
	})
	return res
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
