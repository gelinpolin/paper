package projection_test

import (
	"strings"
	"testing"
	"time"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func build(src string, sels ...projection.Selection) (*markdown.Doc, projection.Result) {
	doc := markdown.Parse(src)
	if len(sels) == 0 {
		return doc, projection.Build(doc, nil, projection.RevealSpan)
	}
	return doc, projection.Build(doc, sels, projection.RevealSpan)
}

func hasReplacement(res projection.Result, start, end int) bool {
	for _, r := range res.Replacements {
		if r.Start == start && r.End == end {
			return true
		}
	}
	return false
}

func TestProjectionFootnotes(t *testing.T) {
	const src2 = "Ref[^a] and again[^a].\n\n[^a]: Note **bold**.\n"
	_, res := build(src2)
	if len(res.FootnoteRefs) != 2 {
		t.Fatalf("refs = %+v", res.FootnoteRefs)
	}
	for i, want := range []string{"[^a]", "[^a]"} {
		fr := res.FootnoteRefs[i]
		if fr.Number != 1 || fr.Label != "a" {
			t.Fatalf("ref %d = %+v", i, fr)
		}
		if got := src2[fr.Start:fr.End]; got != want {
			t.Fatalf("ref %d source = %q", i, got)
		}
		if !hasReplacement(res, fr.Start, fr.End) {
			t.Fatalf("ref %d range not hidden", i)
		}
	}
	if len(res.Footnotes) != 1 {
		t.Fatalf("footnotes = %+v", res.Footnotes)
	}
	fn := res.Footnotes[0]
	if fn.Label != "a" || fn.Number != 1 || fn.First != 2 || fn.Last != 2 || fn.Revealed {
		t.Fatalf("footnote = %+v", fn)
	}
	if got := src2[fn.MarkerStart:fn.MarkerEnd]; got != "[^a]: " {
		t.Fatalf("footnote marker = %q", got)
	}
	if !hasReplacement(res, fn.MarkerStart, fn.MarkerEnd) {
		t.Fatal("footnote marker not hidden")
	}
	// A selection touching the definition line reveals its marker and the
	// descriptor says so; the reference outside stays hidden.
	markerOff := strings.Index(src2, "[^a]: ")
	_, res = build(src2, projection.Selection{Anchor: markerOff, Head: markerOff})
	if len(res.Footnotes) != 1 || !res.Footnotes[0].Revealed {
		t.Fatalf("revealed footnote = %+v", res.Footnotes)
	}
	if hasReplacement(res, res.Footnotes[0].MarkerStart, res.Footnotes[0].MarkerEnd) {
		t.Fatal("revealed footnote marker still hidden")
	}
	if len(res.FootnoteRefs) != 2 {
		t.Fatalf("definition selection hid refs: %+v", res.FootnoteRefs)
	}
	// A selection inside one reference reveals just that reference.
	_, res = build(src2, projection.Selection{Anchor: 3, Head: 4})
	if len(res.FootnoteRefs) != 1 || res.FootnoteRefs[0].Start == 3 {
		t.Fatalf("ref selection result = %+v", res.FootnoteRefs)
	}
	// CJK labels and CRLF keep byte-exact ranges.
	srcCJK := "中文[^注]引用\r\n\r\n[^注]: 脚注正文\r\n"
	d := markdown.Parse(srcCJK)
	r := projection.Build(d, nil, projection.RevealSpan)
	if len(r.FootnoteRefs) != 1 || srcCJK[r.FootnoteRefs[0].Start:r.FootnoteRefs[0].End] != "[^注]" {
		t.Fatalf("CJK ref = %+v", r.FootnoteRefs)
	}
	if len(r.Footnotes) != 1 {
		t.Fatalf("CJK footnote = %+v", r.Footnotes)
	}
	fn = r.Footnotes[0]
	if got := srcCJK[fn.MarkerStart:fn.MarkerEnd]; got != "[^注]: " {
		t.Fatalf("CJK marker = %q", got)
	}
}

func TestProjectionFootnoteReferenceInTableStaysSource(t *testing.T) {
	const src = "| a | b |\n| - | - |\n| x[^n] | y |\n\n[^n]: note\n"
	_, res := build(src)
	if len(res.FootnoteRefs) != 0 {
		t.Fatalf("table footnote ref projected: %+v", res.FootnoteRefs)
	}
	if len(res.Footnotes) != 1 {
		t.Fatalf("definition not projected: %+v", res.Footnotes)
	}
}

func TestProjectionAlerts(t *testing.T) {
	const src = "> [!WARNING]\n> Body **bold**\n\nplain\n"
	_, res := build(src)
	if len(res.Alerts) != 1 {
		t.Fatalf("alerts = %+v", res.Alerts)
	}
	al := res.Alerts[0]
	if al.Kind != "warning" || al.Title != "Warning" || al.Line != 0 || al.First != 0 || al.Last != 1 {
		t.Fatalf("alert = %+v", al)
	}
	lineEnd := strings.IndexByte(src, '\n') + 1
	if al.Start != 0 || al.End != lineEnd {
		t.Fatalf("alert marker range = %d..%d, want 0..%d", al.Start, al.End, lineEnd)
	}
	if !hasReplacement(res, al.Start, al.End) {
		t.Fatal("alert marker line not hidden")
	}
	if len(res.QuoteBars) != 1 {
		t.Fatalf("quote bars = %+v", res.QuoteBars)
	}
	bar := res.QuoteBars[0]
	if bar.Alert != "warning" || bar.Start != lineEnd || bar.End != lineEnd+2 {
		t.Fatalf("alert quote bar = %+v", bar)
	}
	// Selecting inside the alert reveals the exact source: no alert block,
	// no hidden marker line, no quote bars.
	off := strings.Index(src, "Body")
	_, res = build(src, projection.Selection{Anchor: off, Head: off})
	if len(res.Alerts) != 0 || len(res.QuoteBars) != 0 {
		t.Fatalf("revealed alert still projected: %+v %+v", res.Alerts, res.QuoteBars)
	}
	if hasReplacement(res, 0, lineEnd) {
		t.Fatal("revealed alert still hides its marker line")
	}
	// Unknown markers stay a regular quote with no alert descriptor and
	// neutral bars.
	const unknown = "> [!FOO]\n> Body\n"
	_, res = build(unknown)
	if len(res.Alerts) != 0 {
		t.Fatalf("unknown marker became alert: %+v", res.Alerts)
	}
	if len(res.QuoteBars) != 2 {
		t.Fatalf("regular quote bars = %+v", res.QuoteBars)
	}
	for _, b := range res.QuoteBars {
		if b.Alert != "" {
			t.Fatalf("regular quote bar has alert kind: %+v", b)
		}
	}
	// A blank line before the marker is still an alert; the marker line, not
	// necessarily the first quote line, is what hides.
	const blankFirst = ">\n> [!NOTE]\n> Body\n"
	_, res = build(blankFirst)
	if len(res.Alerts) != 1 || res.Alerts[0].Line != 1 {
		t.Fatalf("blank-first alert = %+v", res.Alerts)
	}
	if !hasReplacement(res, res.Alerts[0].Start, res.Alerts[0].End) {
		t.Fatal("blank-first alert marker line not hidden")
	}
	if strings.HasPrefix(blankFirst[res.Alerts[0].Start:res.Alerts[0].End], ">\n") {
		t.Fatal("blank-first alert hid the wrong line")
	}
}

func TestProjectionFrontmatter(t *testing.T) {
	const src = "---\ntitle: Hello\n---\n\n# H\n"
	_, res := build(src)
	if len(res.Frontmatter) != 1 {
		t.Fatalf("front matter = %+v", res.Frontmatter)
	}
	fm := res.Frontmatter[0]
	blockEnd := strings.Index(src, "\n\n# H") + 1
	if fm.First != 0 || fm.Last != 2 || fm.Line != 0 || fm.Format != "yaml" || fm.Title != "Hello" {
		t.Fatalf("front matter = %+v", fm)
	}
	if fm.Start != 0 || fm.End != blockEnd {
		t.Fatalf("range = %d..%d, want 0..%d", fm.Start, fm.End, blockEnd)
	}
	if !hasReplacement(res, fm.Start, fm.End) {
		t.Fatal("front matter not hidden")
	}
	for _, line := range []int{0, 1, 2} {
		off := len("---\ntitle: Hello\n---") - 1
		if line == 0 {
			off = 1
		} else if line == 1 {
			off = strings.Index(src, "title")
		}
		_, res := build(src, projection.Selection{Anchor: off, Head: off})
		if len(res.Frontmatter) != 0 {
			t.Fatalf("line %d selection kept front matter descriptor: %+v", line, res.Frontmatter)
		}
		if hasReplacement(res, fm.Start, fm.End) {
			t.Fatalf("line %d selection kept front matter hidden", line)
		}
	}
	// CRLF: the hidden range covers both line endings and stops before the
	// blank line after the closing fence.
	const crlf = "---\r\ntitle: T\r\n---\r\nBody\r\n"
	_, res = build(crlf)
	if len(res.Frontmatter) != 1 {
		t.Fatalf("CRLF front matter = %+v", res.Frontmatter)
	}
	fm = res.Frontmatter[0]
	if got := crlf[fm.Start:fm.End]; got != "---\r\ntitle: T\r\n---\r\n" {
		t.Fatalf("CRLF hidden range = %q", got)
	}
	// A closing fence at EOF without a trailing newline cannot be hidden by
	// an empty replacement, so it stays source (no descriptor or replacement).
	const eof = "---\ntitle: EOF\n---"
	_, res = build(eof)
	if len(res.Frontmatter) != 0 || len(res.Replacements) != 0 {
		t.Fatalf("EOF front matter fallback = %+v %+v", res.Frontmatter, res.Replacements)
	}
	// Unclosed front matter is ordinary Markdown: no descriptor.
	_, res = build("---\nunclosed\n")
	if len(res.Frontmatter) != 0 {
		t.Fatalf("malformed front matter projected: %+v", res.Frontmatter)
	}
}

func TestProjectionTOC(t *testing.T) {
	const src = "[TOC]\n\n# One\n## Two\n\n## \n\n### **Bold** `code`\n"
	_, res := build(src)
	if len(res.TOCs) != 1 {
		t.Fatalf("TOCs = %+v", res.TOCs)
	}
	toc := res.TOCs[0]
	if toc.Line != 0 || toc.First != 0 || toc.Last != 0 {
		t.Fatalf("toc = %+v", toc)
	}
	wantEntries := []struct {
		line, level int
		text        string
	}{{2, 1, "One"}, {3, 2, "Two"}, {5, 2, ""}, {7, 3, "Bold code"}}
	if len(toc.Entries) != len(wantEntries) {
		t.Fatalf("entries = %+v", toc.Entries)
	}
	for i, want := range wantEntries {
		e := toc.Entries[i]
		if e.Line != want.line || e.Level != want.level || e.Text != want.text {
			t.Fatalf("entry %d = %+v, want %+v", i, e, want)
		}
	}
	lineEnd := strings.IndexByte(src, '\n') + 1
	if toc.Start != 0 || toc.End != lineEnd || !hasReplacement(res, 0, lineEnd) {
		t.Fatalf("toc range/replacement = %+v", toc)
	}
	// A selection on the TOC line reveals the source.
	_, res = build(src, projection.Selection{Anchor: 2, Head: 2})
	if len(res.TOCs) != 0 || hasReplacement(res, 0, lineEnd) {
		t.Fatalf("revealed TOC still projected: %+v", res.TOCs)
	}
	// No headings: the descriptor still exists with no entries.
	_, res = build("[TOC]\n")
	if len(res.TOCs) != 1 || len(res.TOCs[0].Entries) != 0 {
		t.Fatalf("empty TOC = %+v", res.TOCs)
	}
	// Multiple TOCs share the document's entries.
	_, res = build("[TOC]\n\n# A\n\n[toc]\n\n## B\n")
	if len(res.TOCs) != 2 || len(res.TOCs[0].Entries) != 2 || len(res.TOCs[1].Entries) != 2 {
		t.Fatalf("multiple TOCs = %+v", res.TOCs)
	}
	// Inside a fence, quotes and lists it is not a TOC construct.
	for _, s := range []string{
		"```\n[TOC]\n```\n",
		"> [TOC]\n",
		"- [TOC]\n",
		"    [TOC]\n",
	} {
		_, res := build(s)
		if len(res.TOCs) != 0 {
			t.Errorf("%q projected TOC: %+v", s, res.TOCs)
		}
	}
	// CRLF TOC line range includes the CR and LF.
	_, res = build("[TOC]\r\n\r\n# A\r\n")
	if len(res.TOCs) != 1 {
		t.Fatalf("CRLF TOC = %+v", res.TOCs)
	}
	if got := "[TOC]\r\n"[res.TOCs[0].Start:res.TOCs[0].End]; got != "[TOC]\r\n" {
		t.Fatalf("CRLF TOC range = %q", got)
	}
	// A TOC at EOF without a trailing newline stays source.
	_, res = build("[TOC]")
	if len(res.TOCs) != 0 || len(res.Replacements) != 0 {
		t.Fatalf("EOF TOC fallback = %+v %+v", res.TOCs, res.Replacements)
	}
}

func TestProjectionExtensionsCombinedSourceSafety(t *testing.T) {
	const src = "---\ntitle: 扩展\r\n---\r\n\r\n[TOC]\r\n\r\n# 标题\r\n\r\n正文[^注]与[^x]\r\n\r\n> [!TIP]\r\n> 提示 **加粗**\r\n\r\n[^注]: 脚注\r\n[^x]: foot\r\n"
	doc, res := build(src)
	if doc.Src() != src {
		t.Fatal("projection changed source")
	}
	if len(res.Frontmatter) != 1 || len(res.TOCs) != 1 || len(res.Alerts) != 1 || len(res.Footnotes) != 2 || len(res.FootnoteRefs) != 2 {
		t.Fatalf("descriptors = fm:%+v toc:%+v alert:%+v fn:%+v refs:%+v",
			res.Frontmatter, res.TOCs, res.Alerts, res.Footnotes, res.FootnoteRefs)
	}
	prev := -1
	for _, r := range res.Replacements {
		if r.Start < 0 || r.End > len(src) || r.Start >= r.End {
			t.Fatalf("replacement out of range: %+v", r)
		}
		if r.Start < prev {
			t.Fatalf("replacements unsorted/overlapping at %+v (prev %d)", r, prev)
		}
		prev = r.End
	}
	for _, b := range res.QuoteBars {
		if b.Start < 0 || b.End > len(src) || b.Start >= b.End {
			t.Fatalf("quote bar out of range: %+v", b)
		}
	}
	// The same content with LF gives identical relative behaviour.
	lf := strings.ReplaceAll(src, "\r\n", "\n")
	_, resLF := build(lf)
	if len(resLF.Frontmatter) != 1 || len(resLF.TOCs) != 1 || len(resLF.Alerts) != 1 || len(resLF.Footnotes) != 2 {
		t.Fatalf("LF descriptors = %+v", resLF)
	}
}

func TestProjectionExtensionsLargeDocumentBounded(t *testing.T) {
	var b strings.Builder
	b.WriteString("---\ntitle: Large\n---\n\n[TOC]\n\n# Headings\n")
	for i := 0; i < 400; i++ {
		b.WriteString("\n## Heading ")
		b.WriteString(strconvItoa(i))
		b.WriteString("\n\nRef[^f")
		b.WriteString(strconvItoa(i))
		b.WriteString("] text.\n")
	}
	for i := 0; i < 400; i++ {
		b.WriteString("\n[^f")
		b.WriteString(strconvItoa(i))
		b.WriteString("]: note ")
		b.WriteString(strconvItoa(i))
		b.WriteString("\n")
	}
	src := b.String()
	d := markdown.Parse(src)
	start := time.Now()
	res := projection.Build(d, nil, projection.RevealSpan)
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("projection took %v for a 400-footnote document", elapsed)
	}
	if len(res.TOCs) != 1 || len(res.TOCs[0].Entries) != 401 || len(res.Footnotes) != 400 || len(res.FootnoteRefs) != 400 {
		t.Fatalf("large counts: toc=%d entries=%d fn=%d refs=%d",
			len(res.TOCs), len(res.TOCs[0].Entries), len(res.Footnotes), len(res.FootnoteRefs))
	}
}

