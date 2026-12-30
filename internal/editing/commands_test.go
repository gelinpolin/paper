package editing_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

func sel(a, b int) editor.Selection { return editor.Selection{Anchor: a, Head: b} }

func TestSetHeading(t *testing.T) {
	buf := editor.NewBuffer("hello\n  world\n# old\n")
	got := editing.SetHeading(buf, sel(0, 0), 2)
	if want := "## hello\n  world\n# old\n"; buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
	if got != sel(3, 3) {
		t.Fatalf("caret %+v", got)
	}
	// Replace an existing marker and preserve indentation on another line.
	editing.SetHeading(buf, sel(0, buf.Len()), 3)
	if want := "### hello\n  ### world\n### old\n"; buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
	// Paragraph level removes all heading markers.
	editing.SetHeading(buf, sel(0, buf.Len()), 0)
	if want := "hello\n  world\nold\n"; buf.String() != want {
		t.Fatalf("got %q, want %q", buf.String(), want)
	}
}

func TestBackspaceHeadingPrefix(t *testing.T) {
	for _, tc := range []struct {
		name      string
		src       string
		caret     int
		selEnd    int
		want      string
		wantCaret int
		changed   bool
	}{
		{"empty h2", "## ", 3, 3, "", 0, true},
		{"h2 text", "## hello", 3, 3, "hello", 0, true},
		{"empty h6", "###### ", 7, 7, "", 0, true},
		{"quoted", "> ## ", 5, 5, "> ", 2, true},
		{"indented", "  ### title", 6, 6, "  title", 2, true},
		{"bullet heading", "- ## hello\n", 5, 5, "- hello\n", 2, true},
		{"ordered heading", "1. ## hello\n", 6, 6, "1. hello\n", 3, true},
		{"quoted list heading", "> - ## hello\n", 7, 7, "> - hello\n", 4, true},
		{"task heading", "- [ ] ## hello\n", 9, 9, "- [ ] hello\n", 6, true},
		{"footnote heading", "[^a]: ## hello\n", 9, 9, "[^a]: hello\n", 6, true},
		{"continuation heading", "- item\n  ## hello\n", 12, 12, "- item\n  hello\n", 9, true},
		{"empty no space", "##", 2, 2, "", 0, true},
		{"tab heading", "##\tTitle\n", 3, 3, "Title\n", 0, true},
		{"quoted tab heading", "> ##\tTitle\n", 5, 5, "> Title\n", 2, true},
		{"list tab heading", "- ##\tTitle\n", 5, 5, "- Title\n", 2, true},
		{"task tab heading", "- [ ] ##\tTitle\n", 9, 9, "- [ ] Title\n", 6, true},
		{"indented tab heading", "  ##\tTitle\n", 5, 5, "  Title\n", 2, true},
		{"empty tab heading", "##\t\n", 3, 3, "\n", 0, true},
		{"closing hashes empty", "## ##\n", 3, 3, "\n", 0, true},
		{"closing hash empty h1", "# #\n", 2, 2, "\n", 0, true},
		{"spaced closing hashes empty", "##  ##\n", 3, 3, "\n", 0, true},
		{"quoted closing hashes empty", "> ## ##\n", 5, 5, "> \n", 2, true},
		{"non-empty closing hashes", "## hello ##\n", 3, 3, "hello ##\n", 0, true},
		{"unicode space is content", "## \u00a0\n", 3, 3, "\u00a0\n", 0, true},
		{"ideographic space is content", "## \u3000 ##\n", 3, 3, "\u3000 ##\n", 0, true},
		{"crlf", "## \r\nnext", 3, 3, "\nnext", 0, true},
		{"caret mid text", "## hello", 5, 5, "## hello", 5, false},
		{"caret after text", "## hello", 8, 8, "## hello", 8, false},
		{"not atx", "##hello", 2, 2, "##hello", 2, false},
		{"setext", "Title\n=====", 3, 3, "Title\n=====", 3, false},
		{"fenced code", "```\n## \n```\n", 7, 7, "```\n## \n```\n", 7, false},
		{"selection", "## ", 0, 3, "## ", 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := editor.NewBuffer(tc.src)
			doc := markdown.Parse(buf.String())
			got, ok := editing.BackspaceHeadingPrefix(buf, doc, sel(tc.caret, tc.selEnd))
			if ok != tc.changed {
				t.Fatalf("changed = %v, want %v", ok, tc.changed)
			}
			if buf.String() != tc.want {
				t.Fatalf("source = %q, want %q", buf.String(), tc.want)
			}
			wantSel := sel(tc.wantCaret, tc.wantCaret)
			if !tc.changed {
				wantSel = sel(tc.caret, tc.selEnd)
			}
			if got != wantSel {
				t.Fatalf("selection = %+v, want %+v", got, wantSel)
			}
		})
	}
}

