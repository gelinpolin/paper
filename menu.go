package main

import (
	"log"
	"path/filepath"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"

	"github.com/gelinpolin/paper/internal/i18n"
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
	accelQuickOpen     = "CmdOrCtrl+P"
	accelReopenClosed  = "CmdOrCtrl+Shift+T"
	accelNextTab       = "Ctrl+Tab"
	accelPreviousTab   = "Ctrl+Shift+Tab"
	// Focus Mode and Typewriter Mode chords.
	accelFocusMode  = "F8"
	accelTypewriter = "F9"
	// Quick Open already owns CmdOrCtrl+P, so Print uses Shift+P.
	accelPrintPreview = "CmdOrCtrl+Shift+P"
	accelSettings     = "CmdOrCtrl+,"
)

// Menu item IDs for the sidebar and workspace controls.
const (
	menuSidebarID       = "view.sidebar"
	menuToggleOutlineID = "view.outline"
	menuToggleFilesID   = "view.files"
	menuNextTabID       = "view.next-tab"
	menuPreviousTabID   = "view.previous-tab"
	menuMoveTabLeftID   = "view.move-tab-left"
	menuMoveTabRightID  = "view.move-tab-right"
	menuQuickOpenID     = "file.quick-open"
	menuReopenClosedID  = "file.reopen-closed"
	menuOpenFolderID    = "workspace.open-folder"
	menuNewFileID       = "workspace.new-file"
	menuNewFolderID     = "workspace.new-folder"
	menuRenameID        = "workspace.rename"
	menuMoveID          = "workspace.move"
	menuDeleteID        = "workspace.delete"
	menuRefreshID       = "workspace.refresh"
	menuSettingsID      = "file.settings"
	menuCheckUpdatesID  = "file.check-updates"
	menuOpenLogID       = "view.open-log-folder"
	menuCopyDiagID      = "view.copy-diagnostics"
	menuFocusModeID     = "view.focus-mode"
	menuTypewriterID    = "view.typewriter"
	menuPrintID         = "file.print-preview"
)

// menuActions are the menu actions resolved against the window whose menu
// was chosen (or the focused window when the platform supplies none).
type menuActions struct {
	// language is the effective interface language used for menu labels at
	// build time; empty defaults to English (tests).
	language         string
	newDocument      func(*mygo.Window)
	openDocument     func(*mygo.Window)
	openRecent       func(*mygo.Window, string)
	recentDocs       func() []string
	clearRecent      func(*mygo.Window)
	save             func(*mygo.Window)
	saveAs           func(*mygo.Window)
	revert           func(*mygo.Window)
	closeTab         func(*mygo.Window)
	quickOpen        func(*mygo.Window)
	reopenClosed     func(*mygo.Window)
	nextTab          func(*mygo.Window)
	previousTab      func(*mygo.Window)
	moveTabLeft      func(*mygo.Window)
	moveTabRight     func(*mygo.Window)
	toggleSidebar    func(*mygo.Window)
	toggleFileTree   func(*mygo.Window)
	toggleOutline    func(*mygo.Window)
	openFolder       func(*mygo.Window)
	newFile          func(*mygo.Window)
	newFolder        func(*mygo.Window)
	renameEntry      func(*mygo.Window)
	moveEntry        func(*mygo.Window)
	deleteEntry      func(*mygo.Window)
	refreshWorkspace func(*mygo.Window)
	zoomIn           func(*mygo.Window)
	zoomOut          func(*mygo.Window)
	resetZoom        func(*mygo.Window)
	toggleFocusMode  func(*mygo.Window)
	toggleTypewriter func(*mygo.Window)
	// focusModeOn and typewriterOn report the current checked state when the
	// menu is built; checkbox items toggle themselves natively on click and
	// syncModeMenuChecks updates them after keyboard toggles.
	focusModeOn     func() bool
	typewriterOn    func() bool
	exportHTML      func(*mygo.Window)
	exportPDF       func(*mygo.Window)
	printPreview    func(*mygo.Window)
	settings        func(*mygo.Window)
	checkForUpdates func(*mygo.Window)
	openLogFolder   func(*mygo.Window)
	copyDiagnostics func(*mygo.Window)
}