func TestProjectionFootnoteNumberingMatchesExport(t *testing.T) {
	// Repro 2: body refs first (heading c=1, x a=2), then referenced
	// definition content (a's b=3).
	const repro2 = "[^a]: see[^b]\n\n# H[^c]\n\nx[^a]\n\n[^b]: B\n[^c]: C\n"
	_, res := build(repro2)
	refs := map[string][]int{}
	for _, fr := range res.FootnoteRefs {
		refs[fr.Label] = append(refs[fr.Label], fr.Number)
	}
	for label, want := range map[string]int{"c": 1, "a": 2, "b": 3} {
		if len(refs[label]) != 1 || refs[label][0] != want {
			t.Fatalf("repro2 projected ref %q = %v, want [%d]", label, refs[label], want)
		}
	}
	defs := map[string]int{}
	for _, fn := range res.Footnotes {
		defs[fn.Label] = fn.Number
	}
	for label, want := range map[string]int{"a": 2, "b": 3, "c": 1} {
		if defs[label] != want {
			t.Fatalf("repro2 projected def %q = %d, want %d", label, defs[label], want)
		}
	}
	// Repro 1: only c is referenced from the body; a/b and the b reference
	// inside unreferenced a stay unnumbered (0).
	const repro1 = "[^a]: see[^b]\n\n[TOC]\n\n# H[^c]\n\n[^b]: B\n[^c]: C\n"
	_, res = build(repro1)
	refs = map[string][]int{}
	for _, fr := range res.FootnoteRefs {
		refs[fr.Label] = append(refs[fr.Label], fr.Number)
	}
	if len(refs["c"]) != 1 || refs["c"][0] != 1 {
		t.Fatalf("repro1 projected ref c = %v, want [1]", refs["c"])
	}
	if len(refs["b"]) != 1 || refs["b"][0] != 0 {
		t.Fatalf("repro1 projected ref b = %v, want [0]", refs["b"])
	}
	defs = map[string]int{}
	for _, fn := range res.Footnotes {
		defs[fn.Label] = fn.Number
	}
	if defs["c"] != 1 || defs["a"] != 0 || defs["b"] != 0 {
		t.Fatalf("repro1 projected defs = %v, want c=1 a=0 b=0", defs)
	}
	if len(res.TOCs) != 1 || len(res.TOCs[0].Entries) != 1 || res.TOCs[0].Entries[0].Text != "H1" {
		t.Fatalf("repro1 projected TOC = %+v, want H1", res.TOCs)
	}
}

