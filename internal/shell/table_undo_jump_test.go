package shell_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/markdown"
)

// A structural table edit from the rendered grid (right-click or toolbar with
// no active cell) must leave the document caret at the edited table, so
// undoing it with Cmd/Ctrl+Z keeps the table in view instead of revealing a
// stale caret at the top of the document.
func TestTableInsertFromGridUndoKeepsViewportAtTable(t *testing.T) {
	var b strings.Builder
	for i := 0; i < 25; i++ {
		fmt.Fprintf(&b, "paragraph line %d filler text here to make it long\n\n", i)
	}
	b.WriteString("| a | b |\n| --- | --- |\n| 1 | 2 |\n\n")
	b.WriteString("tail paragraph after the table\n")
	doc := b.String()
	tableStart := markdown.Parse(doc).Tables()[0].Start
	// The grid edit parks the caret just before the table boundary.
	focusPos := tableStart - 1

	for _, tc := range []string{"Insert column left", "Insert row above", "Insert row below"} {
		t.Run(tc, func(t *testing.T) {
			a, tr := blockApp(t, doc)
			a.Apply()
			tr.Frame()
			tr.Frame()
			// Bring the table into the viewport without moving the main caret,
			// as a user who scrolled to the table and right-clicked it.
			var cell ui.Rect
			for y := 0; y <= 2000 && cell.W == 0; y += 60 {
				a.State().SetScrollY(float64(y))
				a.Apply()
				tr.Frame()
				tr.Frame()
				if r, ok := tr.Find("1"); ok && r.Center().Y > 150 && r.Center().Y < 600 {
					cell = r
				}
			}
			if cell.W == 0 {
				t.Fatal("could not bring table cell into view")
			}
			beforeScroll := a.State().ScrollY()
			if beforeScroll <= 0 {
				t.Fatalf("fixture scroll = %v, want document scrolled to table", beforeScroll)
			}

			tr.RightClickAt(cell.Center())
			tr.Frame()
			if err := tr.ChooseMenuItem(tc); err != nil {
				t.Fatalf("choose %s: %v", tc, err)
			}
			tr.Frame()
			tr.Frame()
			if got := a.Document().Buffer().String(); got == doc {
				t.Fatalf("%s did not edit the table", tc)
			}
			if got := len(a.State().Blocks()); got != 1 {
				t.Fatalf("after %s grid blocks = %d, want 1 (sel=%+v)", tc, got, a.State().Selection())
			}
			if got := a.State().Selection(); got.Head != focusPos || got.Anchor != focusPos {
				t.Fatalf("caret after %s = %+v, want table boundary %d", tc, got, focusPos)
			}
			if got := a.State().ScrollY(); got < beforeScroll-5 || got <= 0 {
				t.Fatalf("%s jumped viewport from %.0f to %.0f", tc, beforeScroll, got)
			}

			tr.Key(ui.Cmd, ui.KeyZ)
			tr.Frame()
			tr.Frame()
			if got := a.Document().Buffer().String(); got != doc {
				t.Fatalf("undo after %s did not restore source:\ngot  %q\nwant %q", tc, got, doc)
			}
			if got := len(a.State().Blocks()); got != 1 || !a.State().Blocks()[0].Interactive {
				t.Fatalf("undo after %s did not restore rendered table: blocks=%+v sel=%+v", tc, a.State().Blocks(), a.State().Selection())
			}
			if got := a.State().ScrollY(); got < beforeScroll-5 || got <= 0 {
				t.Fatalf("undo after %s jumped viewport from %.0f to %.0f (top=%v)", tc, beforeScroll, got, got <= 0)
			}
			if got := a.State().Selection(); got.Head != focusPos || got.Anchor != focusPos {
				t.Fatalf("undo after %s moved caret to %+v, want table boundary %d", tc, got, focusPos)
			}
		})
	}
}
