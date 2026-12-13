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
	tab      = editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyTab}
	shiftTab = editor.InputEvent{Kind: editor.InputKeyDown, Key: ui.KeyTab, Mods: ui.Shift}
)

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

// The editor's Markdown newline already continues lists, clears an empty item
// and increments numbers. The app does not reimplement it: it installs a
// language named "Markdown", which is what that path checks.
func TestEditorContinuesLists(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		caret int
		want  string
		line  int
		col   int
	}{
		{"bullet", "- a", 3, "- a\n- ", 1, 2},
		{"ordered", "1. a", 4, "1. a\n2. ", 1, 3},
		{"parenthesis", "2) a", 4, "2) a\n3) ", 1, 3},
		{"nested", "  - a", 5, "  - a\n  - ", 1, 4},
		{"cjk", "- 中", 5, "- 中\n- ", 1, 2},
		{"empty ends the list", "- ", 2, "", 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := inputApp(t, tc.src)
			a.State().Select(tc.caret, tc.caret)
			a.State().Run(editor.Newline)
			if got := a.Document().Buffer().String(); got != tc.want {
				t.Fatalf("buffer %q, want %q", got, tc.want)
			}
			if p := a.State().CursorPos(); p.Line != tc.line || p.Col != tc.col {
				t.Fatalf("caret %+v, want line %d col %d", p, tc.line, tc.col)
			}
		})
	}
}

func TestLanguageIsNamedMarkdown(t *testing.T) {
	a := inputApp(t, "x")
	if lang := a.Document().Buffer().Language(); lang == nil || lang.Name != "Markdown" {
		t.Fatalf("language %+v; the editor's list continuation checks the name", lang)
	}
}

func TestContinuationIsOneUndoStep(t *testing.T) {
	a := inputApp(t, "- a")
	a.State().Select(3, 3)
	a.State().Run(editor.Newline)
	buf := a.Document().Buffer()
	buf.Undo()
	if got := buf.String(); got != "- a" {
		t.Fatalf("one undo left %q", got)
	}
}
