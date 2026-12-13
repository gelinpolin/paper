package editing_test

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
	"github.com/gelinpolin/paper/internal/markdown"
)

func item(t *testing.T, src string, line int) markdown.Item {
	t.Helper()
	it, ok := markdown.Parse(src).ItemAt(line)
	if !ok {
		t.Fatalf("%q line %d is not an item", src, line)
	}
	return it
}

func TestIndentItem(t *testing.T) {
	buf := editor.NewBuffer("- a")
	sel := editing.IndentItem(buf, editor.Selection{Anchor: 3, Head: 3}, item(t, buf.String(), 0), 1)
	if got := buf.String(); got != "  - a" {
		t.Fatalf("indented to %q", got)
	}
	if sel != (editor.Selection{Anchor: 5, Head: 5}) {
		t.Fatalf("caret %+v", sel)
	}

	buf = editor.NewBuffer("  - a")
	sel = editing.IndentItem(buf, editor.Selection{Anchor: 5, Head: 5}, item(t, buf.String(), 0), -1)
	if got := buf.String(); got != "- a" {
		t.Fatalf("outdented to %q", got)
	}
	if sel != (editor.Selection{Anchor: 3, Head: 3}) {
		t.Fatalf("caret %+v", sel)
	}

	buf = editor.NewBuffer("- a")
	before := editor.Selection{Anchor: 0, Head: 0}
	if sel := editing.IndentItem(buf, before, item(t, buf.String(), 0), -1); sel != before || buf.String() != "- a" {
		t.Fatalf("outdenting past the margin changed %q to %+v", buf.String(), sel)
	}
}
