package main

import (
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"
)

func menuSubmenu(t *testing.T, items []*mygo.MenuItem, label string) []*mygo.MenuItem {
	t.Helper()
	for _, it := range items {
		if it.Label == label {
			return it.Submenu
		}
	}
	t.Fatalf("menu %q not found", label)
	return nil
}

func viewItem(t *testing.T, items []*mygo.MenuItem, id string) *mygo.MenuItem {
	t.Helper()
	for _, it := range items {
		if it.ID == id {
			return it
		}
	}
	t.Fatalf("menu item %q not found", id)
	return nil
}

func TestAppMenuTemplateRolesAndViewAccelerators(t *testing.T) {
	items := appMenuTemplate(makeMenuActions())
	roles := map[mygo.MenuRole]int{}
	for _, it := range items {
		roles[it.Role]++
	}
	for _, want := range []mygo.MenuRole{
		mygo.RoleAppMenu, mygo.RoleFileMenu, mygo.RoleEditMenu, mygo.RoleWindowMenu,
	} {
		if roles[want] != 1 {
			t.Errorf("top-level role %q count = %d, want 1", want, roles[want])
		}
	}
	view := menuSubmenu(t, items, "View")
	cases := []struct {
		id, label, accel string
		role             mygo.MenuRole
	}{
		{menuSidebarID, "Toggle Sidebar", "", ""},
		{menuToggleOutlineID, "Toggle Outline", accelToggleOutline, ""},
		{menuToggleFilesID, "Toggle Files", accelToggleFiles, ""},
		{"view.zoom-in", "Zoom In", accelZoomIn, ""},
		{"view.zoom-out", "Zoom Out", accelZoomOut, ""},
		{"view.actual-size", "Actual Size", accelActualSize, ""},
		{"view.fullscreen", "Toggle Full Screen", "", mygo.RoleToggleFullScreen},
	}
	for _, c := range cases {
		it := viewItem(t, view, c.id)
		if it.Label != c.label {
			t.Errorf("%s label = %q, want %q", c.id, it.Label, c.label)
		}
		if it.Accelerator != c.accel {
			t.Errorf("%s accelerator = %q, want %q", c.id, it.Accelerator, c.accel)
		}
		if it.Role != c.role {
			t.Errorf("%s role = %q, want %q", c.id, it.Role, c.role)
		}
		if c.role == "" && it.Click == nil {
			t.Errorf("%s has no Click handler", c.id)
		}
	}
	for _, accel := range []string{accelZoomIn, accelZoomOut, accelActualSize} {
		if accel == "CmdOrCtrl+0" || accel == "CmdOrCtrl+=" || accel == "CmdOrCtrl+-" {
			t.Errorf("zoom accelerator %q collides with heading/paragraph shortcuts", accel)
		}
	}

	// The Files sidebar's former buttons are Workspace menu items now: open,
	// new file/folder, rename, delete and refresh, with dialogs marked by an
	// ellipsis and no accelerator colliding with the View switches or export.
	workspace := menuSubmenu(t, items, "Workspace")
	workspaceCases := []struct{ id, label string }{
		{menuOpenFolderID, "Open Folder…"},
		{menuNewFileID, "New File…"},
		{menuNewFolderID, "New Folder…"},
		{menuRenameID, "Rename…"},
		{menuDeleteID, "Delete…"},
		{menuRefreshID, "Refresh"},
	}
	for _, c := range workspaceCases {
		it := viewItem(t, workspace, c.id)
		if it.Label != c.label {
			t.Errorf("%s label = %q, want %q", c.id, it.Label, c.label)
		}
		if it.Accelerator != "" {
			t.Errorf("%s accelerator = %q, want none", c.id, it.Accelerator)
		}
		if it.Click == nil {
			t.Errorf("%s has no Click handler", c.id)
		}
	}
	for _, label := range []string{"Open Folder", "New File", "New Folder", "Rename", "Delete", "Refresh"} {
		for _, it := range workspace {
			if it.Role != "" && (it.Label == label || it.Label == label+"…") {
				t.Errorf("Workspace item %q still has role %q", it.Label, it.Role)
			}
		}
	}
}

