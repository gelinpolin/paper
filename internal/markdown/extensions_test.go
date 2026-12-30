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

func TestFootnoteUnicodeCaseFoldAliases(t *testing.T) {
	for _, pair := range [][2]string{{"Straße", "STRASSE"}, {"İ", "i\u0307"}, {"ﬀ", "ff"}, {"A", "a"}} {
		if got, want := markdown.NormalizeLabel(pair[0]), markdown.NormalizeLabel(pair[1]); got != want {
			t.Errorf("NormalizeLabel(%q) = %q, NormalizeLabel(%q) = %q; want equal", pair[0], got, pair[1], want)
		}
	}
	src := "a[^Straße] b[^STRASSE]\n\n[^STRASSE]: note\n"
	d := markdown.Parse(src)
	refs := 0
	for _, n := range d.Nodes() {
		if n.Kind == markdown.FootnoteRef {
			refs++
			if n.Index != 1 {
				t.Fatalf("footnote ref %q Index = %d, want 1", n.Label, n.Index)
			}
		}
	}
	if refs != 2 {
		t.Fatalf("footnote refs = %d, want 2", refs)
	}
	if got := d.FootnoteNumber("strasse"); got != 1 {
		t.Fatalf("FootnoteNumber(strasse) = %d, want 1", got)
	}
	def, ok := d.FootnoteDef("strasse")
	if !ok || d.FootnoteContent(def) != "note" {
		t.Fatalf("FootnoteDef(strasse) = %+v (%q), %v", def, d.FootnoteContent(def), ok)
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

func TestFootnoteContentTabIndentation(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"tab", "[^a]: line\n\tcont tab\n", "line\ncont tab"},
		{"spaces then tab", "[^a]: line\n  \tcont\n", "line\ncont"},
		{"one space then tab", "[^a]: line\n \tcont\n", "line\ncont"},
		{"three spaces then tab", "[^a]: line\n   \tcont\n", "line\ncont"},
		{"four spaces", "[^a]: line\n    cont\n", "line\ncont"},
		{"five spaces keeps one", "[^a]: line\n     cont\n", "line\n cont"},
		{"tab then space keeps space", "[^a]: line\n\t cont\n", "line\n cont"},
		{"two tabs keep second", "[^a]: line\n\t\tcont\n", "line\n\tcont"},
		{"spaces tab spaces keep two", "[^a]: line\n  \t  cont\n", "line\n  cont"},
		{"crlf tab", "[^a]: line\r\n\tcont\r\n", "line\ncont"},
		{"tab in second paragraph", "[^a]: one\n\n\ttwo\n", "one\n\ntwo"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			def, ok := d.FootnoteDef("a")
			if !ok {
				t.Fatalf("definition not found in %q", tc.src)
			}
			if got := d.FootnoteContent(def); got != tc.want {
				t.Fatalf("FootnoteContent(%q) = %q, want %q", tc.src, got, tc.want)
			}
		})
	}
}

func TestEmptyFootnoteDefinitionInvariant(t *testing.T) {
	for _, src := range []string{
		"x[^a]\n\n[^a]:\n",
		"x[^a]\n\n[^a]:   \n",
		"x[^a]\n\n[^a]:",
		"x[^a]\n\n[^a]:\t\n",
		"> x[^a]\n\n[^a]:\n",
		"- x[^a]\n\n[^a]:\n",
	} {
		d := markdown.Parse(src)
		checkDoc(t, src, d)
		def, ok := d.FootnoteDef("a")
		if !ok {
			t.Fatalf("%q: definition missing", src)
		}
		if def.End < def.MarkerEnd || def.MarkerEnd < def.MarkerStart ||
			def.MarkerStart < def.Start || def.MarkerEnd > len(src) || def.End > len(src) {
			t.Fatalf("%q: definition ranges start=%d end=%d marker=%d..%d", src, def.Start, def.End, def.MarkerStart, def.MarkerEnd)
		}
		if got := d.FootnoteContent(def); got != "" {
			t.Fatalf("%q: empty definition content = %q", src, got)
		}
	}
}