func TestProjectionTOCFootnoteHeadingLabels(t *testing.T) {
	// A footnote reference in a heading contributes its number to the TOC
	// label, matching the heading display and export slug.
	_, res := build("[TOC]\n\n# Title[^a]\n\n[^a]: note\n")
	if len(res.TOCs) != 1 || len(res.TOCs[0].Entries) != 1 {
		t.Fatalf("TOC = %+v", res.TOCs)
	}
	if e := res.TOCs[0].Entries[0]; e.Text != "Title1" || e.Level != 1 || e.Line != 2 {
		t.Fatalf("TOC entry = %+v, want Title1 at line 2", e)
	}
	// A heading inside a footnote definition is footnote content, not a
	// document TOC entry.
	_, res = build("[TOC]\n\n[^a]:\n    # Dup\n\nx[^a]\n\n# Dup\n")
	if len(res.TOCs) != 1 || len(res.TOCs[0].Entries) != 1 {
		t.Fatalf("TOC with footnote heading = %+v", res.TOCs)
	}
	if e := res.TOCs[0].Entries[0]; e.Text != "Dup" || e.Line != 7 {
		t.Fatalf("TOC entry with footnote heading = %+v, want top-level Dup at line 7", e)
	}
	if len(res.Footnotes) != 1 {
		t.Fatalf("footnote definition missing: %+v", res.Footnotes)
	}
}

func strconvItoa(n int) string {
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