// appMenuTemplate is the application menu template. The File menu is Paper's
// own tabbed-workbench menu (New, Open, Open Recent, Save, Save As, Revert,
// exports, Print PDF preview, Close Tab, Quit), not MyGo's Documents controller menu;
// RoleAppMenu and RoleWindowMenu are hidden automatically off macOS by MyGo.
func appMenuTemplate(actions menuActions) []*mygo.MenuItem {
	click := func(fn func(*mygo.Window)) func(*mygo.MenuItem, *mygo.Window) {
		return func(_ *mygo.MenuItem, win *mygo.Window) {
			if fn != nil {
				fn(win)
			}
		}
	}
	checked := func(fn func() bool) bool { return fn != nil && fn() }
	lang := actions.language
	if lang == "" {
		lang = i18n.English
	}
	t := func(key string) string { return i18n.T(lang, key) }
	exportItem := &mygo.MenuItem{
		ID:    exportMenuItemID,
		Label: t(exportMenuItemLabel),
		Click: click(actions.exportHTML),
	}
	exportPDFItem := &mygo.MenuItem{
		ID:    exportPDFMenuItemID,
		Label: t(exportPDFMenuItemLabel),
		Click: click(actions.exportPDF),
	}
	return []*mygo.MenuItem{
		{Role: mygo.RoleAppMenu},
		// Paper owns the File menu because the document tabs live in the
		// workbench rather than MyGo's one-window-per-document controller.
		{Label: t("File"), Submenu: fileMenuItems(actions, exportItem, exportPDFItem)},
		{Role: mygo.RoleEditMenu},
		{Label: t("View"), Submenu: []*mygo.MenuItem{
			{ID: menuNextTabID, Label: t("Next Tab"), Accelerator: accelNextTab, Click: click(actions.nextTab)},
			{ID: menuPreviousTabID, Label: t("Previous Tab"), Accelerator: accelPreviousTab, Click: click(actions.previousTab)},
			{ID: menuMoveTabLeftID, Label: t("Move Tab Left"), Click: click(actions.moveTabLeft)},
			{ID: menuMoveTabRightID, Label: t("Move Tab Right"), Click: click(actions.moveTabRight)},
			mygo.Separator(),
			{ID: menuFocusModeID, Type: mygo.MenuItemCheckbox, Label: t("Focus Mode"), Accelerator: accelFocusMode, Checked: checked(actions.focusModeOn), Click: click(actions.toggleFocusMode)},
			{ID: menuTypewriterID, Type: mygo.MenuItemCheckbox, Label: t("Typewriter Mode"), Accelerator: accelTypewriter, Checked: checked(actions.typewriterOn), Click: click(actions.toggleTypewriter)},
			mygo.Separator(),
			{ID: menuSidebarID, Label: t("Toggle Sidebar"), Click: click(actions.toggleSidebar)},
			{ID: menuToggleOutlineID, Label: t("Toggle Outline"), Accelerator: accelToggleOutline, Click: click(actions.toggleOutline)},
			{ID: menuToggleFilesID, Label: t("Toggle Files"), Accelerator: accelToggleFiles, Click: click(actions.toggleFileTree)},
			mygo.Separator(),
			{ID: "view.zoom-in", Label: t("Zoom In"), Accelerator: accelZoomIn, Click: click(actions.zoomIn)},
			{ID: "view.zoom-out", Label: t("Zoom Out"), Accelerator: accelZoomOut, Click: click(actions.zoomOut)},
			{ID: "view.actual-size", Label: t("Actual Size"), Accelerator: accelActualSize, Click: click(actions.resetZoom)},
			mygo.Separator(),
			{ID: "view.fullscreen", Label: t("Toggle Full Screen"), Role: mygo.RoleToggleFullScreen},
			mygo.Separator(),
			{ID: menuOpenLogID, Label: t("Open Log Folder"), Click: click(actions.openLogFolder)},
			{ID: menuCopyDiagID, Label: t("Copy Diagnostics"), Click: click(actions.copyDiagnostics)},
		}},
		// The Files sidebar's former buttons live here: workspace folder and
		// file operations act on the Files tab without adding controls to the
		// sidebar itself.
		{Label: t("Workspace"), Submenu: []*mygo.MenuItem{
			{ID: menuOpenFolderID, Label: t("Open Folder…"), Click: click(actions.openFolder)},
			mygo.Separator(),
			{ID: menuNewFileID, Label: t("New File…"), Click: click(actions.newFile)},
			{ID: menuNewFolderID, Label: t("New Folder…"), Click: click(actions.newFolder)},
			mygo.Separator(),
			{ID: menuRenameID, Label: t("Rename…"), Click: click(actions.renameEntry)},
			{ID: menuMoveID, Label: t("Move to…"), Click: click(actions.moveEntry)},
			{ID: menuDeleteID, Label: t("Delete…"), Click: click(actions.deleteEntry)},
			mygo.Separator(),
			{ID: menuRefreshID, Label: t("Refresh"), Click: click(actions.refreshWorkspace)},
		}},
		{Role: mygo.RoleWindowMenu},
	}
}

