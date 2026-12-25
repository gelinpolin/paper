package main

import (
	"path/filepath"
	"testing"

	"github.com/gelinpolin/paper/internal/settings"
	"github.com/gelinpolin/paper/internal/shell"
)

// Sidebar width persists through settings, survives unrelated Settings changes,
// broadcasts to sibling tabs and is inherited by new/restarted tabs.
func TestWorkbenchSidebarWidthPersistsSurvivesSettingsAndBroadcasts(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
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
	active := wb.ActiveApp()
	if active == nil {
		t.Fatal("no active app")
	}
	active.SetSidebarWidth(300)

	saved, err := settings.Load(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if saved.SidebarWidth != 300 {
		t.Fatalf("persisted sidebar width = %.0f, want 300", saved.SidebarWidth)
	}
	for i, tab := range wb.tabs {
		if got := tab.app.Preferences().SidebarWidth; got != 300 {
			t.Fatalf("tab %d sidebar width = %.0f, want broadcast 300", i, got)
		}
	}

	// A Settings-dialog change unrelated to width keeps the sidebar width.
	v := wb.settingsValues()
	v.Theme = shell.ThemeDark
	wb.applySettingsValues(v)
	if got := active.SidebarWidth(); got != 300 {
		t.Fatalf("active sidebar width after Settings change = %.0f, want 300", got)
	}
	if saved, err = settings.Load(settingsPath); err != nil {
		t.Fatal(err)
	} else if saved.SidebarWidth != 300 {
		t.Fatalf("Settings change reset persisted sidebar width to %.0f, want 300", saved.SidebarWidth)
	}

	// New tabs inherit the shared width.
	wb.NewDocument()
	if got := wb.ActiveApp().Preferences().SidebarWidth; got != 300 {
		t.Fatalf("new tab sidebar width = %.0f, want 300", got)
	}

	// Restart loads the saved width into the first tab.
	restarted, err := loadPreferences(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	wb2 := newWorkbench(restarted, nil)
	wb2.NewDocument()
	if got := wb2.ActiveApp().SidebarWidth(); got != 300 {
		t.Fatalf("restarted sidebar width = %.0f, want 300", got)
	}
}

// Invalid/out-of-range sidebar widths clamp like the other persisted numeric
// preferences, and a partial older store update preserves the stored width.
func TestPreferencesStoreSidebarWidthDefaultsClampsAndPreservesPartial(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := loadPreferences(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Snapshot().SidebarWidth; got != settings.DefaultSidebarWidth {
		t.Fatalf("default sidebar width = %.0f, want %.0f", got, settings.DefaultSidebarWidth)
	}
	if err := store.ApplyShellPreferences(shell.Preferences{Workspace: "/ws", Zoom: 1, SidebarWidth: 300}); err != nil {
		t.Fatal(err)
	}
	if got := shellPreferencesFromSettings(store.Snapshot()).SidebarWidth; got != 300 {
		t.Fatalf("mapped sidebar width = %.0f, want 300", got)
	}
	if err := store.ApplyShellPreferences(shell.Preferences{Zoom: 1.25}); err != nil {
		t.Fatal(err)
	}
	if got := store.Snapshot().SidebarWidth; got != 300 {
		t.Fatalf("partial update reset sidebar width to %.0f, want 300", got)
	}
	if err := store.ApplyShellPreferences(shell.Preferences{SidebarWidth: 9999}); err != nil {
		t.Fatal(err)
	}
	if got := store.Snapshot().SidebarWidth; got != 480 {
		t.Fatalf("high sidebar width = %.0f, want 480", got)
	}
	if err := store.ApplyShellPreferences(shell.Preferences{SidebarWidth: -4}); err != nil {
		t.Fatal(err)
	}
	if got := store.Snapshot().SidebarWidth; got != 140 {
		t.Fatalf("low sidebar width = %.0f, want 140", got)
	}
}
