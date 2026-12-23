package main

import (
	"sync"

	"github.com/egoist/mygo"

	"github.com/gelinpolin/paper/internal/shell"
)

// Menu accelerators. Zoom chords are Shift-modified so they never collide
// with Cmd/Ctrl+0 (paragraph), Cmd/Ctrl+= / Cmd/Ctrl+- (heading level) or the
// existing Cmd/Ctrl+Shift+L outline chord.
const (
	accelToggleFiles   = "CmdOrCtrl+Shift+E"
	accelToggleOutline = "CmdOrCtrl+Shift+L"
	accelZoomIn        = "CmdOrCtrl+Shift+="
	accelZoomOut       = "CmdOrCtrl+Shift+-"
	accelActualSize    = "CmdOrCtrl+Shift+0"
)

// Menu item IDs for the sidebar and workspace controls.
const (
	menuSidebarID       = "view.sidebar"
	menuToggleOutlineID = "view.outline"
	menuToggleFilesID   = "view.files"
	menuOpenFolderID    = "workspace.open-folder"
	menuNewFileID       = "workspace.new-file"
	menuNewFolderID     = "workspace.new-folder"
	menuRenameID        = "workspace.rename"
	menuDeleteID        = "workspace.delete"
	menuRefreshID       = "workspace.refresh"
)

// menuActions are the menu actions resolved against the window whose menu
// was chosen (or the focused window when the platform supplies none).
type menuActions struct {
	save             func(*mygo.Window)
	toggleSidebar    func(*mygo.Window)
	toggleFileTree   func(*mygo.Window)
	toggleOutline    func(*mygo.Window)
	openFolder       func(*mygo.Window)
	newFile          func(*mygo.Window)
	newFolder        func(*mygo.Window)
	renameEntry      func(*mygo.Window)
	deleteEntry      func(*mygo.Window)
	refreshWorkspace func(*mygo.Window)
	zoomIn           func(*mygo.Window)
	zoomOut          func(*mygo.Window)
	resetZoom        func(*mygo.Window)
	exportHTML       func(*mygo.Window)
	exportPDF        func(*mygo.Window)
}

// appMenuTemplate is the application menu template. RoleFileMenu keeps every
// document role (New, Open, Open Recent, Save, Save As/Rename/Move To,
// Revert, Close, Quit) that MyGo's Documents controller provides; RoleAppMenu
// and RoleWindowMenu are hidden automatically off macOS by MyGo.
func appMenuTemplate(actions menuActions) []*mygo.MenuItem {
	click := func(fn func(*mygo.Window)) func(*mygo.MenuItem, *mygo.Window) {
		return func(_ *mygo.MenuItem, win *mygo.Window) {
			if fn != nil {
				fn(win)
			}
		}
	}
	exportItem := &mygo.MenuItem{
		ID:    exportMenuItemID,
		Label: exportMenuItemLabel,
		Click: click(actions.exportHTML),
	}
	exportPDFItem := &mygo.MenuItem{
		ID:    exportPDFMenuItemID,
		Label: exportPDFMenuItemLabel,
		Click: click(actions.exportPDF),
	}
	return []*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		// RoleFileMenu still expands to MyGo's platform document roles; the
		// Export item is added after Revert so those roles and their order
		// stay intact.
		{Role: mygo.RoleFileMenu, Submenu: fileMenuItems(actions, exportItem, exportPDFItem)},
		{Role: mygo.RoleEditMenu},
		{Label: "View", Submenu: []*mygo.MenuItem{
			{ID: menuSidebarID, Label: "Toggle Sidebar", Click: click(actions.toggleSidebar)},
			{ID: menuToggleOutlineID, Label: "Toggle Outline", Accelerator: accelToggleOutline, Click: click(actions.toggleOutline)},
			{ID: menuToggleFilesID, Label: "Toggle Files", Accelerator: accelToggleFiles, Click: click(actions.toggleFileTree)},
			mygo.Separator(),
			{ID: "view.zoom-in", Label: "Zoom In", Accelerator: accelZoomIn, Click: click(actions.zoomIn)},
			{ID: "view.zoom-out", Label: "Zoom Out", Accelerator: accelZoomOut, Click: click(actions.zoomOut)},
			{ID: "view.actual-size", Label: "Actual Size", Accelerator: accelActualSize, Click: click(actions.resetZoom)},
			mygo.Separator(),
			{ID: "view.fullscreen", Label: "Toggle Full Screen", Role: mygo.RoleToggleFullScreen},
		}},
		// The Files sidebar's former buttons live here: workspace folder and
		// file operations act on the Files tab without adding controls to the
		// sidebar itself.
		{Label: "Workspace", Submenu: []*mygo.MenuItem{
			{ID: menuOpenFolderID, Label: "Open Folder…", Click: click(actions.openFolder)},
			mygo.Separator(),
			{ID: menuNewFileID, Label: "New File…", Click: click(actions.newFile)},
			{ID: menuNewFolderID, Label: "New Folder…", Click: click(actions.newFolder)},
			mygo.Separator(),
			{ID: menuRenameID, Label: "Rename…", Click: click(actions.renameEntry)},
			{ID: menuDeleteID, Label: "Delete…", Click: click(actions.deleteEntry)},
			mygo.Separator(),
			{ID: menuRefreshID, Label: "Refresh", Click: click(actions.refreshWorkspace)},
		}},
		{Role: mygo.RoleWindowMenu},
	}
}

