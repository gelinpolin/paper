package shell

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

func extApp(t *testing.T, src string) (*App, *ui.Tester) {
	t.Helper()
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	return a, tr
}

func findReplacement(rs []editor.Replacement, start, end int) (editor.Replacement, bool) {
	for _, r := range rs {
		if r.Start == start && r.End == end {
			return r, true
		}
	}
	return editor.Replacement{}, false
}

func hasReplacementRange(rs []editor.Replacement, start, end int) bool {
	_, ok := findReplacement(rs, start, end)
	return ok
}

func TestShellExtensionsFootnotes(t *testing.T) {
	const src = "正文[^注]与[^a]再次[^a].\n\n[^注]: 中文脚注 **粗体**\n\n[^a]: First note\n    continuation\n"
	a, tr := extApp(t, src)
	rs := a.State().Replacements()
	refCJK := strings.Index(src, "[^注]")
	refA := strings.Index(src, "[^a]")
	refA2 := refA + 1 + strings.Index(src[refA+1:], "[^a]")
	defCJK := strings.Index(src, "[^注]: ")
	defA := strings.Index(src, "[^a]: ")
	for _, tc := range []struct {
		name       string
		start, end int
		label      string
	}{
		{"cjk ref", refCJK, refCJK + len("[^注]"), "Footnote 1: 注"},
		{"a ref", refA, refA + len("[^a]"), "Footnote 2: a"},
		{"a ref again", refA2, refA2 + len("[^a]"), "Footnote 2: a"},
		{"cjk definition", defCJK, defCJK + len("[^注]: "), "Footnote 1 definition: 注"},
		{"a definition", defA, defA + len("[^a]: "), "Footnote 2 definition: a"},
	} {
		r, ok := findReplacement(rs, tc.start, tc.end)
		if !ok {
			t.Fatalf("%s replacement missing at %d..%d: %+v", tc.name, tc.start, tc.end, rs)
		}
		if !r.Interactive || r.Content == nil || r.Text != "" || r.Width <= 0 || r.Label != tc.label {
			t.Fatalf("%s replacement = %+v", tc.name, r)
		}
	}
	// Definition lines carry a distinct background while not revealed.
	bgs := a.State().LineBackgrounds
	foundCJK, foundA := false, false
	for _, bg := range bgs {
		if bg.First <= 2 && bg.Last >= 2 {
			foundCJK = true
		}
		if bg.First <= 4 && bg.Last >= 5 {
			foundA = true
		}
	}
	if !foundCJK || !foundA {
		t.Fatalf("footnote line backgrounds = %+v", bgs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
	// Accessible names for references and definitions.
	links := 0
	for _, info := range tr.AccessAll() {
		if info.Role == ui.RoleLink && strings.HasPrefix(info.Name, "Footnote ") {
			links++
		}
	}
	if links < 5 {
		t.Fatalf("accessible footnote links = %d, want at least 5", links)
	}
	if _, ok := tr.AccessByRole(ui.RoleLink, "Footnote 1: 注"); !ok {
		t.Fatal("CJK footnote reference is not accessible")
	}
	if _, ok := tr.AccessByRole(ui.RoleLink, "Footnote 2 definition: a"); !ok {
		t.Fatal("footnote definition badge is not accessible")
	}

	// Clicking a reference reveals and scrolls to its definition line; the
	// source is never edited.
	a.jumpToFootnote("注")
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("jumpToFootnote changed buffer to %q", got)
	}
	sel := a.State().Selection()
	if sel.Anchor != defCJK && sel.Head != defCJK {
		t.Fatalf("jumpToFootnote selection = %+v, want caret at %d", sel, defCJK)
	}
	rs = a.State().Replacements()
	if hasReplacementRange(rs, defCJK, defCJK+len("[^注]: ")) {
		t.Fatal("revealed definition marker is still hidden")
	}
	// The other definition stays hidden and styled.
	if !hasReplacementRange(rs, defA, defA+len("[^a]: ")) {
		t.Fatal("unrelated definition marker was revealed")
	}
	// Clicking the definition badge returns to the first reference and
	// reveals its source.
	a.jumpToFootnoteRef("注")
	tr.Frame()
	sel = a.State().Selection()
	if sel.Anchor != refCJK || sel.Head != refCJK {
		t.Fatalf("jumpToFootnoteRef selection = %+v, want caret at %d", sel, refCJK)
	}
	rs = a.State().Replacements()
	if hasReplacementRange(rs, refCJK, refCJK+len("[^注]")) {
		t.Fatal("revealed reference is still hidden")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("jumpToFootnoteRef changed buffer to %q", got)
	}
	// A selection touching one reference reveals just that reference.
	a.State().Select(refA, refA)
	a.Apply()
	tr.Frame()
	rs = a.State().Replacements()
	if hasReplacementRange(rs, refA, refA+len("[^a]")) {
		t.Fatal("selected reference is still hidden")
	}
	if !hasReplacementRange(rs, refA2, refA2+len("[^a]")) {
		t.Fatal("unselected duplicate reference was revealed")
	}
}

func TestShellExtensionsFootnotesEdgeCases(t *testing.T) {
	// Missing definitions stay plain source; CRLF and CJK ranges are exact.
	// The editor buffer normalizes line endings for offsets and preserves
	// each line's ending on save, so ranges use the normalized source and
	// byte fidelity is checked through Document.Bytes.
	const src = "前[^missing]后[^注]\r\n\r\n[^注]: 内容\r\n"
	norm := strings.ReplaceAll(src, "\r\n", "\n")
	a, _ := extApp(t, src)
	rs := a.State().Replacements()
	if hasReplacementRange(rs, 3, 3+len("[^missing]")) {
		t.Fatal("undefined footnote was hidden")
	}
	ref := strings.Index(norm, "[^注]")
	if !hasReplacementRange(rs, ref, ref+len("[^注]")) {
		t.Fatalf("CRLF CJK reference not hidden: %+v", rs)
	}
	def := strings.Index(norm, "[^注]: ")
	if !hasReplacementRange(rs, def, def+len("[^注]: ")) {
		t.Fatalf("CRLF CJK definition marker not hidden: %+v", rs)
	}
	if got := string(a.Document().Bytes()); got != src {
		t.Fatalf("buffer bytes changed to %q", got)
	}
	// A reference in a table cell stays source (table cells keep their own
	// inline/source editing).
	const table = "| h |\n| - |\n| x[^n] |\n\n[^n]: note\n"
	a, _ = extApp(t, table)
	rs = a.State().Replacements()
	ref = strings.Index(table, "[^n]")
	for _, r := range rs {
		if r.Start == ref && r.End == ref+len("[^n]") && r.Interactive {
			t.Fatalf("table cell footnote reference became interactive: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != table {
		t.Fatalf("table buffer changed to %q", got)
	}
}

func TestShellExtensionsAlerts(t *testing.T) {
	const src = "> [!WARNING]\n> Body **bold**\n\nplain\n"
	a, tr := extApp(t, src)
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("blocks = %+v", blocks)
	}
	al := blocks[0]
	if al.Line != 0 || al.Height != alertHeaderHeight || al.Label != "Warning alert" || al.Content == nil {
		t.Fatalf("alert block = %+v", al)
	}
	lineEnd := strings.IndexByte(src, '\n') + 1
	rs := a.State().Replacements()
	if !hasReplacementRange(rs, 0, lineEnd) {
		t.Fatalf("alert marker line not hidden: %+v", rs)
	}
	// Only the body line keeps a quote bar, and it is the alert-coloured bar.
	bars := 0
	for _, r := range rs {
		if r.Width == quoteBarWidth && r.Content != nil {
			bars++
			if r.Start != lineEnd || r.End != lineEnd+2 {
				t.Fatalf("alert bar range = %d..%d", r.Start, r.End)
			}
		}
	}
	if bars != 1 {
		t.Fatalf("alert quote bars = %d, want 1: %+v", bars, rs)
	}
	if !tr.HasText("Warning") {
		t.Fatal("alert title is not shown")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
	// A selection inside the alert reveals the exact source: no alert block,
	// no hidden marker line, no quote bars.
	body := strings.Index(src, "Body")
	a.State().Select(body, body)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("revealed alert kept blocks: %+v", blocks)
	}
	rs = a.State().Replacements()
	if hasReplacementRange(rs, 0, lineEnd) {
		t.Fatal("revealed alert still hides its marker line")
	}
	for _, r := range rs {
		if r.Width == quoteBarWidth {
			t.Fatalf("revealed alert kept a quote bar: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealed alert changed buffer to %q", got)
	}
	// Unknown markers stay a regular quote with neutral bars and visible text.
	const unknown = "> [!FOO]\n> Body\n"
	a, _ = extApp(t, unknown)
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("unknown marker became an alert block: %+v", blocks)
	}
	bars = 0
	for _, r := range a.State().Replacements() {
		if r.Width == quoteBarWidth {
			bars++
		}
	}
	if bars != 2 {
		t.Fatalf("unknown quote bars = %d, want 2", bars)
	}
	// A blank line before the marker still makes an alert; the marker line
	// is the one hidden.
	const blankFirst = ">\n> [!NOTE]\n> Body\n"
	a, _ = extApp(t, blankFirst)
	blocks = a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Line != 1 || blocks[0].Label != "Note alert" {
		t.Fatalf("blank-first alert blocks = %+v", blocks)
	}
	markerLineStart := strings.Index(blankFirst, "> [!NOTE]")
	markerLineEnd := markerLineStart + len("> [!NOTE]\n")
	if !hasReplacementRange(a.State().Replacements(), markerLineStart, markerLineEnd) {
		t.Fatalf("blank-first marker line not hidden: %+v", a.State().Replacements())
	}
	// An alert marker inside a list item is not a top-level alert.
	const inList = "- item\n\n  > [!NOTE]\n  > Body\n"
	a, _ = extApp(t, inList)
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("list-nested marker became an alert: %+v", blocks)
	}
	// CRLF alert marker range covers the normalized marker line; the
	// document's CRLF bytes stay intact.
	const crlf = "> [!TIP]\r\n> Body\r\n"
	a, _ = extApp(t, crlf)
	blocks = a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Label != "Tip alert" {
		t.Fatalf("CRLF alert blocks = %+v", blocks)
	}
	if !hasReplacementRange(a.State().Replacements(), 0, len("> [!TIP]\n")) {
		t.Fatalf("CRLF alert marker range wrong: %+v", a.State().Replacements())
	}
	if got := string(a.Document().Bytes()); got != crlf {
		t.Fatalf("CRLF alert bytes changed to %q", got)
	}
}

func TestShellExtensionsFrontmatter(t *testing.T) {
	const src = "---\ntitle: Hello\n---\n\n# H\n"
	a, tr := extApp(t, src)
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("front matter blocks = %+v", blocks)
	}
	fm := blocks[0]
	if fm.Line != 0 || fm.Label != "Front matter: Hello" || fm.Height <= 0 || fm.Content == nil {
		t.Fatalf("front matter block = %+v", fm)
	}
	blockEnd := strings.Index(src, "\n\n# H") + 1
	if !hasReplacementRange(a.State().Replacements(), 0, blockEnd) {
		t.Fatalf("front matter not hidden: %+v", a.State().Replacements())
	}
	if !tr.HasText("YAML front matter") || !tr.HasText("title: Hello") {
		t.Fatal("front matter metadata card text missing")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
	// A selection in any front matter line reveals the exact source.
	titleOff := strings.Index(src, "title")
	a.State().Select(titleOff, titleOff)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("revealed front matter kept blocks: %+v", blocks)
	}
	if hasReplacementRange(a.State().Replacements(), 0, blockEnd) {
		t.Fatal("revealed front matter still hidden")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealed front matter changed buffer to %q", got)
	}
	// A closing fence at EOF without a newline stays source (no block).
	const eof = "---\ntitle: EOF\n---"
	a, _ = extApp(t, eof)
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("EOF front matter block = %+v", blocks)
	}
	if got := a.Document().Buffer().String(); got != eof {
		t.Fatalf("EOF buffer changed to %q", got)
	}
	// CRLF front matter hides the normalized lines and keeps CRLF bytes.
	const crlf = "---\r\ntitle: T\r\n---\r\nBody\r\n"
	a, _ = extApp(t, crlf)
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("CRLF front matter blocks = %+v", blocks)
	}
	if !hasReplacementRange(a.State().Replacements(), 0, len("---\ntitle: T\n---\n")) {
		t.Fatalf("CRLF front matter range wrong: %+v", a.State().Replacements())
	}
	if got := string(a.Document().Bytes()); got != crlf {
		t.Fatalf("CRLF front matter bytes changed to %q", got)
	}
	// Unclosed leading --- is ordinary Markdown, not front matter.
	a, _ = extApp(t, "---\nunclosed\n")
	for _, b := range a.State().Blocks() {
		if b.Label == "Front matter" || strings.HasPrefix(b.Label, "Front matter:") {
			t.Fatalf("malformed front matter became a block: %+v", b)
		}
	}
}

