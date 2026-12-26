package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/i18n"
	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/shell"
	work "github.com/gelinpolin/paper/internal/workspace"
)

const (
	// maxReopenClosedTabs bounds the session-only reopened-tab stack.
	maxReopenClosedTabs = 20
	// maxQuickOpenWorkspaceFiles bounds workspace files listed by Quick Open.
	maxQuickOpenWorkspaceFiles = 200
)

// appWorkbench owns the single application window and its document tabs.
// Each tab has its own shell.App (authoritative Markdown buffer, undo history
// and editor state) and a tabDocumentHost bridging the shell's FileHost to
// this file lifecycle. Only the active tab's UI is mounted in the window.
type appWorkbench struct {
	win      *mygo.Window
	shellWin *shell.Window
	prefs    *preferencesStore

	tabs      []*docTab
	active    int
	nextID    int
	focusBack []int // previously focused tab ids, most recent last

	// reopenClosed is the bounded LIFO stack of closed file-backed tab paths;
	// untitled tabs are never recorded because their text has no second store.
	reopenClosed []string
	// sessionSuspended stops session writes while startup restores tabs.
	sessionSuspended bool
	// explicitLastClose marks a Close Tab of the last tab so a confirmed
	// window close removes it from the session; a canceled close resets it.
	explicitLastClose bool
	// requestCloseWindow replaces win.Close in headless tests for the
	// explicit-last-tab close path.
	requestCloseWindow func()
	// quickFiles caches the bounded workspace Markdown listing for Quick Open.
	quickFilesRoot      string
	quickFiles          []string
	quickFilesTruncated bool
	quickFilesCached    bool

	store   *recovery.Store
	closing bool
	mounted bool

	// uiLang is the effective interface language last applied to the window
	// and menu (English or Chinese); uiLangChoice is the stored choice last
	// mirrored into MyGo's native locale.
	uiLang       string
	uiLangChoice string

	// workspaceWatch is the running workspace root watcher (nil when stopped);
	// it exists only while the view is mounted and a workspace is configured.
	// watchWorkspace and postFn are test seams: tests inject the real MyGo
	// watcher and a queue that marshals background updates onto the test
	// goroutine. Production leaves watchWorkspace nil and uses MyGo.WatchFiles.
	workspaceWatch *workspaceWatch
	watchWorkspace func(ctx context.Context, root string, opts mygo.FileWatchOptions) (*mygo.FileWatcher, error)
	postFn         func(func())

	// promptClose asks whether an edited tab closes with Save or Don't Save;
	// nil uses the native message dialog. Tests replace it.
	promptClose func(tab *docTab) closeDecision

	// promptOverwrite asks whether Save may overwrite a file changed on disk
	// since it was opened or saved; nil uses the native "File changed on disk"
	// dialog. Tests replace it to exercise conflict/deleted save prompts.
	promptOverwrite func(tab *docTab, target string) bool

	// chooseSavePath asks where Save As writes; nil uses the native save
	// dialog. Tests replace it to exercise Save As headlessly.
	chooseSavePath func(defaultPath string) (string, error)

	// openPathExternally hands a non-Markdown local link (or directory) to
	// the system. Tests replace it to observe local link routing.
	openPathExternally func(path string) error
}

// closeDecision is the user's answer to a tab's close prompt.
type closeDecision int

const (
	closeCancel closeDecision = iota
	closeDiscard
	closeSave
)

// docTab is one open document in the workbench.
type docTab struct {
	id   int
	name string // untitled display name, or basename of path
	path string // absolute file path, "" for untitled
	app  *shell.App
	host *tabDocumentHost

	// untitledKey is the stable sidecar key for an untitled draft; empty for
	// file-backed tabs, whose copy key is recovery.Key(path).
	untitledKey string

	keeper      *recovery.Keeper
	watchCancel context.CancelFunc
}

func (t *docTab) title() string {
	if t.path != "" {
		if base := filepath.Base(t.path); base != "" && base != "." {
			return base
		}
		return t.path
	}
	if t.name == "" {
		return "Untitled"
	}
	return t.name
}

// recoveryKey names this tab's sidecar copy: the path hash once the tab is
// file-backed, or its stable untitled key while it has no path.
func (t *docTab) recoveryKey() string {
	if t.path != "" {
		return recovery.Key(t.path)
	}
	return t.untitledKey
}

// tabDocumentHost implements shell.FileHost for one tab.
type tabDocumentHost struct {
	wb    *appWorkbench
	tab   *docTab
	snap  editor.Snapshot
	saved editor.Snapshot
	state shell.FileState
	stamp fileStamp
}

type fileStamp struct {
	exists bool
	size   int64
	mod    int64
}

func isReadOnlyPath(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode().Perm()&0o222 == 0
}

func stampOf(path string) fileStamp {
	if path == "" {
		return fileStamp{}
	}
	info, err := os.Stat(path)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{exists: true, size: info.Size(), mod: info.ModTime().UnixNano()}
}

func (s fileStamp) same(o fileStamp) bool {
	return s.exists == o.exists && s.size == o.size && s.mod == o.mod
}

func (h *tabDocumentHost) SetSnapshot(snap editor.Snapshot) {
	h.snap = snap
	edited := !snapshotsEqual(snap, h.saved)
	if edited == h.state.Edited {
		return
	}
	h.state.Edited = edited
	tab := h.tab
	h.wb.post(func() {
		if h.wb.findTab(tab.id) != tab {
			return
		}
		tab.app.UpdateFileState(h.State())
		h.wb.refreshTabs()
	})
}

func (h *tabDocumentHost) Save() error { return h.wb.saveTab(h.tab, false) }

func (h *tabDocumentHost) State() shell.FileState {
	st := h.state
	st.Edited = !snapshotsEqual(h.snap, h.saved)
	return st
}

func openLocalPathExternally(path string) error {
	if !mygo.App.IsReady() {
		return errors.New(tr("desktop file opener unavailable"))
	}
	return mygo.Shell.OpenPath(path)
}

func newWorkbench(prefs *preferencesStore, store *recovery.Store) *appWorkbench {
	wb := &appWorkbench{prefs: prefs, store: store, nextID: 1, openPathExternally: openLocalPathExternally}
	wb.uiLang = wb.language()
	wb.uiLangChoice = wb.languageChoice()
	wb.shellWin = shell.NewDocumentWindow(
		func(id int) { wb.selectTab(id) },
		func(id int) { wb.closeTab(id) },
		func() { wb.NewDocument() },
	)
	wb.shellWin.SetLanguage(wb.uiLang)
	wb.shellWin.SetTabReorder(func(id, to int) { wb.reorderTabByID(id, to) })
	wb.shellWin.SetQuickOpen(wb.quickOpenItems, wb.chooseQuickOpen)
	wb.shellWin.SetDocumentCommands(wb.documentCommands())
	wb.shellWin.SetSettings(wb.settingsValues, wb.applySettingsValues)
	return wb
}

// languageChoice is the stored interface language choice for this workbench.
func (wb *appWorkbench) languageChoice() string {
	if wb == nil || wb.prefs == nil {
		return i18n.System
	}
	return i18n.NormalizeChoice(wb.prefs.Snapshot().Language)
}

// language is the effective interface language (English or Chinese).
func (wb *appWorkbench) language() string {
	if wb == nil {
		return i18n.Resolve(i18n.System)
	}
	return i18n.Resolve(wb.languageChoice())
}

func (wb *appWorkbench) t(key string) string { return i18n.T(wb.language(), key) }

func (wb *appWorkbench) tf(format string, args ...any) string {
	return i18n.F(wb.language(), format, args...)
}

// applyLanguage mirrors a language choice into the window, menus and MyGo's
// native controls. It does nothing when the effective language is unchanged.
func (wb *appWorkbench) applyLanguage(choice string) {
	if wb == nil {
		return
	}
	choice = i18n.NormalizeChoice(choice)
	lang := i18n.Resolve(choice)
	changed := wb.uiLang != lang
	choiceChanged := wb.uiLangChoice != choice
	wb.uiLang, wb.uiLangChoice = lang, choice
	if wb.shellWin != nil {
		wb.shellWin.SetLanguage(lang)
	}
	if changed || choiceChanged {
		applyNativeLocale(choice)
		wb.refreshMenu()
		wb.refreshTabs()
		if wb.shellWin != nil {
			wb.shellWin.RefreshSettingsContext()
		}
	}
}

// displayTitle is the tab title shown in the UI: untitled tabs localize the
// default name while the internal recovery/session identity stays Untitled.
func (wb *appWorkbench) displayTitle(t *docTab) string {
	if t == nil {
		return ""
	}
	title := t.title()
	if t.path != "" {
		return title
	}
	if title == "Untitled" {
		return wb.t("Untitled")
	}
	if strings.HasPrefix(title, "Untitled ") {
		return wb.t("Untitled") + strings.TrimPrefix(title, "Untitled")
	}
	return title
}