// fileMenuBaseItems returns MyGo's expanded RoleFileMenu for the current
// platform and document state. Expanding through a temporary menu keeps
// MyGo's own role order and availability; the items are re-parented when the
// application menu is prepared. The menu must be built after NewDocuments so
// the document roles are present.
func fileMenuBaseItems() []*mygo.MenuItem {
	expanded := mygo.NewMenu([]*mygo.MenuItem{{Role: mygo.RoleFileMenu}}).Items()
	if len(expanded) == 0 {
		return nil
	}
	return expanded[0].Submenu
}

// fileMenuItems adapts MyGo's expanded File menu: Save becomes a custom item
// that runs the shell's Save synchronously (flushing an active table cell and
// pushing the latest snapshot before MyGo writes), and exportItem is inserted
// after MyGo's Revert role. Every other expanded role keeps its order. A
// separator is added only when one does not already follow an insertion point.
func fileMenuItems(actions menuActions, exportItems ...*mygo.MenuItem) []*mygo.MenuItem {
	base := fileMenuBaseItems()
	saveClick := func(_ *mygo.MenuItem, win *mygo.Window) {
		if actions.save != nil {
			actions.save(win)
		}
	}
	for i, it := range base {
		if it.Role != mygo.RoleSave {
			continue
		}
		label, accel := it.Label, it.Accelerator
		if label == "" {
			label = "Save"
		}
		if accel == "" {
			accel = "CmdOrCtrl+S"
		}
		// A custom item must not keep the RoleSave too: MyGo runs a role and
		// then Click, which would save twice through two different paths.
		base[i] = &mygo.MenuItem{ID: saveMenuItemID, Label: label, Accelerator: accel, Click: saveClick}
		break
	}
	at := len(base)
	for i, it := range base {
		if it.Role == mygo.RoleRevert {
			at = i + 1
			break
		}
	}
	items := make([]*mygo.MenuItem, 0, len(base)+2)
	items = append(items, base[:at]...)
	if len(items) > 0 && items[len(items)-1].Type != mygo.MenuItemSeparator {
		items = append(items, mygo.Separator())
	}
	items = append(items, exportItems...)
	items = append(items, base[at:]...)
	return items
}

func installAppMenu(actions menuActions) {
	mygo.App.SetMenu(mygo.NewMenu(appMenuTemplate(actions)))
}

const saveMenuItemID = "file.save"

