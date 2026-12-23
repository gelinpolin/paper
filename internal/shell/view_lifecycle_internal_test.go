package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/math"
	"github.com/gelinpolin/paper/internal/mermaid"
)

// Switching a reusable tab's view away and back must suspend only the view:
// the active table cell is closed, the flushed cell edit stays in the source,
// and the image/Mermaid/math loaders keep working for new blocks.
func TestReusableTabViewSwitchKeepsStateAndLoaders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 300, 220), 0o644); err != nil {
		t.Fatal(err)
	}
	const tableSrc = "| h | i |\n| --- | --- |\n| x | y |\n"
	docA := document.New(filepath.Join(dir, "a.md"), tableSrc)
	a := New(docA)
	a.SetViewReusable(true)
	mf := &fakeMathEngine{}
	a.math.setEngineFactory(func() (math.Engine, error) { return mf, nil })
	df := &fakeDiagramEngine{}
	a.mermaid.setEngineFactory(func() (mermaid.Engine, error) { return df, nil })

	b := New(document.New(filepath.Join(dir, "b.md"), "# B\n"))
	b.SetViewReusable(true)
	active := ui.NewSignal(0)
	mount := func() {
		ui.DynamicOn(func() int { return active.Get() }, func(id int) {
			if id == 0 {
				a.Mount()
			} else {
				b.Mount()
			}
		})
	}
	tr := ui.NewTester(mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	a.Apply()
	tr.Frame()

	// Edit a table cell and flush it the way a tab switch does.
	a.activateCursor(tableCursor{table: 0, row: 1, col: 0})
	tr.Frame()
	if a.cellState == nil {
		t.Fatal("table cell did not activate")
	}
	a.cellState.Select(a.cellState.Buffer.Len(), a.cellState.Buffer.Len())
	a.cellState.Insert("z")
	a.FlushPending()
	if !strings.Contains(a.Document().Buffer().String(), "xz") {
		t.Fatalf("flushed cell edit missing from source: %q", a.Document().Buffer().String())
	}

	active.Set(1)
	tr.Frame()
	tr.Frame()
	if a.mounted {
		t.Fatal("inactive tab's view stayed mounted")
	}
	if a.cell != nil || a.cellState != nil {
		t.Fatalf("inactive tab kept a stale active cell: cell=%v state=%v", a.cell, a.cellState)
	}

	// Add blocks while the tab is inactive, then switch back; a closed loader
	// would fail every new image/diagram/formula request.
	n := a.Document().Buffer().Len()
	a.Document().Replace(n, n, "\n![pic](pic.png)\n\n```mermaid\ngraph TD\nA-->B\n```\n\n$$\nx^2\n$$\n")
	active.Set(0)
	tr.Frame()
	tr.Frame()
	if !a.mounted {
		t.Fatal("tab's view did not remount")
	}
	if a.cell != nil || a.cellState != nil {
		t.Fatal("remounted tab revived a stale table cell")
	}
	a.Apply()
	a.WaitImages()
	a.WaitDiagrams()
	a.WaitMath()
	tr.Frame()
	tr.Frame()

	if _, state := a.images.bitmap(docA.Path(), "pic.png"); state != imageReady {
		t.Fatalf("image after tab switch state = %v, want ready", state)
	}
	if calls, _, _ := mf.snapshot(); calls == 0 {
		t.Fatal("math loader did not render after tab switch")
	}
	if calls, _, _ := df.snapshot(); calls == 0 {
		t.Fatal("Mermaid loader did not render after tab switch")
	}
	if got := a.Document().Buffer().String(); !strings.Contains(got, "xz") {
		t.Fatalf("source lost the flushed cell edit across tab switch: %q", got)
	}
}
