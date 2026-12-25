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
	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/shell"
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

	store   *recovery.Store
	closing bool

	// promptClose asks whether an edited tab closes with Save or Don't Save;
	// nil uses the native message dialog. Tests replace it.
	promptClose func(tab *docTab) closeDecision

	// chooseSavePath asks where Save As writes; nil uses the native save
	// dialog. Tests replace it to exercise untitled Save As headlessly.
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
		return errors.New("desktop file opener unavailable")
	}
	return mygo.Shell.OpenPath(path)
}

func newWorkbench(prefs *preferencesStore, store *recovery.Store) *appWorkbench {
	wb := &appWorkbench{prefs: prefs, store: store, nextID: 1, openPathExternally: openLocalPathExternally}
	wb.shellWin = shell.NewDocumentWindow(
		func(id int) { wb.selectTab(id) },
		func(id int) { wb.closeTab(id) },
		func() { wb.NewDocument() },
	)
	return wb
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
	app.BindMedia(&dialogMediaHost{win: wb.win})
	app.OnPreferencesChanged(func(p shell.Preferences) {
		wb.applyPreferencesFrom(tab, p)
	})
	wb.tabs = append(wb.tabs, tab)
	wb.shellWin.Register(id, app)
	wb.startWatch(tab)
	wb.startKeeper(tab)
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
			_ = wb.store.Remove(key)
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

// restoreRecovery reopens recovered drafts as unsaved edits: file-backed
// copies whose original file still matches the sidecar's size and
// modification time, then untitled draft copies with valid, bounded text.
// Existing open tabs are never duplicated, and malformed sidecars are skipped.
func (wb *appWorkbench) restoreRecovery() {
	if wb.store == nil {
		return
	}
	copies, err := wb.store.All()
	if err != nil {
		log.Printf("paper: recovery: %v", err)
		return
	}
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
			continue
		}
		saved, err := readSnapshot(bytes.NewReader(data))
		if err != nil {
			continue
		}
		draft, err := readSnapshot(bytes.NewReader(c.Text))
		if err != nil {
			continue
		}
		if snapshotsEqual(draft, saved) {
			continue
		}
		abs := filepath.Clean(c.Entry.Path)
		exists := false
		for _, t := range wb.tabs {
			if t.path == abs {
				exists = true
				break
			}
		}
		if exists {
			continue
		}
		st := stampOf(abs)
		tab := wb.addTab(abs, "", draft, saved, st)
		if tab.keeper != nil {
			tab.keeper.NoteExistingCopy()
		}
		tab.host.state.Edited = true
		wb.activate(tab)
	}
	wb.restoreUntitled(untitled, empty)
}

// restoreUntitled restores untitled drafts after file-backed drafts. They are
// ordered by their original name (Untitled, Untitled 2, ...) with the sidecar
// key as a deterministic tie-break. Each keeps its stored name when it is
// still valid and free; otherwise it receives the next unique Untitled name.
func (wb *appWorkbench) restoreUntitled(copies []recovery.Copy, empty editor.Snapshot) {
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
		wb.activate(tab)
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
func (wb *appWorkbench) OpenFile(path string) error {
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
		return err
	}
	snap, err := readSnapshot(bytes.NewReader(data))
	if err != nil {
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
		return errors.New("system file opener unavailable")
	}
	return wb.openPathExternally(path)
}