func (wb *appWorkbench) documentCommands() shell.DocumentCommands {
	return shell.DocumentCommands{
		QuickOpen:       wb.OpenQuickOpen,
		NextTab:         wb.NextTab,
		PreviousTab:     wb.PreviousTab,
		ReopenClosedTab: wb.ReopenClosedTab,
		OpenSettings:    wb.OpenSettings,
		OverlayOpen: func() bool {
			return wb.shellWin != nil && (wb.shellWin.QuickOpenVisible() || wb.shellWin.SettingsVisible())
		},
	}
}

func (wb *appWorkbench) findTabByPath(path string) *docTab {
	if path == "" {
		return nil
	}
	clean := filepath.Clean(path)
	for _, t := range wb.tabs {
		if t.path != "" && filepath.Clean(t.path) == clean {
			return t
		}
	}
	return nil
}

func (wb *appWorkbench) findTab(id int) *docTab {
	for _, t := range wb.tabs {
		if t.id == id {
			return t
		}
	}
	return nil
}

func (wb *appWorkbench) activeTab() *docTab {
	return wb.findTab(wb.active)
}

// ActiveApp returns the shell App of the active tab, or nil.
func (wb *appWorkbench) ActiveApp() *shell.App {
	if tab := wb.activeTab(); tab != nil {
		return tab.app
	}
	return nil
}

func (wb *appWorkbench) post(fn func()) {
	if wb.postFn != nil {
		wb.postFn(fn)
		return
	}
	if wb.win != nil {
		wb.win.Update(fn)
		return
	}
	fn()
}

func (wb *appWorkbench) preferences() shell.Preferences {
	if wb.prefs == nil {
		return shell.Preferences{}
	}
	return shellPreferencesFromSettings(wb.prefs.Snapshot())
}

// settingsValues builds the Settings dialog snapshot from the live shell
// preferences plus read-only workspace and session context.
func (wb *appWorkbench) settingsValues() shell.SettingsValues {
	p := wb.preferences()
	fileTabs := 0
	for _, t := range wb.tabs {
		if t.path != "" {
			fileTabs++
		}
	}
	session := wb.tf("%d open tab(s); %d file-backed tab(s) reopen at next launch", len(wb.tabs), fileTabs)
	return shell.SettingsValues{
		FontSize:       p.FontSize,
		Theme:          p.Theme,
		Language:       p.Language,
		Zoom:           p.Zoom,
		SidebarVisible: p.SidebarVisible,
		SidebarTab:     p.SidebarTab,
		Workspace:      p.Workspace,
		Session:        session,
	}
}

// applySettingsValues persists a Settings dialog change and applies it to
// every open tab. Source buffers, selections and undo history are untouched.
func (wb *appWorkbench) applySettingsValues(v shell.SettingsValues) {
	sidebarWidth := wb.preferences().SidebarWidth
	if wb.prefs == nil {
		if active := wb.ActiveApp(); active != nil {
			sidebarWidth = active.SidebarWidth()
		}
	}
	p := shell.Preferences{
		Workspace:      v.Workspace,
		SidebarVisible: v.SidebarVisible,
		SidebarTab:     v.SidebarTab,
		SidebarWidth:   sidebarWidth,
		Zoom:           v.Zoom,
		FontSize:       v.FontSize,
		Theme:          v.Theme,
		Language:       v.Language,
	}
	if wb.prefs != nil {
		if err := wb.prefs.ApplyShellPreferences(p); err != nil {
			log.Printf("paper: settings: %v", err)
		}
	}
	for _, t := range wb.tabs {
		t.app.SetPreferences(p)
	}
	wb.applyLanguage(p.Language)
	wb.quickFilesCached = false
	wb.shellWin.InvalidateQuickOpen()
}

// OpenSettings shows the Settings dialog for the workbench window.
func (wb *appWorkbench) OpenSettings() {
	if wb != nil && wb.shellWin != nil {
		wb.shellWin.OpenSettings()
	}
}

// applyPreferencesFrom persists a tab's preference change and applies it to
// every other tab, so workspace/sidebar/zoom stay shared in the single window.
func (wb *appWorkbench) applyPreferencesFrom(source *docTab, p shell.Preferences) {
	if wb.prefs != nil {
		if err := wb.prefs.ApplyShellPreferences(p); err != nil {
			log.Printf("paper: settings: %v", err)
		}
	}
	for _, t := range wb.tabs {
		if t == source {
			continue
		}
		t.app.SetPreferences(p)
	}
	wb.quickFilesCached = false
	wb.shellWin.InvalidateQuickOpen()
	wb.syncModeMenuChecks()
	wb.syncWorkspaceWatch()
	if p.Language != "" {
		wb.applyLanguage(p.Language)
	}
}

func (wb *appWorkbench) addTab(path, untitledName string, snap, saved editor.Snapshot, stamp fileStamp) *docTab {
	key := ""
	if path == "" {
		key = wb.newUntitledKey()
	}
	return wb.addTabWithKey(path, untitledName, key, snap, saved, stamp)
}

// addTabWithKey builds one tab with its recovery identity. For restored
// drafts the saved snapshot is the buffer's saved baseline and the draft is
// applied as an unsaved edit, so the buffer's modified flag agrees with the
// tab's Edited state and the keeper clears the copy when the edit is undone
// back to the saved baseline.
func (wb *appWorkbench) addTabWithKey(path, untitledName, untitledKey string, snap, saved editor.Snapshot, stamp fileStamp) *docTab {
	id := wb.nextID
	wb.nextID++
	name := untitledName
	if path != "" {
		name = filepath.Base(path)
	}
	if name == "" {
		name = "Untitled"
	}
	doc := document.NewFromSnapshot(path, saved)
	if !snapshotsEqual(snap, saved) {
		var b bytes.Buffer
		_, _ = snap.WriteTo(&b)
		// EditWithLineEndings keeps the draft's exact per-line endings on top
		// of the saved baseline, unlike Set which follows the old buffer's
		// endings for lines that already exist.
		doc.Buffer().EditWithLineEndings(editor.Edit{Start: 0, End: doc.Buffer().Len(), Text: b.String()})
	}
	app := shell.New(doc)
	app.SetViewReusable(true)
	host := &tabDocumentHost{
		wb:    wb,
		snap:  snap,
		saved: saved,
		stamp: stamp,
		state: shell.FileState{Name: name, Path: path, Edited: !snapshotsEqual(snap, saved), ReadOnly: isReadOnlyPath(path)},
	}
	tab := &docTab{id: id, name: name, path: path, app: app, host: host}
	if path == "" {
		tab.untitledKey = untitledKey
	}
	host.tab = tab
	app.Bind(host)
	app.SetPreferences(wb.preferences())
	app.SetWorkspaceHost(&desktopWorkspaceHost{wb: wb})
	app.SetLocalLinkOpener(wb.openLocalLink)
	app.SetOnWorkspaceEdit(func() { wb.syncWorkspaceTrees(tab) })
	app.SetOnWorkspaceRename(func(oldPath, newPath string) { wb.renameTabPaths(oldPath, newPath) })
	app.SetDocumentCommands(wb.documentCommands())
	app.BindMedia(&dialogMediaHost{win: wb.win})
	app.OnPreferencesChanged(func(p shell.Preferences) {
		wb.applyPreferencesFrom(tab, p)
	})
	wb.tabs = append(wb.tabs, tab)
	wb.shellWin.Register(id, app)
	wb.startWatch(tab)
	wb.startKeeper(tab)
	wb.syncWorkspaceWatch()
	return tab
}

func (wb *appWorkbench) startKeeper(tab *docTab) {
	if wb.store == nil || tab.keeper != nil {
		return
	}
	key := tab.recoveryKey()
	if key == "" {
		return
	}
	var k *recovery.Keeper
	if tab.path == "" {
		k = recovery.NewUntitledKeeper(wb.store, key, tab.name, tab.app.Document().Buffer())
	} else {
		k = recovery.NewKeeper(wb.store, key, tab.app.Document().Buffer(), tab.path)
	}
	k.OnError(func(err error) { log.Printf("paper: recovery: %v", err) })
	k.Start()
	tab.keeper = k
}

func (wb *appWorkbench) stopTab(tab *docTab) {
	if tab == nil {
		return
	}
	if tab.watchCancel != nil {
		tab.watchCancel()
		tab.watchCancel = nil
	}
	if tab.keeper != nil {
		tab.keeper.Stop()
		tab.keeper = nil
	}
}

// releaseTab stops a tab's watcher and keeper and closes its background
// loaders once the tab is actually removed or the window is going away.
func (wb *appWorkbench) releaseTab(tab *docTab) {
	if tab == nil {
		return
	}
	wb.stopTab(tab)
	if tab.app != nil {
		tab.app.Close()
	}
}

func (wb *appWorkbench) discardRecovery(tab *docTab) {
	if tab == nil {
		return
	}
	if tab.keeper != nil {
		tab.keeper.Discard()
	}
	if wb.store != nil {
		if key := tab.recoveryKey(); key != "" {
			if err := wb.store.Remove(key); err != nil {
				log.Printf("paper: recovery: %v", err)
			}
		}
	}
}