func TestAppMenuTemplateExportItemAndClickDispatch(t *testing.T) {
	var calls int
	var gotWin *mygo.Window
	items := appMenuTemplate(menuActions{exportHTML: func(win *mygo.Window) {
		calls++
		gotWin = win
	}})
	var file *mygo.MenuItem
	for _, it := range items {
		if it.Role == mygo.RoleFileMenu {
			file = it
			break
		}
	}
	if file == nil {
		t.Fatal("RoleFileMenu missing from template")
	}
	export := viewItem(t, file.Submenu, exportMenuItemID)
	if export.Label != exportMenuItemLabel {
		t.Errorf("label = %q, want %q", export.Label, exportMenuItemLabel)
	}
	if export.Role != "" {
		t.Errorf("role = %q, want none", export.Role)
	}
	if export.Accelerator != "" {
		t.Errorf("accelerator = %q, want none (CmdOrCtrl+Shift+E toggles the file tree)", export.Accelerator)
	}
	if export.Accelerator == accelToggleFiles {
		t.Fatalf("export accelerator collides with %s", accelToggleFiles)
	}
	if export.Click == nil {
		t.Fatal("export item has no Click handler")
	}
	window := &mygo.Window{}
	export.Click(export, window)
	if calls != 1 || gotWin != window {
		t.Fatalf("click dispatched calls=%d win=%v, want 1 call with the given window", calls, gotWin)
	}

	// A nil action keeps a safe Click handler.
	empty := appMenuTemplate(menuActions{})
	var emptyFile *mygo.MenuItem
	for _, it := range empty {
		if it.Role == mygo.RoleFileMenu {
			emptyFile = it
			break
		}
	}
	clickItem := viewItem(t, emptyFile.Submenu, exportMenuItemID)
	clickItem.Click(clickItem, window)
}

func TestApplicationMenuExpandsDocumentRoleMenus(t *testing.T) {
	// NewDocuments is what makes MyGo expand RoleFileMenu with the document
	// roles; production calls it before installAppMenu for the same reason.
	mygo.NewDocuments(mygo.DocumentsOptions[editor.Snapshot]{
		Types:  []mygo.DocumentType{{Name: "Markdown Document", Extensions: []string{"md", "markdown"}}},
		New:    func() editor.Snapshot { return editor.NewBuffer("").Snapshot() },
		Read:   readSnapshot,
		Write:  writeSnapshot,
		Window: func(*mygo.Document[editor.Snapshot]) *mygo.Window { return nil },
	})
	menu := mygo.NewMenu(appMenuTemplate(makeMenuActions()))
	top := menu.Items()
	findTop := func(role mygo.MenuRole) *mygo.MenuItem {
		for _, it := range top {
			if it.Role == role {
				return it
			}
		}
		t.Fatalf("top menu role %q missing after expansion", role)
		return nil
	}
	file := findTop(mygo.RoleFileMenu)
	if len(file.Submenu) == 0 {
		t.Fatal("RoleFileMenu did not expand")
	}
	fileRoles := map[mygo.MenuRole]bool{}
	for _, it := range file.Submenu {
		fileRoles[it.Role] = true
	}
	required := []mygo.MenuRole{mygo.RoleNew, mygo.RoleOpen, mygo.RoleOpenRecent, mygo.RoleRevert, mygo.RoleClose}
	if runtime.GOOS == "darwin" {
		required = append(required, mygo.RoleDuplicate, mygo.RoleRename, mygo.RoleMoveTo)
	} else {
		required = append(required, mygo.RoleSaveAs, mygo.RoleQuit)
	}
	for _, role := range required {
		if !fileRoles[role] {
			t.Errorf("File menu missing role %q", role)
		}
	}
	if fileRoles[mygo.RoleSave] {
		t.Error("File menu kept RoleSave alongside the custom Save item; a click would save twice")
	}
	save := viewItem(t, file.Submenu, saveMenuItemID)
	if save.Label == "" || save.Accelerator == "" || save.Click == nil {
		t.Errorf("custom Save item incomplete: label=%q accel=%q hasClick=%v", save.Label, save.Accelerator, save.Click != nil)
	}

	var exportItem *mygo.MenuItem
	for _, it := range file.Submenu {
		if it.ID == exportMenuItemID {
			exportItem = it
		}
	}
	if exportItem == nil {
		t.Error("expanded File menu missing Export to HTML item")
	} else {
		if exportItem.Label != exportMenuItemLabel {
			t.Errorf("export label = %q, want %q", exportItem.Label, exportMenuItemLabel)
		}
		if exportItem.Accelerator != "" {
			t.Errorf("export accelerator = %q, want none", exportItem.Accelerator)
		}
		if exportItem.Click == nil {
			t.Error("export item has no Click handler")
		}
	}

	// Every expanded RoleFileMenu role is kept in order except RoleSave, which
	// is replaced by the custom synchronous Save item.
	base := fileMenuBaseItems()
	baseRoles := make([]mygo.MenuRole, 0, len(base))
	for _, it := range base {
		if it.Role != "" && it.Role != mygo.RoleSave {
			baseRoles = append(baseRoles, it.Role)
		}
	}
	template := appMenuTemplate(makeMenuActions())
	var templateFile *mygo.MenuItem
	for _, it := range template {
		if it.Role == mygo.RoleFileMenu {
			templateFile = it
			break
		}
	}
	if templateFile == nil {
		t.Fatal("template missing RoleFileMenu")
	}
	gotRoles := make([]mygo.MenuRole, 0, len(baseRoles))
	exportAt, revertAt := -1, -1
	for i, it := range templateFile.Submenu {
		if it.Role != "" {
			gotRoles = append(gotRoles, it.Role)
			if it.Role == mygo.RoleRevert {
				revertAt = i
			}
		}
		if it.ID == exportMenuItemID {
			exportAt = i
		}
	}
	if exportAt < 0 {
		t.Fatal("template File menu missing Export item")
	}
	if !slices.Equal(gotRoles, baseRoles) {
		t.Errorf("File role order changed: got %v, want %v", gotRoles, baseRoles)
	}
	if revertAt >= 0 && exportAt <= revertAt {
		t.Errorf("Export item at %d, want after Revert at %d", exportAt, revertAt)
	}

	edit := findTop(mygo.RoleEditMenu)
	if len(edit.Submenu) == 0 {
		t.Fatal("RoleEditMenu did not expand")
	}
	window := findTop(mygo.RoleWindowMenu)
	if len(window.Submenu) == 0 {
		t.Fatal("RoleWindowMenu did not expand")
	}
	app := findTop(mygo.RoleAppMenu)
	if len(app.Submenu) == 0 {
		t.Fatal("RoleAppMenu did not expand")
	}
}