// OpenDocument shows the native open dialog and opens every chosen Markdown
// file as a tab. Files outside the workspace are allowed; the status bar
// keeps showing that they do not belong to the current workspace.
func (wb *appWorkbench) OpenDocument() {
	opts := mygo.OpenDialogOptions{
		Parent:   wb.win,
		Title:    "Open",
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
		wb.setStatus("Open failed: " + err.Error())
		return
	}
	var firstErr error
	for _, p := range paths {
		if err := wb.OpenFile(p); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if firstErr != nil {
		wb.setStatus("Open failed: " + firstErr.Error())
	}
}

func (wb *appWorkbench) OpenRecent(path string) {
	if err := wb.OpenFile(path); err != nil {
		wb.setStatus("Open failed: " + err.Error())
	}
}

func markdownFilters() []mygo.FileFilter {
	return []mygo.FileFilter{{Name: "Markdown Document", Extensions: []string{"md", "markdown"}}}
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
		infos = append(infos, shell.TabInfo{ID: t.id, Title: t.title(), Edited: t.host.State().Edited})
	}
	active := wb.active
	if wb.findTab(active) == nil && len(wb.tabs) > 0 {
		active = wb.tabs[0].id
		wb.active = active
	}
	wb.shellWin.SetTabs(infos, active)
	if wb.win != nil {
		if tab := wb.activeTab(); tab != nil {
			wb.win.SetTitle(tab.title() + " - Paper")
		} else {
			wb.win.SetTitle("Paper")
		}
	}
	if tab := wb.activeTab(); tab != nil {
		registerWindowApp(wb.win, tab.app)
	}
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
			tab.app.SetStatus("Not saved")
			return
		}
		tab.app.SetStatus("Save failed: " + err.Error())
		return
	}
	tab.app.UpdateFileState(tab.host.State())
	tab.app.SetStatus("Saved")
	wb.refreshTabs()
}

func (wb *appWorkbench) revertActive() {
	tab := wb.activeTab()
	if tab == nil {
		return
	}
	if tab.path == "" {
		tab.app.SetStatus("Not saved: the document has no path")
		return
	}
	tab.app.FlushPending()
	if tab.host.State().Edited {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent:             wb.win,
			Type:               mygo.MessageWarning,
			Title:              "Revert " + tab.title() + "?",
			Message:            "Discard unsaved changes and reload the file from disk?",
			Buttons:            []string{"Cancel", "Revert"},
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
		tab.app.SetStatus("Revert failed: " + err.Error())
		return
	}
	snap, err := readSnapshot(bytes.NewReader(data))
	if err != nil {
		tab.app.SetStatus("Revert failed: " + err.Error())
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
	tab.app.SetStatus("Reverted")
	wb.refreshTabs()
}

func (wb *appWorkbench) saveTab(tab *docTab, as bool) error {
	if tab == nil {
		return errors.New("no document")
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
				Title:       "Save As",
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
		}
		if abs, err := filepath.Abs(dest); err == nil {
			dest = filepath.Clean(abs)
		}
		target = dest
	}
	if info, err := os.Stat(target); err == nil && info.Mode().Perm()&0o222 == 0 {
		return errors.New("permission denied: file is read-only")
	}
	// If overwriting the same file that changed on disk since it was opened
	// or saved, ask before replacing it.
	if target == tab.path && tab.path != "" {
		now := stampOf(target)
		if !now.same(tab.host.stamp) {
			res, err := mygo.Dialog.Message(mygo.MessageOptions{
				Parent:             wb.win,
				Type:               mygo.MessageWarning,
				Title:              "File changed on disk",
				Message:            fmt.Sprintf("%q changed on disk since it was opened. Overwrite it?", tab.title()),
				Buttons:            []string{"Cancel", "Overwrite"},
				DefaultButton:      0,
				CancelButton:       0,
				DestructiveButtons: []int{1},
			})
			if err != nil || res.Button != 1 {
				return shell.ErrSaveCanceled
			}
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
			_ = wb.store.Remove(oldKey)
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
		return
	}
	snap, err := readSnapshot(bytes.NewReader(data))
	if err != nil {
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
		Title:              "Save changes to " + tab.title() + "?",
		Message:            "Your changes will be lost if you don't save them.",
		Buttons:            []string{"Cancel", "Don't Save", "Save"},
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
				tab.app.SetStatus("Save failed: " + err.Error())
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
		return
	}
	wb.refreshTabs()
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
			wb.win.Close()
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
			return false
		}
	}
	wb.closing = true
	for _, tab := range wb.tabs {
		// Every tab is closing now, including Don't Save choices whose
		// recovery copy and watcher were deliberately left intact while
		// later prompts could still cancel.
		wb.discardRecovery(tab)
		wb.releaseTab(tab)
	}
	return true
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
		for _, tab := range append([]*docTab(nil), wb.tabs...) {
			wb.releaseTab(tab)
		}
	})
	wb.shellWin.Mount()
}
