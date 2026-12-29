package main

import (
	"testing"

	"github.com/egoist/mygo"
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

func TestAppMenuAcceleratorsUniqueIncludingSettings(t *testing.T) {
	items := appMenuTemplate(makeMenuActions())
	seen := map[string]string{}
	var walk func(items []*mygo.MenuItem)
	walk = func(items []*mygo.MenuItem) {
		for _, it := range items {
			if it == nil {
				continue
			}
			if it.Accelerator != "" {
				if prev, dup := seen[it.Accelerator]; dup {
					t.Errorf("accelerator %q used by %q and %q", it.Accelerator, prev, it.Label)
				}
				seen[it.Accelerator] = it.Label
			}
			walk(it.Submenu)
		}
	}
	walk(items)
	if _, ok := seen[accelSettings]; !ok {
		t.Fatalf("Settings accelerator %q missing from menu", accelSettings)
	}
}

func TestAppMenuTemplateRolesAndViewAccelerators(t *testing.T) {
	items := appMenuTemplate(makeMenuActions())
	roles := map[mygo.MenuRole]int{}
	for _, it := range items {
		roles[it.Role]++
	}
	for _, want := range []mygo.MenuRole{
		mygo.RoleAppMenu, mygo.RoleEditMenu, mygo.RoleWindowMenu,
	} {
		if roles[want] != 1 {
			t.Errorf("top-level role %q count = %d, want 1", want, roles[want])
		}
	}
	if _, ok := fileMenuOf(t, items); !ok {
		t.Fatal("custom File menu missing")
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
		{menuMoveID, "Move to…"},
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

func fileMenuOf(t *testing.T, items []*mygo.MenuItem) (*mygo.MenuItem, bool) {
	t.Helper()
	for _, it := range items {
		if it.Label == "File" {
			return it, true
		}
	}
	return nil, false
}

func TestAppMenuTemplateExportItemAndClickDispatch(t *testing.T) {
	var calls int
	var gotWin *mygo.Window
	items := appMenuTemplate(menuActions{exportHTML: func(win *mygo.Window) {
		calls++
		gotWin = win
	}})
	file, ok := fileMenuOf(t, items)
	if !ok {
		t.Fatal("File menu missing from template")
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
	emptyFile, ok := fileMenuOf(t, empty)
	if !ok {
		t.Fatal("File menu missing from empty template")
	}
	clickItem := viewItem(t, emptyFile.Submenu, exportMenuItemID)
	clickItem.Click(clickItem, window)
}

func TestFileMenuCustomItemsRecentAndDispatch(t *testing.T) {
	calls := map[string]int{}
	var gotWin *mygo.Window
	var gotRecent string
	mark := func(name string) func(*mygo.Window) {
		return func(win *mygo.Window) {
			calls[name]++
			gotWin = win
		}
	}
	items := appMenuTemplate(menuActions{
		newDocument:  mark("new"),
		openDocument: mark("open"),
		openRecent: func(win *mygo.Window, path string) {
			calls["recent"]++
			gotWin = win
			gotRecent = path
		},
		recentDocs:  func() []string { return []string{"/tmp/a.md", "/tmp/b.md"} },
		clearRecent: mark("clearRecent"),
		save:        mark("save"),
		saveAs:      mark("saveAs"),
		revert:      mark("revert"),
		closeTab:    mark("closeTab"),
		exportHTML:  mark("exportHTML"),
		exportPDF:   mark("exportPDF"),
		settings:    mark("settings"),
	})
	file, ok := fileMenuOf(t, items)
	if !ok {
		t.Fatal("File menu missing")
	}
	check := func(id, label, accel string) {
		t.Helper()
		it := viewItem(t, file.Submenu, id)
		if label != "" && it.Label != label {
			t.Errorf("%s label = %q, want %q", id, it.Label, label)
		}
		if it.Accelerator != accel {
			t.Errorf("%s accelerator = %q, want %q", id, it.Accelerator, accel)
		}
		if it.Click == nil {
			t.Errorf("%s has no Click handler", id)
		}
	}
	check("file.new", "New", "CmdOrCtrl+N")
	check("file.open", "Open…", "CmdOrCtrl+O")
	check(saveMenuItemID, "Save", "CmdOrCtrl+S")
	check("file.save-as", "Save As…", "CmdOrCtrl+Shift+S")
	check("file.revert", "Revert", "")
	check(exportMenuItemID, exportMenuItemLabel, "")
	check(exportPDFMenuItemID, exportPDFMenuItemLabel, "")
	check("file.close", "Close Tab", "CmdOrCtrl+W")
	check(menuSettingsID, "Settings…", accelSettings)
	if accelSettings != "CmdOrCtrl+," {
		t.Fatalf("settings accelerator = %q, want CmdOrCtrl+,", accelSettings)
	}

	recent := viewItem(t, file.Submenu, "file.open-recent")
	if recent.Label != "Open Recent" || len(recent.Submenu) != 4 {
		t.Fatalf("Open Recent = %+v", recent)
	}
	if recent.Submenu[0].Label != "a.md" || recent.Submenu[1].Label != "b.md" {
		t.Fatalf("Open Recent labels = %q, %q", recent.Submenu[0].Label, recent.Submenu[1].Label)
	}
	if recent.Submenu[2].Type != mygo.MenuItemSeparator || recent.Submenu[3].Label != "Clear Recent" {
		t.Fatalf("Open Recent tail = %+v", recent.Submenu[2:])
	}

	window := &mygo.Window{}
	for _, id := range []string{"file.new", "file.open", saveMenuItemID, "file.save-as", "file.revert", "file.close", menuSettingsID} {
		it := viewItem(t, file.Submenu, id)
		it.Click(it, window)
		if gotWin != window {
			t.Errorf("%s click got window %v", id, gotWin)
		}
	}
	if calls["new"] != 1 || calls["open"] != 1 || calls["save"] != 1 || calls["saveAs"] != 1 || calls["revert"] != 1 || calls["closeTab"] != 1 || calls["settings"] != 1 {
		t.Fatalf("dispatches = %+v", calls)
	}
	recent.Submenu[0].Click(recent.Submenu[0], window)
	if calls["recent"] != 1 || gotRecent != "/tmp/a.md" || gotWin != window {
		t.Fatalf("recent click calls=%d path=%q win=%v", calls["recent"], gotRecent, gotWin)
	}
	recent.Submenu[3].Click(recent.Submenu[3], window)
	if calls["clearRecent"] != 1 {
		t.Fatalf("clear recent calls = %d", calls["clearRecent"])
	}

	// Every File item is Paper's own click handler or the native Quit role;
	// no item keeps a MyGo document role that would depend on its controller.
	for _, it := range file.Submenu {
		if it.Role != "" && it.Role != mygo.RoleQuit {
			t.Errorf("File item %q kept role %q", it.Label, it.Role)
		}
	}

	// The Edit, Window and App role menus still expand from MyGo.
	menu := mygo.NewMenu(items)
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
	if edit := findTop(mygo.RoleEditMenu); len(edit.Submenu) == 0 {
		t.Fatal("RoleEditMenu did not expand")
	}
	if windowMenu := findTop(mygo.RoleWindowMenu); len(windowMenu.Submenu) == 0 {
		t.Fatal("RoleWindowMenu did not expand")
	}
	if app := findTop(mygo.RoleAppMenu); len(app.Submenu) == 0 {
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
		moveEntry:        mark("moveEntry"),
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
		{"moveEntry", workspace, menuMoveID},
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
				it.ID == menuNewFolderID || it.ID == menuRenameID || it.ID == menuMoveID || it.ID == menuDeleteID ||
				it.ID == menuRefreshID {
				if it.Click == nil {
					t.Fatalf("nil action %s has no Click handler", it.ID)
				}
				it.Click(it, window)
			}
		}
	}
}

func TestViewMenuDiagnosticsItemsAndDispatch(t *testing.T) {
	calls := map[string]int{}
	items := appMenuTemplate(menuActions{
		openLogFolder:   func(*mygo.Window) { calls["openLogFolder"]++ },
		copyDiagnostics: func(*mygo.Window) { calls["copyDiagnostics"]++ },
	})
	view := menuSubmenu(t, items, "View")
	window := &mygo.Window{}
	for _, c := range []struct{ id, label, call string }{
		{menuOpenLogID, "Open Log Folder", "openLogFolder"},
		{menuCopyDiagID, "Copy Diagnostics", "copyDiagnostics"},
	} {
		it := viewItem(t, view, c.id)
		if it.Label != c.label {
			t.Errorf("%s label = %q, want %q", c.id, it.Label, c.label)
		}
		if it.Accelerator != "" {
			t.Errorf("%s accelerator = %q, want none", c.id, it.Accelerator)
		}
		if it.Role != "" {
			t.Errorf("%s role = %q, want none", c.id, it.Role)
		}
		if it.Click == nil {
			t.Fatalf("%s has no Click handler", c.id)
		}
		it.Click(it, window)
		if calls[c.call] != 1 {
			t.Errorf("%s dispatch count = %d, want 1", c.call, calls[c.call])
		}
	}
	// A nil action still has an inert Click handler.
	empty := appMenuTemplate(menuActions{})
	emptyView := menuSubmenu(t, empty, "View")
	for _, id := range []string{menuOpenLogID, menuCopyDiagID} {
		it := viewItem(t, emptyView, id)
		if it.Click == nil {
			t.Fatalf("%s nil action has no Click handler", id)
		}
		it.Click(it, window)
	}
	actions := makeMenuActions()
	if actions.openLogFolder == nil || actions.copyDiagnostics == nil {
		t.Fatal("makeMenuActions did not wire diagnostics actions")
	}
}

func TestAppMenuDocumentWorkflowEntriesAndDispatch(t *testing.T) {
	calls := map[string]int{}
	mark := func(name string) func(*mygo.Window) {
		return func(*mygo.Window) { calls[name]++ }
	}
	items := appMenuTemplate(menuActions{
		quickOpen:    mark("quickOpen"),
		reopenClosed: mark("reopenClosed"),
		nextTab:      mark("nextTab"),
		previousTab:  mark("previousTab"),
		moveTabLeft:  mark("moveTabLeft"),
		moveTabRight: mark("moveTabRight"),
	})
	file, ok := fileMenuOf(t, items)
	if !ok {
		t.Fatal("File menu missing")
	}
	view := menuSubmenu(t, items, "View")
	cases := []struct {
		name  string
		items []*mygo.MenuItem
		id    string
		label string
		accel string
	}{
		{"quickOpen", file.Submenu, menuQuickOpenID, "Quick Open…", accelQuickOpen},
		{"reopenClosed", file.Submenu, menuReopenClosedID, "Reopen Closed Tab", accelReopenClosed},
		{"nextTab", view, menuNextTabID, "Next Tab", accelNextTab},
		{"previousTab", view, menuPreviousTabID, "Previous Tab", accelPreviousTab},
		{"moveTabLeft", view, menuMoveTabLeftID, "Move Tab Left", ""},
		{"moveTabRight", view, menuMoveTabRightID, "Move Tab Right", ""},
	}
	window := &mygo.Window{}
	accels := map[string]string{}
	for _, c := range cases {
		it := viewItem(t, c.items, c.id)
		if it.Label != c.label {
			t.Errorf("%s label = %q, want %q", c.id, it.Label, c.label)
		}
		if it.Accelerator != c.accel {
			t.Errorf("%s accelerator = %q, want %q", c.id, it.Accelerator, c.accel)
		}
		if it.Role != "" {
			t.Errorf("%s role = %q, want none", c.id, it.Role)
		}
		if it.Click == nil {
			t.Fatalf("%s has no Click handler", c.id)
		}
		if c.accel != "" {
			if prev, dup := accels[c.accel]; dup {
				t.Errorf("%s accelerator %q collides with %s", c.id, c.accel, prev)
			}
			accels[c.accel] = c.id
		}
		it.Click(it, window)
		if calls[c.name] != 1 {
			t.Errorf("%s click count = %d, want 1", c.name, calls[c.name])
		}
	}
	for _, accel := range []string{accelQuickOpen, accelReopenClosed, accelNextTab, accelPreviousTab} {
		if accel == "CmdOrCtrl+W" || accel == "CmdOrCtrl+Shift+E" || accel == "CmdOrCtrl+Shift+L" {
			t.Errorf("new accelerator %q collides with a tab/sidebar chord", accel)
		}
	}
	// Nil actions keep safe inert Click handlers.
	empty := appMenuTemplate(menuActions{})
	emptyFile, _ := fileMenuOf(t, empty)
	for _, it := range []*mygo.MenuItem{
		viewItem(t, emptyFile.Submenu, menuQuickOpenID),
		viewItem(t, emptyFile.Submenu, menuReopenClosedID),
		viewItem(t, menuSubmenu(t, empty, "View"), menuNextTabID),
		viewItem(t, menuSubmenu(t, empty, "View"), menuPreviousTabID),
		viewItem(t, menuSubmenu(t, empty, "View"), menuMoveTabLeftID),
		viewItem(t, menuSubmenu(t, empty, "View"), menuMoveTabRightID),
	} {
		if it.Click == nil {
			t.Fatalf("nil action %s has no Click handler", it.ID)
		}
		it.Click(it, window)
	}
}

func TestFileMenuCheckForUpdatesDispatch(t *testing.T) {
	calls := 0
	items := appMenuTemplate(menuActions{checkForUpdates: func(*mygo.Window) { calls++ }})
	file, ok := fileMenuOf(t, items)
	if !ok {
		t.Fatal("File menu missing")
	}
	item := viewItem(t, file.Submenu, menuCheckUpdatesID)
	if item.Label != "Check for Updates…" || item.Accelerator != "" {
		t.Fatalf("Check for Updates item = %+v", item)
	}
	window := &mygo.Window{}
	item.Click(item, window)
	if calls != 1 {
		t.Fatalf("checkForUpdates click count = %d, want 1", calls)
	}
	actions := makeMenuActions()
	if actions.checkForUpdates == nil {
		t.Fatal("makeMenuActions did not wire checkForUpdates")
	}
}

func TestFileMenuSaveDispatch(t *testing.T) {
	var calls int
	var got *mygo.Window
	items := appMenuTemplate(menuActions{save: func(win *mygo.Window) { calls++; got = win }})
	file, ok := fileMenuOf(t, items)
	if !ok {
		t.Fatal("File menu missing")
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
