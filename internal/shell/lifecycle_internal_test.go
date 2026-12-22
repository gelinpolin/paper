package shell

import (
	"bytes"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

type recordingFileHost struct {
	snaps []editor.Snapshot
}

func (h *recordingFileHost) SetSnapshot(snap editor.Snapshot) {
	h.snaps = append(h.snaps, snap)
}

func (h *recordingFileHost) Save() error { return nil }

func (h *recordingFileHost) State() FileState {
	return FileState{Name: "t.md", Path: "t.md"}
}

func (h *recordingFileHost) text(t *testing.T, i int) string {
	t.Helper()
	var b bytes.Buffer
	if _, err := h.snaps[i].WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Table cell writes push a fresh snapshot immediately, and undo/redo of
// those writes push through Apply like any other source change.
func TestBoundCellWriteAndUndoPushSnapshots(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a := New(document.New("t.md", src))
	host := &recordingFileHost{}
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
	a.cellState.Buffer.Set("12")
	a.flushCell()
	if len(host.snaps) != 1 {
		t.Fatalf("cell write pushed %d snapshots, want 1", len(host.snaps))
	}
	if got := host.text(t, 0); !strings.Contains(got, "| 12 | 2 |") {
		t.Fatalf("pushed snapshot lacks cell write:\n%s", got)
	}
	a.doc.Buffer().Undo()
	a.Apply()
	if len(host.snaps) != 2 {
		t.Fatalf("undo pushed %d snapshots, want 2", len(host.snaps))
	}
	if got := host.text(t, 1); !strings.Contains(got, "| 1 | 2 |") || strings.Contains(got, "| 12 | 2 |") {
		t.Fatalf("undo snapshot wrong:\n%s", got)
	}
	a.doc.Buffer().Redo()
	a.Apply()
	if len(host.snaps) != 3 {
		t.Fatalf("redo pushed %d snapshots, want 3", len(host.snaps))
	}
	if got := host.text(t, 2); !strings.Contains(got, "| 12 | 2 |") {
		t.Fatalf("redo snapshot wrong:\n%s", got)
	}
}