func TestAdjustHeading(t *testing.T) {
	buf := editor.NewBuffer("para\n# one\n###### six\n")
	editing.AdjustHeading(buf, sel(0, 0), true)
	if got, want := buf.String(), "# para\n# one\n###### six\n"; got != want {
		t.Fatalf("increase paragraph: got %q, want %q", got, want)
	}
	// Increasing a heading makes it more prominent; H1 stays H1.
	editing.SetHeading(buf, sel(0, buf.Len()), 3)
	editing.AdjustHeading(buf, sel(0, buf.Len()), true)
	if got, want := buf.String(), "## para\n## one\n## six\n"; got != want {
		t.Fatalf("increase: got %q, want %q", got, want)
	}
	editing.AdjustHeading(buf, sel(0, buf.Len()), false)
	if got, want := buf.String(), "### para\n### one\n### six\n"; got != want {
		t.Fatalf("decrease: got %q, want %q", got, want)
	}
}

func TestToggleQuote(t *testing.T) {
	buf := editor.NewBuffer("a\n\nb\n")
	editing.ToggleQuote(buf, sel(0, buf.Len()))
	if got, want := buf.String(), "> a\n> \n> b\n"; got != want {
		t.Fatalf("quote: got %q, want %q", got, want)
	}
	editing.ToggleQuote(buf, sel(0, buf.Len()))
	if got, want := buf.String(), "a\n\nb\n"; got != want {
		t.Fatalf("unquote: got %q, want %q", got, want)
	}
}

func TestToggleList(t *testing.T) {
	buf := editor.NewBuffer("a\n  b\nc\n")
	editing.ToggleList(buf, sel(0, buf.Len()), false)
	if got, want := buf.String(), "- a\n  - b\n- c\n"; got != want {
		t.Fatalf("unordered: got %q, want %q", got, want)
	}
	// Convert to ordered.
	editing.ToggleList(buf, sel(0, buf.Len()), true)
	if got, want := buf.String(), "1. a\n  2. b\n3. c\n"; got != want {
		t.Fatalf("ordered: got %q, want %q", got, want)
	}
	// Same target removes markers.
	editing.ToggleList(buf, sel(0, buf.Len()), true)
	if got, want := buf.String(), "a\n  b\nc\n"; got != want {
		t.Fatalf("unlist: got %q, want %q", got, want)
	}
}

func TestToggleCode(t *testing.T) {
	buf := editor.NewBuffer("abc")
	got := editing.ToggleCode(buf, sel(0, 3))
	if buf.String() != "`abc`" || got != sel(1, 4) {
		t.Fatalf("wrap: %q %+v", buf.String(), got)
	}
	editing.ToggleCode(buf, got)
	if buf.String() != "abc" {
		t.Fatalf("unwrap: %q", buf.String())
	}
	// Backticks inside the selection use a longer delimiter.
	buf = editor.NewBuffer("a`b")
	editing.ToggleCode(buf, sel(0, 3))
	if buf.String() != "``a`b``" {
		t.Fatalf("nested backtick: %q", buf.String())
	}
	// Empty caret inserts a pair and puts the caret inside.
	buf = editor.NewBuffer("")
	got = editing.ToggleCode(buf, sel(0, 0))
	if buf.String() != "``" || got != sel(1, 1) {
		t.Fatalf("empty caret: %q %+v", buf.String(), got)
	}
}

func TestToggleUnderline(t *testing.T) {
	buf := editor.NewBuffer("abc")
	got := editing.ToggleUnderline(buf, sel(0, 3))
	if buf.String() != "<u>abc</u>" || got != sel(3, 6) {
		t.Fatalf("wrap: %q %+v", buf.String(), got)
	}
	editing.ToggleUnderline(buf, got)
	if buf.String() != "abc" {
		t.Fatalf("unwrap: %q", buf.String())
	}
	buf = editor.NewBuffer("abc")
	got = editing.ToggleUnderline(buf, sel(1, 1))
	if buf.String() != "a<u></u>bc" || got != sel(4, 4) {
		t.Fatalf("caret: %q %+v", buf.String(), got)
	}
}

