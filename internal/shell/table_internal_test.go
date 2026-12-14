package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

// A save must include the active cell field's latest text even when no frame
// has run the signal-to-buffer effect yet.
func TestSaveFlushesActiveCell(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := New(doc)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	// Set the field's signal directly: no frame runs the effect that writes it
	// to the buffer before Save.
	a.cellText.Set("12")
	a.Save()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(data); !strings.Contains(got, "| 12 | 2 |") {
		t.Fatalf("Save omitted the active cell's last text:\n%s", got)
	}
}
