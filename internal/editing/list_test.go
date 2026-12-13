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

func TestContinueItem(t *testing.T) {
	for _, tc := range []struct {
		name   string
		src    string
		caret  int
		want   string
		wantAt int
	}{
		{"bullet", "- a", 3, "- a\n- ", 6},
		{"ordered", "1. a", 4, "1. a\n2. ", 8},
		{"parenthesis", "2) a", 4, "2) a\n3) ", 8},
		{"nested", "  - a", 5, "  - a\n  - ", 10},
		{"cjk", "- 中", 5, "- 中\n- ", 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			buf := editor.NewBuffer(tc.src)
			sel := editing.ContinueItem(buf, editor.Selection{Anchor: tc.caret, Head: tc.caret}, item(t, tc.src, 0))
			if got := buf.String(); got != tc.want {
				t.Fatalf("buffer %q, want %q", got, tc.want)
			}
			if sel != (editor.Selection{Anchor: tc.wantAt, Head: tc.wantAt}) {
				t.Fatalf("caret %+v, want %d", sel, tc.wantAt)
			}
		})
	}
}

func TestEndItem(t *testing.T) {
	buf := editor.NewBuffer("- \nnext")
	sel := editing.EndItem(buf, item(t, buf.String(), 0))
	if got := buf.String(); got != "\nnext" {
		t.Fatalf("buffer %q", got)
	}
	if sel != (editor.Selection{Anchor: 0, Head: 0}) {
		t.Fatalf("caret %+v", sel)
	}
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