func TestToggleLinkAndImage(t *testing.T) {
	buf := editor.NewBuffer("text")
	got := editing.ToggleLink(buf, sel(0, 4))
	if buf.String() != "[text]()" || got != sel(7, 7) {
		t.Fatalf("link: %q %+v", buf.String(), got)
	}
	editing.ToggleLink(buf, sel(0, len("[text]()")))
	if buf.String() != "text" {
		t.Fatalf("unlink: %q", buf.String())
	}
	buf = editor.NewBuffer("")
	got = editing.ToggleLink(buf, sel(0, 0))
	if buf.String() != "[]()" || got != sel(1, 1) {
		t.Fatalf("empty link: %q %+v", buf.String(), got)
	}
	buf = editor.NewBuffer("alt")
	got = editing.InsertImage(buf, sel(0, 3))
	if buf.String() != "![alt]()" || got != sel(7, 7) {
		t.Fatalf("image: %q %+v", buf.String(), got)
	}
	buf = editor.NewBuffer("")
	got = editing.InsertImage(buf, sel(0, 0))
	if buf.String() != "![]()" || got != sel(2, 2) {
		t.Fatalf("empty image: %q %+v", buf.String(), got)
	}
}

func TestToggleFence(t *testing.T) {
	buf := editor.NewBuffer("code\n")
	got := editing.ToggleFence(buf, sel(2, 2), "```")
	if buf.String() != "```\ncode\n```\n" {
		t.Fatalf("wrap: %q", buf.String())
	}
	if got != sel(6, 6) {
		t.Fatalf("caret after wrap %+v", got)
	}
	// Unwrap from inside the block.
	editing.ToggleFence(buf, sel(6, 6), "```")
	if buf.String() != "code\n" {
		t.Fatalf("unwrap: %q", buf.String())
	}
	buf = editor.NewBuffer("x = 1\n")
	editing.ToggleFence(buf, sel(0, 0), "$$")
	if buf.String() != "$$\nx = 1\n$$\n" {
		t.Fatalf("math wrap: %q", buf.String())
	}
	editing.ToggleFence(buf, sel(3, 3), "$$")
	if buf.String() != "x = 1\n" {
		t.Fatalf("math unwrap: %q", buf.String())
	}
}

func TestClearInlineFormat(t *testing.T) {
	cases := []struct {
		src, want string
		a, b      int
	}{
		{"**bold** and *it*", "bold and *it*", 2, 6},
		{"**bold** and *it*", "**bold** and it", 13, 15},
		{"~~gone~~ x", "gone x", 2, 6},
		{"`code` x", "code x", 1, 5},
		{"[label](url) x", "label x", 1, 6},
		{"<u>under</u> x", "under x", 3, 8},
		{"***both***", "both", 0, 10},
	}
	for _, tc := range cases {
		buf := editor.NewBuffer(tc.src)
		editing.ClearInlineFormat(buf, sel(tc.a, tc.b))
		if got := strings.TrimSpace(buf.String()); got != tc.want {
			t.Errorf("ClearInlineFormat(%q, %d..%d) = %q, want %q", tc.src, tc.a, tc.b, got, tc.want)
		}
	}
}

func TestDeleteWord(t *testing.T) {
	buf := editor.NewBuffer("hello world")
	got := editing.DeleteWord(buf, sel(2, 2))
	if buf.String() != " world" || got != sel(0, 0) {
		t.Fatalf("DeleteWord = %q %+v", buf.String(), got)
	}
	buf = editor.NewBuffer("hello world")
	got = editing.DeleteWord(buf, sel(6, 11))
	if buf.String() != "hello " || got != sel(6, 6) {
		t.Fatalf("DeleteWord selection = %q %+v", buf.String(), got)
	}
}

func TestSelectWord(t *testing.T) {
	for _, tc := range []struct {
		src  string
		at   int
		want editor.Selection
	}{
		{"hello world", 2, sel(0, 5)},
		{"hello world", 8, sel(6, 11)},
		{"你好，世界", 3, sel(0, 6)}, // CJK word bytes
		{"a b", 1, sel(0, 1)},
	} {
		buf := editor.NewBuffer(tc.src)
		if got := editing.SelectWord(buf, sel(tc.at, tc.at)); got != tc.want {
			t.Errorf("SelectWord(%q, %d) = %+v, want %+v", tc.src, tc.at, got, tc.want)
		}
	}
}

