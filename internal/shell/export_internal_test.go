package shell

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

type exportHost struct {
	snaps []editor.Snapshot
	state FileState
}

func (h *exportHost) SetSnapshot(s editor.Snapshot) { h.snaps = append(h.snaps, s) }
func (h *exportHost) Save() error                   { return nil }
func (h *exportHost) State() FileState              { return h.state }

func TestExportTitle(t *testing.T) {
	cases := []struct {
		name  string
		state FileState
		path  string
		want  string
	}{
		{"bound markdown name", FileState{Name: "note.md"}, "/x/note.md", "note"},
		{"bound cjk name", FileState{Name: "中文.markdown"}, "", "中文"},
		{"multi dot name", FileState{Name: "a.b.md"}, "", "a.b"},
		{"numbered untitled name", FileState{Name: "Untitled 2"}, "", "Untitled 2"},
		{"doc base fallback", FileState{}, "/docs/指南.md", "指南"},
		{"empty name and path", FileState{}, "", "Untitled"},
		{"extension only", FileState{Name: ".md"}, "", "Untitled"},
		{"trimmed name", FileState{Name: "  spaced.md  "}, "", "spaced"},
	}
	for _, c := range cases {
		if got := exportTitle(c.state, c.path); got != c.want {
			t.Errorf("%s: exportTitle(%+v, %q) = %q, want %q", c.name, c.state, c.path, got, c.want)
		}
	}
}

func TestExportSourceUntitledDoesNotMutate(t *testing.T) {
	const src = "# 标题\r\n\r\n正文 **粗体**\r\n"
	a := New(document.New("", src))
	v := a.Document().Version()
	got := a.ExportSource()
	if got.Source != src {
		t.Fatalf("source = %q, want exact %q", got.Source, src)
	}
	if got.Title != "Untitled" {
		t.Fatalf("title = %q, want Untitled", got.Title)
	}
	if got.Path != "" {
		t.Fatalf("path = %q, want empty for an untitled document", got.Path)
	}
	if a.Document().Version() != v {
		t.Fatal("export changed the source version")
	}
	if a.Document().Modified() {
		t.Fatal("export marked the document modified")
	}
	if a.Document().Buffer().CanUndo() {
		t.Fatal("export added undo history")
	}
	if again := a.ExportSource(); again != got {
		t.Fatalf("second export = %+v, want %+v", again, got)
	}
}

func TestExportSourceBoundTitlePathAndUndo(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "笔记.markdown")
	const original = "original\n"
	a := New(document.New("", original))
	host := &exportHost{state: FileState{Name: "笔记.markdown", Path: path}}
	a.Bind(host)
	a.Document().Replace(0, 0, "edited ")
	v := a.Document().Version()
	got := a.ExportSource()
	if got.Source != "edited "+original {
		t.Fatalf("source = %q", got.Source)
	}
	if got.Title != "笔记" {
		t.Fatalf("title = %q, want 笔记", got.Title)
	}
	if got.Path != path {
		t.Fatalf("path = %q, want %q", got.Path, path)
	}
	if a.Document().Version() != v {
		t.Fatal("export changed the source version")
	}
	if !a.Document().Modified() {
		t.Fatal("export cleared the pending edit's modified state")
	}
	if len(host.snaps) != 0 {
		t.Fatalf("export pushed %d snapshots, want none before Apply", len(host.snaps))
	}
	a.Document().Buffer().Undo()
	if got := string(a.Document().Bytes()); got != original {
		t.Fatalf("undo after export restored %q, want %q", got, original)
	}
}

func TestExportSourceTitleFromDocPathWithoutHostName(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "指南.md")
	a := New(document.New("", "body"))
	host := &exportHost{state: FileState{Path: path}}
	a.Bind(host)
	got := a.ExportSource()
	if got.Title != "指南" || got.Path != path {
		t.Fatalf("export = %+v, want title 指南 path %q", got, path)
	}
}

func TestExportSourceInSourceCodeMode(t *testing.T) {
	const src = "# 标题\n\n| a | b |\n| --- | --- |\n| 1 | 2 |\n"
	a := New(document.New("", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	a.ToggleSourceMode()
	if !a.sourceMode {
		t.Fatal("ToggleSourceMode did not enter source mode")
	}
	v := a.Document().Version()
	got := a.ExportSource()
	if got.Source != src {
		t.Fatalf("source mode export = %q, want %q", got.Source, src)
	}
	if !a.sourceMode {
		t.Fatal("export left source mode")
	}
	if a.Document().Version() != v || a.Document().Modified() || a.Document().Buffer().CanUndo() {
		t.Fatal("source mode export mutated the document state")
	}
}

func TestExportSourceFlushesActiveCell(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a := New(document.New("", src))
	host := &exportHost{state: FileState{Name: "表格.md"}}
	a.Bind(host)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	if a.cellState == nil {
		t.Fatal("no active cell editor")
	}

	// An unchanged active cell is not flushed: the export is read-only.
	v0 := a.Document().Version()
	if got := a.ExportSource(); got.Source != src {
		t.Fatalf("clean cell export = %q, want %q", got.Source, src)
	}
	if a.Document().Version() != v0 || a.Document().Modified() || len(host.snaps) != 0 {
		t.Fatal("exporting with an unchanged cell mutated the document")
	}

	a.cellState.Buffer.Set("12")
	v1 := a.Document().Version()
	got := a.ExportSource()
	if !strings.Contains(got.Source, "| 12 | 2 |") {
		t.Fatalf("export omitted active cell text:\n%s", got.Source)
	}
	if got.Title != "表格" {
		t.Fatalf("title = %q, want 表格", got.Title)
	}
	if a.Document().Version() == v1 {
		t.Fatal("cell flush did not edit the buffer")
	}
	if len(host.snaps) != 1 {
		t.Fatalf("cell flush pushed %d snapshots, want 1", len(host.snaps))
	}
	v2 := a.Document().Version()
	if again := a.ExportSource(); again.Source != got.Source {
		t.Fatalf("second export changed source:\n%s\n%s", got.Source, again.Source)
	}
	if a.Document().Version() != v2 {
		t.Fatal("second export changed the buffer")
	}
	if len(host.snaps) != 1 {
		t.Fatalf("second export pushed snapshots: %d", len(host.snaps))
	}
	a.Document().Buffer().Undo()
	if undone := a.Document().Buffer().String(); !strings.Contains(undone, "| 1 | 2 |") {
		t.Fatalf("undo after export did not restore the cell source:\n%s", undone)
	}
}