func TestShellExtensionsTOC(t *testing.T) {
	const src = "[TOC]\n\n# One\n## Two\n\n## \n\n### **Bold**\n"
	a, tr := extApp(t, src)
	blocks := a.State().Blocks()
	if len(blocks) != 1 {
		t.Fatalf("TOC blocks = %+v", blocks)
	}
	toc := blocks[0]
	if toc.Line != 0 || toc.Label != "Table of contents" || !toc.Interactive || toc.Content == nil {
		t.Fatalf("TOC block = %+v", toc)
	}
	wantHeight := float32(16 + 4*tocRowHeight)
	if toc.Height != wantHeight {
		t.Fatalf("TOC height = %v, want %v", toc.Height, wantHeight)
	}
	lineEnd := strings.IndexByte(src, '\n') + 1
	if !hasReplacementRange(a.State().Replacements(), 0, lineEnd) {
		t.Fatalf("TOC source not hidden: %+v", a.State().Replacements())
	}
	for _, label := range []string{"One", "Two", "(empty heading)", "Bold"} {
		if _, ok := tr.AccessByRole(ui.RoleLink, label); !ok {
			t.Fatalf("TOC entry %q is not an accessible link", label)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
	// A selection on the TOC line reveals its exact source.
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("revealed TOC kept blocks: %+v", blocks)
	}
	if hasReplacementRange(a.State().Replacements(), 0, lineEnd) {
		t.Fatal("revealed TOC still hidden")
	}
	// No headings still draws an empty-state block.
	a, tr = extApp(t, "[TOC]\n")
	blocks = a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Height != float32(16+tocRowHeight) {
		t.Fatalf("empty TOC block = %+v", blocks)
	}
	if !tr.HasText("No headings") {
		t.Fatal("empty TOC has no empty-state text")
	}
	// TOC inside a fence is source, not a block.
	a, _ = extApp(t, "```\n[TOC]\n```\n")
	for _, b := range a.State().Blocks() {
		if b.Label == "Table of contents" {
			t.Fatalf("fenced TOC became a block: %+v", b)
		}
	}
	// CRLF and CJK headings: the normalized TOC line hides and CRLF bytes
	// stay intact; entries stay readable.
	const crlf = "[TOC]\r\n\r\n# 中文标题\r\n"
	a, tr = extApp(t, crlf)
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("CRLF TOC blocks = %+v", blocks)
	}
	if !hasReplacementRange(a.State().Replacements(), 0, len("[TOC]\n")) {
		t.Fatalf("CRLF TOC range wrong: %+v", a.State().Replacements())
	}
	if got := string(a.Document().Bytes()); got != crlf {
		t.Fatalf("CRLF TOC bytes changed to %q", got)
	}
	if _, ok := tr.AccessByRole(ui.RoleLink, "中文标题"); !ok {
		t.Fatal("CJK TOC entry is not accessible")
	}
	// Editing headings updates the TOC block on the next Apply.
	a, tr = extApp(t, "[TOC]\n\n# One\n")
	buf := a.Document().Buffer()
	buf.Edit(editor.Edit{Start: buf.Len(), End: buf.Len(), Text: "\n## Added\n"})
	a.State().Select(buf.Len(), buf.Len())
	a.Apply()
	tr.Frame()
	blocks = a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Height != float32(16+2*tocRowHeight) {
		t.Fatalf("updated TOC block = %+v", blocks)
	}
	if _, ok := tr.AccessByRole(ui.RoleLink, "Added"); !ok {
		t.Fatal("new heading did not appear in the TOC")
	}
}