func TestInsertTable(t *testing.T) {
	buf := editor.NewBuffer("")
	got := editing.InsertTable(buf, sel(0, 0))
	if got != sel(2, 2) {
		t.Fatalf("caret %+v", got)
	}
	if !strings.HasPrefix(buf.String(), "|  |  |\n| --- | --- |\n|  |  |\n") {
		t.Fatalf("table %q", buf.String())
	}
}

func TestCommandsAreOneUndoStep(t *testing.T) {
	cases := []struct {
		src string
		sel editor.Selection
		fn  func(*editor.Buffer, editor.Selection) editor.Selection
	}{
		{"a\nb\n", sel(0, 4), func(b *editor.Buffer, s editor.Selection) editor.Selection { return editing.ToggleQuote(b, s) }},
		{"a\nb\n", sel(0, 4), func(b *editor.Buffer, s editor.Selection) editor.Selection { return editing.ToggleList(b, s, false) }},
		{"a\nb\n", sel(0, 4), func(b *editor.Buffer, s editor.Selection) editor.Selection { return editing.ToggleFence(b, s, "```") }},
		{"abc", sel(0, 3), editing.ToggleCode},
		{"abc", sel(0, 3), editing.ToggleUnderline},
		{"abc", sel(0, 3), editing.ToggleLink},
		{"abc", sel(0, 3), editing.InsertImage},
		{"# a\n# b\n", sel(0, 8), func(b *editor.Buffer, s editor.Selection) editor.Selection { return editing.SetHeading(b, s, 2) }},
	}
	for _, tc := range cases {
		buf := editor.NewBuffer(tc.src)
		tc.fn(buf, tc.sel)
		if !buf.CanUndo() {
			t.Errorf("no undo step after edit of %q", tc.src)
			continue
		}
		buf.Undo()
		if buf.String() != tc.src {
			t.Errorf("one undo left %q, want %q", buf.String(), tc.src)
		}
	}
}

func TestToggleCodeLeavesMultipleSpansIntact(t *testing.T) {
	src := "`a` and `b`"
	buf := editor.NewBuffer(src)
	got := editing.ToggleCode(buf, sel(0, len(src)))
	want := "`` `a` and `b` ``"
	if buf.String() != want {
		t.Fatalf("wrap multiple spans: got %q, want %q", buf.String(), want)
	}
	if got != sel(3, len(want)-3) {
		t.Fatalf("wrap selection = %+v", got)
	}
	editing.ToggleCode(buf, got)
	if buf.String() != src {
		t.Fatalf("unwrap multiple spans: got %q, want %q", buf.String(), src)
	}
	// Selecting a whole single span removes its delimiters.
	buf = editor.NewBuffer("`abc`")
	if got := editing.ToggleCode(buf, sel(0, 5)); buf.String() != "abc" || got != sel(0, 3) {
		t.Fatalf("unwrap whole span: %q %+v", buf.String(), got)
	}
}

func TestClearInlineFormatNestedMarkers(t *testing.T) {
	cases := []struct {
		src, want string
		a, b      int
	}{
		{"<u>**bold**</u>", "bold", 5, 9},
		{"~~**both**~~", "both", 4, 8},
		{"<u><ins>x</ins></u>", "x", 8, 9},
		{"<u>a</u> and <ins>b</ins>", "<u>a</u> and b", 15, 19},
	}
	for _, tc := range cases {
		buf := editor.NewBuffer(tc.src)
		editing.ClearInlineFormat(buf, sel(tc.a, tc.b))
		if got := strings.TrimSpace(buf.String()); got != tc.want {
			t.Errorf("ClearInlineFormat(%q) = %q, want %q", tc.src, got, tc.want)
		}
	}
}

