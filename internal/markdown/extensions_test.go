package markdown_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestExtensionsFixture(t *testing.T) {
	raw, err := os.ReadFile("testdata/extensions.md")
	if err != nil {
		t.Fatalf("fixture missing: %v", err)
	}
	src := string(raw)
	d := markdown.Parse(src)
	if d.Src() != src {
		t.Fatal("parse changed the source")
	}
	fm, ok := d.FrontMatter()
	if !ok {
		t.Fatal("front matter not found")
	}
	if fm.Format != "yaml" || fm.Title != "扩展测试 Extensions" || len(fm.Lines) != 2 {
		t.Fatalf("front matter = %+v", fm)
	}
	if fm.Lines[0] != "title: \"扩展测试 Extensions\"" || fm.Lines[1] != "author: Paper" {
		t.Fatalf("front matter lines = %q", fm.Lines)
	}
	counts := map[markdown.Kind]int{}
	var toc int
	var alertKinds []string
	var alerts []markdown.Node
	for _, n := range d.Nodes() {
		counts[n.Kind]++
		if n.Start < 0 || n.End > len(src) || n.Start > n.End {
			t.Fatalf("%s node out of range: %+v", n.Kind, n)
		}
		for _, m := range n.Markers {
			if m.Start < 0 || m.End > len(src) || m.Start > m.End {
				t.Fatalf("%s marker out of range: %+v", n.Kind, m)
			}
		}
		if n.Kind == markdown.TOC {
			toc++
		}
		if n.Kind == markdown.Quote && n.Alert != "" {
			alertKinds = append(alertKinds, n.Alert)
			alerts = append(alerts, n)
		}
	}
	if counts[markdown.Frontmatter] != 1 || toc != 1 {
		t.Fatalf("counts = %v", counts)
	}
	if counts[markdown.FootnoteRef] != 3 {
		t.Fatalf("footnote refs = %d, want 3 (inside the fence is not one)", counts[markdown.FootnoteRef])
	}
	if counts[markdown.FootnoteDefinition] != 2 {
		t.Fatalf("footnote definitions = %d, want 2", counts[markdown.FootnoteDefinition])
	}
	if strings.Join(alertKinds, ",") != "note,tip,important,warning,caution" {
		t.Fatalf("alert kinds = %v", alertKinds)
	}
	for _, al := range alerts {
		if al.AlertLine < al.Line || al.AlertStart > al.AlertTextStart || al.AlertTextEnd > al.AlertEnd {
			t.Fatalf("alert marker ranges wrong: %+v", al)
		}
		if !strings.HasPrefix(strings.ToLower(src[al.AlertStart:al.AlertEnd]), "> [!") {
			t.Fatalf("alert marker line source = %q", src[al.AlertStart:al.AlertEnd])
		}
	}
	for _, n := range d.Nodes() {
		if n.Kind == markdown.FootnoteDefinition {
			content := d.FootnoteContent(n)
			if !strings.Contains(content, "Continuation line") && n.Label == "note" {
				t.Fatalf("footnote content for note = %q", content)
			}
			if n.Label == "中文" && !strings.Contains(content, "中文脚注") {
				t.Fatalf("CJK footnote content = %q", content)
			}
		}
	}
}

func TestFootnotesParsing(t *testing.T) {
	src := "First[^a] second[^B] again[^a] missing[^none].\r\n\r\n[^a]: line one\r\n    line two **strong**\r\n\r\n    second para\r\n\r\n[^b]: 中文定义\r\n\r\n[^unused]: unreferenced"
	d := markdown.Parse(src)
	var refs []markdown.Node
	var defs []markdown.Node
	for _, n := range d.Nodes() {
		switch n.Kind {
		case markdown.FootnoteRef:
			refs = append(refs, n)
		case markdown.FootnoteDefinition:
			defs = append(defs, n)
		}
	}
	if len(refs) != 3 {
		t.Fatalf("refs = %d: %+v", len(refs), refs)
	}
	if refs[0].Index != 1 || refs[1].Index != 2 || refs[2].Index != 1 {
		t.Fatalf("ref numbers = %d,%d,%d; want 1,2,1", refs[0].Index, refs[1].Index, refs[2].Index)
	}
	if got := src[refs[0].Start:refs[0].End]; got != "[^a]" {
		t.Fatalf("first ref source = %q", got)
	}
	if refs[1].Label != "B" {
		t.Fatalf("second ref label = %q", refs[1].Label)
	}
	if len(defs) != 3 {
		t.Fatalf("defs = %d: %+v", len(defs), defs)
	}
	if defs[0].Index != 1 || defs[1].Index != 2 || defs[2].Index != 0 {
		t.Fatalf("def numbers = %d,%d,%d; want 1,2,0", defs[0].Index, defs[1].Index, defs[2].Index)
	}
	if got := src[defs[0].MarkerStart:defs[0].MarkerEnd]; got != "[^a]: " {
		t.Fatalf("marker = %q", got)
	}
	if got := d.FootnoteContent(defs[0]); got != "line one\nline two **strong**\n\nsecond para" {
		t.Fatalf("content = %q", got)
	}
	if got := d.FootnoteContent(defs[1]); got != "中文定义" {
		t.Fatalf("CJK content = %q", got)
	}
	if line, ok := d.FootnoteLine("a"); !ok || line != 2 {
		t.Fatalf("FootnoteLine(a) = %d, %v", line, ok)
	}
	if line, ok := d.FootnoteLine("b"); !ok || line != 7 {
		t.Fatalf("FootnoteLine(b) = %d, %v", line, ok)
	}
	if line, ok := d.FootnoteRefLine("a"); !ok || line != 0 {
		t.Fatalf("FootnoteRefLine(a) = %d, %v", line, ok)
	}
	if _, ok := d.FootnoteLine("none"); ok {
		t.Fatal("missing definition resolved")
	}
	// Missing definitions stay plain source, not FootnoteRef nodes.
	for _, n := range refs {
		if n.Label == "none" {
			t.Fatalf("undefined footnote became a node: %+v", n)
		}
	}
}

