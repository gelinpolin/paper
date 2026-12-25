package markdown

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// OutlineEntry is one heading as the outline lists it: the line it starts on,
// its level, and its label with the Markdown syntax taken off. Everything here
// is derived from the same parse as Nodes; nothing here reads or writes the
// source beyond the bytes the parse already found.
type OutlineEntry struct {
	Line  int // the heading's first line, from 0
	Level int // 1 to 6
	Text  string
}

// Outline returns the document's headings in source order: ATX and setext,
// headings inside a container included. Its labels are plain text, not
// Markdown: the hashes, a closing run, a setext underline and the markers of
// the heading's parsed inline nodes are taken off, an image shows its alt
// text, and an entity shows the character it stands for.
//
// The label is assembled from the parse, not guessed from the bytes: only the
// ranges the parser called syntax are removed, and only the text the parser
// called content is kept. A `<` or `_` or `~` that the parser did not mark as
// syntax therefore stays in the label exactly as written.
func (d *Doc) Outline() []OutlineEntry {
	// Headings inside footnote definitions are footnote content, not document
	// sections: export renders them at the end in the footnote list, so
	// keeping them out of the outline keeps TOC links, heading ids, PDF
	// bookmarks and document titles in the same render order. Labels use the
	// same footnote numbers as the body (numberFootnotes), so a heading's
	// TOC/title/slug text matches its visible superscript number.
	var defs []Range
	for _, n := range d.nodes {
		if n.Kind == FootnoteDefinition {
			defs = append(defs, Range{Start: n.Start, End: n.End})
		}
	}
	sort.Slice(defs, func(i, j int) bool { return defs[i].Start < defs[j].Start })
	inFootnote := func(off int) bool {
		i := sort.Search(len(defs), func(i int) bool { return defs[i].Start > off }) - 1
		return i >= 0 && off < defs[i].End
	}
	var out []OutlineEntry
	for _, n := range d.nodes {
		if n.Kind != Heading || inFootnote(n.Start) {
			continue
		}
		out = append(out, OutlineEntry{
			Line:  n.Line,
			Level: n.Level,
			Text:  d.headingText(n),
		})
	}
	return out
}

// headingText is the heading's label without its block syntax. For an ATX
// heading the opening #s and any closing run are outside the content; for a
// setext heading the underline is its one marker, and the content may run over
// more than one line.
func (d *Doc) headingText(n Node) string {
	start, end := n.Start, n.End
	if n.Setext {
		if len(n.Markers) > 0 {
			end = n.Markers[len(n.Markers)-1].Start
		} else {
			// No underline marker (not expected): stop at the first line so
			// the label never grows the underline's "=" or "-" run.
			end = d.LineTextEnd(n.Line)
		}
	} else {
		if len(n.Markers) > 0 && n.Markers[0].Start == n.Start {
			start = n.Markers[0].End
		}
		if len(n.Markers) > 1 && n.Markers[1].Start >= start {
			end = n.Markers[1].Start
		}
	}
	start = max(0, min(start, len(d.src)))
	end = max(start, min(end, len(d.src)))
	return d.label(start, end)
}

