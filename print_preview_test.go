package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func printSnapshot() shell.ExportData {
	return shell.ExportData{Source: "# Print\n\nBody **text**.\n", Title: "Print", Path: "/work/print.md"}
}

func TestPrintPreviewMenuAndShortcutUniqueness(t *testing.T) {
	calls := map[string]int{}
	var gotWin *mygo.Window
	mark := func(name string) func(*mygo.Window) {
		return func(win *mygo.Window) {
			calls[name]++
			gotWin = win
		}
	}
	items := appMenuTemplate(menuActions{
		printPreview:     mark("print"),
		toggleFocusMode:  mark("focus"),
		toggleTypewriter: mark("typewriter"),
		focusModeOn:      func() bool { return true },
		typewriterOn:     func() bool { return false },
	})
	file, ok := fileMenuOf(t, items)
	if !ok {
		t.Fatal("File menu missing")
	}
	printItem := viewItem(t, file.Submenu, menuPrintID)
	if printItem.Label != menuPrintLabel || printItem.Accelerator != accelPrintPreview || printItem.Role != "" || printItem.Click == nil {
		t.Fatalf("print item = %+v", printItem)
	}
	if printItem.Accelerator == accelQuickOpen {
		t.Fatalf("print accelerator %q collides with Quick Open", printItem.Accelerator)
	}
	if !strings.Contains(strings.ToLower(printItem.ToolTip), "pdf") || !strings.Contains(strings.ToLower(printItem.ToolTip), "viewer") {
		t.Fatalf("print tooltip does not disclose the PDF preview fallback: %q", printItem.ToolTip)
	}
	win := &mygo.Window{}
	printItem.Click(printItem, win)
	if calls["print"] != 1 || gotWin != win {
		t.Fatalf("print click calls=%d win=%v", calls["print"], gotWin)
	}

	view := menuSubmenu(t, items, "View")
	focusItem := viewItem(t, view, menuFocusModeID)
	if focusItem.Label != "Focus Mode" || focusItem.Type != mygo.MenuItemCheckbox ||
		focusItem.Accelerator != accelFocusMode || accelFocusMode != "F8" || !focusItem.Checked || focusItem.Click == nil {
		t.Fatalf("Focus Mode item = %+v", focusItem)
	}
	typeItem := viewItem(t, view, menuTypewriterID)
	if typeItem.Label != "Typewriter Mode" || typeItem.Type != mygo.MenuItemCheckbox ||
		typeItem.Accelerator != accelTypewriter || accelTypewriter != "F9" || typeItem.Checked || typeItem.Click == nil {
		t.Fatalf("Typewriter Mode item = %+v", typeItem)
	}
	focusItem.Click(focusItem, win)
	typeItem.Click(typeItem, win)
	if calls["focus"] != 1 || calls["typewriter"] != 1 || gotWin != win {
		t.Fatalf("mode clicks = %+v win=%v", calls, gotWin)
	}

	// Every non-empty accelerator in Paper's own template is unique.
	seen := map[string]string{}
	var walk func([]*mygo.MenuItem)
	walk = func(ms []*mygo.MenuItem) {
		for _, it := range ms {
			if it.Accelerator != "" {
				if prev, dup := seen[it.Accelerator]; dup {
					t.Errorf("accelerator %q used by both %q and %q", it.Accelerator, prev, it.Label)
				}
				seen[it.Accelerator] = it.Label
			}
			walk(it.Submenu)
		}
	}
	walk(items)
	for _, want := range []string{accelFocusMode, accelTypewriter, accelPrintPreview} {
		if _, ok := seen[want]; !ok {
			t.Errorf("accelerator %q missing from menu template", want)
		}
	}

	// Nil actions leave clickable inert items (Mode menu items are checkboxes
	// with no state closure, so they build unchecked).
	empty := appMenuTemplate(menuActions{})
	emptyFile, _ := fileMenuOf(t, empty)
	inertPrint := viewItem(t, emptyFile.Submenu, menuPrintID)
	if inertPrint.Click == nil {
		t.Fatal("nil print action has no Click handler")
	}
	inertPrint.Click(inertPrint, win)
	emptyView := menuSubmenu(t, empty, "View")
	for _, id := range []string{menuFocusModeID, menuTypewriterID} {
		it := viewItem(t, emptyView, id)
		if it.Click == nil || it.Checked || it.Type != mygo.MenuItemCheckbox {
			t.Fatalf("nil mode item %s = %+v", id, it)
		}
		it.Click(it, win)
	}

	// Keyboard toggles update the existing menu's checkbox items in place.
	live := mygo.NewMenu(appMenuTemplate(menuActions{}))
	syncModeChecks(live, shell.Preferences{FocusMode: true, Typewriter: true})
	if it := live.ItemByID(menuFocusModeID); it == nil || !it.IsChecked() {
		t.Fatalf("Focus Mode menu item not checked after sync: %+v", it)
	}
	if it := live.ItemByID(menuTypewriterID); it == nil || !it.IsChecked() {
		t.Fatalf("Typewriter Mode menu item not checked after sync: %+v", it)
	}
	syncModeChecks(live, shell.Preferences{FocusMode: false, Typewriter: true})
	if live.ItemByID(menuFocusModeID).IsChecked() || !live.ItemByID(menuTypewriterID).IsChecked() {
		t.Fatal("mode menu checks did not track independent mode state")
	}
	syncModeChecks(nil, shell.Preferences{FocusMode: true})

	actions := makeMenuActions()
	if actions.printPreview == nil || actions.toggleFocusMode == nil || actions.toggleTypewriter == nil ||
		actions.focusModeOn == nil || actions.typewriterOn == nil {
		t.Fatal("makeMenuActions did not wire editor modes/printing")
	}
	if actions.focusModeOn() || actions.typewriterOn() {
		t.Fatal("mode menu state defaulted on without a workbench")
	}
	// Expanding the template through MyGo accepts checkbox items and roles.
	expanded := mygo.NewMenu(items)
	if len(expanded.Items()) == 0 {
		t.Fatal("expanded menu is empty")
	}
	if it := expanded.ItemByID(menuFocusModeID); it == nil || !it.IsChecked() {
		t.Fatalf("expanded Focus Mode item = %+v", it)
	}
	if it := expanded.ItemByID(menuTypewriterID); it == nil || it.IsChecked() {
		t.Fatalf("expanded Typewriter item = %+v", it)
	}
}

