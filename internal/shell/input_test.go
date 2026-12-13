package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

func inputApp(t *testing.T, src string) *App {
	t.Helper()
	a := New(document.New("t.md", src))
	ui.Render(a.Mount, 900, 700, 1)
	a.Apply()
	return a
}

var (
	enter    = editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyEnter}
	tab      = editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyTab}
	shiftTab = editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyTab, Mods: ui.Shift}
)

func TestEnterContinuesList(t *testing.T) {
	a := inputApp(t, "- a")
	a.State().Select(3, 3)
	if !a.onInput(enter) {
		t.Fatal("Enter was not taken")
	}
	if got := a.Document().Buffer().String(); got != "- a\n- " {
		t.Fatalf("buffer %q", got)
	}
	if p := a.State().CursorPos(); p.Line != 1 || p.Col != 2 {
		t.Fatalf("caret at %+v", p)
	}
}

func TestEnterOnEmptyItemEndsList(t *testing.T) {
	a := inputApp(t, "- ")
	a.State().Select(2, 2)
	if !a.onInput(enter) {
		t.Fatal("Enter was not taken")
	}
	if got := a.Document().Buffer().String(); got != "" {
		t.Fatalf("buffer %q", got)
	}
	if p := a.State().CursorPos(); p.Line != 0 || p.Col != 0 {
		t.Fatalf("caret at %+v", p)
	}
}

func TestEnterLeavesOtherLines(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		sel  editor.Selection
	}{
		{"paragraph", "hello", editor.Selection{Anchor: 5, Head: 5}},
		{"selection in item", "- a", editor.Selection{Anchor: 2, Head: 3}},
		{"before the marker", "- a", editor.Selection{Anchor: 0, Head: 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := inputApp(t, tc.src)
			a.State().SetSelections(tc.sel)
			if a.onInput(enter) {
				t.Fatal("Enter was taken")
			}
			if got := a.Document().Buffer().String(); got != tc.src {
				t.Fatalf("buffer %q", got)
			}
		})
	}
}

func TestTabIndentsAndOutdents(t *testing.T) {
	a := inputApp(t, "- a")
	a.State().Select(3, 3)
	if !a.onInput(tab) {
		t.Fatal("Tab was not taken")
	}
	if got := a.Document().Buffer().String(); got != "  - a" {
		t.Fatalf("buffer %q", got)
	}
	if p := a.State().CursorPos(); p.Line != 0 || p.Col != 5 {
		t.Fatalf("caret at %+v", p)
	}
	a.Apply()
	if !a.onInput(shiftTab) {
		t.Fatal("Shift+Tab was not taken")
	}
	if got := a.Document().Buffer().String(); got != "- a" {
		t.Fatalf("buffer %q", got)
	}
	if p := a.State().CursorPos(); p.Line != 0 || p.Col != 3 {
		t.Fatalf("caret at %+v", p)
	}
}

func TestTabLeavesParagraphs(t *testing.T) {
	a := inputApp(t, "text")
	a.State().Select(4, 4)
	if a.onInput(tab) {
		t.Fatal("Tab was taken in a paragraph")
	}
}

func TestListCommandIsOneUndoStep(t *testing.T) {
	a := inputApp(t, "- a")
	a.State().Select(3, 3)
	a.onInput(enter)
	buf := a.Document().Buffer()
	if !buf.CanUndo() {
		t.Fatal("no undo step")
	}
	buf.Undo()
	if got := buf.String(); got != "- a" {
		t.Fatalf("one undo left %q", got)
	}
	if buf.CanUndo() {
		t.Fatal("more than one undo step")
	}
}
