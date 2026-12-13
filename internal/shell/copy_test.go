package shell

import (
	"strings"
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

// Cmd+C on a link reference definition line must not panic: the definition's
// marker carries the line's newline, which lies outside a selection of the line
// alone, so the line's source is copied as it is.
func TestCopyDefinitionLine(t *testing.T) {
	const src = "See [ref][r].\n\n[ref]: https://example.com\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	start := strings.Index(src, "[ref]:")
	a.State().Select(start, start+len("[ref]: https://example.com"))
	tr.Key(ui.Cmd, ui.KeyC)
	if got := tr.Clipboard(); got != "[ref]: https://example.com" {
		t.Fatalf("Cmd+C copied %q", got)
	}
	if got := a.Status(); got != "Copied" {
		t.Fatalf("status %q", got)
	}
}

// The rendered copy of a task and of a quote uses the same boxes and bars the
// preview draws.
func TestCopyTaskAndQuote(t *testing.T) {
	const src = "- [x] done\n\n> quoted\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	a.State().Select(0, len("- [x] done"))
	tr.Key(ui.Cmd, ui.KeyC)
	if got := tr.Clipboard(); got != "☑ done" {
		t.Fatalf("task copied %q", got)
	}

	start := strings.Index(src, "> quoted")
	a.State().Select(start, start+len("> quoted"))
	tr.Key(ui.Cmd, ui.KeyC)
	if got := tr.Clipboard(); got != "│ quoted" {
		t.Fatalf("quote copied %q", got)
	}
}
