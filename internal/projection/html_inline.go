package projection

import (
	"sort"
	"strings"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

// HTMLInline is a paired inline HTML element inside a Markdown paragraph that
// carries CSS styling (an inline style attribute or a matching rule). The
// shell draws it as a measured native inline object while the caret is away;
// touching it reveals the ordinary inline HTML source and text.
type HTMLInline struct {
	Start, End   int
	Line         int
	Tag          string
	Root         *htmlcss.Node
	Context      Style // surrounding Markdown faces (bold/italic/strike/underline)
	HeadingLevel int   // heading line level, 0 when not on a heading
}

type inlineOpen struct {
	name          string
	start, end    int
	blockStart    int
	blockEnd      int
	line          int
	hasStyleAttrs bool
}

func excludedInlineTag(tag string) bool {
	switch tag {
	case "sup", "sub", "u", "ins", "mark", "br", "img", "script", "style":
		return true
	}
	return false
}

// prepareHTMLInlines pairs inline HTML tags within one Markdown block, parses
// their raw snippets and computes styles from the collected rules. Only
// elements with a style attribute or at least one matched rule become
// descriptors, so existing inline HTML behavior is untouched otherwise.
func prepareHTMLInlines(doc *markdown.Doc, rules []htmlcss.Rule, tableRanges []markdown.Range, sels []Selection, mode Mode, runs []Run, baseFontSize ...float32) []HTMLInline {
	base := float32(htmlcss.DefaultFontSize)
	if len(baseFontSize) > 0 && baseFontSize[0] > 0 {
		base = baseFontSize[0]
	}
	headings := make(map[int]int)
	for _, n := range doc.Nodes() {
		if n.Kind == markdown.Heading {
			if _, ok := headings[n.Line]; !ok {
				headings[n.Line] = n.Level
			}
		}
	}
	stacks := make(map[[2]int][]inlineOpen)
	var out []HTMLInline
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.InlineHTML || len(n.Markers) == 0 {
			continue
		}
		info := htmlcss.ParseTag(n.Text)
		if !info.OK || info.SelfClosing {
			continue
		}
		key := [2]int{n.BlockStart, n.BlockEnd}
		if !info.Closing {
			if excludedInlineTag(info.Name) {
				continue
			}
			stacks[key] = append(stacks[key], inlineOpen{
				name: info.Name, start: n.Start, end: n.End,
				blockStart: n.BlockStart, blockEnd: n.BlockEnd, line: n.Line,
				hasStyleAttrs: info.Attrs["style"] != "",
			})
			continue
		}
		st := stacks[key]
		idx := -1
		for i := len(st) - 1; i >= 0; i-- {
			if st[i].name == info.Name {
				idx = i
				break
			}
		}
		if idx < 0 {
			continue
		}
		open := st[idx]
		stacks[key] = st[:idx]
		if open.start >= n.End || overlapsAny(tableRanges, open.start, n.End) {
			continue
		}
		innerStart, innerEnd := open.end, n.Start
		if innerStart < 0 || innerEnd > len(doc.Src()) || innerEnd <= innerStart {
			continue
		}
		inner := doc.Src()[innerStart:innerEnd]
		if strings.ContainsAny(inner, "\r\n") {
			continue
		}
		raw := doc.Src()[open.start:n.End]
		root := htmlcss.ParseFragment(raw)
		elem := firstHTMLElement(root)
		if elem == nil {
			continue
		}
		styled := open.hasStyleAttrs
		if !styled {
			if m := htmlcss.MatchRules(root, rules); len(m) > 0 {
				styled = true
			}
		}
		if !styled {
			continue
		}
		line := doc.LineOf(open.start)
		baseSize := base
		if level := headings[line]; level > 0 {
			baseSize = HeadingFontSizeFor(base, level)
		}
		htmlcss.ComputeInline(root, rules, baseSize)
		if revealed(doc, markdown.Node{
			Kind: markdown.InlineHTML, Start: open.start, End: n.End, Line: line,
			BlockStart: open.blockStart, BlockEnd: open.blockEnd,
		}, sels, mode) {
			continue
		}
		var ctx Style
		for _, r := range runs {
			if r.Start < n.End && r.End > open.start {
				ctx |= r.Style
			}
		}
		out = append(out, HTMLInline{
			Start: open.start, End: n.End, Line: line, Tag: open.name, Root: root,
			Context: ctx, HeadingLevel: headings[line],
		})
	}
	if len(out) <= 1 {
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Start != out[j].Start {
			return out[i].Start < out[j].Start
		}
		return out[i].End > out[j].End
	})
	kept := out[:0]
	lastEnd := -1
	for _, h := range out {
		if h.Start < lastEnd {
			continue
		}
		kept = append(kept, h)
		lastEnd = h.End
	}
	return kept
}

func firstHTMLElement(root *htmlcss.Node) *htmlcss.Node {
	if root == nil {
		return nil
	}
	for _, c := range root.Children {
		if !c.IsText() {
			return c
		}
	}
	return nil
}