// fileMenuItems builds Paper's File menu for the tabbed workbench: New,
// Open, Open Recent, Save, Save As, Revert, exports, Close Tab and Quit.
func fileMenuItems(actions menuActions, exportItems ...*mygo.MenuItem) []*mygo.MenuItem {
	click := func(fn func(*mygo.Window)) func(*mygo.MenuItem, *mygo.Window) {
		return func(_ *mygo.MenuItem, win *mygo.Window) {
			if fn != nil {
				fn(win)
			}
		}
	}
	lang := actions.language
	if lang == "" {
		lang = i18n.English
	}
	t := func(key string) string { return i18n.T(lang, key) }
	items := []*mygo.MenuItem{
		{ID: "file.new", Label: t("New"), Accelerator: "CmdOrCtrl+N", Click: click(actions.newDocument)},
		{ID: "file.open", Label: t("Open…"), Accelerator: "CmdOrCtrl+O", Click: click(actions.openDocument)},
	}
	var recent func() []string
	if actions.recentDocs != nil {
		recent = actions.recentDocs
	}
	if recent != nil {
		paths := recent()
		sub := make([]*mygo.MenuItem, 0, len(paths)+2)
		for _, p := range paths {
			path := p
			sub = append(sub, &mygo.MenuItem{
				Label:   filepath.Base(path),
				ToolTip: path,
				Click: func(_ *mygo.MenuItem, win *mygo.Window) {
					if actions.openRecent != nil {
						actions.openRecent(win, path)
					}
				},
			})
		}
		if len(sub) > 0 {
			sub = append(sub, mygo.Separator())
		}
		sub = append(sub, &mygo.MenuItem{
			Label:    t("Clear Recent"),
			Disabled: len(paths) == 0,
			Click:    click(actions.clearRecent),
		})
		items = append(items, &mygo.MenuItem{ID: "file.open-recent", Label: t("Open Recent"), Submenu: sub})
	}
	items = append(items,
		&mygo.MenuItem{ID: menuQuickOpenID, Label: t("Quick Open…"), Accelerator: accelQuickOpen, Click: click(actions.quickOpen)},
		mygo.Separator(),
		&mygo.MenuItem{ID: saveMenuItemID, Label: t("Save"), Accelerator: "CmdOrCtrl+S", Click: click(actions.save)},
		&mygo.MenuItem{ID: "file.save-as", Label: t("Save As…"), Accelerator: "CmdOrCtrl+Shift+S", Click: click(actions.saveAs)},
		&mygo.MenuItem{ID: "file.revert", Label: t("Revert"), Click: click(actions.revert)},
		mygo.Separator(),
	)
	items = append(items, exportItems...)
	items = append(items,
		&mygo.MenuItem{ID: menuPrintID, Label: t(menuPrintLabel), Accelerator: accelPrintPreview,
			ToolTip: t("Generate a temporary A4 PDF and open it in the system PDF viewer; print from there"),
			Click:   click(actions.printPreview)},
		mygo.Separator(),
		&mygo.MenuItem{ID: "file.close", Label: t("Close Tab"), Accelerator: "CmdOrCtrl+W", Click: click(actions.closeTab)},
		&mygo.MenuItem{ID: menuReopenClosedID, Label: t("Reopen Closed Tab"), Accelerator: accelReopenClosed, Click: click(actions.reopenClosed)},
		mygo.Separator(),
		&mygo.MenuItem{ID: menuSettingsID, Label: t("Settings…"), Accelerator: accelSettings, Click: click(actions.settings)},
		&mygo.MenuItem{ID: menuCheckUpdatesID, Label: t("Check for Updates…"), Click: click(actions.checkForUpdates)},
		mygo.Separator(),
		&mygo.MenuItem{Role: mygo.RoleQuit},
	)
	return items
}