func TestFootnoteDuplicateDefinitionAndAliases(t *testing.T) {
	src := "a[^x] b[^X]\n\n[^x]: first\n\n[^X]: second\n"
	d := markdown.Parse(src)
	var refs, defs []markdown.Node
	for _, n := range d.Nodes() {
		if n.Kind == markdown.FootnoteRef {
			refs = append(refs, n)
		}
		if n.Kind == markdown.FootnoteDefinition {
			defs = append(defs, n)
		}
	}
	if len(refs) != 2 || refs[0].Index != 1 || refs[1].Index != 1 {
		t.Fatalf("refs = %+v", refs)
	}
	if len(defs) != 2 {
		t.Fatalf("defs = %+v", defs)
	}
	first, ok := d.FootnoteDef("X")
	if !ok || d.FootnoteContent(first) != "first" {
		t.Fatalf("first definition = %+v (%q), %v", first, d.FootnoteContent(first), ok)
	}
	line, ok := d.FootnoteLine("x")
	if !ok || line != 2 {
		t.Fatalf("FootnoteLine(x) = %d, %v", line, ok)
	}
}

func TestAlertsParsing(t *testing.T) {
	cases := []struct {
		name string
		src  string
		kind string
		line int
	}{
		{"note", "> [!NOTE]\n> Body", "note", 0},
		{"tip", "> [!TIP]\n> Body", "tip", 0},
		{"important", "> [!IMPORTANT]\n> Body", "important", 0},
		{"warning", "> [!WARNING]\n> Body", "warning", 0},
		{"caution", "> [!CAUTION]\n> Body", "caution", 0},
		{"case", "> [!warning]\n> Body", "warning", 0},
		{"spaces", ">  [!TIP]   \n> Body", "tip", 0},
		{"blank first", ">\n> [!NOTE]\n> Body", "note", 1},
		{"lazy", "> [!NOTE]\nlazy line", "note", 0},
		{"crumb", "> [!NOTE]\r\n> Body\r\n", "note", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			var quote markdown.Node
			for _, n := range d.Nodes() {
				if n.Kind == markdown.Quote {
					quote = n
					break
				}
			}
			if quote.Alert != tc.kind || quote.AlertLine != tc.line {
				t.Fatalf("quote alert = %q line %d, want %q line %d", quote.Alert, quote.AlertLine, tc.kind, tc.line)
			}
			token := tc.src[quote.AlertTextStart:quote.AlertTextEnd]
			if !strings.EqualFold(token, "[!"+strings.ToUpper(tc.kind)+"]") {
				t.Fatalf("marker token = %q", token)
			}
			if quote.AlertStart > quote.AlertTextStart || quote.AlertEnd < quote.AlertTextEnd {
				t.Fatalf("marker range does not hold token: %+v", quote)
			}
			if got := markdown.AlertTitle(tc.kind); got != strings.ToUpper(tc.kind[:1])+tc.kind[1:] {
				t.Fatalf("AlertTitle(%q) = %q", tc.kind, got)
			}
		})
	}
	for _, src := range []string{
		"> [!FOO]\n> Body",
		"> [!NOTE] Body",
		"> [!NOTE]",
		"> > [!NOTE]\n> > Body",
		"> a\n> [!NOTE]\n> Body",
		"\x60\x60\x60\n> [!NOTE]\n> Body\n\x60\x60\x60\n",
	} {
		d := markdown.Parse(src)
		for _, n := range d.Nodes() {
			if n.Kind == markdown.Quote && n.Alert != "" {
				t.Fatalf("%q became alert %q", src, n.Alert)
			}
		}
	}
}