func TestEmptyFootnoteDefinitionResolvesInContainers(t *testing.T) {
	for _, src := range []string{
		"x[^a]\n\n[^a]:\n",
		"> x[^a]\n\n[^a]:\n",
		"- x[^a]\n\n[^a]:\n",
		"| h |\n| - |\n| x[^a] |\n\n[^a]:\n",
	} {
		d := markdown.Parse(src)
		refs := 0
		for _, n := range d.Nodes() {
			if n.Kind == markdown.FootnoteRef && n.Label == "a" {
				refs++
			}
		}
		if refs != 1 {
			t.Fatalf("%q: %d footnote refs, want 1", src, refs)
		}
		text := d.FootnotesText()
		if !strings.Contains(text, "[^a]:\n") {
			t.Fatalf("%q: FootnotesText = %q, want empty definition line", src, text)
		}
		// A synthetic fragment parse with the emitted definitions resolves the
		// reference the same way the document does.
		frag := markdown.ParseFragment("x[^a]\n\n" + text)
		found := false
		for _, n := range frag.Nodes() {
			if n.Kind == markdown.FootnoteRef && n.Label == "a" {
				found = true
			}
		}
		if !found {
			t.Fatalf("%q: synthetic parse did not resolve reference with %q", src, text)
		}
	}
}

func TestFrontMatterTitleCommentsAndTripleQuotes(t *testing.T) {
	cases := []struct {
		name, src, want string
	}{
		{"yaml double comment", "---\ntitle: \"Foo\" # comment\n---\n", "Foo"},
		{"yaml single comment", "---\ntitle: 'Foo' # comment\n---\n", "Foo"},
		{"yaml bare comment", "---\ntitle: Foo # comment\n---\n", "Foo"},
		{"yaml hash without space", "---\ntitle: Foo#bar\n---\n", "Foo#bar"},
		{"yaml quoted hash without space", "---\ntitle: \"Foo\"#comment\n---\n", ""},
		{"yaml quoted trailing junk", "---\ntitle: \"Foo\" trailing\n---\n", ""},
		{"yaml unterminated", "---\ntitle: \"Foo\n---\n", ""},
		{"yaml triple double", "---\ntitle: \"\"\"Foo\"\"\"\n---\n", ""},
		{"yaml triple single", "---\ntitle: '''Foo'''\n---\n", ""},
		{"toml double comment", "+++\ntitle = \"Foo\" # comment\n+++\n", "Foo"},
		{"toml single comment", "+++\ntitle = 'Foo' # comment\n+++\n", "Foo"},
		{"toml bare comment", "+++\ntitle = Foo # comment\n+++\n", "Foo"},
		{"toml comment no space", "+++\ntitle = \"Foo\"#comment\n+++\n", "Foo"},
		{"toml triple double", "+++\ntitle = \"\"\"Multi\"\"\"\n+++\n", ""},
		{"toml triple single", "+++\ntitle = '''Multi'''\n+++\n", ""},
		{"toml multiline start", "+++\ntitle = \"\"\"\nMulti\n\"\"\"\n+++\n", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			fm, ok := d.FrontMatter()
			if !ok {
				t.Fatalf("no front matter for %q", tc.src)
			}
			if fm.Title != tc.want {
				t.Fatalf("Title = %q, want %q (lines %q)", fm.Title, tc.want, fm.Lines)
			}
		})
	}
}

