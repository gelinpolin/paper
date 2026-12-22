package shell_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func joinedTexts(tr interface{ Texts() []string }) string {
	return strings.Join(tr.Texts(), "\n")
}

func hasReplacementAt(rs []editor.Replacement, start, end int) bool {
	for _, r := range rs {
		if r.Start == start && r.End == end {
			return true
		}
	}
	return false
}

// Acceptance A native rendering: an inline-styled block becomes one native
// HTML block, hides its source, and leaves the buffer untouched.
func TestHTMLCSSInlineStyleRendersNativeBlock(t *testing.T) {
	const src = "<p style=\"color: red; font-weight: bold;\">\n    Hello World\n</p>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	blocks := a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Label != "HTML" || blocks[0].Content == nil || blocks[0].Height <= 0 {
		t.Fatalf("blocks = %+v, want one native HTML block", blocks)
	}
	if rs := a.State().Replacements(); !hasReplacementAt(rs, 0, len(src)) {
		t.Fatalf("replacements = %+v, want the block source hidden", rs)
	}
	if texts := joinedTexts(tr); !strings.Contains(texts, "Hello World") {
		t.Fatalf("rendered texts = %q, want Hello World", texts)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Acceptance B native rendering: nested inline styles render one native block
// and reveal only when the caret enters it.
func TestHTMLCSSNestedStylesRenderNativeBlock(t *testing.T) {
	const src = "<div style=\"color: #333;\">\n    <strong style=\"color: red;\">\n        Hello\n        <del>World</del>\n    </strong>\n</div>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "HTML" {
		t.Fatalf("blocks = %+v", blocks)
	}
	texts := joinedTexts(tr)
	if !strings.Contains(texts, "Hello") || !strings.Contains(texts, "World") {
		t.Fatalf("rendered texts = %q, want Hello and World", texts)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
	a.State().Select(strings.Index(src, "World"), strings.Index(src, "World"))
	a.Apply()
	tr.Frame()
	if rs := a.State().Replacements(); len(rs) != 0 {
		t.Fatalf("caret inside the block left replacements %+v", rs)
	}
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("editing the block kept the native block: %+v", blocks)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("revealing changed the source to %q", got)
	}
}