// startWatch follows a file-backed tab's file on disk so external edits
// refresh an unedited tab and flag a conflict on an edited one.
func (wb *appWorkbench) startWatch(tab *docTab) {
	if tab.watchCancel != nil {
		tab.watchCancel()
		tab.watchCancel = nil
	}
	if tab.path == "" || wb.win == nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	tab.watchCancel = cancel
	path := tab.path
	go func() {
		w, err := mygo.WatchFiles(ctx, path, mygo.FileWatchOptions{Debounce: 100 * time.Millisecond})
		if err != nil {
			log.Printf("paper: watch %s: %v", path, err)
			return
		}
		defer w.Close()
		for {
			events, err := w.Next(ctx)
			if err != nil {
				return
			}
			if len(events) == 0 {
				continue
			}
			wb.post(func() { wb.checkTabDisk(tab) })
		}
	}()
}

const (
	// workspaceWatchDebounce coalesces bursts of external changes before the
	// workspace tree refreshes; MaxDelay bounds how long steady changes wait.
	workspaceWatchDebounce   = 150 * time.Millisecond
	workspaceWatchMaxDelay   = 500 * time.Millisecond
	workspaceWatchPollPeriod = 2 * time.Second
)

// workspaceWatch is one running watch of a workspace root and the goroutine
// signals that stop it and wait for its exit.
type workspaceWatch struct {
	root   string
	cancel context.CancelFunc
	done   chan struct{}
}

// workspaceWatchOptions configures the workspace tree watch: recursive and
// debounced, bounded by MyGo's entry limit, polling where the OS watch is
// unsupported, and ignoring what the tree filters out (hidden names, .git,
// node_modules, non-Markdown files) so huge workspaces stay cheap.
func workspaceWatchOptions() mygo.FileWatchOptions {
	return mygo.FileWatchOptions{
		Recursive:    true,
		Ignore:       workspaceWatchIgnore,
		Debounce:     workspaceWatchDebounce,
		MaxDelay:     workspaceWatchMaxDelay,
		PollInterval: workspaceWatchPollPeriod,
	}
}

// workspaceWatchIgnore reports whether the tree watcher may skip rel, a
// slash-separated path relative to the workspace root. It mirrors file-tree
// filters: hidden names at any depth and non-Markdown files are skipped while
// directories stay watched so new folders and Markdown files still appear. A
// node_modules directory entry itself stays watched so creating/removing the
// row refreshes the tree (the tree lists the row but never descends into it);
// everything below node_modules is skipped, and the name matches
// case-insensitively like workspace.tree's descent filter.
func workspaceWatchIgnore(rel string, isDir bool) bool {
	if rel == "" || rel == "." {
		return false
	}
	parts := strings.Split(rel, "/")
	for i, part := range parts {
		if strings.HasPrefix(part, ".") {
			return true
		}
		if strings.EqualFold(part, "node_modules") {
			if i < len(parts)-1 || !isDir {
				// A path inside a node_modules subtree, or a plain file
				// named node_modules: never watched/reported.
				return true
			}
			// The directory row itself is tracked so its creation/removal
			// reports; its children hit the branch above when listed.
			return false
		}
	}
	if !isDir && !work.MarkdownExt(rel) {
		return true
	}
	return false
}

// normalizeWatchRoot returns the cleaned absolute workspace root used to
// compare watcher roots, or "" when unset.
func normalizeWatchRoot(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(p)
}

// stopped reports whether the watch goroutine has exited (its done channel
// is closed), so a finished watch is never mistaken for a running one.
func (ww *workspaceWatch) stopped() bool {
	if ww == nil {
		return true
	}
	select {
	case <-ww.done:
		return true
	default:
		return false
	}
}

// syncWorkspaceWatch starts, keeps or stops the workspace root watcher to
// match the configured workspace. It runs only while the view is mounted,
// not closing, and either the window exists (production) or a test injected
// watchWorkspace; headless tests without an injected watcher stay inert. A
// watcher whose goroutine already exited (root removed, runtime error, watch
// limit) is treated as stopped so a same-root resync restarts it.
func (wb *appWorkbench) syncWorkspaceWatch() {
	root := ""
	if wb.mounted && !wb.closing {
		root = normalizeWatchRoot(wb.currentWorkspace())
	}
	if root != "" && wb.workspaceWatch != nil && wb.workspaceWatch.root == root && !wb.workspaceWatch.stopped() {
		return
	}
	wb.stopWorkspaceWatch()
	if root == "" {
		return
	}
	watch := wb.watchWorkspace
	if watch == nil {
		if wb.win == nil {
			return
		}
		watch = mygo.WatchFiles
	}
	ctx, cancel := context.WithCancel(context.Background())
	ww := &workspaceWatch{root: root, cancel: cancel, done: make(chan struct{})}
	wb.workspaceWatch = ww
	go func() {
		defer close(ww.done)
		w, err := watch(ctx, root, workspaceWatchOptions())
		if err != nil {
			if ctx.Err() == nil {
				log.Printf("paper: watch workspace %s: %v", root, err)
			}
			return
		}
		defer w.Close()
		for {
			events, err := w.Next(ctx)
			if err != nil {
				if ctx.Err() == nil {
					log.Printf("paper: watch workspace %s: %v", root, err)
				}
				return
			}
			if len(events) == 0 {
				continue
			}
			// Events are hints to re-read the tree; the watch already
			// debounced and coalesced a burst into this batch.
			wb.post(func() { wb.workspaceDiskChanged(ww) })
		}
	}()
}

// stopWorkspaceWatch cancels the running workspace watch and waits for its
// goroutine (and MyGo's watcher Close) to finish, so no watcher goroutine or
// handle outlives a workspace switch, window close or teardown.
func (wb *appWorkbench) stopWorkspaceWatch() {
	ww := wb.workspaceWatch
	wb.workspaceWatch = nil
	if ww == nil {
		return
	}
	ww.cancel()
	<-ww.done
}

// workspaceDiskChanged refreshes every tab's file tree after the workspace
// root watcher reported external changes. It ignores stale watchers and never
// reloads or edits a document buffer; file tabs keep their existing conflict
// and reload rules. Expansion and surviving selection are preserved.
func (wb *appWorkbench) workspaceDiskChanged(ww *workspaceWatch) {
	if ww == nil || wb.workspaceWatch != ww || wb.closing || !wb.mounted {
		return
	}
	if normalizeWatchRoot(wb.currentWorkspace()) != ww.root {
		return
	}
	for _, t := range wb.tabs {
		if t.app != nil {
			t.app.RefreshWorkspaceTree()
		}
	}
	wb.quickFilesCached = false
	wb.shellWin.InvalidateQuickOpen()
}

// startup restores the previous session when no CLI files are given, matching
// recovery drafts, and any CLI files. CLI files take precedence over session
// restore; an empty workbench gets one untitled tab. The resulting file-backed
// tabs and active index are persisted as the new session, so stale session
// entries and startup failures clear safely.
func (wb *appWorkbench) startup(files []string) {
	wb.sessionSuspended = true
	defer func() { wb.sessionSuspended = false }()
	skipped := 0
	if len(files) == 0 {
		skipped = wb.restoreSession()
	}
	wb.restoreRecovery()
	// Recovery can append draft tabs without activating them when a session
	// was restored; refresh so the strip reflects every restored tab.
	wb.refreshTabs()
	for _, f := range files {
		_ = wb.OpenFile(f)
	}
	if len(wb.tabs) == 0 {
		wb.NewDocument()
	}
	wb.sessionSuspended = false
	wb.persistSession()
	if skipped > 0 {
		wb.setStatus(wb.tf("Skipped %d unavailable tab(s) from last session", skipped))
	}
}

// restoreSession reopens the file-backed tabs recorded in settings, in their
// saved order, and focuses the saved active tab when it is still available.
// Missing, non-Markdown, unreadable or invalid files are skipped with a log
// and counted for the startup status message.
func (wb *appWorkbench) restoreSession() int {
	if wb.prefs == nil {
		return 0
	}
	v := wb.prefs.Snapshot()
	if len(v.SessionTabs) == 0 {
		return 0
	}
	activePath := ""
	if v.SessionActive >= 0 && v.SessionActive < len(v.SessionTabs) {
		activePath = v.SessionTabs[v.SessionActive]
	}
	skipped := 0
	for _, p := range v.SessionTabs {
		abs, err := resolvableSessionFile(p)
		if err != nil {
			log.Printf("paper: session: skip %q: %v", p, err)
			skipped++
			continue
		}
		if err := wb.openFile(abs, false); err != nil {
			log.Printf("paper: session: skip %q: %v", p, err)
			skipped++
			continue
		}
	}
	activeSet := false
	if activePath != "" {
		if abs, err := resolvableSessionFile(activePath); err == nil {
			if tab := wb.findTabByPath(abs); tab != nil {
				wb.activateTab(tab, false)
				activeSet = true
			}
		}
	}
	if !activeSet && len(wb.tabs) > 0 {
		wb.activateTab(wb.tabs[0], false)
	}
	return skipped
}

