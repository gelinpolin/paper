package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

// Cmd+C copies the selection as the preview shows it; Cmd+Shift+C copies the
// source bytes.
func TestCopyFiltered(t *testing.T) {
	a := New(document.New("t.md", "A **bold** word."))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	a.State().Select(2, 10)
	tr.Key(ui.Cmd, ui.KeyC)
	if got := tr.Clipboard(); got != "bold" {
		t.Fatalf("Cmd+C copied %q, want %q", got, "bold")
	}

	a.State().Select(2, 10)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyC)
	if got := tr.Clipboard(); got != "**bold**" {
		t.Fatalf("Cmd+Shift+C copied %q, want the source", got)
	}
}

// A selection that cuts through a construct keeps its syntax.
func TestCopyPartialConstruct(t *testing.T) {
	a := New(document.New("t.md", "**bold**"))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	a.State().Select(0, 4)
	tr.Key(ui.Cmd, ui.KeyC)
	if got := tr.Clipboard(); got != "**bo" {
		t.Fatalf("copied %q", got)
	}
}