func TestCommandsComposeContainerPrefixes(t *testing.T) {
	buf := editor.NewBuffer("> a\n> b\n")
	editing.SetHeading(buf, sel(0, buf.Len()), 2)
	if got, want := buf.String(), "> ## a\n> ## b\n"; got != want {
		t.Fatalf("heading in quote: got %q, want %q", got, want)
	}
	editing.SetHeading(buf, sel(0, buf.Len()), 0)
	if got, want := buf.String(), "> a\n> b\n"; got != want {
		t.Fatalf("paragraph in quote: got %q, want %q", got, want)
	}
	buf = editor.NewBuffer("> a\n> b\n")
	editing.ToggleList(buf, sel(0, buf.Len()), true)
	if got, want := buf.String(), "> 1. a\n> 2. b\n"; got != want {
		t.Fatalf("ordered in quote: got %q, want %q", got, want)
	}
	editing.ToggleList(buf, sel(0, buf.Len()), false)
	if got, want := buf.String(), "> - a\n> - b\n"; got != want {
		t.Fatalf("unordered in quote: got %q, want %q", got, want)
	}
	editing.ToggleList(buf, sel(0, buf.Len()), false)
	if got, want := buf.String(), "> a\n> b\n"; got != want {
		t.Fatalf("unlist in quote: got %q, want %q", got, want)
	}
}

func TestCommandsKeepLineEndings(t *testing.T) {
	writtenBytes := func(b *editor.Buffer) string {
		var sb strings.Builder
		if _, err := b.WriteTo(&sb); err != nil {
			t.Fatalf("WriteTo: %v", err)
		}
		return sb.String()
	}
	buf := editor.NewBuffer("code\r\n")
	editing.ToggleFence(buf, sel(2, 2), "```")
	if got, want := writtenBytes(buf), "```\r\ncode\r\n```\r\n"; got != want {
		t.Fatalf("fence CRLF written: got %q, want %q", got, want)
	}
	editing.ToggleFence(buf, sel(6, 6), "```")
	if got, want := writtenBytes(buf), "code\r\n"; got != want {
		t.Fatalf("unfenced CRLF written: got %q, want %q", got, want)
	}
	buf = editor.NewBuffer("x\r\n")
	editing.ToggleFence(buf, sel(0, 0), "$$")
	if got, want := writtenBytes(buf), "$$\r\nx\r\n$$\r\n"; got != want {
		t.Fatalf("math CRLF written: got %q, want %q", got, want)
	}
	editing.ToggleFence(buf, sel(3, 3), "$$")
	if got, want := writtenBytes(buf), "x\r\n"; got != want {
		t.Fatalf("unmath CRLF written: got %q, want %q", got, want)
	}
	buf = editor.NewBuffer("a\r\nb\r\n")
	editing.InsertTable(buf, sel(1, 1))
	if got, want := writtenBytes(buf), "a\r\n|  |  |\r\n| --- | --- |\r\n|  |  |\r\nb\r\n"; got != want {
		t.Fatalf("table CRLF written: got %q, want %q", got, want)
	}
}

func TestInsertTableOnItsOwnLines(t *testing.T) {
	buf := editor.NewBuffer("hello world")
	got := editing.InsertTable(buf, sel(5, 5))
	want := "hello\n|  |  |\n| --- | --- |\n|  |  |\n world"
	if buf.String() != want {
		t.Fatalf("mid-line table: got %q, want %q", buf.String(), want)
	}
	if got != sel(8, 8) {
		t.Fatalf("caret %+v, want 8", got)
	}
	buf = editor.NewBuffer("abc")
	got = editing.InsertTable(buf, sel(0, 3))
	if want := "|  |  |\n| --- | --- |\n|  |  |\n"; buf.String() != want || got != sel(2, 2) {
		t.Fatalf("replace selection: %q %+v", buf.String(), got)
	}
}

func TestInsertHardBreak(t *testing.T) {
	buf := editor.NewBuffer("ab")
	got := editing.InsertHardBreak(buf, sel(1, 1))
	if buf.String() != "a\\\nb" || got != sel(3, 3) {
		t.Fatalf("InsertHardBreak = %q %+v", buf.String(), got)
	}
	buf = editor.NewBuffer("replace me")
	got = editing.InsertHardBreak(buf, sel(0, 10))
	if buf.String() != "\\\n" || got != sel(2, 2) {
		t.Fatalf("InsertHardBreak selection = %q %+v", buf.String(), got)
	}
	buf = editor.NewBuffer("a")
	editing.InsertHardBreak(buf, sel(1, 1))
	buf.Undo()
	if buf.String() != "a" {
		t.Fatalf("undo left %q", buf.String())
	}
}
