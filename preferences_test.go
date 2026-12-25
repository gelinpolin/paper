package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/settings"
	"github.com/gelinpolin/paper/internal/shell"
)

func TestPreferencesStoreLoadsOldFileAndPersistsShellPrefs(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"fontSize":18,"outlineVisible":true,"workspace":"/old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := loadPreferences(path)
	if err != nil {
		t.Fatalf("loadPreferences: %v", err)
	}
	got := store.Snapshot()
	if got.FontSize != 18 || got.Zoom != settings.DefaultZoom || got.Workspace != "/old" ||
		!got.SidebarVisible || got.SidebarTab != settings.SidebarTabOutline ||
		got.OutlineVisible || got.FileTreeVisible || got.Typewriter || got.FocusMode {
		t.Fatalf("loaded old settings = %+v", got)
	}

	if err := store.ApplyShellPreferences(shell.Preferences{
		Workspace: "/notes", SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1.75,
		Typewriter: true, FocusMode: true,
	}); err != nil {
		t.Fatalf("ApplyShellPreferences: %v", err)
	}
	saved, err := settings.Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if saved.FontSize != 18 || saved.Workspace != "/notes" || !saved.SidebarVisible ||
		saved.SidebarTab != settings.SidebarTabFiles || saved.OutlineVisible || saved.FileTreeVisible ||
		saved.Zoom != 1.75 || !saved.Typewriter || !saved.FocusMode {
		t.Fatalf("saved settings = %+v", saved)
	}

	if err := store.ApplyShellPreferences(shell.Preferences{Zoom: 99}); err != nil {
		t.Fatalf("clamp save: %v", err)
	}
	if got := store.Snapshot().Zoom; got != 3 {
		t.Fatalf("clamped zoom = %v, want 3", got)
	}
}

func TestPreferencesStoreApplySessionPreservesFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := loadPreferences(path)
	if err != nil {
		t.Fatalf("loadPreferences: %v", err)
	}
	if err := store.Modify(func(v *settings.Values) {
		v.FontSize = 19
		v.Workspace = "/notes"
		v.SidebarVisible = true
		v.SidebarTab = settings.SidebarTabFiles
		v.Zoom = 1.25
		v.Typewriter = true
		v.FocusMode = true
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.ApplySession([]string{"/notes/b.md", "/notes/a.md"}, 1); err != nil {
		t.Fatalf("ApplySession: %v", err)
	}
	saved, err := settings.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(saved.SessionTabs) != 2 || saved.SessionTabs[0] != "/notes/b.md" || saved.SessionTabs[1] != "/notes/a.md" || saved.SessionActive != 1 {
		t.Fatalf("session = %v active %d", saved.SessionTabs, saved.SessionActive)
	}
	if saved.FontSize != 19 || saved.Workspace != "/notes" || !saved.SidebarVisible || saved.SidebarTab != settings.SidebarTabFiles || saved.Zoom != 1.25 ||
		!saved.Typewriter || !saved.FocusMode {
		t.Fatalf("session update lost other preferences: %+v", saved)
	}
	// Clearing the session keeps the other fields.
	if err := store.ApplySession(nil, 0); err != nil {
		t.Fatal(err)
	}
	cleared, err := settings.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(cleared.SessionTabs) != 0 || cleared.SessionActive != 0 || cleared.Workspace != "/notes" || cleared.FontSize != 19 ||
		!cleared.Typewriter || !cleared.FocusMode {
		t.Fatalf("cleared session = %+v", cleared)
	}
}

// Editor modes map between shell.Preferences and settings.json, survive a
// simulated restart, and survive unrelated session updates.
func TestPreferencesStoreEditorModesPersistAndRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyShellPreferences(shell.Preferences{Typewriter: true, FocusMode: true, Zoom: 1}); err != nil {
		t.Fatalf("ApplyShellPreferences: %v", err)
	}
	saved, err := settings.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Typewriter || !saved.FocusMode || saved.Zoom != 1 {
		t.Fatalf("saved modes = %+v", saved)
	}
	p := shellPreferencesFromSettings(saved)
	if !p.Typewriter || !p.FocusMode {
		t.Fatalf("shell preferences from settings = %+v", p)
	}

	// Restart: a fresh store loads what was saved.
	restarted, err := loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	rp := shellPreferencesFromSettings(restarted.Snapshot())
	if !rp.Typewriter || !rp.FocusMode {
		t.Fatalf("restarted shell preferences = %+v", rp)
	}
	app := shell.New(document.New("restart.md", "# Hi\n"))
	app.SetPreferences(rp)
	if !app.Typewriter() || !app.FocusMode() || !app.Preferences().Typewriter || !app.Preferences().FocusMode {
		t.Fatalf("restarted app modes = %+v", app.Preferences())
	}

	// Independent updates: Focus off, Typewriter stays on; session writes
	// preserve both.
	if err := store.ApplyShellPreferences(shell.Preferences{Typewriter: true, FocusMode: false, Zoom: 1}); err != nil {
		t.Fatal(err)
	}
	if err := store.ApplySession([]string{"/notes/a.md"}, 0); err != nil {
		t.Fatal(err)
	}
	saved, err = settings.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !saved.Typewriter || saved.FocusMode || len(saved.SessionTabs) != 1 {
		t.Fatalf("saved modes/session = %+v", saved)
	}
}

func TestLoadPreferencesCorruptAndMissing(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing.json")
	store, err := loadPreferences(missing)
	if err != nil {
		t.Fatalf("missing settings errored: %v", err)
	}
	if !reflect.DeepEqual(store.Snapshot(), settings.Default()) {
		t.Fatalf("missing settings = %+v, want defaults", store.Snapshot())
	}

	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err = loadPreferences(path)
	if err == nil {
		t.Fatal("corrupt settings did not report an error")
	}
	if !reflect.DeepEqual(store.Snapshot(), settings.Default()) {
		t.Fatalf("corrupt settings = %+v, want defaults", store.Snapshot())
	}

	if _, err := loadPreferences(""); err == nil {
		t.Fatal("empty settings path did not error")
	}
}

func TestPreferencesApplyToShellAppHeadless(t *testing.T) {
	ws := t.TempDir()
	note := filepath.Join(ws, "note.md")
	if err := os.WriteFile(note, []byte("# Note\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	values := settings.Values{Workspace: ws, SidebarVisible: true, SidebarTab: settings.SidebarTabFiles, Zoom: 1.5}
	prefs := shellPreferencesFromSettings(values)
	app := shell.New(document.New(note, "# Note\n"))
	app.SetPreferences(prefs)
	if !app.SidebarVisible() || !app.FileTreeVisible() || app.SidebarTab() != shell.SidebarTabFiles || app.Zoom() != 1.5 {
		t.Fatalf("shell prefs = %+v zoom=%v", app.Preferences(), app.Zoom())
	}
	if app.Preferences().Workspace != filepath.Clean(ws) {
		t.Fatalf("workspace = %q, want %q", app.Preferences().Workspace, filepath.Clean(ws))
	}
	tr := ui.NewTester(app.Mount, 800, 600)
	t.Cleanup(tr.Close)
	tr.Frame()
	tr.Advance(250 * time.Millisecond)
	tr.Frame()
	tree, ok := tr.AccessByRole(ui.RoleTree, "Files")
	if !ok || tree.Bounds.W <= 0 {
		t.Fatalf("file tree did not mount: %+v found=%v", tree, ok)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md"); !ok {
		t.Fatalf("workspace file is not listed: %q", tr.Texts())
	}
}
