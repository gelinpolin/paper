package editing_test

import (
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/editing"
)

func TestToggleWrapsAndUnwraps(t *testing.T) {
	buf := editor.NewBuffer("abc")
	sel := editing.ToggleEmphasis(buf, editor.Selection{Anchor: 0, Head: 3}, "**")
	if got := buf.String(); got != "**abc**" {
		t.Fatalf("wrapped to %q", got)
	}
	if sel != (editor.Selection{Anchor: 2, Head: 5}) {
		t.Fatalf("selection after wrap is %+v", sel)
	}
	sel = editing.ToggleEmphasis(buf, sel, "**")
	if got := buf.String(); got != "abc" {
		t.Fatalf("unwrapped to %q", got)
	}
	if sel != (editor.Selection{Anchor: 0, Head: 3}) {
		t.Fatalf("selection after unwrap is %+v", sel)
	}
}

func TestToggleOnEmptySelection(t *testing.T) {
	buf := editor.NewBuffer("abc")
	sel := editing.ToggleEmphasis(buf, editor.Selection{Anchor: 1, Head: 1}, "**")
	if got := buf.String(); got != "a****bc" {
		t.Fatalf("inserted %q", got)
	}
	if sel != (editor.Selection{Anchor: 3, Head: 3}) {
		t.Fatalf("caret at %+v", sel)
	}
	sel = editing.ToggleEmphasis(buf, sel, "**")
	if got := buf.String(); got != "abc" {
		t.Fatalf("removed to %q", got)
	}
	if sel != (editor.Selection{Anchor: 1, Head: 1}) {
		t.Fatalf("caret back at %+v", sel)
	}
}

// A selection that already selects the markers loses them, rather than
// gaining another pair.
func TestToggleSelectionIncludingMarkers(t *testing.T) {
	buf := editor.NewBuffer("**abc**")
	sel := editing.ToggleEmphasis(buf, editor.Selection{Anchor: 0, Head: 7}, "**")
	if got := buf.String(); got != "abc" {
		t.Fatalf("unwrapped to %q", got)
	}
	if sel != (editor.Selection{Anchor: 0, Head: 3}) {
		t.Fatalf("selection %+v", sel)
	}
}

// One toggle is one undo step, whatever edits it took.
func TestToggleIsOneUndoStep(t *testing.T) {
	buf := editor.NewBuffer("abc")
	if buf.CanUndo() {
		t.Fatal("a fresh buffer has nothing to undo")
	}
	editing.ToggleEmphasis(buf, editor.Selection{Anchor: 0, Head: 3}, "**")
	if !buf.CanUndo() {
		t.Fatal("no undo step after a toggle")
	}
	buf.Undo()
	if got := buf.String(); got != "abc" {
		t.Fatalf("one undo left %q", got)
	}
	if buf.CanUndo() {
		t.Fatal("a toggle took more than one undo step")
	}
}