func TestStartPrintPreviewActionAsyncSnapshotAndSuccess(t *testing.T) {
	root := t.TempDir()
	snap := printSnapshot()
	sourceCalls := 0
	var gotDest string
	var gotSnap shell.ExportData
	writeCalls := 0
	var opened string
	var status string
	var work func()
	startPrintPreviewAction(printPreviewAction{
		source: func() shell.ExportData {
			sourceCalls++
			return snap
		},
		tempRoot: root,
		write: func(dest string, s shell.ExportData) (string, error) {
			writeCalls++
			gotDest, gotSnap = dest, s
			if err := os.WriteFile(dest, []byte("%PDF-1.7\n"), 0o600); err != nil {
				return "", err
			}
			return dest, nil
		},
		open: func(path string) error {
			opened = path
			return nil
		},
		setStatus: func(s string) { status = s },
	}, func(fn func()) { work = fn })

	// The snapshot is taken synchronously; the render/open work is deferred.
	if sourceCalls != 1 || writeCalls != 0 || work == nil {
		t.Fatalf("async launch source=%d write=%d work=%v", sourceCalls, writeCalls, work != nil)
	}
	work()
	if writeCalls != 1 {
		t.Fatalf("write calls = %d, want 1", writeCalls)
	}
	if gotSnap != snap {
		t.Fatalf("snapshot changed: %+v, want %+v", gotSnap, snap)
	}
	if filepath.Base(filepath.Dir(gotDest)) == "" || !strings.HasPrefix(filepath.Base(filepath.Dir(gotDest)), printPreviewPrefix) {
		t.Fatalf("dest %q is not in a private print temp dir", gotDest)
	}
	if opened != gotDest {
		t.Fatalf("opened %q, want written %q", opened, gotDest)
	}
	if !strings.Contains(status, "Print preview PDF opened") || !strings.Contains(status, "preview.pdf") ||
		!strings.Contains(status, "system PDF viewer") {
		t.Fatalf("status = %q", status)
	}
	data, err := os.ReadFile(gotDest)
	if err != nil || !bytes.HasPrefix(data, []byte("%PDF-")) {
		t.Fatalf("written PDF = %q err=%v", data, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || !strings.HasPrefix(entries[0].Name(), printPreviewPrefix) {
		t.Fatalf("temp root after success = %v", entries)
	}
}

func TestPrintPreviewFailuresCleanTempAndReportStatus(t *testing.T) {
	cases := []struct {
		name   string
		write  func(dest string, snap shell.ExportData) (string, error)
		open   func(path string) error
		status string
	}{
		{
			name: "render failure",
			write: func(dest string, _ shell.ExportData) (string, error) {
				_ = os.WriteFile(dest, []byte("partial"), 0o600)
				return "", errors.New("render boom")
			},
			open:   func(string) error { return nil },
			status: "Print preview failed: render boom",
		},
		{
			name:   "empty written path",
			write:  func(string, shell.ExportData) (string, error) { return "", nil },
			open:   func(string) error { return nil },
			status: "Print preview failed: no PDF preview was written",
		},
		{
			name: "open failure",
			write: func(dest string, _ shell.ExportData) (string, error) {
				if err := os.WriteFile(dest, []byte("%PDF-1.7\n"), 0o600); err != nil {
					return "", err
				}
				return dest, nil
			},
			open:   func(string) error { return errors.New("no system viewer") },
			status: "Print preview failed: no system viewer",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			var status string
			startPrintPreviewAction(printPreviewAction{
				source:    printSnapshot,
				tempRoot:  root,
				write:     tc.write,
				open:      tc.open,
				setStatus: func(s string) { status = s },
			}, nil)
			if status != tc.status {
				t.Fatalf("status = %q, want %q", status, tc.status)
			}
			entries, err := os.ReadDir(root)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), printPreviewPrefix) {
					t.Fatalf("failed print left temp dir %q", e.Name())
				}
			}
		})
	}

	// Missing source/write/open is a safe no-op and launches nothing.
	launched := false
	startPrintPreviewAction(printPreviewAction{
		source: printSnapshot,
		write: func(string, shell.ExportData) (string, error) {
			t.Fatal("write called without open")
			return "", nil
		},
	}, func(func()) { launched = true })
	if launched {
		t.Fatal("incomplete print action launched work")
	}
	startPrintPreviewAction(printPreviewAction{}, nil)
}

