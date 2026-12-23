package shell_test

import (
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// Tab clicks persist the sidebar visibility and chosen tab, and leaving the
// outline clears its chosen row so returning starts fresh.
func TestSidebarTabClickReportsPreferencesAndClearsOutlineChoice(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "note.md"), "note")
	doc := document.New(filepath.Join(base, "note.md"), "# One\n\n## Two\n\nbody\n")
	app := shell.New(doc)
	app.SetWorkspaceHost(&fakeWorkspaceHost{})
	app.SetPreferences(shell.Preferences{Workspace: base, SidebarVisible: true, SidebarTab: shell.SidebarTabOutline, Zoom: 1})
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	app.Apply()
	tr.Frame()
	settleMotion(tr)
	tr.Frame()

	var changes []shell.Preferences
	app.OnPreferencesChanged(func(p shell.Preferences) { changes = append(changes, p) })

	if err := tr.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if info, ok := tr.AccessByRole(ui.RoleTreeItem, "Two"); !ok || !info.Selected {
		t.Fatalf("outline row not chosen: %+v found=%v", info, ok)
	}

	clickSidebarTab(t, tr, "Files")
	if len(changes) == 0 {
		t.Fatal("clicking the Files tab did not report a preference change")
	}
	if last := changes[len(changes)-1]; !last.SidebarVisible || last.SidebarTab != shell.SidebarTabFiles {
		t.Fatalf("Files tab preference = %+v, want visible/files", last)
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Outline"); ok {
		t.Fatal("outline tree remained after choosing Files")
	}

	clickSidebarTab(t, tr, "Outline")
	if last := changes[len(changes)-1]; !last.SidebarVisible || last.SidebarTab != shell.SidebarTabOutline {
		t.Fatalf("Outline tab preference = %+v, want visible/outline", last)
	}
	if info, ok := tr.AccessByRole(ui.RoleTreeItem, "Two"); !ok || info.Selected {
		t.Fatalf("outline kept its chosen row across a tab switch: %+v found=%v", info, ok)
	}
}

// The sidebar remembers its tab while hidden, and programmatic toggles report
// preference changes in order.
func TestSidebarHiddenRemembersTabAndPreferences(t *testing.T) {
	app := shell.New(document.New("note.md", "# Title\n"))
	var tabs []string
	var visible []bool
	app.OnPreferencesChanged(func(p shell.Preferences) {
		tabs = append(tabs, p.SidebarTab)
		visible = append(visible, p.SidebarVisible)
	})
	app.SetPreferences(shell.Preferences{SidebarVisible: false, SidebarTab: shell.SidebarTabFiles})
	if app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles {
		t.Fatalf("hidden Files prefs = %+v", app.Preferences())
	}
	app.ToggleSidebar()
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles {
		t.Fatalf("ToggleSidebar did not reopen Files: %+v", app.Preferences())
	}
	app.ToggleOutline()
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabOutline || !app.OutlineVisible() {
		t.Fatalf("ToggleOutline from Files = %+v", app.Preferences())
	}
	app.ToggleOutline()
	if app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabOutline {
		t.Fatalf("second ToggleOutline did not hide keeping Outline: %+v", app.Preferences())
	}
	app.ToggleOutline()
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabOutline {
		t.Fatalf("ToggleOutline after hide = %+v", app.Preferences())
	}
	wantTabs := []string{
		shell.SidebarTabFiles, shell.SidebarTabOutline,
		shell.SidebarTabOutline, shell.SidebarTabOutline,
	}
	wantVisible := []bool{true, true, false, true}
	if len(tabs) != len(wantTabs) || len(visible) != len(wantVisible) {
		t.Fatalf("preference changes tabs=%v visible=%v", tabs, visible)
	}
	for i := range wantTabs {
		if tabs[i] != wantTabs[i] || visible[i] != wantVisible[i] {
			t.Fatalf("change %d = (%q,%v), want (%q,%v)", i, tabs[i], visible[i], wantTabs[i], wantVisible[i])
		}
	}
	// Unknown tab names normalize to Outline without changing visibility.
	app.SetPreferences(shell.Preferences{SidebarVisible: true, SidebarTab: "bogus"})
	if app.SidebarTab() != shell.SidebarTabOutline {
		t.Fatalf("unknown tab normalized to %q", app.SidebarTab())
	}
}

// Workspace menu actions without a folder report a helpful status and never
// open the sidebar unexpectedly.
func TestWorkspaceActionsWithoutWorkspaceReportStatus(t *testing.T) {
	app := shell.New(document.New("untitled", ""))
	app.OpenFolder()
	if got := app.Status(); got != "Open folder is unavailable" {
		t.Fatalf("OpenFolder status = %q", got)
	}
	app.NewFile()
	if got := app.Status(); got != "Open a folder first" {
		t.Fatalf("NewFile status = %q", got)
	}
	app.NewFolder()
	if got := app.Status(); got != "Open a folder first" {
		t.Fatalf("NewFolder status = %q", got)
	}
	app.RenameSelected()
	if got := app.Status(); got != "Select a file or folder to rename" {
		t.Fatalf("RenameSelected status = %q", got)
	}
	app.DeleteSelected()
	if got := app.Status(); got != "Open a folder first" {
		t.Fatalf("DeleteSelected status = %q", got)
	}
	app.RefreshWorkspace()
	if app.SidebarVisible() {
		t.Fatal("workspace action without a folder opened the sidebar")
	}
}
