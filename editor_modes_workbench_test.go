package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/settings"
)

// Editor modes live in shell preferences, persist through the workbench store,
// broadcast to every open tab, and come back checked/active after a restart.
func TestWorkbenchEditorModesPersistBroadcastAndRestore(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n\nalpha\n")
	writeTestDoc(t, b, "# B\n\nbeta\n")
	path := filepath.Join(t.TempDir(), "settings.json")
	prefs, err := loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := prefs.Modify(func(v *settings.Values) {
		v.Workspace = dir
		v.SidebarVisible = true
		v.SidebarTab = settings.SidebarTabFiles
		v.Zoom = 1.25
	}); err != nil {
		t.Fatal(err)
	}
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	tabA, tabB := wb.findTabByPath(a), wb.findTabByPath(b)
	if tabA == nil || tabB == nil || wb.activeTab() != tabB {
		t.Fatalf("tabs = %+v active = %v", wb.tabs, wb.activeTab())
	}
	if tabA.app.Typewriter() || tabA.app.FocusMode() || tabB.app.Typewriter() || tabB.app.FocusMode() {
		t.Fatal("new tabs did not start with modes off")
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()

	// Toggling from one tab persists and broadcasts to the other tab without
	// losing unrelated preferences.
	tabB.app.SetTypewriter(true)
	tabB.app.SetFocusMode(true)
	if !tabA.app.Typewriter() || !tabA.app.FocusMode() || !tabB.app.Typewriter() || !tabB.app.FocusMode() {
		t.Fatalf("mode broadcast failed: A=%+v B=%+v", tabA.app.Preferences(), tabB.app.Preferences())
	}
	saved, err := settings.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Typewriter || !saved.FocusMode || saved.Workspace != dir || !saved.SidebarVisible ||
		saved.SidebarTab != settings.SidebarTabFiles || saved.Zoom != 1.25 {
		t.Fatalf("saved after mode toggle = %+v", saved)
	}
	tr.Frame()
	if c := tabB.app.State().Theme.Tokens[editor.TokenDeleted].Color; c.A == 0 || c.A >= 200 {
		t.Fatalf("active tab focus dim token alpha = %d", c.A)
	}

	// A rebuilt menu reflects the saved checkbox states.
	oldWorkbench := workbench
	workbench = wb
	defer func() { workbench = oldWorkbench }()
	items := appMenuTemplate(makeMenuActions())
	view := menuSubmenu(t, items, "View")
	if !viewItem(t, view, menuFocusModeID).Checked || !viewItem(t, view, menuTypewriterID).Checked {
		t.Fatalf("menu checks after toggles: focus=%v typewriter=%v",
			viewItem(t, view, menuFocusModeID).Checked, viewItem(t, view, menuTypewriterID).Checked)
	}

	// Turning Focus Mode off persists independently from Typewriter Mode.
	tabB.app.SetFocusMode(false)
	saved, err = settings.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Typewriter || saved.FocusMode {
		t.Fatalf("saved after Focus off = %+v", saved)
	}
	if tabA.app.Typewriter() != true || tabA.app.FocusMode() {
		t.Fatalf("tab A after Focus off = %+v", tabA.app.Preferences())
	}
	tabB.app.SetFocusMode(true)

	// Restart: a fresh workbench restores both modes into new tabs and menus.
	prefs2, err := loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	wb2 := newWorkbench(prefs2, nil)
	if err := wb2.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	restored := wb2.ActiveApp()
	if restored == nil || !restored.Typewriter() || !restored.FocusMode() {
		t.Fatalf("restored app modes = %+v", restored)
	}
	if c := restored.State().Theme.Tokens[editor.TokenDeleted].Color; c.A == 0 || c.A >= 200 {
		t.Fatalf("restored app focus dim token alpha = %d", c.A)
	}
	workbench = wb2
	items = appMenuTemplate(makeMenuActions())
	view = menuSubmenu(t, items, "View")
	if !viewItem(t, view, menuFocusModeID).Checked || !viewItem(t, view, menuTypewriterID).Checked {
		t.Fatal("restarted menu checks did not restore modes")
	}
}