func TestAppMenuWorkspaceAndSidebarDispatch(t *testing.T) {
	calls := map[string]int{}
	var gotWin *mygo.Window
	mark := func(name string) func(*mygo.Window) {
		return func(win *mygo.Window) {
			calls[name]++
			gotWin = win
		}
	}
	items := appMenuTemplate(menuActions{
		toggleSidebar:    mark("toggleSidebar"),
		openFolder:       mark("openFolder"),
		newFile:          mark("newFile"),
		newFolder:        mark("newFolder"),
		renameEntry:      mark("renameEntry"),
		deleteEntry:      mark("deleteEntry"),
		refreshWorkspace: mark("refreshWorkspace"),
	})
	view := menuSubmenu(t, items, "View")
	workspace := menuSubmenu(t, items, "Workspace")
	window := &mygo.Window{}
	dispatch := []struct {
		name  string
		items []*mygo.MenuItem
		id    string
	}{
		{"toggleSidebar", view, menuSidebarID},
		{"openFolder", workspace, menuOpenFolderID},
		{"newFile", workspace, menuNewFileID},
		{"newFolder", workspace, menuNewFolderID},
		{"renameEntry", workspace, menuRenameID},
		{"deleteEntry", workspace, menuDeleteID},
		{"refreshWorkspace", workspace, menuRefreshID},
	}
	for _, d := range dispatch {
		it := viewItem(t, d.items, d.id)
		if it.Click == nil {
			t.Fatalf("%s has no Click handler", d.name)
		}
		it.Click(it, window)
		if calls[d.name] != 1 {
			t.Errorf("%s click count = %d, want 1", d.name, calls[d.name])
		}
		if gotWin != window {
			t.Errorf("%s got window %v, want %v", d.name, gotWin, window)
		}
	}

	// A nil action still leaves an inert Click handler rather than panicking.
	empty := appMenuTemplate(menuActions{})
	for _, menu := range []string{"View", "Workspace"} {
		for _, it := range menuSubmenu(t, empty, menu) {
			if it.ID == menuSidebarID || it.ID == menuOpenFolderID || it.ID == menuNewFileID ||
				it.ID == menuNewFolderID || it.ID == menuRenameID || it.ID == menuDeleteID ||
				it.ID == menuRefreshID {
				if it.Click == nil {
					t.Fatalf("nil action %s has no Click handler", it.ID)
				}
				it.Click(it, window)
			}
		}
	}
}

func TestFileMenuSaveDispatch(t *testing.T) {
	var calls int
	var got *mygo.Window
	items := appMenuTemplate(menuActions{save: func(win *mygo.Window) { calls++; got = win }})
	var file *mygo.MenuItem
	for _, it := range items {
		if it.Role == mygo.RoleFileMenu {
			file = it
			break
		}
	}
	if file == nil {
		t.Fatal("RoleFileMenu missing")
	}
	save := viewItem(t, file.Submenu, saveMenuItemID)
	if save.Accelerator != "CmdOrCtrl+S" && save.Accelerator != "Cmd+S" && save.Accelerator != "Ctrl+S" {
		t.Errorf("Save accelerator = %q", save.Accelerator)
	}
	window := &mygo.Window{}
	save.Click(save, window)
	if calls != 1 || got != window {
		t.Fatalf("save click calls=%d win=%v", calls, got)
	}
}