// resolvableSessionFile validates one session path without reading its bytes;
// OpenFile still reports unreadable files and invalid UTF-8 or NUL content.
func resolvableSessionFile(p string) (string, error) {
	if p == "" {
		return "", errors.New(tr("empty path"))
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	if !work.MarkdownExt(abs) {
		return "", errors.New(tr("not a Markdown file"))
	}
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	if info.IsDir() {
		return "", errors.New(tr("is a directory"))
	}
	if !info.Mode().IsRegular() {
		return "", errors.New(tr("not a regular file"))
	}
	return abs, nil
}

// sessionState returns the file-backed tab paths in strip order and the
// active tab's index among them. Untitled tabs are omitted; when an untitled
// tab is active, the nearest file-backed neighbor stands in as active.
func (wb *appWorkbench) sessionState() ([]string, int) {
	var paths []string
	fileIndex := make([]int, len(wb.tabs))
	activeFull := -1
	for i, t := range wb.tabs {
		if t.id == wb.active {
			activeFull = i
		}
		if t.path == "" {
			fileIndex[i] = -1
			continue
		}
		fileIndex[i] = len(paths)
		paths = append(paths, t.path)
	}
	if len(paths) == 0 {
		return nil, 0
	}
	if activeFull >= 0 && fileIndex[activeFull] >= 0 {
		return paths, fileIndex[activeFull]
	}
	if activeFull >= 0 {
		for d := 1; d < len(wb.tabs); d++ {
			if activeFull-d >= 0 && fileIndex[activeFull-d] >= 0 {
				return paths, fileIndex[activeFull-d]
			}
			if activeFull+d < len(wb.tabs) && fileIndex[activeFull+d] >= 0 {
				return paths, fileIndex[activeFull+d]
			}
		}
	}
	return paths, 0
}

// persistSession writes the current file-backed tabs and active index. It is
// a no-op during startup restore and when no settings store exists.
func (wb *appWorkbench) persistSession() {
	if wb.prefs == nil || wb.sessionSuspended {
		return
	}
	paths, active := wb.sessionState()
	if err := wb.prefs.ApplySession(paths, active); err != nil {
		log.Printf("paper: session: %v", err)
	}
}

// clearSession removes every file-backed tab from the saved session, as when
// the last tab is explicitly closed and the window accepts closing.
func (wb *appWorkbench) clearSession() {
	if wb.prefs == nil {
		return
	}
	if err := wb.prefs.ApplySession(nil, 0); err != nil {
		log.Printf("paper: session: %v", err)
	}
}

// restoreRecovery reopens recovered drafts as unsaved edits: file-backed
// copies whose original file still matches the sidecar's size and
// modification time, then untitled draft copies with valid, bounded text.
// A matching draft for a clean tab already restored from the session replaces
// that tab's buffer instead of being skipped. Existing open tabs are never
// duplicated, and malformed sidecars are skipped.
func (wb *appWorkbench) restoreRecovery() {
	if wb.store == nil {
		return
	}
	copies, err := wb.store.All()
	if err != nil {
		log.Printf("paper: recovery: %v", err)
		return
	}
	activateDrafts := len(wb.tabs) == 0
	empty := editor.NewBuffer("").Snapshot()
	var untitled []recovery.Copy
	for _, c := range copies {
		if c.Entry.Path == "" {
			if recovery.IsUntitledKey(c.Key) {
				untitled = append(untitled, c)
			}
			continue
		}
		if recovery.IsUntitledKey(c.Key) || !recovery.Matches(c.Entry, c.Entry.Path) {
			continue
		}
		if !utf8.Valid(c.Text) || bytes.IndexByte(c.Text, 0) >= 0 {
			continue
		}
		data, err := os.ReadFile(c.Entry.Path)
		if err != nil {
			log.Printf("paper: recovery restore %s: %v", c.Entry.Path, err)
			continue
		}
		saved, err := readSnapshot(bytes.NewReader(data))
		if err != nil {
			log.Printf("paper: recovery restore %s: %v", c.Entry.Path, err)
			continue
		}
		draft, err := readSnapshot(bytes.NewReader(c.Text))
		if err != nil {
			log.Printf("paper: recovery restore %s: %v", c.Entry.Path, err)
			continue
		}
		if snapshotsEqual(draft, saved) {
			continue
		}
		abs := filepath.Clean(c.Entry.Path)
		if tab := wb.findTabByPath(abs); tab != nil {
			if tab.host.State().Edited {
				continue
			}
			var draftBytes bytes.Buffer
			if _, err := draft.WriteTo(&draftBytes); err != nil {
				continue
			}
			// Keep the disk version as the buffer's saved baseline and apply
			// the draft as an unsaved edit so Modified() matches Edited and
			// undo/keeper clearing works like a freshly restored draft.
			buf := tab.app.Document().Buffer()
			buf.EditWithLineEndings(editor.Edit{Start: 0, End: buf.Len(), Text: draftBytes.String()})
			tab.host.snap = draft
			tab.host.saved = saved
			tab.host.stamp = stampOf(abs)
			tab.host.state.Edited = true
			tab.host.state.Conflict = false
			tab.host.state.Deleted = false
			if tab.keeper != nil {
				tab.keeper.NoteExistingCopy()
			}
			tab.app.Apply()
			tab.app.UpdateFileState(tab.host.State())
			wb.refreshTabs()
			continue
		}
		st := stampOf(abs)
		tab := wb.addTab(abs, "", draft, saved, st)
		if tab.keeper != nil {
			tab.keeper.NoteExistingCopy()
		}
		tab.host.state.Edited = true
		if activateDrafts {
			wb.activate(tab)
		}
	}
	wb.restoreUntitled(untitled, empty, activateDrafts)
}

// restoreUntitled restores untitled drafts after file-backed drafts. They are
// ordered by their original name (Untitled, Untitled 2, ...) with the sidecar
// key as a deterministic tie-break. Each keeps its stored name when it is
// still valid and free; otherwise it receives the next unique Untitled name.
func (wb *appWorkbench) restoreUntitled(copies []recovery.Copy, empty editor.Snapshot, activateDrafts bool) {
	if len(copies) == 0 {
		return
	}
	sort.SliceStable(copies, func(i, j int) bool {
		ri, rj := untitledNameRank(copies[i].Entry.Name), untitledNameRank(copies[j].Entry.Name)
		if ri != rj {
			return ri < rj
		}
		if copies[i].Entry.Name != copies[j].Entry.Name {
			return copies[i].Entry.Name < copies[j].Entry.Name
		}
		return copies[i].Key < copies[j].Key
	})
	for _, c := range copies {
		if !recovery.ValidUntitledDraft(c.Text) {
			continue
		}
		draft, err := readSnapshot(bytes.NewReader(c.Text))
		if err != nil {
			continue
		}
		if snapshotsEqual(draft, empty) {
			continue
		}
		duplicate := false
		for _, t := range wb.tabs {
			if t.path == "" && t.untitledKey == c.Key {
				duplicate = true
				break
			}
		}
		if duplicate {
			continue
		}
		name := c.Entry.Name
		if !validUntitledName(name) || wb.untitledNameTaken(name) {
			name = wb.uniqueUntitledName()
		}
		tab := wb.addTabWithKey("", name, c.Key, draft, empty, fileStamp{})
		if tab.keeper != nil {
			tab.keeper.NoteExistingCopy()
		}
		tab.host.state.Edited = true
		if activateDrafts {
			wb.activate(tab)
		}
	}
}

// syncWorkspaceTrees reloads every other tab's file tree after source edited
// the shared workspace folder (new file/folder, rename, delete or refresh).
func (wb *appWorkbench) syncWorkspaceTrees(source *docTab) {
	for _, t := range wb.tabs {
		if t == source {
			continue
		}
		t.app.ReloadWorkspaceTree()
	}
	wb.quickFilesCached = false
	wb.shellWin.InvalidateQuickOpen()
	// A manual Refresh or tree edit is also a cheap resync point: if the
	// workspace watcher stopped (for example the root was removed and
	// recreated), start it again for the current root.
	wb.syncWorkspaceWatch()
}

// newUntitledKey picks an untitled draft key not used by an open tab or an
// existing sidecar. It returns "" only if the OS random source fails.
func (wb *appWorkbench) newUntitledKey() string {
	for i := 0; i < 4; i++ {
		key, err := recovery.NewUntitledKey()
		if err != nil {
			log.Printf("paper: recovery: %v", err)
			return ""
		}
		taken := false
		for _, t := range wb.tabs {
			if t.path == "" && t.untitledKey == key {
				taken = true
				break
			}
		}
		if !taken && wb.store != nil {
			if _, _, ok := wb.store.Load(key); ok {
				taken = true
			}
		}
		if !taken {
			return key
		}
	}
	return ""
}

// validUntitledName accepts the names uniqueUntitledName generates.
func validUntitledName(name string) bool {
	if name == "Untitled" {
		return true
	}
	const prefix = "Untitled "
	if !strings.HasPrefix(name, prefix) {
		return false
	}
	digits := strings.TrimPrefix(name, prefix)
	if len(digits) == 0 || digits[0] == '0' {
		return false
	}
	n, err := strconv.Atoi(digits)
	return err == nil && n >= 2 && strconv.Itoa(n) == digits
}

// untitledNameRank orders Untitled before Untitled 2, Untitled 3, ... and
// puts malformed names last.
func untitledNameRank(name string) int {
	if !validUntitledName(name) {
		return int(^uint(0) >> 1)
	}
	if name == "Untitled" {
		return 1
	}
	n, _ := strconv.Atoi(strings.TrimPrefix(name, "Untitled "))
	return n
}

// untitledNameTaken reports whether any open tab already shows name,
// including file-backed tabs (a path without an extension or with an unusual
// basename can be titled Untitled or Untitled N).
func (wb *appWorkbench) untitledNameTaken(name string) bool {
	for _, t := range wb.tabs {
		if t.title() == name {
			return true
		}
	}
	return false
}

func (wb *appWorkbench) uniqueUntitledName() string {
	if !wb.untitledNameTaken("Untitled") {
		return "Untitled"
	}
	for n := 2; ; n++ {
		name := fmt.Sprintf("Untitled %d", n)
		if !wb.untitledNameTaken(name) {
			return name
		}
	}
}

// NewDocument opens a new untitled tab and makes it active.
func (wb *appWorkbench) NewDocument() {
	empty := editor.NewBuffer("").Snapshot()
	tab := wb.addTab("", wb.uniqueUntitledName(), empty, empty, fileStamp{})
	wb.activate(tab)
}

// OpenFile opens path in a tab, focusing an existing tab when already open.
func (wb *appWorkbench) OpenFile(path string) error { return wb.openFile(path, true) }

// openFiles opens paths in order, focusing an existing tab for a repeated
// path and skipping a file that fails to open without stopping later files.
func (wb *appWorkbench) openFiles(paths []string) {
	for _, path := range paths {
		_ = wb.OpenFile(path)
	}
}

// openFile opens path; report controls whether a read/snapshot failure is
// logged here. Callers with their own contextual log pass false to avoid a
// duplicate line.
func (wb *appWorkbench) openFile(path string, report bool) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	abs = filepath.Clean(abs)
	for _, t := range wb.tabs {
		if t.path == abs {
			wb.selectTab(t.id)
			return nil
		}
	}
	data, err := os.ReadFile(abs)
	if err != nil {
		if report {
			log.Printf("paper: open %s: %v", abs, err)
		}
		return err
	}
	snap, err := readSnapshot(bytes.NewReader(data))
	if err != nil {
		if report {
			log.Printf("paper: open %s: %v", abs, err)
		}
		return err
	}
	st := stampOf(abs)
	tab := wb.addTab(abs, "", snap, snap, st)
	tab.host.state.Name = filepath.Base(abs)
	if mygo.App.IsReady() {
		_ = mygo.App.AddRecentDocument(abs)
		wb.refreshMenu()
	}
	wb.activate(tab)
	return nil
}