func TestFootnoteNumberingMatchesExportOrder(t *testing.T) {
	// Repro 2: definition before the body, heading reference before body
	// reference, and a definition referencing another footnote.
	const repro2 = "[^a]: see[^b]\n\n# H[^c]\n\nx[^a]\n\n[^b]: B\n[^c]: C\n"
	d := markdown.Parse(repro2)
	checkDoc(t, repro2, d)
	wantRef := map[string]int{"c": 1, "a": 2, "b": 3}
	wantDef := map[string]int{"a": 2, "b": 3, "c": 1}
	refs := map[string][]int{}
	defs := map[string]int{}
	for _, n := range d.Nodes() {
		switch n.Kind {
		case markdown.FootnoteRef:
			refs[n.Label] = append(refs[n.Label], n.Index)
		case markdown.FootnoteDefinition:
			defs[n.Label] = n.Index
		}
	}
	for label, want := range wantRef {
		if len(refs[label]) != 1 || refs[label][0] != want {
			t.Fatalf("repro2 ref %q = %v, want [%d]", label, refs[label], want)
		}
		if got := d.FootnoteNumber(label); got != want {
			t.Fatalf("repro2 FootnoteNumber(%q) = %d, want %d", label, got, want)
		}
	}
	for label, want := range wantDef {
		if defs[label] != want {
			t.Fatalf("repro2 def %q = %d, want %d", label, defs[label], want)
		}
	}
	if outline := d.Outline(); len(outline) != 1 || outline[0].Text != "H1" {
		t.Fatalf("repro2 outline = %+v, want H1", outline)
	}
	if line, ok := d.AnchorLine("h1"); !ok || line != 2 {
		t.Fatalf("repro2 AnchorLine(h1) = %d, %v", line, ok)
	}

	// Repro 1: only c is referenced from the body; a and b (and the b
	// reference inside unreferenced a) stay unnumbered.
	const repro1 = "[^a]: see[^b]\n\n[TOC]\n\n# H[^c]\n\n[^b]: B\n[^c]: C\n"
	d = markdown.Parse(repro1)
	checkDoc(t, repro1, d)
	refs = map[string][]int{}
	defs = map[string]int{}
	for _, n := range d.Nodes() {
		switch n.Kind {
		case markdown.FootnoteRef:
			refs[n.Label] = append(refs[n.Label], n.Index)
		case markdown.FootnoteDefinition:
			defs[n.Label] = n.Index
		}
	}
	if len(refs["c"]) != 1 || refs["c"][0] != 1 {
		t.Fatalf("repro1 ref c = %v, want [1]", refs["c"])
	}
	if len(refs["b"]) != 1 || refs["b"][0] != 0 {
		t.Fatalf("repro1 ref b inside unreferenced definition = %v, want [0]", refs["b"])
	}
	if defs["c"] != 1 || defs["a"] != 0 || defs["b"] != 0 {
		t.Fatalf("repro1 defs = %v, want c=1 a=0 b=0", defs)
	}
	if d.FootnoteNumber("c") != 1 || d.FootnoteNumber("a") != 0 || d.FootnoteNumber("b") != 0 {
		t.Fatalf("repro1 numbers c=%d a=%d b=%d", d.FootnoteNumber("c"), d.FootnoteNumber("a"), d.FootnoteNumber("b"))
	}
	if outline := d.Outline(); len(outline) != 1 || outline[0].Text != "H1" {
		t.Fatalf("repro1 outline = %+v, want H1", outline)
	}
	// Navigation helpers keep source-order first-reference semantics.
	if line, ok := d.FootnoteRefLine("b"); !ok || line != 0 {
		t.Fatalf("repro1 FootnoteRefLine(b) = %d, %v, want line 0", line, ok)
	}
	if rng, ok := d.FootnoteRefRange("b"); !ok || repro1[rng.Start:rng.End] != "[^b]" {
		t.Fatalf("repro1 FootnoteRefRange(b) = %+v, %v", rng, ok)
	}
	if line, ok := d.FootnoteLine("a"); !ok || line != 0 {
		t.Fatalf("repro1 FootnoteLine(a) = %d, %v", line, ok)
	}
}

func TestApplyFootnoteNumbersFromPropagatesNestedFragments(t *testing.T) {
	root := markdown.Parse("[TOC]\n\n# Top[^b]\n\nx[^a]\n\n> - # Sub[^a]\n\n[^a]: A\n[^b]: B\n")
	if root.FootnoteNumber("b") != 1 || root.FootnoteNumber("a") != 2 {
		t.Fatalf("root numbers b=%d a=%d, want 1,2", root.FootnoteNumber("b"), root.FootnoteNumber("a"))
	}
	frag := markdown.ParseFragment("# Sub[^a]\n\n[^a]: A\n[^b]: B\n")
	frag.ApplyFootnoteNumbersFrom(root)
	if frag.FootnoteNumber("a") != 2 || frag.FootnoteNumber("b") != 1 {
		t.Fatalf("fragment numbers a=%d b=%d, want 2,1", frag.FootnoteNumber("a"), frag.FootnoteNumber("b"))
	}
	for _, n := range frag.Nodes() {
		if n.Kind == markdown.FootnoteRef && n.Index != frag.FootnoteNumber(n.Label) {
			t.Fatalf("fragment ref %q Index=%d, FootnoteNumber=%d", n.Label, n.Index, frag.FootnoteNumber(n.Label))
		}
	}
	if outline := frag.Outline(); len(outline) != 1 || outline[0].Text != "Sub2" {
		t.Fatalf("fragment outline = %+v, want Sub2", outline)
	}
	// A nested child fragment inherits the copied map too.
	grand := markdown.ParseFragment("# Deep[^a]\n\n[^a]: A\n[^b]: B\n")
	grand.ApplyFootnoteNumbersFrom(frag)
	if grand.FootnoteNumber("a") != 2 || grand.FootnoteNumber("b") != 1 {
		t.Fatalf("grandchild numbers a=%d b=%d, want 2,1", grand.FootnoteNumber("a"), grand.FootnoteNumber("b"))
	}
	if outline := grand.Outline(); len(outline) != 1 || outline[0].Text != "Deep2" {
		t.Fatalf("grandchild outline = %+v, want Deep2", outline)
	}
	// The root numbering map is not mutated by fragment application.
	if root.FootnoteNumber("a") != 2 || root.FootnoteNumber("b") != 1 {
		t.Fatalf("root numbers changed to a=%d b=%d", root.FootnoteNumber("a"), root.FootnoteNumber("b"))
	}
	// Nil source is a safe no-op.
	frag.ApplyFootnoteNumbersFrom(nil)
	if frag.FootnoteNumber("a") != 2 {
		t.Fatalf("nil ApplyFootnoteNumbersFrom changed numbers: %d", frag.FootnoteNumber("a"))
	}
}