func TestShellExtensionsTOCEntryClickScrollsWithoutEditing(t *testing.T) {
	var b strings.Builder
	b.WriteString("[TOC]\n\n# Top\n\n")
	for i := 0; i < 80; i++ {
		b.WriteString("paragraph line ")
		b.WriteString(strconvItoaSmall(i))
		b.WriteString("\n\n")
	}
	b.WriteString("## Far Heading\n\nTail\n")
	src := b.String()
	a, tr := extApp(t, src)
	// Keep the caret just after the TOC line so the TOC stays visible at
	// the top of the document while the far heading is off screen.
	a.State().Select(len("[TOC]\n"), len("[TOC]\n"))
	a.Apply()
	tr.Frame()
	beforeSel := a.State().Selection()
	beforeScroll := a.State().ScrollY()
	if err := tr.Click("Far Heading"); err != nil {
		t.Fatalf("click TOC entry: %v", err)
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("TOC click changed buffer to %q", got)
	}
	if sel := a.State().Selection(); sel != beforeSel {
		t.Fatalf("TOC click moved selection from %+v to %+v", beforeSel, sel)
	}
	if a.State().ScrollY() <= beforeScroll {
		t.Fatalf("TOC click did not scroll: %v -> %v", beforeScroll, a.State().ScrollY())
	}
}