// openLocalLink opens a link resolved from a document to an absolute local
// path. Markdown targets open or focus a document tab (jumping to a fragment
// when present); other files and directories go to the system opener.
func (wb *appWorkbench) openLocalLink(path, fragment string) error {
	info, err := os.Stat(path)
	if err != nil {
		log.Printf("paper: local link %s: %v", path, err)
		return err
	}
	if !info.IsDir() {
		switch strings.ToLower(filepath.Ext(path)) {
		case ".md", ".markdown":
			if err := wb.OpenFile(path); err != nil {
				return err
			}
			if fragment != "" {
				if tab := wb.activeTab(); tab != nil && tab.app != nil {
					tab.app.JumpToAnchor(fragment)
				}
			}
			return nil
		}
	}
	if wb.openPathExternally == nil {
		log.Printf("paper: local link %s: system file opener unavailable", path)
		return errors.New(wb.t("system file opener unavailable"))
	}
	if err := wb.openPathExternally(path); err != nil {
		log.Printf("paper: local link %s: %v", path, err)
		return err
	}
	return nil
}

// OpenDocument shows the native open dialog and opens every chosen Markdown
// file as a tab. Files outside the workspace are allowed; the status bar
// keeps showing that they do not belong to the current workspace.
func (wb *appWorkbench) OpenDocument() {
	opts := mygo.OpenDialogOptions{
		Parent:   wb.win,
		Title:    wb.t("Open"),
		Multiple: true,
		Filters:  markdownFilters(),
	}
	if ws := wb.currentWorkspace(); ws != "" {
		opts.DefaultPath = ws
	} else if dir := exportDocumentsDir(); dir != "" {
		opts.DefaultPath = dir
	}
	paths, err := mygo.Dialog.Open(opts)
	if err != nil {
		log.Printf("paper: open dialog: %v", err)
		wb.setStatus(wb.tf("Open failed: %s", err.Error()))
		return
	}
	var firstErr error
	for _, p := range paths {
		if err := wb.OpenFile(p); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		wb.setStatus(wb.tf("Open failed: %s", firstErr.Error()))
	}
}

func (wb *appWorkbench) OpenRecent(path string) {
	if err := wb.OpenFile(path); err != nil {
		wb.setStatus(wb.tf("Open failed: %s", err.Error()))
	}
}

func markdownFilters() []mygo.FileFilter {
	return []mygo.FileFilter{{Name: tr("Markdown Document"), Extensions: []string{"md", "markdown"}}}
}

func (wb *appWorkbench) currentWorkspace() string {
	if p := wb.preferences().Workspace; p != "" {
		return p
	}
	return ""
}

func (wb *appWorkbench) refreshMenu() {
	if !mygo.App.IsReady() {
		return
	}
	installAppMenu(makeMenuActions())
}

// syncModeMenuChecks updates the View menu's Focus Mode and Typewriter Mode
// checkbox state after a keyboard shortcut toggles them. Rebuilding the whole
// menu is avoided so a native menu click that is still unwinding is untouched.
func (wb *appWorkbench) syncModeMenuChecks() {
	if !mygo.App.IsReady() {
		return
	}
	syncModeChecks(mygo.App.Menu(), wb.preferences())
}

// syncModeChecks reflects Focus Mode and Typewriter Mode in an existing menu's
// checkbox items, without rebuilding the menu while a click may be unwinding.
func syncModeChecks(menu *mygo.Menu, p shell.Preferences) {
	if menu == nil {
		return
	}
	if it := menu.ItemByID(menuFocusModeID); it != nil && it.IsChecked() != p.FocusMode {
		it.SetChecked(p.FocusMode)
	}
	if it := menu.ItemByID(menuTypewriterID); it != nil && it.IsChecked() != p.Typewriter {
		it.SetChecked(p.Typewriter)
	}
}

func (wb *appWorkbench) setStatus(msg string) {
	if app := wb.ActiveApp(); app != nil {
		app.SetStatus(msg)
	}
}

func (wb *appWorkbench) activate(tab *docTab) {
	wb.activateTab(tab, true)
}

// activateTab makes tab active; when recordHistory is true, the previously
// active tab is pushed onto the focus-back stack so closing the current tab
// can return to it.
func (wb *appWorkbench) activateTab(tab *docTab, recordHistory bool) {
	if tab == nil {
		return
	}
	if cur := wb.activeTab(); cur != nil && cur != tab {
		cur.app.FlushPending()
		if recordHistory {
			wb.focusBack = append(wb.focusBack, cur.id)
		}
	}
	wb.active = tab.id
	wb.shellWin.SetActive(tab.id)
	registerWindowApp(wb.win, tab.app)
	wb.refreshTabs()
	wb.persistSession()
}

// fallbackAfterClose chooses the next active tab in LIFO focus-stack order,
// ignoring closed or missing tabs. When the stack has no usable tab, it falls
// back to the adjacent tab (right, else left).
func (wb *appWorkbench) fallbackAfterClose(closing *docTab, idx int) *docTab {
	for len(wb.focusBack) > 0 {
		last := len(wb.focusBack) - 1
		id := wb.focusBack[last]
		wb.focusBack = wb.focusBack[:last]
		if closing != nil && id == closing.id {
			continue
		}
		if t := wb.findTab(id); t != nil && t != closing {
			return t
		}
	}
	remaining := len(wb.tabs) - 1
	switch {
	case remaining <= 0:
		return nil
	case idx < remaining:
		return wb.tabs[idx+1]
	case idx > 0:
		return wb.tabs[idx-1]
	}
	return nil
}

func (wb *appWorkbench) selectTab(id int) {
	tab := wb.findTab(id)
	if tab == nil || tab.id == wb.active {
		return
	}
	wb.activate(tab)
}