func TestFootnoteNumberingUnreferencedDuplicateAndCycles(t *testing.T) {
	// Unreferenced definitions and references inside them stay 0.
	d := markdown.Parse("[^a]: see[^b]\n\n[^b]: B\n\n# H\n")
	for _, n := range d.Nodes() {
		switch n.Kind {
		case markdown.FootnoteRef, markdown.FootnoteDefinition:
			if n.Index != 0 {
				t.Fatalf("unreferenced %s %q has Index %d, want 0", n.Kind, n.Label, n.Index)
			}
		}
	}
	// Duplicate definitions: only the first is active; the duplicate and
	// references inside it stay 0 and do not affect numbering.
	const dup = "x[^a]\n\n[^a]: first[^b]\n\n[^a]: dup[^b]\n\n[^b]: B\n"
	d = markdown.Parse(dup)
	checkDoc(t, dup, d)
	var defs []markdown.Node
	var refs []markdown.Node
	for _, n := range d.Nodes() {
		if n.Kind == markdown.FootnoteDefinition {
			defs = append(defs, n)
		}
		if n.Kind == markdown.FootnoteRef {
			refs = append(refs, n)
		}
	}
	if len(defs) != 3 || len(refs) != 3 {
		t.Fatalf("duplicate fixture defs=%d refs=%d", len(defs), len(refs))
	}
	if defs[0].Index != 1 || defs[1].Index != 0 || defs[2].Index != 2 {
		t.Fatalf("duplicate def indices = %d,%d,%d, want 1,0,2", defs[0].Index, defs[1].Index, defs[2].Index)
	}
	if refs[0].Index != 1 || refs[1].Index != 2 || refs[2].Index != 0 {
		t.Fatalf("duplicate ref indices = %d,%d,%d, want 1,2,0", refs[0].Index, refs[1].Index, refs[2].Index)
	}
	// Self and mutual cycles reuse existing numbers and terminate.
	d = markdown.Parse("x[^a]\n\n[^a]: self[^a]\n")
	for _, n := range d.Nodes() {
		if n.Kind == markdown.FootnoteRef || n.Kind == markdown.FootnoteDefinition {
			if n.Index != 1 {
				t.Fatalf("self cycle %s %q Index = %d, want 1", n.Kind, n.Label, n.Index)
			}
		}
	}
	d = markdown.Parse("x[^a]\n\n[^a]: to[^b]\n\n[^b]: back[^a]\n")
	for _, n := range d.Nodes() {
		if n.Kind != markdown.FootnoteRef && n.Kind != markdown.FootnoteDefinition {
			continue
		}
		want := 1
		if n.Label == "b" {
			want = 2
		}
		if n.Index != want {
			t.Fatalf("mutual cycle %s %q Index = %d, want %d", n.Kind, n.Label, n.Index, want)
		}
	}
}

func TestOutlineFootnoteRefsAndFootnoteHeadings(t *testing.T) {
	d := markdown.Parse("# Title[^a]\n\n[^a]: note\n")
	outline := d.Outline()
	if len(outline) != 1 || outline[0].Text != "Title1" {
		t.Fatalf("outline = %+v, want Title1", outline)
	}
	if line, ok := d.AnchorLine("title1"); !ok || line != 0 {
		t.Fatalf("AnchorLine(title1) = %d, %v", line, ok)
	}
	if line, ok := d.AnchorLine("Title1"); !ok || line != 0 {
		t.Fatalf("AnchorLine(Title1) = %d, %v", line, ok)
	}
	d = markdown.Parse("# [^a]\n\n[^a]: note\n")
	if outline := d.Outline(); len(outline) != 1 || outline[0].Text != "1" {
		t.Fatalf("only-footnote heading outline = %+v, want 1", outline)
	}
	// Headings inside footnote definitions are footnote content, not document
	// outline entries; they render later in the footnote list.
	d = markdown.Parse("[^a]:\n    # Dup\n\nx[^a]\n\n# Dup\n")
	outline = d.Outline()
	if len(outline) != 1 || outline[0].Text != "Dup" || outline[0].Line != 5 {
		t.Fatalf("outline with footnote heading = %+v, want only top-level Dup at line 5", outline)
	}
}