// The real A4 PDF writer feeds the print preview: a valid PDF is produced in
// the private temp dir, opened, and stale/extra snapshots are pruned to the
// bounded retention while unrelated temp directories are left alone.
func TestPrintPreviewRealPDFAndBoundedPruning(t *testing.T) {
	root := t.TempDir()
	now := time.Now()
	mk := func(name string, age time.Duration) string {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		mod := now.Add(-age)
		if err := os.Chtimes(dir, mod, mod); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	stale := mk(printPreviewPrefix+"stale", 48*time.Hour)
	unrelated := mk("not-paper-print", 48*time.Hour)
	var fresh []string
	for i := 1; i <= 10; i++ {
		fresh = append(fresh, mk(printPreviewPrefix+"fresh-"+string(rune('0'+i/10))+string(rune('0'+i%10)), time.Duration(i)*time.Minute))
	}
	var status, opened string
	startPrintPreviewAction(printPreviewAction{
		source:   printSnapshot,
		tempRoot: root,
		write:    writePDFForDocument,
		open: func(path string) error {
			opened = path
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if !bytes.HasPrefix(data, []byte("%PDF-")) {
				return errors.New("opener got non-PDF bytes")
			}
			if pages := bytes.Count(data, []byte("/Type /Page")); pages < 1 {
				return errors.New("PDF has no pages")
			}
			return nil
		},
		setStatus: func(s string) { status = s },
	}, nil)
	if !strings.Contains(status, "Print preview PDF opened") {
		t.Fatalf("status = %q, opened=%q", status, opened)
	}
	if _, err := os.Stat(opened); err != nil {
		t.Fatalf("opened PDF missing: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Fatalf("stale snapshot survived pruning: %v", err)
	}
	if info, err := os.Stat(unrelated); err != nil || !info.IsDir() {
		t.Fatalf("unrelated temp dir was removed: %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	kept := 0
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), printPreviewPrefix) {
			kept++
		}
	}
	if kept != printPreviewKeep {
		t.Fatalf("retained print dirs = %d, want %d", kept, printPreviewKeep)
	}
	// The oldest fresh snapshots are the ones evicted.
	for i, dir := range fresh {
		_, err := os.Stat(dir)
		if i >= printPreviewKeep-1 {
			if !os.IsNotExist(err) {
				t.Errorf("old snapshot %s survived (index %d): %v", filepath.Base(dir), i, err)
			}
		} else if err != nil {
			t.Errorf("newer snapshot %s was removed: %v", filepath.Base(dir), err)
		}
	}
}

// The print preview's default source is ExportSource: without an active table
// cell, preparing it must not modify the document, version, dirty flag or undo
// history.
func TestPrintPreviewSourceInvariants(t *testing.T) {
	const src = "# Invariant\n\nBody text.\n"
	doc := document.New("Invariant.md", src)
	app := shell.New(doc)
	ver := doc.Version()
	root := t.TempDir()
	var got shell.ExportData
	startPrintPreviewAction(printPreviewAction{
		source:   app.ExportSource,
		tempRoot: root,
		write: func(dest string, snap shell.ExportData) (string, error) {
			got = snap
			if err := os.WriteFile(dest, []byte("%PDF-1.7\n"), 0o600); err != nil {
				return "", err
			}
			return dest, nil
		},
		open:      func(string) error { return nil },
		setStatus: func(string) {},
	}, nil)
	if got.Source != src || got.Title != "Invariant" || got.Path != "Invariant.md" {
		t.Fatalf("print snapshot = %+v", got)
	}
	if got := doc.Buffer().String(); got != src {
		t.Fatalf("print source changed document: %q", got)
	}
	if doc.Version() != ver || doc.Modified() || doc.Buffer().CanUndo() {
		t.Fatalf("print source changed version/dirty/undo: ver=%d modified=%v canUndo=%v", doc.Version(), doc.Modified(), doc.Buffer().CanUndo())
	}
}

// With an active table cell holding pending uncommitted text, print preview
// follows App.ExportSource (same as Save/PDF export): the pending cell text is
// committed as an ordinary undoable edit, the snapshot includes it, the main
// selection stays put, and the print action itself performs no further
// document mutation. The pending text is written straight into the active cell
// editor without a frame so the sync effect has not committed it yet.
func TestPrintPreviewActiveCellFlushesPendingText(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	doc := document.New("Table.md", src)
	app := shell.New(doc)
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	app.Apply()
	tr.Frame()
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	cellState := app.ActiveCellState()
	if cellState == nil {
		t.Fatal("no active table cell after click")
	}
	selBefore := app.State().Selection()
	verBefore := doc.Version()
	cellState.Buffer.Set("19")
	if strings.Contains(doc.Buffer().String(), "19") {
		t.Fatalf("fixture committed pending cell text before print action: %q", doc.Buffer().String())
	}
	if doc.Version() != verBefore || doc.Buffer().CanUndo() {
		t.Fatalf("pending cell setup mutated document: ver=%d canUndo=%v", doc.Version(), doc.Buffer().CanUndo())
	}

	root := t.TempDir()
	var got shell.ExportData
	var status string
	startPrintPreviewAction(printPreviewAction{
		source:   app.ExportSource,
		tempRoot: root,
		write: func(dest string, snap shell.ExportData) (string, error) {
			got = snap
			if err := os.WriteFile(dest, []byte("%PDF-1.7\n"), 0o600); err != nil {
				return "", err
			}
			return dest, nil
		},
		open:      func(string) error { return nil },
		setStatus: func(s string) { status = s },
	}, nil)
	if !strings.Contains(got.Source, "| 19 | 2 |") {
		t.Fatalf("print snapshot omitted pending active cell text: %q", got.Source)
	}
	if !strings.Contains(doc.Buffer().String(), "| 19 | 2 |") {
		t.Fatalf("buffer lacks committed active cell text: %q", doc.Buffer().String())
	}
	if doc.Version() <= verBefore {
		t.Fatalf("active-cell flush did not increase version: %d -> %d", verBefore, doc.Version())
	}
	if !doc.Buffer().CanUndo() {
		t.Fatal("active-cell flush did not create an undoable edit")
	}
	if !strings.Contains(status, "Print preview PDF opened") {
		t.Fatalf("status = %q", status)
	}
	if app.State().Selection() != selBefore {
		t.Fatalf("print snapshot changed main selection: %+v -> %+v", selBefore, app.State().Selection())
	}
	// A second snapshot is strictly read-only.
	verAfter := doc.Version()
	again := app.ExportSource()
	if again.Source != got.Source || doc.Version() != verAfter || !doc.Buffer().CanUndo() {
		t.Fatal("follow-up print snapshot mutated the document")
	}
	doc.Buffer().Undo()
	if restored := doc.Buffer().String(); restored != src {
		t.Fatalf("undo after print snapshot = %q, want original %q", restored, src)
	}
}