// label is a span of source with the markers of the parsed inlines inside it
// replaced by what they stand for. The replacements are built from nodes only:
// strong, emphasis and code contribute their delimiter ranges, a link its
// brackets and destination, an image its whole range as its alt text, an
// inline HTML tag its tag, and an entity the character it decodes to.
func (d *Doc) label(start, end int) string {
	type edit struct {
		start, end int
		text       string
	}
	var edits []edit
	for _, n := range d.nodes {
		if n.Start < start || n.End > end || n.Start >= n.End {
			continue
		}
		switch n.Kind {
		case Image:
			// The image is one unit: its description's own markers are
			// inside the range and the alt text has already lost them.
			edits = append(edits, edit{n.Start, n.End, n.Alt})
		case Entity:
			edits = append(edits, edit{n.Start, n.End, n.Text})
		case FootnoteRef:
			// A heading's footnote reference displays as its superscript
			// number; the outline/TOC/title label uses the same number
			// assigned by numberFootnotes (export render order) so slugs and
			// accessible names match what the heading shows.
			if n.Index > 0 {
				edits = append(edits, edit{n.Start, n.End, strconv.Itoa(n.Index)})
			} else {
				edits = append(edits, edit{n.Start, n.End, ""})
			}
		case InlineHTML, HTMLComment:
			// A tag or a comment draws nothing of its own; the text
			// around it stays.
			edits = append(edits, edit{n.Start, n.End, ""})
		case Link:
			// A link with markers hides its brackets and destination. A
			// bare URL, www address or mail address is a link the parser
			// found without any markers: the source bytes are the visible
			// label already, so it has nothing to mask.
			for _, m := range n.Markers {
				edits = append(edits, edit{m.Start, m.End, ""})
			}
		case Strong, Emphasis, Strikethrough, Code, HardBreak:
			for _, m := range n.Markers {
				edits = append(edits, edit{m.Start, m.End, ""})
			}
		}
	}
	if len(edits) == 0 {
		return collapseSpace(d.src[start:end])
	}
	sort.SliceStable(edits, func(i, j int) bool {
		if edits[i].start != edits[j].start {
			return edits[i].start < edits[j].start
		}
		return edits[i].end > edits[j].end
	})

	var b strings.Builder
	b.Grow(end - start)
	at := start
	for _, e := range edits {
		if e.start < at {
			// Inside an earlier edit, as an image's description is inside
			// the image: the earlier edit already decided those bytes.
			continue
		}
		if e.start > at {
			b.WriteString(d.src[at:e.start])
		}
		b.WriteString(e.text)
		at = e.end
	}
	if at < end {
		b.WriteString(d.src[at:end])
	}
	return collapseSpace(b.String())
}

// collapseSpace folds the whitespace a multi-line heading (or a replacement)
// holds to single spaces, so a label is one line.
func collapseSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// AnchorLine resolves a same-document fragment to the heading line it names.
// It accepts the heading's rendered label (case-insensitive, CJK literal),
// GitHub-style slugs (lowercase, spaces to hyphens, punctuation removed,
// duplicates suffixed -1, -2, ...) and percent-encoded forms. The leading
// "#" is optional.
func (d *Doc) AnchorLine(fragment string) (int, bool) {
	entries := d.Outline()
	labels := make([]string, len(entries))
	for i, e := range entries {
		labels[i] = e.Text
	}
	idx, ok := AnchorIndex(fragment, labels)
	if !ok {
		return 0, false
	}
	return entries[idx].Line, true
}

// AnchorIndex resolves a same-document fragment against heading labels in
// document order using the same GitHub-style slug, duplicate suffix and
// case-insensitive label rules as AnchorLine. It is shared by editor link
// navigation and PDF bookmark/internal-link destinations so both agree on
// which heading a fragment names.
func AnchorIndex(fragment string, labels []string) (int, bool) {
	fragment = strings.TrimPrefix(fragment, "#")
	if fragment == "" {
		return 0, false
	}
	decoded, err := url.PathUnescape(fragment)
	if err == nil {
		fragment = decoded
	}
	want := strings.TrimSpace(fragment)
	if want == "" {
		return 0, false
	}
	used := make(map[string]bool)
	seenLabels := make(map[string]bool)
	for i, raw := range labels {
		label := strings.TrimSpace(raw)
		base := anchorSlug(label)
		slug := base
		if slug != "" {
			for n := 1; used[slug]; n++ {
				slug = fmt.Sprintf("%s-%d", base, n)
			}
			used[slug] = true
		}
		if strings.EqualFold(want, slug) && slug != "" {
			return i, true
		}
		if !seenLabels[strings.ToLower(label)] {
			seenLabels[strings.ToLower(label)] = true
			if label != "" && strings.EqualFold(want, label) {
				return i, true
			}
		}
	}
	return 0, false
}

// anchorSlug is the GitHub-style heading slug: lowercased letters, digits,
// underscores and hyphens kept, whitespace runs become one hyphen, other
// punctuation dropped.
func anchorSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	var b strings.Builder
	lastDash := false
	for _, r := range s {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-':
			b.WriteRune(r)
			lastDash = r == '-'
		case unicode.IsSpace(r):
			if b.Len() > 0 && !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	return strings.Trim(b.String(), "-")
}
