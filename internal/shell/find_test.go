package shell_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// Cmd+F opens the editor's own find bar. It seeds the query from the word at
// the caret, counts the matches as the query is typed, and closes on Escape
// with the keyboard back in the editor — all without writing the source.
func TestFindBarFindsWithoutChangingSource(t *testing.T) {
	const src = "alpha beta alpha\n\ngamma\n"
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()

	tr.Key(ui.Cmd, ui.KeyF)
	tr.Frame()
	if !tr.HasText("Previous match") {
		t.Fatalf("Cmd+F did not open the find bar: %q", tr.Texts())
	}
	if q := st.FindQuery().Text; q != "alpha" {
		t.Fatalf("the query seeded from the caret is %q, want alpha", q)
	}
	if n, _ := st.FindMatches(); n != 2 {
		t.Fatalf("%d matches for alpha, want 2", n)
	}

	tr.Type("beta")
	tr.Frame()
	if q := st.FindQuery().Text; q != "beta" {
		t.Fatalf("typing did not change the query to %q", q)
	}
	if n, _ := st.FindMatches(); n != 1 {
		t.Fatalf("%d matches for beta, want 1", n)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("finding changed the source to %q", got)
	}

	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if n, cur := st.FindMatches(); n != 0 || cur != 0 {
		t.Fatalf("the find bar is still open: %d matches, current %d", n, cur)
	}
	if tr.HasText("Previous match") {
		t.Fatalf("Escape left the find bar open: %q", tr.Texts())
	}
	if !st.Focused() {
		t.Fatal("Escape did not give the keyboard back to the editor")
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("closing the find bar changed the source to %q", got)
	}
}

// Cmd+Alt+F opens the same bar with its replacement row. Typing the
// replacement writes nothing; Enter replaces the match, which is one undo step.
func TestReplaceBarReplacesAsOneUndo(t *testing.T) {
	const src = "alpha beta alpha\n"
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()

	tr.Key(ui.Cmd|ui.Alt, ui.KeyF)
	tr.Frame()
	if !tr.HasText("Replace All") {
		t.Fatalf("Cmd+Alt+F did not open the replace bar: %q", tr.Texts())
	}
	if q := st.FindQuery().Text; q != "alpha" {
		t.Fatalf("the query seeded from the caret is %q, want alpha", q)
	}

	field, ok := tr.AccessByRole(ui.RoleTextField, "Replace")
	if !ok {
		t.Fatal("the replace bar has no replacement field")
	}
	tr.ClickAt(ui.Point{X: field.Bounds.X + 8, Y: field.Bounds.Y + field.Bounds.H/2})
	tr.Frame()
	tr.Type("omega")
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("typing the replacement changed the source to %q", got)
	}

	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "omega beta alpha\n"; got != want {
		t.Fatalf("replacing one match wrote %q, want %q", got, want)
	}
	if !a.Document().Modified() {
		t.Fatal("a replace left the document unmodified")
	}

	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if tr.HasText("Replace All") {
		t.Fatalf("Escape left the replace bar open: %q", tr.Texts())
	}
	if !st.Focused() {
		t.Fatal("Escape did not give the keyboard back to the editor")
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo left %q, want %q", got, src)
	}
	if a.Document().Modified() {
		t.Fatal("undo back to the saved text left the document modified")
	}
}

// Replace All replaces every match, and one undo puts them all back.
func TestReplaceAllIsOneUndo(t *testing.T) {
	const src = "alpha beta alpha\n"
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()

	tr.Key(ui.Cmd|ui.Alt, ui.KeyF)
	tr.Frame()
	tr.Type("alpha")
	tr.Frame()

	field, ok := tr.AccessByRole(ui.RoleTextField, "Replace")
	if !ok {
		t.Fatal("the replace bar has no replacement field")
	}
	tr.ClickAt(ui.Point{X: field.Bounds.X + 8, Y: field.Bounds.Y + field.Bounds.H/2})
	tr.Frame()
	tr.Type("omega")
	tr.Frame()
	tr.Click("Replace All")
	tr.Frame()
	if got, want := a.Document().Buffer().String(), "omega beta omega\n"; got != want {
		t.Fatalf("Replace All wrote %q, want %q", got, want)
	}

	tr.Click("Close")
	tr.Frame()
	if !st.Focused() {
		t.Fatal("closing the replace bar did not give the keyboard to the editor")
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("one undo left %q, want %q", got, src)
	}
	if a.Document().Modified() {
		t.Fatal("undo back to the saved text left the document modified")
	}
}

// The editor's own platform shortcut for replace still works beside the app's
// Cmd+Alt+F: Control+H where Control is not Command, and Command+Shift+H on
// macOS.
func TestReplacePlatformShortcut(t *testing.T) {
	const src = "alpha beta\n"
	a, tr := outlineApp(t, src)
	st := a.State()
	st.Select(0, 0)
	a.Apply()
	tr.Frame()

	mods, key := ui.Ctrl, ui.KeyH
	if ui.Cmd != ui.Ctrl {
		mods, key = ui.Cmd|ui.Shift, ui.KeyH
	}
	tr.Key(mods, key)
	tr.Frame()
	if !tr.HasText("Replace All") {
		t.Fatalf("the platform replace shortcut did not open the bar: %q", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("opening replace changed the source to %q", got)
	}
}
