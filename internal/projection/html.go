package projection

import (
	"strings"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
)

// HTMLBlock is a raw HTML block drawn as native widgets in place of its
// hidden source lines. Root is the parsed fragment with computed styles; the
// shell maps it onto MyGo elements. Revealed means a selection touches the
// block, so the source shows too (above the block, as a Mermaid block does).
type HTMLBlock struct {
	Line        int
	First, Last int
	Start, End  int
	Revealed    bool
	Root        *htmlcss.Node
}

type htmlBlockInfo struct {
	root       *htmlcss.Node
	renderable bool
	styleOnly  bool
}

// prepareHTMLBlocks parses every raw HTML block once, collects the CSS rules
// of all <style> elements in document order, and computes each block's styles
// against the combined rules.
func prepareHTMLBlocks(doc *markdown.Doc, baseFontSize float32) (map[int]*htmlBlockInfo, []htmlcss.Rule) {
	infos := make(map[int]*htmlBlockInfo)
	var rules []htmlcss.Rule
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.HTMLBlock {
			continue
		}
		root := htmlcss.ParseFragment(n.Text)
		for _, css := range htmlcss.StyleTexts(root) {
			rules = append(rules, htmlcss.ParseStylesheet(css)...)
		}
		infos[n.Start] = &htmlBlockInfo{root: root}
	}
	for _, info := range infos {
		htmlcss.Compute(info.root, rules, baseFontSize)
		info.renderable = htmlRenderable(info.root)
		info.styleOnly = !info.renderable && htmlHasStyle(info.root)
	}
	return infos, rules
}

// htmlRenderable reports whether the fragment has any visible content. A
// block holding only <style>, <script> or metadata is not drawn as content.
func htmlRenderable(root *htmlcss.Node) bool {
	if root == nil {
		return false
	}
	var walk func(*htmlcss.Node) bool
	walk = func(n *htmlcss.Node) bool {
		if n.IsText() {
			return strings.TrimSpace(n.Text) != ""
		}
		if htmlcss.IsSkippedTag(n.Tag) || n.Style.Display == htmlcss.DisplayNone {
			return false
		}
		if n.Tag != "#root" {
			return true
		}
		for _, c := range n.Children {
			if walk(c) {
				return true
			}
		}
		return false
	}
	return walk(root)
}

// htmlImageStyle computes the CSS style of a standalone raw HTML <img> tag
// from its attributes and inline style, without document stylesheet rules.
func htmlImageStyle(raw string) (htmlcss.Style, bool) {
	return htmlImageStyleBase(raw, htmlcss.DefaultFontSize)
}

func htmlImageStyleBase(raw string, baseFontSize float32) (htmlcss.Style, bool) {
	if baseFontSize <= 0 {
		baseFontSize = htmlcss.DefaultFontSize
	}
	root := htmlcss.ParseFragment(raw)
	htmlcss.Compute(root, nil, baseFontSize)
	var style htmlcss.Style
	found := false
	var walk func(*htmlcss.Node)
	walk = func(n *htmlcss.Node) {
		if n == nil || found || n.IsText() {
			return
		}
		if n.Tag == "img" {
			style, found = n.Style, true
			return
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(root)
	return style, found
}

func htmlHasStyle(root *htmlcss.Node) bool {
	if root == nil {
		return false
	}
	var walk func(*htmlcss.Node) bool
	walk = func(n *htmlcss.Node) bool {
		if n.IsText() {
			return false
		}
		if n.Tag == "style" {
			return true
		}
		for _, c := range n.Children {
			if walk(c) {
				return true
			}
		}
		return false
	}
	return walk(root)
}