func TestFrontMatterParsing(t *testing.T) {
	cases := []struct {
		name, src, format, title string
		lines                    int
	}{
		{"yaml", "---\ntitle: Hello\n---\n# H\n", "yaml", "Hello", 1},
		{"yaml double", "---\ntitle: \"A: B\"\nauthor: x\n---\nBody\n", "yaml", "A: B", 2},
		{"yaml single", "---\ntitle: 'It''s'\n---\n", "yaml", "It's", 1},
		{"toml", "+++\ntitle = \"Toml Title\"\n+++\nBody\n", "toml", "Toml Title", 1},
		{"toml bare", "+++\ntitle='Bare'\n+++\n", "toml", "Bare", 1},
		{"crlf", "---\r\ntitle: CRLF\r\n---\r\nBody\r\n", "yaml", "CRLF", 1},
		{"eof no newline", "---\ntitle: EOF\n---", "yaml", "EOF", 1},
		{"empty", "---\n---\nBody\n", "yaml", "", 0},
		{"block scalar ignored", "---\ntitle: |\n  line\n---\n", "yaml", "", 2},
		{"nested ignored", "---\nmeta:\n  title: Inner\n---\n", "yaml", "", 2},
		{"closing spaces", "---\ntitle: T\n---   \nBody\n", "yaml", "T", 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			fm, ok := d.FrontMatter()
			if !ok {
				t.Fatalf("no front matter for %q", tc.src)
			}
			if fm.Format != tc.format || fm.Title != tc.title || len(fm.Lines) != tc.lines {
				t.Fatalf("fm = %+v", fm)
			}
			var fmNodes, headings, breaks int
			for _, n := range d.Nodes() {
				switch n.Kind {
				case markdown.Frontmatter:
					fmNodes++
				case markdown.Heading:
					headings++
				case markdown.ThematicBreak:
					breaks++
				}
			}
			if fmNodes != 1 {
				t.Fatalf("front matter nodes = %d", fmNodes)
			}
			if tc.name == "yaml" && (headings != 1 || breaks != 0) {
				t.Fatalf("front matter leaked into structure: headings=%d breaks=%d", headings, breaks)
			}
			if tc.name == "eof no newline" && breaks != 0 {
				t.Fatalf("closed front matter at EOF became a rule: breaks=%d", breaks)
			}
			if fm.Lines != nil {
				// Raw lines must never include fences or line endings.
				for _, l := range fm.Lines {
					if strings.HasSuffix(l, "\r") || strings.HasSuffix(l, "\n") || l == "---" || l == "+++" {
						t.Fatalf("raw metadata line = %q", l)
					}
				}
			}
		})
	}
	// Malformed / not-at-start front matter stays ordinary Markdown.
	for _, src := range []string{
		"---\nunclosed\n\n# H\n",
		"\n---\ntitle: Late\n---\n",
		"+++\nunclosed\n",
	} {
		d := markdown.Parse(src)
		if _, ok := d.FrontMatter(); ok {
			t.Fatalf("%q was read as front matter", src)
		}
	}
	// An unclosed leading --- must remain a paragraph plus setext heading,
	// matching CommonMark rather than becoming a thematic break.
	d := markdown.Parse("---\nunclosed\n\n# H\n")
	if fm, _ := d.FrontMatter(); fm.Format != "" {
		t.Fatal("unexpected front matter")
	}
	// front matter Content is not exposed as body nodes.
	d = markdown.Parse("---\ntitle: X\n---\nBody\n")
	if got := d.Outline(); len(got) != 0 {
		t.Fatalf("front matter produced outline %+v", got)
	}
}

func TestTOCNodeParsing(t *testing.T) {
	cases := []struct {
		src   string
		count int
	}{
		{"[TOC]\n\n# One\n", 1},
		{"[toc]\n\n# One\n", 1},
		{"  [Toc]  \n\n# One\n", 1},
		{"[TOC]\r\n\r\n# One\r\n", 1},
		{"[TOC]\n\n[TOC]\n\n# One\n", 2},
		{"[TOC] extra\n", 0},
		{"\\[TOC]\n", 0},
		{"text\n[TOC]\n", 0},
		{"\x60\x60\x60\n[TOC]\n\x60\x60\x60\n", 0},
		{"> [TOC]\n", 0},
		{"- [TOC]\n", 0},
		{"    [TOC]\n", 0},
	}
	for _, tc := range cases {
		d := markdown.Parse(tc.src)
		count := 0
		for _, n := range d.Nodes() {
			if n.Kind == markdown.TOC {
				count++
				if got := d.Src()[n.Start:n.End]; !strings.EqualFold(strings.TrimSpace(got), "[TOC]") {
					t.Fatalf("TOC node source = %q", got)
				}
			}
		}
		if count != tc.count {
			t.Errorf("%q: %d TOC nodes, want %d", tc.src, count, tc.count)
		}
	}
}