// refreshTabs updates the window tab strip, window title and registry.
func (wb *appWorkbench) refreshTabs() {
	infos := make([]shell.TabInfo, 0, len(wb.tabs))
	for _, t := range wb.tabs {
		infos = append(infos, shell.TabInfo{ID: t.id, Title: wb.displayTitle(t), Edited: t.host.State().Edited})
	}
	active := wb.active
	if wb.findTab(active) == nil && len(wb.tabs) > 0 {
		active = wb.tabs[0].id
		wb.active = active
	}
	wb.shellWin.SetTabs(infos, active)
	if wb.win != nil {
		if tab := wb.activeTab(); tab != nil {
			wb.win.SetTitle(wb.displayTitle(tab) + " - Paper")
		} else {
			wb.win.SetTitle("Paper")
		}
	}
	if tab := wb.activeTab(); tab != nil {
		registerWindowApp(wb.win, tab.app)
	}
	wb.shellWin.InvalidateQuickOpen()
}

func (wb *appWorkbench) onTabStateChanged(tab *docTab) {
	if wb.findTab(tab.id) != tab {
		return
	}
	tab.app.UpdateFileState(tab.host.State())
	wb.refreshTabs()
}

func (wb *appWorkbench) saveAsActive() {
	tab := wb.activeTab()
	if tab == nil {
		return
	}
	if err := wb.saveTab(tab, true); err != nil {
		if errors.Is(err, shell.ErrSaveCanceled) {
			tab.app.SetStatus(wb.t("Not saved"))
			return
		}
		log.Printf("paper: save %s: %v", tab.title(), err)
		tab.app.SetStatus(wb.tf("Save failed: %s", err.Error()))
		return
	}
	tab.app.UpdateFileState(tab.host.State())
	tab.app.SetStatus(wb.t("Saved"))
	wb.refreshTabs()
}

func (wb *appWorkbench) revertActive() {
	tab := wb.activeTab()
	if tab == nil {
		return
	}
	if tab.path == "" {
		tab.app.SetStatus(wb.t("Not saved: the document has no path"))
		return
	}
	tab.app.FlushPending()
	if tab.host.State().Edited {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             wb.win,
			Type:               mygo.MessageWarning,
			Title:              wb.tf("Revert %s?", wb.displayTitle(tab)),
			Message:            wb.t("Discard unsaved changes and reload the file from disk?"),
			Buttons:            []string{wb.t("Cancel"), wb.t("Revert")},
			DefaultButton:      0,
			CancelButton:       0,
			DestructiveButtons: []int{1},
		})
		if err != nil || res.Button != 1 {
			return
		}
	}
	data, err := os.ReadFile(tab.path)
	if err != nil {
		log.Printf("paper: revert %s: %v", tab.title(), err)
		tab.app.SetStatus(wb.tf("Revert failed: %s", err.Error()))
		return
	}
	snap, err := readSnapshot(bytes.NewReader(data))
	if err != nil {
		log.Printf("paper: revert %s: %v", tab.title(), err)
		tab.app.SetStatus(wb.tf("Revert failed: %s", err.Error()))
		return
	}
	tab.host.snap = snap
	tab.host.saved = snap
	tab.host.stamp = stampOf(tab.path)
	tab.host.state.Edited = false
	tab.host.state.Conflict = false
	tab.host.state.Deleted = false
	tab.app.Reload(snap)
	tab.app.UpdateFileState(tab.host.State())
	wb.discardRecovery(tab)
	tab.app.SetStatus(wb.t("Reverted"))
	wb.refreshTabs()
}

// confirmOverwrite asks whether Save may overwrite target after the file
// changed on disk since it was opened or saved. promptOverwrite is a test
// seam; production shows MyGo's native Cancel / Overwrite warning dialog.
func (wb *appWorkbench) confirmOverwrite(tab *docTab, target string) bool {
	if wb.promptOverwrite != nil {
		return wb.promptOverwrite(tab, target)
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             wb.win,
		Type:               mygo.MessageWarning,
		Title:              wb.t("File changed on disk"),
		Message:            wb.tf("%q changed on disk since it was opened. Overwrite it?", wb.displayTitle(tab)),
		Buttons:            []string{wb.t("Cancel"), wb.t("Overwrite")},
		DefaultButton:      0,
		CancelButton:       0,
		DestructiveButtons: []int{1},
	})
	if err != nil {
		return false
	}
	return res.Button == 1
}

func (wb *appWorkbench) saveTab(tab *docTab, as bool) error {
	if tab == nil {
		return errors.New(wb.t("no document"))
	}
	tab.app.FlushPending()
	target := tab.path
	if tab.host.state.ReadOnly {
		as = true
	}
	if as || target == "" {
		defaultPath := tab.path
		if defaultPath == "" {
			name := tab.title()
			if !strings.HasSuffix(strings.ToLower(name), ".md") && !strings.HasSuffix(strings.ToLower(name), ".markdown") {
				name += ".md"
			}
			if dir := exportDocumentsDir(); dir != "" {
				defaultPath = filepath.Join(dir, name)
			} else {
				defaultPath = name
			}
		}
		var dest string
		var err error
		if wb.chooseSavePath != nil {
			dest, err = wb.chooseSavePath(defaultPath)
		} else {
			dest, err = mygo.Dialog.Save(mygo.SaveDialogOptions{
				Parent:      wb.win,
				Title:       wb.t("Save As"),
				DefaultPath: defaultPath,
				Filters:     markdownFilters(),
			})
		}
		if err != nil {
			return err
		}
		if dest == "" {
			return shell.ErrSaveCanceled
		}
		if filepath.Ext(dest) == "" {
			dest += ".md"
		} else if !work.MarkdownExt(dest) {
			return errors.New(wb.t("save path must use .md or .markdown"))
		}
		if abs, err := filepath.Abs(dest); err == nil {
			dest = filepath.Clean(abs)
		}
		target = dest
	}
	// Never save a second tab onto a path already open in another tab: the
	// session stores unique paths and Normalize would collapse the duplicate
	// on restart, silently losing one tab.
	if other := wb.findTabByPath(target); other != nil && other != tab {
		return errors.New(wb.tf("file is already open in another tab: %s", filepath.Base(target)))
	}
	if info, err := os.Stat(target); err == nil && info.Mode().Perm()&0o222 == 0 {
		return errors.New(wb.t("permission denied: file is read-only"))
	}
	// If overwriting the same file that changed on disk since it was opened
	// or saved, ask before replacing it.
	if target == tab.path && tab.path != "" {
		now := stampOf(target)
		if !now.same(tab.host.stamp) && !wb.confirmOverwrite(tab, target) {
			return shell.ErrSaveCanceled
		}
	}
	if err := writeSnapshotAtomic(target, tab.host.snap); err != nil {
		return err
	}
	oldPath := tab.path
	oldKey := tab.recoveryKey()
	changedPath := target != oldPath
	tab.path = target
	tab.name = filepath.Base(target)
	tab.untitledKey = ""
	tab.host.saved = tab.host.snap
	tab.host.stamp = stampOf(target)
	tab.host.state.Name = tab.name
	tab.host.state.Path = target
	tab.host.state.Edited = false
	tab.host.state.Conflict = false
	tab.host.state.Deleted = false
	tab.host.state.ReadOnly = false
	if changedPath {
		wb.stopTab(tab)
		if wb.store != nil && oldKey != "" {
			if err := wb.store.Remove(oldKey); err != nil {
				log.Printf("paper: recovery: %v", err)
			}
		}
		wb.startKeeper(tab)
		wb.startWatch(tab)
	} else {
		wb.discardRecovery(tab)
	}
	if tab.app != nil {
		// UpdateFileState updates doc.Path and re-applies relative images.
		tab.app.UpdateFileState(tab.host.State())
	}
	if mygo.App.IsReady() {
		_ = mygo.App.AddRecentDocument(target)
		wb.refreshMenu()
	}
	wb.refreshTabs()
	wb.persistSession()
	return nil
}

