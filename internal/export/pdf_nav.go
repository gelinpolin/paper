package export

import (
	"strings"

	"github.com/gelinpolin/paper/internal/markdown"
)

// pdfHeadingTarget is one rendered heading's PDF destination, in source
// order. Heading labels follow Doc.Outline so AnchorIndex resolves fragments
// with the same rules the editor uses.
type pdfHeadingTarget struct {
	label string
	page  int
	y     float64
}

// pdfInternalLink is one clickable internal annotation awaiting its heading
// destination. The annotation is created while painting a page, but the
// destination page/y may only be known after later headings are laid out.
type pdfInternalLink struct {
	id   int
	dest string
}

// addHeadingAnchor records the heading destination and adds one outline
// bookmark. Levels are normalized so a jump from H1 to H3 nests instead of
// producing an invalid outline tree.
func (p *pdfEngine) addHeadingAnchor(label string, level int, y float64) {
	p.headingTargets = append(p.headingTargets, pdfHeadingTarget{
		label: label,
		page:  p.f.PageNo(),
		y:     y,
	})
	title := strings.TrimSpace(label)
	if title == "" {
		title = "(empty heading)"
	}
	bookmarkLevel := 0
	if p.bookmarksStarted {
		bookmarkLevel = level - 1
		if bookmarkLevel < 0 {
			bookmarkLevel = 0
		}
		if max := p.bookmarkLevel + 1; bookmarkLevel > max {
			bookmarkLevel = max
		}
	}
	p.bookmarkLevel = bookmarkLevel
	p.bookmarksStarted = true
	p.f.Bookmark(title, bookmarkLevel, y)
}

// addLinkRect adds a clickable rectangle for an external URL or a
// same-document #fragment. Missing anchors get no annotation; internal
// destinations are attached by finishInternalLinks once all headings exist.
func (p *pdfEngine) addLinkRect(link string, x, y, w, h float64) {
	link = strings.TrimSpace(link)
	if link == "" || w <= 0 || h <= 0 {
		return
	}
	if strings.HasPrefix(link, "#") {
		if len(p.anchorLabels) == 0 {
			return
		}
		if _, ok := markdown.AnchorIndex(link, p.anchorLabels); !ok {
			return
		}
		id := p.f.AddLink()
		p.f.Link(x, y, w, h, id)
		p.internalLinks = append(p.internalLinks, pdfInternalLink{id: id, dest: link})
		return
	}
	if linkablePDFURL(link) {
		p.f.LinkString(x, y, w, h, link)
	}
}

// finishInternalLinks resolves pending annotations against the headings that
// were actually rendered. Every link that passed the pre-check should resolve;
// a defensive fallback keeps a mismatched destination from producing an
// invalid PDF object reference.
func (p *pdfEngine) finishInternalLinks() {
	if len(p.internalLinks) == 0 {
		return
	}
	labels := make([]string, len(p.headingTargets))
	for i, t := range p.headingTargets {
		labels[i] = t.label
	}
	for _, l := range p.internalLinks {
		idx, ok := markdown.AnchorIndex(l.dest, labels)
		if !ok || idx < 0 || idx >= len(p.headingTargets) {
			p.f.SetLink(l.id, p.marginTop, 1)
			continue
		}
		t := p.headingTargets[idx]
		p.f.SetLink(l.id, t.y, t.page)
	}
}