func installAppMenu(actions menuActions) {
	mygo.App.SetMenu(mygo.NewMenu(appMenuTemplate(actions)))
}

const saveMenuItemID = "file.save"

func makeMenuActions() menuActions {
	return menuActions{
		language: appLanguage(),
		newDocument: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.NewDocument() })
		},
		openDocument: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.OpenDocument() })
		},
		openRecent: func(win *mygo.Window, path string) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.OpenRecent(path) })
		},
		recentDocs: func() []string { return mygo.App.RecentDocuments() },
		clearRecent: func(win *mygo.Window) {
			if err := mygo.App.ClearRecentDocuments(); err != nil {
				log.Printf("paper: recent documents: %v", err)
			}
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.refreshMenu() })
		},
		save: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.Save() })
		},
		saveAs: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.saveAsActive() })
		},
		revert: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.revertActive() })
		},
		closeTab: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.CloseActiveTab() })
		},
		quickOpen: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.OpenQuickOpen() })
		},
		reopenClosed: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.ReopenClosedTab() })
		},
		nextTab: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.NextTab() })
		},
		previousTab: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.PreviousTab() })
		},
		moveTabLeft: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.MoveActiveTab(-1) })
		},
		moveTabRight: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.MoveActiveTab(1) })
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
		moveEntry: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.MoveSelected() })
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
		printPreview: func(win *mygo.Window) {
			withWindowAndApp(win, func(win *mygo.Window, a *shell.App) {
				runPrintPreviewWindow(win, a)
			})
		},
		toggleFocusMode: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ToggleFocusMode() })
		},
		toggleTypewriter: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { a.ToggleTypewriter() })
		},
		focusModeOn: func() bool {
			if workbench == nil {
				return false
			}
			return workbench.preferences().FocusMode
		},
		typewriterOn: func() bool {
			if workbench == nil {
				return false
			}
			return workbench.preferences().Typewriter
		},
		settings: func(win *mygo.Window) {
			withWindowWorkbench(win, func(wb *appWorkbench) { wb.OpenSettings() })
		},
		checkForUpdates: func(*mygo.Window) {
			updater.CheckForUpdates()
		},
		openLogFolder: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { appDiagnostics.OpenLogFolderIn(appLanguage(), a.SetStatus) })
		},
		copyDiagnostics: func(win *mygo.Window) {
			withWindowApp(win, func(a *shell.App) { appDiagnostics.CopyDiagnosticsIn(appLanguage(), a.SetStatus) })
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
// open document tab before a quit/close prompt decides what to save.
func flushAllWindowApps() {
	if workbench != nil {
		workbench.flushAll()
		return
	}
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

// withWindowWorkbench runs fn on the UI thread with the workbench of win (or
// the focused window). The app has one window; nil windows are safe.
func withWindowWorkbench(win *mygo.Window, fn func(*appWorkbench)) {
	if win == nil {
		win = mygo.FocusedWindow()
	}
	if win == nil || workbench == nil {
		return
	}
	win.Update(func() { fn(workbench) })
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