func writeSnapshotAtomic(path string, snap editor.Snapshot) error {
	var buf bytes.Buffer
	if _, err := snap.WriteTo(&buf); err != nil {
		return err
	}
	data := buf.Bytes()
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".paper-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// refreshFileStates checks every file-backed tab for external changes when
// the window regains focus (watches can miss events after sleep).
func (wb *appWorkbench) refreshFileStates() {
	for _, tab := range wb.tabs {
		wb.checkTabDisk(tab)
	}
}

// checkTabDisk reconciles one tab with its file on disk: an unedited tab
// reloads external edits, an edited one is marked in conflict, and a missing
// file is marked deleted until the next save writes it again.
func (wb *appWorkbench) checkTabDisk(tab *docTab) {
	if tab == nil || tab.path == "" || wb.findTab(tab.id) != tab || wb.closing {
		return
	}
	now := stampOf(tab.path)
	if !now.exists {
		if tab.host.stamp.exists && !tab.host.state.Deleted {
			tab.host.state.Deleted = true
			tab.host.state.Conflict = false
			tab.app.UpdateFileState(tab.host.State())
			wb.refreshTabs()
		}
		return
	}
	if now.same(tab.host.stamp) {
		if tab.host.state.Deleted || tab.host.state.Conflict {
			// A file restored to the saved stamp is not in conflict.
			tab.host.state.Deleted = false
			tab.host.state.Conflict = false
			tab.app.UpdateFileState(tab.host.State())
			wb.refreshTabs()
		}
		return
	}
	if tab.host.State().Edited {
		if !tab.host.state.Conflict || tab.host.state.Deleted {
			tab.host.state.Conflict = true
			tab.host.state.Deleted = false
			tab.app.UpdateFileState(tab.host.State())
			wb.refreshTabs()
		}
		return
	}
	data, err := os.ReadFile(tab.path)
	if err != nil {
		log.Printf("paper: reload %s: %v", tab.title(), err)
		return
	}
	snap, err := readSnapshot(bytes.NewReader(data))
	if err != nil {
		log.Printf("paper: reload %s: %v", tab.title(), err)
		return
	}
	tab.host.snap = snap
	tab.host.saved = snap
	tab.host.stamp = now
	tab.host.state.Edited = false
	tab.host.state.Conflict = false
	tab.host.state.Deleted = false
	tab.app.Reload(snap)
	tab.app.UpdateFileState(tab.host.State())
	wb.discardRecovery(tab)
	wb.refreshTabs()
}

func (wb *appWorkbench) askCloseTab(tab *docTab) closeDecision {
	if wb.promptClose != nil {
		return wb.promptClose(tab)
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             wb.win,
		Type:               mygo.MessageQuestion,
		Title:              wb.tf("Save changes to %s?", wb.displayTitle(tab)),
		Message:            wb.t("Your changes will be lost if you don't save them."),
		Buttons:            []string{wb.t("Cancel"), wb.t("Don't Save"), wb.t("Save")},
		DefaultButton:      2,
		CancelButton:       0,
		DestructiveButtons: []int{1},
	})
	if err != nil {
		return closeCancel
	}
	switch res.Button {
	case 1:
		return closeDiscard
	case 2:
		return closeSave
	}
	return closeCancel
}

// confirmCloseTab asks about one edited tab. It writes a Save the user chose,
// but discarding a tab's recovery copy and stopping its watcher/keeper is
// deferred to the close that actually happens: a later Cancel must leave an
// earlier Don't Save tab open with its recovery and watcher intact.
func (wb *appWorkbench) confirmCloseTab(tab *docTab) bool {
	if tab == nil {
		return true
	}
	tab.app.FlushPending()
	if !tab.host.State().Edited {
		return true
	}
	switch wb.askCloseTab(tab) {
	case closeDiscard:
		return true
	case closeSave:
		if err := wb.saveTab(tab, false); err != nil {
			if !errors.Is(err, shell.ErrSaveCanceled) {
				log.Printf("paper: save %s: %v", tab.title(), err)
				tab.app.SetStatus(wb.tf("Save failed: %s", err.Error()))
			}
			return false
		}
		tab.app.UpdateFileState(tab.host.State())
		return true
	}
	return false
}