func TestShellExtensionsHeadingFootnoteRefs(t *testing.T) {
	const src = "[TOC]\n\n# Title[^a]\n\n[^a]: note\n"
	a, tr := extApp(t, src)
	outline := a.outline.Get()
	if len(outline) != 1 || outline[0].Text != "Title1" {
		t.Fatalf("outline = %+v, want Title1", outline)
	}
	if _, ok := tr.AccessByRole(ui.RoleLink, "Title1"); !ok {
		t.Fatal("TOC entry for heading with footnote reference is not accessible as Title1")
	}
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "Table of contents" {
		t.Fatalf("TOC block = %+v", blocks)
	}
	// A heading inside a footnote definition is not a document outline/TOC
	// entry.
	const nested = "[TOC]\n\n[^a]:\n    # Dup\n\nx[^a]\n\n# Dup\n"
	a, tr = extApp(t, nested)
	outline = a.outline.Get()
	if len(outline) != 1 || outline[0].Text != "Dup" {
		t.Fatalf("outline with footnote heading = %+v, want only top-level Dup", outline)
	}
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Height != float32(16+tocRowHeight) {
		t.Fatalf("TOC block with footnote heading = %+v", blocks)
	}
	if _, ok := tr.AccessByRole(ui.RoleLink, "Dup"); !ok {
		t.Fatal("top-level Dup TOC entry missing")
	}
}

func strconvItoaSmall(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [8]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}