func makeMenuActions() menuActions {
	return menuActions{
		save: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.Save() })
		},
		toggleSidebar: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ToggleSidebar() })
		},
		toggleFileTree: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ToggleFileTree() })
		},
		toggleOutline: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ToggleOutline() })
		},
		openFolder: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.OpenFolder() })
		},
		newFile: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.NewFile() })
		},
		newFolder: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.NewFolder() })
		},
		renameEntry: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.RenameSelected() })
		},
		deleteEntry: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.DeleteSelected() })
		},
		refreshWorkspace: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.RefreshWorkspace() })
		},
		zoomIn: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ZoomIn() })
		},
		zoomOut: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ZoomOut() })
		},
		resetZoom: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ResetZoom() })
		},
		exportHTML: func(win *mygo.Window) {
			withWindowAndApp(win, func(win *mygo.Window, a *shell.App) {
				runExportWindow(win, a)
			})
		},
		exportPDF: func(win *mygo.Window) {
			withWindowAndApp(win, func(win *mygo.Window, a *shell.App) {
				runExportPDFWindow(win, a)
			})
		},
	}
}

// windowApps maps each live document window to its shell app for menu actions
// and preference broadcasts. Entries are removed when the window closes.
type windowApps struct {
	mu    sync.Mutex
	byWin map[*mygo.Window]*shell.App
}

var windowRegistry = &windowApps{byWin: map[*mygo.Window]*shell.App{}}

func registerWindowApp(win *mygo.Window, app *shell.App) {
	if win == nil || app == nil {
		return
	}
	windowRegistry.mu.Lock()
	windowRegistry.byWin[win] = app
	windowRegistry.mu.Unlock()
}

func unregisterWindowApp(win *mygo.Window) {
	windowRegistry.mu.Lock()
	delete(windowRegistry.byWin, win)
	windowRegistry.mu.Unlock()
}

func appForWindow(win *mygo.Window) *shell.App {
	windowRegistry.mu.Lock()
	defer windowRegistry.mu.Unlock()
	return windowRegistry.byWin[win]
}

// flushAllWindowApps commits pending table-cell text and snapshots for every
// live window before MyGo's document quit handler decides what to save. It
// runs in OnBeforeQuit on the main thread, before the listeners NewDocuments
// registers.
func flushAllWindowApps() {
	windowRegistry.mu.Lock()
	apps := make([]*shell.App, 0, len(windowRegistry.byWin))
	for _, app := range windowRegistry.byWin {
		apps = append(apps, app)
	}
	windowRegistry.mu.Unlock()
	for _, app := range apps {
		app.FlushPending()
	}
}

// withWindowApp runs fn on the UI thread with the shell app of win, or of the
// focused window when the platform gave no window.
func withWindowApp(win *mygo.Window, fn func(*shell.App)) {
	withWindowAndApp(win, func(_ *mygo.Window, app *shell.App) { fn(app) })
}

// withWindowAndApp is withWindowApp passing the resolved window too, for
// actions such as dialogs that need it as the parent.
func withWindowAndApp(win *mygo.Window, fn func(*mygo.Window, *shell.App)) {
	if win == nil {
		win = mygo.FocusedWindow()
	}
	if win == nil {
		return
	}
	app := appForWindow(win)
	if app == nil {
		return
	}
	win.Update(func() { fn(win, app) })
}

// broadcastPreferences applies shared preferences to every other open
// document window. The source window already holds the new state.
func broadcastPreferences(sourceWin *mygo.Window, sourceApp *shell.App, p shell.Preferences) {
	type entry struct {
		win *mygo.Window
		app *shell.App
	}
	windowRegistry.mu.Lock()
	entries := make([]entry, 0, len(windowRegistry.byWin))
	for win, app := range windowRegistry.byWin {
		if win == sourceWin || app == sourceApp {
			continue
		}
		entries = append(entries, entry{win, app})
	}
	windowRegistry.mu.Unlock()
	for _, e := range entries {
		e := e
		e.win.Update(func() { e.app.SetPreferences(p) })
	}
}