func (wb *appWorkbench) removeTab(tab *docTab) {
	if tab == nil {
		return
	}
	idx := -1
	for i, t := range wb.tabs {
		if t == tab {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	untitled := tab.path == ""
	if !untitled {
		wb.rememberClosedTab(tab)
	}
	wb.discardRecovery(tab)
	wb.releaseTab(tab)
	wasActive := wb.active == tab.id
	var next *docTab
	if wasActive {
		next = wb.fallbackAfterClose(tab, idx)
	}
	wb.tabs = append(wb.tabs[:idx], wb.tabs[idx+1:]...)
	wb.shellWin.Unregister(tab.id)
	// Drop any remaining references to the closed tab from the focus stack.
	if len(wb.focusBack) > 0 {
		kept := wb.focusBack[:0]
		for _, id := range wb.focusBack {
			if id != tab.id {
				kept = append(kept, id)
			}
		}
		wb.focusBack = kept
	}
	if wasActive && next != nil {
		wb.activateTab(next, false)
		if untitled {
			wb.setStatus(wb.t("Closed untitled tab (cannot be reopened)"))
		}
		return
	}
	wb.refreshTabs()
	wb.persistSession()
	if untitled && len(wb.tabs) > 0 {
		wb.setStatus(wb.t("Closed untitled tab (cannot be reopened)"))
	}
}

// rememberClosedTab pushes a file-backed tab path onto the bounded LIFO
// reopen stack. Re-closing the same path moves it to the top.
func (wb *appWorkbench) rememberClosedTab(tab *docTab) {
	if tab == nil || tab.path == "" {
		return
	}
	path := filepath.Clean(tab.path)
	kept := wb.reopenClosed[:0]
	for _, p := range wb.reopenClosed {
		if p != path {
			kept = append(kept, p)
		}
	}
	wb.reopenClosed = append(kept, path)
	if len(wb.reopenClosed) > maxReopenClosedTabs {
		wb.reopenClosed = append([]string(nil), wb.reopenClosed[len(wb.reopenClosed)-maxReopenClosedTabs:]...)
	}
}

// ReopenClosedTab reopens the most recently closed file-backed tab, skipping
// paths that are already open or no longer readable. The stack is bounded and
// session-only; untitled tabs are never reopened because their text is not
// stored anywhere else.
func (wb *appWorkbench) ReopenClosedTab() {
	if len(wb.reopenClosed) == 0 {
		wb.setStatus(wb.t("No closed tab to reopen"))
		return
	}
	var lastErr error
	for len(wb.reopenClosed) > 0 {
		last := len(wb.reopenClosed) - 1
		path := wb.reopenClosed[last]
		wb.reopenClosed = wb.reopenClosed[:last]
		if tab := wb.findTabByPath(path); tab != nil {
			wb.activate(tab)
			return
		}
		if err := wb.openFile(path, false); err != nil {
			log.Printf("paper: reopen %s: %v", path, err)
			lastErr = err
			continue
		}
		wb.setStatus(wb.tf("Reopened %s", filepath.Base(path)))
		return
	}
	if lastErr != nil {
		wb.setStatus(wb.tf("Reopen failed: %s", lastErr.Error()))
		return
	}
	wb.setStatus(wb.t("No closed tab to reopen"))
}

// NextTab activates the next document tab, wrapping at the ends.
func (wb *appWorkbench) NextTab() { wb.switchTab(1) }

// PreviousTab activates the previous document tab, wrapping at the start.
func (wb *appWorkbench) PreviousTab() { wb.switchTab(-1) }

func (wb *appWorkbench) switchTab(delta int) {
	if len(wb.tabs) < 2 {
		return
	}
	idx := -1
	for i, t := range wb.tabs {
		if t.id == wb.active {
			idx = i
			break
		}
	}
	if idx < 0 {
		idx = 0
	}
	next := (idx + delta) % len(wb.tabs)
	if next < 0 {
		next += len(wb.tabs)
	}
	wb.activate(wb.tabs[next])
}

// MoveActiveTab moves the active tab delta places in the strip (negative left),
// clamping at the ends. The order is session UI state only; document buffers,
// selection and undo history are untouched.
func (wb *appWorkbench) MoveActiveTab(delta int) {
	idx := -1
	for i, t := range wb.tabs {
		if t.id == wb.active {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	wb.moveTab(idx, idx+delta)
}

// moveTab moves the tab at from to final index to (clamped to the strip),
// keeping the active tab id and persisting the new order in the session.
func (wb *appWorkbench) moveTab(from, to int) bool {
	if from < 0 || from >= len(wb.tabs) {
		return false
	}
	if to < 0 {
		to = 0
	}
	if to >= len(wb.tabs) {
		to = len(wb.tabs) - 1
	}
	if from == to {
		return false
	}
	moved := wb.tabs[from]
	order := make([]*docTab, 0, len(wb.tabs))
	for i, t := range wb.tabs {
		if i != from {
			order = append(order, t)
		}
	}
	order = append(order, nil)
	copy(order[to+1:], order[to:])
	order[to] = moved
	wb.tabs = order
	wb.refreshTabs()
	wb.persistSession()
	return true
}

func (wb *appWorkbench) reorderTabByID(id, to int) bool {
	from := -1
	for i, t := range wb.tabs {
		if t.id == id {
			from = i
			break
		}
	}
	if from < 0 {
		return false
	}
	return wb.moveTab(from, to)
}

// closeTab closes a tab from its close button, prompting when edited. The
// last tab closes the window through the normal close prompt path.
func (wb *appWorkbench) closeTab(id int) bool {
	tab := wb.findTab(id)
	if tab == nil {
		return false
	}
	if len(wb.tabs) == 1 {
		if wb.win != nil {
			wb.explicitLastClose = true
			wb.win.Close()
		} else if wb.requestCloseWindow != nil {
			wb.explicitLastClose = true
			wb.requestCloseWindow()
		}
		return false
	}
	if !wb.confirmCloseTab(tab) {
		return false
	}
	wb.removeTab(tab)
	return true
}

func (wb *appWorkbench) CloseActiveTab() {
	if tab := wb.activeTab(); tab != nil {
		wb.closeTab(tab.id)
	}
}

// closeAll runs before the window closes: flush every tab, prompt for each
// edited document (Save / Don't Save / Cancel), and stop when the user
// cancels. It returns false to prevent the window from closing.
func (wb *appWorkbench) closeAll() bool {
	if wb.closing {
		return true
	}
	for _, tab := range append([]*docTab(nil), wb.tabs...) {
		if !wb.confirmCloseTab(tab) {
			wb.explicitLastClose = false
			return false
		}
	}
	wb.closing = true
	wb.stopWorkspaceWatch()
	if wb.explicitLastClose {
		// The user explicitly closed the only tab (which closes the window);
		// that tab is removed from the saved session.
		wb.clearSession()
	} else {
		// Window close or quit keeps the open file-backed tabs in the session
		// for the next launch.
		wb.persistSession()
	}
	wb.explicitLastClose = false
	for _, tab := range wb.tabs {
		// Every tab is closing now, including Don't Save choices whose
		// recovery copy and watcher were deliberately left intact while
		// later prompts could still cancel.
		wb.discardRecovery(tab)
		wb.releaseTab(tab)
	}
	return true
}

// OpenQuickOpen shows the Quick Open palette with fresh workspace candidates.
func (wb *appWorkbench) OpenQuickOpen() {
	wb.quickFilesCached = false
	wb.shellWin.InvalidateQuickOpen()
	wb.shellWin.OpenQuickOpen()
}

// quickOpenItems builds the Quick Open candidate rows: every open document tab
// (including untitled ones) first, then workspace Markdown files that are not
// already open, capped to maxQuickOpenWorkspaceFiles with a disabled notice.
func (wb *appWorkbench) quickOpenItems() []shell.QuickOpenItem {
	items := make([]shell.QuickOpenItem, 0, len(wb.tabs)+maxQuickOpenWorkspaceFiles+1)
	openPaths := make(map[string]bool, len(wb.tabs))
	for _, t := range wb.tabs {
		title := wb.displayTitle(t)
		if t.host.State().Edited {
			// Match the dirty marker the tab strip renders.
			title += " •"
		}
		item := shell.QuickOpenItem{
			ID:    fmt.Sprintf("tab:%d", t.id),
			Title: title,
		}
		if t.path != "" {
			openPaths[filepath.Clean(t.path)] = true
			item.Detail = wb.tf("Open tab — %s", t.path)
			item.Keywords = t.path
		} else {
			item.Detail = wb.t("Open untitled tab")
		}
		items = append(items, item)
	}
	ws := wb.currentWorkspace()
	if ws == "" {
		return items
	}
	files, truncated := wb.workspaceQuickFiles(ws)
	for _, p := range files {
		if openPaths[filepath.Clean(p)] {
			continue
		}
		rel, err := filepath.Rel(ws, p)
		if err != nil || rel == "." {
			rel = p
		}
		items = append(items, shell.QuickOpenItem{
			ID:       "file:" + p,
			Title:    filepath.Base(p),
			Detail:   rel,
			Keywords: rel,
		})
	}
	if truncated {
		items = append(items, shell.QuickOpenItem{
			ID:       "file:limit",
			Title:    wb.tf("Showing first %d workspace files", maxQuickOpenWorkspaceFiles),
			Detail:   wb.t("Narrow the query or use the Files panel"),
			Disabled: true,
		})
	}
	return items
}

// workspaceQuickFiles caches the bounded workspace Markdown listing until the
// workspace changes or Quick Open reopens.
func (wb *appWorkbench) workspaceQuickFiles(root string) ([]string, bool) {
	if wb.quickFilesCached && wb.quickFilesRoot == root {
		return wb.quickFiles, wb.quickFilesTruncated
	}
	files, truncated, err := work.MarkdownFiles(root, maxQuickOpenWorkspaceFiles)
	if err != nil {
		log.Printf("paper: quick open workspace: %v", err)
		files, truncated = nil, false
	}
	wb.quickFilesRoot = root
	wb.quickFiles = files
	wb.quickFilesTruncated = truncated
	wb.quickFilesCached = true
	return files, truncated
}

// chooseQuickOpen focuses an open tab or opens a workspace file chosen in the
// Quick Open palette. It never edits a document buffer.
func (wb *appWorkbench) chooseQuickOpen(id string) {
	switch {
	case strings.HasPrefix(id, "tab:"):
		var tabID int
		if _, err := fmt.Sscanf(id, "tab:%d", &tabID); err == nil {
			wb.selectTab(tabID)
		}
	case strings.HasPrefix(id, "file:"):
		path := strings.TrimPrefix(id, "file:")
		if path == "" || path == "limit" {
			return
		}
		if err := wb.OpenFile(path); err != nil {
			wb.setStatus(wb.tf("Open failed: %s", err.Error()))
		}
	}
}

// renameTabPaths follows a Files-panel rename or move of a file or folder:
// any open tab at the old path (or under the old folder) is retargeted, and
// the session and closed-tab stack record the new path.
func (wb *appWorkbench) renameTabPaths(oldPath, newPath string) {
	oldAbs, err1 := filepath.Abs(oldPath)
	newAbs, err2 := filepath.Abs(newPath)
	if err1 != nil || err2 != nil {
		return
	}
	oldAbs, newAbs = filepath.Clean(oldAbs), filepath.Clean(newAbs)
	oldPrefix := oldAbs + string(filepath.Separator)
	remap := func(p string) (string, bool) {
		if p == "" {
			return "", false
		}
		clean := filepath.Clean(p)
		if clean == oldAbs {
			return newAbs, true
		}
		if strings.HasPrefix(clean, oldPrefix) {
			return filepath.Join(newAbs, strings.TrimPrefix(clean, oldPrefix)), true
		}
		return "", false
	}
	changed := false
	for _, tab := range wb.tabs {
		if next, ok := remap(tab.path); ok {
			wb.retargetTab(tab, next)
			changed = true
		}
	}
	for i, p := range wb.reopenClosed {
		if next, ok := remap(p); ok {
			wb.reopenClosed[i] = next
		}
	}
	if changed {
		wb.refreshTabs()
		wb.persistSession()
	}
}

// retargetTab moves a file-backed tab to newPath after a rename or move,
// migrating any recovery sidecar and restarting its watcher and keeper on the
// new path. The saved stamp baseline and any Conflict/Deleted flags are
// preserved: moving a file or its folder must not erase an unresolved external
// change or deletion, so Save still prompts (and a missing file stays marked
// deleted). Only a successful save/reload updates the baseline.
func (wb *appWorkbench) retargetTab(tab *docTab, newPath string) {
	if tab == nil || tab.path == "" || filepath.Clean(newPath) == filepath.Clean(tab.path) {
		return
	}
	if !work.MarkdownExt(newPath) {
		log.Printf("paper: rename: skip non-Markdown tab path %q", newPath)
		return
	}
	oldPath := tab.path
	tab.app.FlushPending()
	wb.stopTab(tab)
	if wb.store != nil {
		oldKey := recovery.Key(oldPath)
		newKey := recovery.Key(newPath)
		if text, entry, ok := wb.store.Load(oldKey); ok {
			st := recovery.StampOf(newPath)
			entry.Path = newPath
			entry.Size = st.Size
			entry.Mod = st.Mod
			if err := wb.store.Save(newKey, text, entry); err != nil {
				// Keep the old sidecar: it is the only copy of the draft. A
				// later save/reload or retry can migrate it.
				log.Printf("paper: recovery rename: %v (old sidecar kept: %s)", err, oldPath)
			} else if oldKey != newKey {
				if err := wb.store.Remove(oldKey); err != nil {
					log.Printf("paper: recovery rename: remove old sidecar: %v", err)
				}
			}
		}
	}
	tab.path = newPath
	tab.name = filepath.Base(newPath)
	tab.host.state.Name = tab.name
	tab.host.state.Path = newPath
	tab.host.state.ReadOnly = isReadOnlyPath(newPath)
	tab.app.UpdateFileState(tab.host.State())
	wb.startKeeper(tab)
	wb.startWatch(tab)
}

func (wb *appWorkbench) flushAll() {
	for _, tab := range wb.tabs {
		tab.app.FlushPending()
	}
}

// Mount builds the window content. When the window content is disposed, any
// tab resources still alive (for example in tests or after an unprevented
// window teardown) are released without discarding recovery copies.
func (wb *appWorkbench) Mount() {
	ui.OnCleanup(func() {
		wb.stopWorkspaceWatch()
		wb.mounted = false
		for _, tab := range append([]*docTab(nil), wb.tabs...) {
			wb.releaseTab(tab)
		}
	})
	wb.mounted = true
	wb.shellWin.Mount()
	wb.syncWorkspaceWatch()
}
