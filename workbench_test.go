package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/settings"
)

func writeTestDoc(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testWorkbenchPrefs(t *testing.T, workspace string) *preferencesStore {
	t.Helper()
	prefs, _ := loadPreferences(filepath.Join(t.TempDir(), "settings.json"))
	if err := prefs.Modify(func(v *settings.Values) {
		v.Workspace = workspace
		v.SidebarTab = "files"
		v.SidebarVisible = true
		v.Zoom = 1
	}); err != nil {
		t.Fatal(err)
	}
	return prefs
}

// Opening multiple files creates tabs in one workbench window; the tab strip
// switches the active document, close buttons remove tabs, and the active
// document keeps its buffer and undo state across switches.
func TestWorkbenchTabsSwitchPreserveAndClose(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n\nalpha\n")
	writeTestDoc(t, b, "# B\n\nbeta\n")

	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	if len(wb.tabs) != 2 {
		t.Fatalf("tabs = %d, want 2", len(wb.tabs))
	}
	if wb.ActiveApp().Document().Buffer().String() != "# B\n\nbeta\n" {
		t.Fatalf("active buffer after opening b = %q", wb.ActiveApp().Document().Buffer().String())
	}

	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()

	if _, ok := tr.AccessByRole(ui.RoleTabList, "Documents"); !ok {
		t.Fatalf("document tab list missing: %q", tr.Texts())
	}
	ta, ok := tr.AccessByRole(ui.RoleTab, "a.md")
	if !ok || ta.Selected {
		t.Fatalf("a.md tab selected=%v found=%v", ta.Selected, ok)
	}
	tb, ok := tr.AccessByRole(ui.RoleTab, "b.md")
	if !ok || !tb.Selected {
		t.Fatalf("b.md tab selected=%v found=%v", tb.Selected, ok)
	}

	// Click the a.md tab: the active document switches in the same window.
	if err := tr.Click("Show a.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if wb.ActiveApp().Document().Buffer().String() != "# A\n\nalpha\n" {
		t.Fatalf("active buffer after tab click = %q", wb.ActiveApp().Document().Buffer().String())
	}
	if ta, _ := tr.AccessByRole(ui.RoleTab, "a.md"); !ta.Selected {
		t.Fatal("a.md tab did not become selected")
	}

	// Edit a.md, switch away and back: the edit and buffer state stay.
	tabA := wb.activeTab()
	tabA.app.Document().Replace(0, 0, "X")
	tabA.app.FlushPending()
	tr.Frame()
	if edited, ok := tr.AccessByRole(ui.RoleTab, "a.md"); !ok || edited.Name != "a.md" {
		t.Fatalf("tab label = %q found=%v", edited.Name, ok)
	}
	if !tr.HasText("a.md •") {
		t.Fatalf("edited tab has no dirty mark: %q", tr.Texts())
	}
	if err := tr.Click("Show b.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if wb.ActiveApp().Document().Buffer().String() != "# B\n\nbeta\n" {
		t.Fatalf("b buffer after switch = %q", wb.ActiveApp().Document().Buffer().String())
	}
	if err := tr.Click("Show a.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if got := wb.ActiveApp().Document().Buffer().String(); got != "X# A\n\nalpha\n" {
		t.Fatalf("a buffer lost after switch = %q", got)
	}

	// Saving writes the buffer and clears the dirty mark.
	if err := wb.saveTab(tabA, false); err != nil {
		t.Fatal(err)
	}
	tabA.app.UpdateFileState(tabA.host.State())
	wb.refreshTabs()
	tr.Frame()
	data, err := os.ReadFile(a)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "X# A\n\nalpha\n" {
		t.Fatalf("saved a.md = %q", data)
	}
	if tr.HasText("a.md •") {
		t.Fatalf("saved tab still dirty: %q", tr.Texts())
	}

	// Closing b.md from its close button removes its tab and keeps a.md active.
	if err := tr.Click("Close b.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if len(wb.tabs) != 1 || wb.activeTab().path != a {
		t.Fatalf("after closing b: tabs=%d active=%v", len(wb.tabs), wb.activeTab())
	}
	if _, ok := tr.AccessByRole(ui.RoleTab, "b.md"); ok {
		t.Fatal("closed b.md tab still shown")
	}

	// The New Tab (+) button opens a new untitled document in the same window.
	if err := tr.Click("New Tab"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if len(wb.tabs) != 2 || wb.activeTab().path != "" || wb.activeTab().title() != "Untitled" {
		t.Fatalf("new tab = %+v tabs=%d", wb.activeTab(), len(wb.tabs))
	}
}

// A batch open from one open event creates one tab per distinct valid path,
// focuses an existing tab for a repeated path, skips a missing file without
// blocking later paths, ends on the last valid path and leaves source bytes
// and buffers untouched.
func TestWorkbenchOpenFilesBatch(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	c := filepath.Join(dir, "c.md")
	missing := filepath.Join(dir, "missing.md")
	const (
		srcA = "# A\r\n\r\nalpha 中文\u200b\r\n"
		srcB = "# B\n\nbeta\n"
		srcC = "# C\r\n\r\ngamma\r\n"
	)
	writeTestDoc(t, a, srcA)
	writeTestDoc(t, b, srcB)
	writeTestDoc(t, c, srcC)

	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	wb.openFiles([]string{a, missing, b, a, missing, c})
	if len(wb.tabs) != 3 {
		t.Fatalf("tabs after batch = %d, want 3", len(wb.tabs))
	}
	for i, want := range []string{a, b, c} {
		if got := wb.tabs[i].path; got != want {
			t.Fatalf("tab %d path = %q, want %q", i, got, want)
		}
	}
	if got := wb.activeTab().path; got != c {
		t.Fatalf("active tab after batch = %q, want last valid %q", got, c)
	}

	// Repeating an already open path focuses its existing tab instead of
	// adding another.
	wb.openFiles([]string{b})
	if len(wb.tabs) != 3 {
		t.Fatalf("tabs after duplicate = %d, want 3", len(wb.tabs))
	}
	if got := wb.activeTab().path; got != b {
		t.Fatalf("active tab after duplicate = %q, want %q", got, b)
	}

	// Buffers and the files on disk keep their exact source bytes.
	for i, want := range []string{srcA, srcB, srcC} {
		tab := wb.tabs[i]
		var got bytes.Buffer
		if _, err := tab.app.Document().Buffer().Snapshot().WriteTo(&got); err != nil {
			t.Fatalf("snapshot %s: %v", tab.path, err)
		}
		if got.String() != want {
			t.Errorf("buffer %s = %q, want exact source %q", tab.path, got.String(), want)
		}
		data, err := os.ReadFile(tab.path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != want {
			t.Errorf("file %s bytes = %q, want %q", tab.path, data, want)
		}
	}
}

// Deleting or creating workspace entries in one tab refreshes the Files tree
// shown in every other tab sharing that workspace.
func TestWorkbenchWorkspaceTreeStaysInSyncAcrossTabs(t *testing.T) {
	ws := t.TempDir()
	a := filepath.Join(ws, "a.md")
	b := filepath.Join(ws, "b.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	wb := newWorkbench(testWorkbenchPrefs(t, ws), nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	if !tr.HasText("a.md") || !tr.HasText("b.md") {
		t.Fatalf("initial files missing: %q", tr.Texts())
	}

	newFile := filepath.Join(ws, "new.md")
	writeTestDoc(t, newFile, "# New\n")
	// Simulate another tab creating new.md; the active tab must pick it up.
	wb.syncWorkspaceTrees(wb.tabs[0])
	tr.Frame()
	settleWorkspaceTree(t, tr, wb.ActiveApp())
	if !tr.HasText("new.md") {
		t.Fatalf("created file missing after cross-tab sync: %q", tr.Texts())
	}

	if err := os.Remove(newFile); err != nil {
		t.Fatal(err)
	}
	// Deleting it again must remove the stale row from this tab's tree.
	wb.syncWorkspaceTrees(wb.tabs[0])
	tr.Frame()
	settleWorkspaceTree(t, tr, wb.ActiveApp())
	if tr.HasText("new.md") {
		t.Fatalf("deleted file still shown after cross-tab sync: %q", tr.Texts())
	}
}

// Closing the active tab returns focus in LIFO focus-stack order to the most
// recently focused surviving tab, not simply the neighboring tab index.
func TestWorkbenchClosedTabFocusFallsBackInStackOrder(t *testing.T) {
	dir := t.TempDir()
	paths := []string{filepath.Join(dir, "a.md"), filepath.Join(dir, "b.md"), filepath.Join(dir, "c.md")}
	for i, p := range paths {
		writeTestDoc(t, p, fmt.Sprintf("# %d\n", i))
	}
	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	for _, p := range paths {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	// Focus history after opening a, b, c: [a, b], active c.
	if got := wb.activeTab().title(); got != "c.md" {
		t.Fatalf("active after open = %q, want c.md", got)
	}
	// Switch to a: history becomes [a, b, c], active a.
	wb.selectTab(wb.tabs[0].id)
	if got := wb.activeTab().title(); got != "a.md" {
		t.Fatalf("active after select = %q, want a.md", got)
	}
	// Close a: the most recently focused surviving tab is c (top of stack).
	if !wb.closeTab(wb.active) {
		t.Fatal("closing clean tab a failed")
	}
	if got := wb.activeTab().title(); got != "c.md" {
		t.Fatalf("after closing a active = %q, want c.md", got)
	}
	// Close c: stack returns to b.
	if !wb.closeTab(wb.active) {
		t.Fatal("closing clean tab c failed")
	}
	if got := wb.activeTab().title(); got != "b.md" {
		t.Fatalf("after closing c active = %q, want b.md", got)
	}
}

// A short window with a tall file tree keeps the bottom sidebar tabs and the
// status bar inside the window instead of clipping them off the bottom.
func TestWorkbenchShortWindowKeepsBottomBarsVisible(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 60; i++ {
		writeTestDoc(t, filepath.Join(dir, fmt.Sprintf("file%02d.md", i)), "# A\n")
	}
	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	if err := wb.OpenFile(filepath.Join(dir, "file00.md")); err != nil {
		t.Fatal(err)
	}
	const height = 260
	tr := ui.NewTester(wb.Mount, 900, height)
	defer tr.Close()
	tr.Frame()
	wb.ActiveApp().Apply()
	tr.Frame()
	tr.Frame()

	sidebarTabs, ok := tr.AccessByRole(ui.RoleTabList, "Sidebar")
	if !ok || sidebarTabs.Bounds.H < 30 || sidebarTabs.Bounds.Y+sidebarTabs.Bounds.H > height {
		t.Fatalf("bottom sidebar tabs clipped at short height: %+v", sidebarTabs.Bounds)
	}
	filesTab, ok := tr.AccessByRole(ui.RoleTab, "Files")
	if !ok || filesTab.Bounds.H < 28 || filesTab.Bounds.Y+filesTab.Bounds.H > height {
		t.Fatalf("bottom Files tab clipped at short height: %+v", filesTab.Bounds)
	}
	sidebarBtn, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok || sidebarBtn.Bounds.H < 16 || sidebarBtn.Bounds.Y+sidebarBtn.Bounds.H > height {
		t.Fatalf("status Sidebar button clipped at short height: %+v", sidebarBtn.Bounds)
	}
	addFolder, ok := tr.AccessByRole(ui.RoleButton, "Add Folder")
	if !ok || addFolder.Bounds.Y+addFolder.Bounds.H > height {
		t.Fatalf("Add Folder footer clipped at short height: %+v", addFolder.Bounds)
	}
	editor, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok || editor.Bounds.Y+editor.Bounds.H > sidebarBtn.Bounds.Y {
		t.Fatalf("editor overlaps the status bar at short height: editor=%+v status=%+v", editor.Bounds, sidebarBtn.Bounds)
	}
}

// A matching recovery sidecar reopens the file as an unsaved draft; saving or
// discarding clears it.
func TestWorkbenchRestoresRecoveryDraft(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "draft.md")
	writeTestDoc(t, path, "saved\n")
	store, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	st := recovery.StampOf(path)
	if err := store.Save(recovery.Key(path), []byte("draft\n"), recovery.Entry{Path: path, Size: st.Size, Mod: st.Mod}); err != nil {
		t.Fatal(err)
	}
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	wb.restoreRecovery()
	if len(wb.tabs) != 1 {
		t.Fatalf("restored tabs = %d, want 1", len(wb.tabs))
	}
	tab := wb.activeTab()
	defer wb.stopTab(tab)
	if got := tab.app.Document().Buffer().String(); got != "draft\n" {
		t.Fatalf("restored buffer = %q, want draft", got)
	}
	if !tab.host.State().Edited {
		t.Fatal("restored draft is not marked edited")
	}
	if _, _, ok := store.Load(recovery.Key(path)); !ok {
		t.Fatal("recovery copy missing before save")
	}
	if err := wb.saveTab(tab, false); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := store.Load(recovery.Key(path)); ok {
		t.Fatal("recovery copy remained after save")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "draft\n" {
		t.Fatalf("saved draft = %q", data)
	}
}

// Opening a file outside the workspace never changes the workspace folder;
// the active tab keeps showing the outside-workspace notice until a file
// inside the workspace is active.
func TestWorkbenchWorkspaceSeparateFromOpenedFiles(t *testing.T) {
	ws := filepath.Join(t.TempDir(), "workspace")
	inside := filepath.Join(ws, "inside.md")
	outside := filepath.Join(t.TempDir(), "outside.md")
	writeTestDoc(t, inside, "# In\n")
	writeTestDoc(t, outside, "# Out\n")

	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(inside); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(outside); err != nil {
		t.Fatal(err)
	}
	if got := wb.preferences().Workspace; got != ws {
		t.Fatalf("opening an outside file changed workspace from %q to %q", ws, got)
	}

	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()
	if !tr.HasText("Not in workspace") {
		t.Fatalf("outside file missing persistent notice: %q", tr.Texts())
	}

	if err := tr.Click("Show inside.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if tr.HasText("Not in workspace") {
		t.Fatalf("inside workspace file shows outside notice: %q", tr.Texts())
	}
	if got := wb.preferences().Workspace; got != ws {
		t.Fatalf("switching tabs changed workspace to %q", got)
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "Add Folder"); !ok {
		t.Fatalf("Files footer Add Folder action missing: %q", tr.Texts())
	}
}

func editWorkbenchTab(t *testing.T, tab *docTab, text string) {
	t.Helper()
	tab.app.Document().Replace(0, 0, text)
	tab.app.FlushPending()
	if !tab.host.State().Edited {
		t.Fatal("edited tab is not marked edited")
	}
}

func seedTabRecovery(t *testing.T, store *recovery.Store, path string) {
	t.Helper()
	st := recovery.StampOf(path)
	if err := store.Save(recovery.Key(path), []byte("recovery draft\n"), recovery.Entry{Path: path, Size: st.Size, Mod: st.Mod}); err != nil {
		t.Fatal(err)
	}
}

// Canceling a later close prompt after choosing Don't Save on an earlier tab
// must leave that earlier tab open with its recovery copy and keeper intact.
func TestCloseAllCancelAfterDontSaveKeepsRecoveryAndKeeper(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	store, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	for _, tab := range wb.tabs {
		editWorkbenchTab(t, tab, "edited ")
		seedTabRecovery(t, store, tab.path)
	}
	calls := 0
	wb.promptClose = func(tab *docTab) closeDecision {
		calls++
		if calls == 1 {
			return closeDiscard
		}
		return closeCancel
	}
	if wb.closeAll() {
		t.Fatal("closeAll succeeded after Cancel")
	}
	if len(wb.tabs) != 2 {
		t.Fatalf("tabs = %d after canceled close, want 2", len(wb.tabs))
	}
	for _, tab := range wb.tabs {
		if tab.keeper == nil {
			t.Fatalf("%s keeper stopped before the close was confirmed", tab.title())
		}
		if !tab.host.State().Edited {
			t.Fatalf("%s lost its edited state after canceled close", tab.title())
		}
		if _, _, ok := store.Load(recovery.Key(tab.path)); !ok {
			t.Fatalf("%s recovery copy removed before the close was confirmed", tab.title())
		}
	}
}

// Once every close prompt is answered, Don't Save clears every closing tab's
// recovery copy and releases its keeper; a Save branch still writes the file.
func TestCloseAllConfirmedDiscardsAndSaves(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	store, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	wb := newWorkbench(testWorkbenchPrefs(t, dir), store)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	for _, tab := range wb.tabs {
		editWorkbenchTab(t, tab, "edited ")
		seedTabRecovery(t, store, tab.path)
	}
	wb.promptClose = func(tab *docTab) closeDecision { return closeDiscard }
	if !wb.closeAll() {
		t.Fatal("closeAll failed")
	}
	for _, tab := range wb.tabs {
		if tab.keeper != nil {
			t.Fatalf("%s keeper still running after close", tab.title())
		}
		if _, _, ok := store.Load(recovery.Key(tab.path)); ok {
			t.Fatalf("%s recovery copy remained after Don't Save close", tab.title())
		}
	}
	for _, path := range []string{a, b} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if string(data) != "# A\n" && string(data) != "# B\n" {
			t.Fatalf("Don't Save wrote %s: %q", path, data)
		}
	}

	// A Save choice writes the edited content and clears its recovery copy.
	dir2 := t.TempDir()
	c := filepath.Join(dir2, "c.md")
	writeTestDoc(t, c, "# C\n")
	store2, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	wb2 := newWorkbench(testWorkbenchPrefs(t, dir2), store2)
	if err := wb2.OpenFile(c); err != nil {
		t.Fatal(err)
	}
	editWorkbenchTab(t, wb2.tabs[0], "saved ")
	seedTabRecovery(t, store2, c)
	wb2.promptClose = func(tab *docTab) closeDecision { return closeSave }
	if !wb2.closeAll() {
		t.Fatal("closeAll with Save failed")
	}
	data, err := os.ReadFile(c)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "saved # C\n" {
		t.Fatalf("Save branch wrote %q", data)
	}
	if _, _, ok := store2.Load(recovery.Key(c)); ok {
		t.Fatal("Save branch left its recovery copy behind")
	}
}

func writeWorkbenchPNG(t *testing.T, path string, w, h int) {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 120, G: 160, B: 210, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Switching tabs through the workbench keeps the image loader alive: an image
// added after coming back to a tab still decodes and replaces its placeholder.
func TestWorkbenchTabSwitchKeepsImageLoader(t *testing.T) {
	dir := t.TempDir()
	a := filepath.Join(dir, "a.md")
	b := filepath.Join(dir, "b.md")
	writeTestDoc(t, a, "# A\n")
	writeTestDoc(t, b, "# B\n")
	writeWorkbenchPNG(t, filepath.Join(dir, "pic.png"), 300, 220)

	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	if err := wb.OpenFile(a); err != nil {
		t.Fatal(err)
	}
	if err := wb.OpenFile(b); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	tr.Frame()
	tr.Frame()

	if err := tr.Click("Show a.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if err := tr.Click("Show b.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if err := tr.Click("Show a.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()

	tab := wb.activeTab()
	if tab.path != a {
		t.Fatalf("active tab = %s, want a.md", tab.title())
	}
	n := tab.app.Document().Buffer().Len()
	tab.app.Document().Replace(n, n, "![pic](pic.png)\n")
	tab.app.FlushPending()
	tab.app.Apply()
	tab.app.WaitImages()
	tr.Frame()
	tr.Frame()

	loaded := false
	for _, block := range tab.app.State().Blocks() {
		if block.Label == "pic" && block.Height > 100 {
			loaded = true
			break
		}
	}
	if !loaded {
		t.Fatalf("image did not decode after tab switch: blocks=%+v", tab.app.State().Blocks())
	}
}