// Acceptance C native rendering: <style> contributes rules but never becomes
// visible content or a block; the styled div is one native block.
func TestHTMLCSSStyleElementRendersOnlyContent(t *testing.T) {
	const src = "<style>\n.note {\n    background-color: #f5f5f5;\n    padding: 12px;\n    border-radius: 8px;\n}\n\n.note strong {\n    color: #d33;\n}\n</style>\n\n<div class=\"note\">\n    <strong>Important</strong>\n    <p>Notice content.</p>\n</div>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	blocks := a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Label != "HTML" || blocks[0].Content == nil {
		t.Fatalf("blocks = %+v, want only the div block", blocks)
	}
	styleStart := strings.Index(src, "<style>")
	styleEnd := strings.Index(src, "</style>") + len("</style>\n")
	divStart := strings.Index(src, "<div")
	if rs := a.State().Replacements(); !hasReplacementAt(rs, styleStart, styleEnd) || !hasReplacementAt(rs, divStart, len(src)) {
		t.Fatalf("replacements = %+v, want style and div source hidden", rs)
	}
	texts := joinedTexts(tr)
	if !strings.Contains(texts, "Important") || !strings.Contains(texts, "Notice content.") {
		t.Fatalf("rendered texts = %q", texts)
	}
	// Caret inside the style source reveals the CSS text for editing, but no
	// block is created for the <style> element.
	at := strings.Index(src, ".note")
	a.State().Select(at, at)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("style reveal created blocks %+v", blocks)
	}
	if rs := a.State().Replacements(); len(rs) != 1 || !hasReplacementAt(rs, divStart, len(src)) {
		t.Fatalf("style reveal replacements = %+v, want only div hidden", rs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Acceptance D native rendering: Markdown headings, bold and strikethrough
// keep working alongside a styled HTML block.
func TestHTMLCSSMarkdownMixRenders(t *testing.T) {
	const src = "# Document\n\n这是 **Markdown 粗体**。\n\n<div style=\"padding: 12px; background-color: #f5f5f5;\">\n    <strong>HTML 粗体</strong>\n</div>\n\n继续 Markdown，包含 ~~删除线~~。\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "HTML" {
		t.Fatalf("blocks = %+v", blocks)
	}
	divStart := strings.Index(src, "<div")
	divEnd := strings.Index(src, "</div>") + len("</div>\n")
	if rs := a.State().Replacements(); !hasReplacementAt(rs, divStart, divEnd) || len(rs) < 4 {
		t.Fatalf("replacements = %+v, want Markdown markers and the HTML block hidden", rs)
	}
	styled := false
	for _, s := range a.State().LineStyles() {
		if s.Line == 0 && s.Font.Size > 20 {
			styled = true
		}
	}
	if !styled {
		t.Fatalf("heading line style missing: %+v", a.State().LineStyles())
	}
	if texts := joinedTexts(tr); !strings.Contains(texts, "HTML 粗体") {
		t.Fatalf("rendered texts = %q, missing the HTML block text", texts)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// Acceptance F: rendering, revealing, editing outside and Undo/Redo leave
// the source exact and keep the block in sync.
func TestHTMLCSSSourceIntegrityAndUndoRedo(t *testing.T) {
	const src = "# Doc\n\n<div style=\"color: red; padding: 8px;\">\n    <strong>Bold</strong>\n</div>\n\ntail\n"
	divStart := strings.Index(src, "<div")
	divEnd := strings.Index(src, "</div>") + len("</div>\n")
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("blocks = %+v", blocks)
	}
	if rs := a.State().Replacements(); !hasReplacementAt(rs, divStart, divEnd) {
		t.Fatalf("replacements = %+v", rs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source to %q", got)
	}
	tail := strings.Index(src, "tail")
	if _, ok := a.State().Rect(tail); !ok {
		t.Fatal("no source mapping rect after the hidden HTML block")
	}
	// Reveal inside the block, then leave it again.
	inside := strings.Index(src, "Bold")
	a.State().Select(inside, inside)
	a.Apply()
	tr.Frame()
	if rs := a.State().Replacements(); hasReplacementAt(rs, divStart, divEnd) {
		t.Fatalf("revealed block left replacements %+v", rs)
	}
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("revealed block still drew a native block: %+v", blocks)
	}
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if rs := a.State().Replacements(); !hasReplacementAt(rs, divStart, divEnd) {
		t.Fatalf("leaving the block did not hide it again: %+v", rs)
	}
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("leaving the block did not restore the native block: %+v", blocks)
	}
	// Edit Markdown after the block; the HTML source stays untouched.
	a.State().Select(tail, tail+4)
	a.Apply()
	a.ToggleBold()
	tr.Frame()
	edited := a.Document().Buffer().String()
	if !strings.Contains(edited, "**tail**") || !strings.Contains(edited, "<div style=\"color: red; padding: 8px;\">") {
		t.Fatalf("edit changed the wrong bytes: %q", edited)
	}
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("HTML block disappeared after edit: %+v", blocks)
	}
	// One Undo restores the exact original source and the hidden block.
	a.State().Run(editor.Undo)
	a.Apply()
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("Undo left %q, want original %q", got, src)
	}
	if blocks := a.State().Blocks(); len(blocks) != 1 {
		t.Fatalf("HTML block missing after Undo: %+v", blocks)
	}
	if rs := a.State().Replacements(); !hasReplacementAt(rs, divStart, divEnd) {
		t.Fatalf("HTML block not hidden after Undo: %+v", rs)
	}
}

// CSS flex and box properties map onto native layout without panicking, and
// <script> content is never rendered or executed.
func TestHTMLCSSFlexAndScriptSafety(t *testing.T) {
	const src = "<style>\n.card { display: flex; flex-direction: row; justify-content: space-between; align-items: center; gap: 8px; border: 1px solid #ccc; border-radius: 6px; }\n.bad { color: expression(alert(1)); width: url(x); }\n</style>\n\n<div class=\"card bad\"><script>alert(1)</script><span style=\"color: red\">safe</span><div>right</div></div>\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 1 || blocks[0].Label != "HTML" {
		t.Fatalf("blocks = %+v", blocks)
	}
	texts := joinedTexts(tr)
	if !strings.Contains(texts, "safe") || !strings.Contains(texts, "right") {
		t.Fatalf("rendered texts = %q", texts)
	}
	if strings.Contains(texts, "alert(1)") {
		t.Fatalf("script content reached the rendered preview: %q", texts)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}
