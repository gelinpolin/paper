package main

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/settings"
	"github.com/gelinpolin/paper/internal/shell"
)

func TestSettingsUIAppliesPersistsAndBroadcastsAcrossTabs(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n\nalpha 中文\n")
	writeTestDoc(t, b, "# B\n\nbeta **bold**\n")
	settingsPath := filepath.Join(dir, "settings.json")
	prefs, err := loadPreferences(settingsPath)
	if err != nil {
		t.Fatalf("loadPreferences: %v", err)
	}
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	if len(wb.tabs) != 2 {
		t.Fatalf("tabs = %d, want 2", len(wb.tabs))
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.SetDark(false)
	tr.Frame()
	tr.Frame()

	// Capture source, selection and undo state for both tabs.
	for _, tab := range wb.tabs {
		tab.app.State().Select(1, 3)
		tab.app.Apply()
	}
	tr.Frame()
	type snapshot struct {
		src     string
		version uint64
		sel     editor.Selection
	}
	before := make([]snapshot, len(wb.tabs))
	for i, tab := range wb.tabs {
		before[i] = snapshot{
			src:     tab.app.Document().Buffer().String(),
			version: tab.app.Document().Buffer().Version(),
			sel:     tab.app.State().Selection(),
		}
	}

	// Cmd/Ctrl+, opens Settings; Tab reaches Body font size; typing a valid
	// number applies to every tab and persists immediately.
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	if !wb.shellWin.SettingsVisible() {
		t.Fatal("Settings did not open from Cmd/Ctrl+,")
	}
	if _, ok := tr.AccessByRole(ui.RoleDialog, "Settings"); !ok {
		t.Fatalf("Settings dialog missing: %q", tr.Texts())
	}
	if !tr.Focused("Appearance") {
		t.Fatal("Settings did not focus Appearance")
	}
	tr.Key(0, ui.KeyTab)
	tr.Frame()
	if !tr.Focused("Body font size") {
		t.Fatal("Tab did not reach Body font size")
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("22")
	tr.Frame()
	tr.Frame()
	for i, tab := range wb.tabs {
		if got := tab.app.FontSize(); got != 22 {
			t.Fatalf("tab %d FontSize = %v, want 22", i, got)
		}
		if got := tab.app.State().Font.Size; got != 22 {
			t.Fatalf("tab %d editor font = %v, want 22", i, got)
		}
	}
	saved, err := settings.Load(settingsPath)
	if err != nil {
		t.Fatalf("reload settings: %v", err)
	}
	if saved.FontSize != 22 || saved.Theme != settings.ThemeSystem {
		t.Fatalf("persisted after font change = %+v", saved)
	}
	if tr.HasText("2 open tab(s); 2 file-backed tab(s) reopen at next launch") == false {
		t.Fatalf("session readout missing: %q", tr.Texts())
	}

	// Escape closes, focus returns to the editor, and reopening reloads the
	// applied values from the store.
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if wb.shellWin.SettingsVisible() {
		t.Fatal("Escape did not close Settings")
	}
	if !tr.Focused("Code editor") {
		t.Fatal("editor focus not restored after closing Settings")
	}
	tr.Key(ui.Cmd, ui.KeyComma)
	tr.Frame()
	if !tr.Focused("Appearance") {
		t.Fatal("reopened Settings did not focus Appearance")
	}
	if font, ok := tr.AccessByRole(ui.RoleTextField, "Body font size"); !ok || font.Value != "22" {
		t.Fatalf("reopened font field = %+v ok=%v, want 22", font, ok)
	}

	// Choose Dark from Appearance using the keyboard: both tabs receive the
	// theme live and it persists.
	tr.Key(0, ui.KeyDown)
	tr.Frame()
	tr.Key(0, ui.KeyD)
	tr.Frame()
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	for i, tab := range wb.tabs {
		if got := tab.app.Theme(); got != shell.ThemeDark {
			t.Fatalf("tab %d Theme = %q, want dark", i, got)
		}
	}
	if !wb.ActiveApp().ThemeDark() {
		t.Fatal("active tab did not apply the dark theme")
	}
	saved, err = settings.Load(settingsPath)
	if err != nil {
		t.Fatalf("reload settings after theme: %v", err)
	}
	if saved.Theme != settings.ThemeDark || saved.FontSize != 22 {
		t.Fatalf("persisted after theme = %+v", saved)
	}
	if err := tr.Click("Close"); err != nil {
		t.Fatalf("Close Settings: %v", err)
	}
	tr.Frame()
	if wb.shellWin.SettingsVisible() {
		t.Fatal("Close did not dismiss Settings")
	}

	// Switching tabs keeps the shared font and theme on the newly mounted
	// document, and no settings change touched any tab's source or history.
	if err := tr.Click("Show a.md"); err != nil {
		t.Fatalf("switch to a.md: %v", err)
	}
	tr.Frame()
	if got := wb.ActiveApp().Document().Buffer().String(); got != before[0].src {
		t.Fatalf("a.md source changed to %q", got)
	}
	if got := wb.ActiveApp().FontSize(); got != 22 {
		t.Fatalf("mounted a.md FontSize = %v, want 22", got)
	}
	if !wb.ActiveApp().ThemeDark() {
		t.Fatal("mounted a.md did not keep the dark theme")
	}
	for i, tab := range wb.tabs {
		if got := tab.app.Document().Buffer().String(); got != before[i].src {
			t.Fatalf("tab %d source changed to %q, want %q", i, got, before[i].src)
		}
		if got := tab.app.Document().Buffer().Version(); got != before[i].version {
			t.Fatalf("tab %d version changed to %d, want %d", i, got, before[i].version)
		}
		if got := tab.app.State().Selection(); got != before[i].sel {
			t.Fatalf("tab %d selection changed to %+v, want %+v", i, got, before[i].sel)
		}
		if tab.app.Document().Buffer().Modified() || tab.app.Document().Buffer().CanUndo() {
			t.Fatalf("tab %d modified/undoable after settings changes", i)
		}
	}

	// Restarting with the same settings file starts with the saved type and
	// theme on the first mounted tab.
	restarted, err := loadPreferences(settingsPath)
	if err != nil {
		t.Fatalf("loadPreferences restart: %v", err)
	}
	wb2 := newWorkbench(restarted, nil)
	if err := wb2.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	tr2 := ui.NewTester(wb2.Mount, 900, 700)
	defer tr2.Close()
	tr2.SetDark(false)
	tr2.Frame()
	tr2.Frame()
	if got := wb2.ActiveApp().FontSize(); got != 22 {
		t.Fatalf("restarted FontSize = %v, want 22", got)
	}
	if got := wb2.ActiveApp().Theme(); got != shell.ThemeDark {
		t.Fatalf("restarted Theme = %q, want dark", got)
	}
	if !wb2.ActiveApp().ThemeDark() {
		t.Fatal("restarted theme did not mount dark")
	}
	if got := wb2.ActiveApp().Document().Buffer().String(); got != before[0].src {
		t.Fatalf("restarted source = %q, want %q", got, before[0].src)
	}
}
