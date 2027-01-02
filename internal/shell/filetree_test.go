package shell_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

type fakeWorkspaceHost struct {
	chooseDir    string
	chooseErr    error
	chooseCalls  int
	confirm      bool
	confirmCalls []string
	opened       []string

	// Trash stand-in: confirmed deletes move entries here instead of removing
	// them, so tests can verify no bytes are lost and restore is possible.
	trashDir   string
	trashErr   error
	trashed    []string
	trashPaths []string
	revealErr  error
	revealed   []string
	copyErr    error
	copied     []string
}

func (f *fakeWorkspaceHost) ChooseFolder() (string, error) {
	f.chooseCalls++
	return f.chooseDir, f.chooseErr
}

func (f *fakeWorkspaceHost) ConfirmDelete(path, name string) bool {
	f.confirmCalls = append(f.confirmCalls, path)
	return f.confirm
}

func (f *fakeWorkspaceHost) OpenFile(path string) {
	f.opened = append(f.opened, path)
}

func (f *fakeWorkspaceHost) TrashItem(path string) error {
	if f.trashErr != nil {
		return f.trashErr
	}
	if f.trashDir == "" {
		return fmt.Errorf("trash directory unavailable")
	}
	if err := os.MkdirAll(f.trashDir, 0o755); err != nil {
		return err
	}
	dest := filepath.Join(f.trashDir, fmt.Sprintf("%d-%s", len(f.trashed)+1, filepath.Base(path)))
	if err := os.Rename(path, dest); err != nil {
		return err
	}
	f.trashed = append(f.trashed, path)
	f.trashPaths = append(f.trashPaths, dest)
	return nil
}

func (f *fakeWorkspaceHost) RevealItem(path string) error {
	if f.revealErr != nil {
		return f.revealErr
	}
	f.revealed = append(f.revealed, path)
	return nil
}

func (f *fakeWorkspaceHost) CopyPath(path string) error {
	if f.copyErr != nil {
		return f.copyErr
	}
	f.copied = append(f.copied, path)
	return nil
}

// coreOnlyWorkspaceHost implements only the base WorkspaceHost interface, to
// exercise disabled trash/reveal/copy-path actions when host capabilities are
// absent.
type coreOnlyWorkspaceHost struct {
	base *fakeWorkspaceHost
}

func (h *coreOnlyWorkspaceHost) ChooseFolder() (string, error) { return h.base.ChooseFolder() }
func (h *coreOnlyWorkspaceHost) ConfirmDelete(path, name string) bool {
	return h.base.ConfirmDelete(path, name)
}
func (h *coreOnlyWorkspaceHost) OpenFile(path string) { h.base.OpenFile(path) }

func writeWorkspaceFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// settleWorkspaceTree pumps posted directory results and waits for every
// lazily started listing until the materialized tree is complete. Directory
// reads happen on worker goroutines, so a frame alone is not a barrier.
func settleWorkspaceTree(t *testing.T, app *shell.App, tr *ui.Tester) {
	t.Helper()
	for i := 0; i < 10000; i++ {
		app.WaitWorkspaceTree()
		tr.Frame()
		if app.WorkspaceTreeSettled() {
			return
		}
	}
	t.Fatalf("workspace tree did not settle: %q", tr.Texts())
}

func fileTreeApp(t *testing.T, ws string, host shell.WorkspaceHost, docPath string) (*shell.App, *ui.Tester) {
	t.Helper()
	if docPath == "" {
		docPath = filepath.Join(ws, "active.md")
	}
	doc := document.New(docPath, "# Active\n\nbody\n")
	app := shell.New(doc)
	if host == nil {
		host = &fakeWorkspaceHost{}
	}
	if f, ok := host.(*fakeWorkspaceHost); ok && f.trashDir == "" {
		f.trashDir = t.TempDir()
	}
	app.SetWorkspaceHost(host)
	app.SetPreferences(shell.Preferences{Workspace: ws, SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1})
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	app.Apply()
	tr.Frame()
	settleMotion(tr)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	return app, tr
}

func clickSidebarTab(t *testing.T, tr *ui.Tester, label string) {
	t.Helper()
	tab, ok := tr.AccessByRole(ui.RoleTab, label)
	if !ok {
		t.Fatalf("sidebar tab %q missing: %q", label, tr.Texts())
	}
	tr.ClickAt(tab.Bounds.Center())
	tr.Frame()
}

func TestFileTreeShowsWorkspaceFiltersAndTabsWithoutButtons(t *testing.T) {
	base := filepath.Join(t.TempDir(), "my-notes")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "guide.md"), "guide")
	writeWorkspaceFile(t, filepath.Join(base, "b.md"), "b")
	writeWorkspaceFile(t, filepath.Join(base, "A.markdown"), "A")
	writeWorkspaceFile(t, filepath.Join(base, "notes.txt"), "txt")
	writeWorkspaceFile(t, filepath.Join(base, ".hidden.md"), "hidden")

	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")

	if !tr.HasText("my-notes") {
		t.Fatalf("workspace basename is missing: %q", tr.Texts())
	}
	tabList, ok := tr.AccessByRole(ui.RoleTabList, "Sidebar")
	if !ok || tabList.Bounds.W == 0 {
		t.Fatalf("sidebar tab list missing: %+v found=%v", tabList, ok)
	}
	filesTab, ok := tr.AccessByRole(ui.RoleTab, "Files")
	if !ok || !filesTab.Selected {
		t.Fatalf("Files tab checked=%v found=%v", filesTab.Checked, ok)
	}
	outlineTab, ok := tr.AccessByRole(ui.RoleTab, "Outline")
	if !ok || outlineTab.Selected {
		t.Fatalf("Outline tab selected=%v found=%v, want unchecked beside Files", outlineTab.Selected, ok)
	}

	tree, ok := tr.AccessByRole(ui.RoleTree, "Files")
	if !ok {
		t.Fatal("the file tree has no accessible Files tree")
	}
	if tree.Bounds.W <= 0 || tree.Bounds.W > 220 {
		t.Fatalf("file tree width %.1f, want inside the 220 DIP pane", tree.Bounds.W)
	}
	for _, want := range []string{"docs", "b.md", "A.markdown"} {
		if !tr.HasText(want) {
			t.Fatalf("tree lacks %q: %q", want, tr.Texts())
		}
	}
	for _, gone := range []string{"notes.txt", ".hidden.md"} {
		if tr.HasText(gone) {
			t.Fatalf("tree filtered file %q is shown: %q", gone, tr.Texts())
		}
	}

	// The Files panel carries the header icon actions, a footer Add Folder
	// action, and no old wide sidebar action buttons; the status bar has one
	// Sidebar switch instead of separate Files/Outline chips.
	for _, label := range []string{"New File", "New Folder", "Add Folder"} {
		if _, ok := tr.AccessByRole(ui.RoleButton, label); !ok {
			t.Fatalf("Files panel missing %q button: %q", label, tr.Texts())
		}
	}
	if !tr.HasText("Workspace actions") {
		t.Fatalf("Files header missing its ellipsis actions button: %q", tr.Texts())
	}
	for _, label := range []string{"Open Folder", "Rename", "Delete", "Refresh"} {
		if _, ok := tr.AccessByRole(ui.RoleButton, label); ok {
			t.Fatalf("sidebar still has %q button", label)
		}
	}
	for _, label := range []string{"Files", "Outline"} {
		if _, ok := tr.AccessByRole(ui.RoleButton, label); ok {
			t.Fatalf("status bar still has a separate %q switch", label)
		}
	}
	// The sidebar tabs sit at the bottom and share its width equally.
	if tabList.Bounds.Y <= tree.Bounds.Y {
		t.Fatalf("sidebar tab list y=%.1f is not below the tree y=%.1f", tabList.Bounds.Y, tree.Bounds.Y)
	}
	if diff := outlineTab.Bounds.W - filesTab.Bounds.W; diff > 1.5 || diff < -1.5 {
		t.Fatalf("sidebar tabs widths outline=%.1f files=%.1f, want equal", outlineTab.Bounds.W, filesTab.Bounds.W)
	}
	if tabList.Bounds.W < 180 {
		t.Fatalf("sidebar tab list width=%.1f, want spanning the sidebar", tabList.Bounds.W)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "my-notes"); !ok {
		t.Fatalf("workspace root row missing: %q", tr.Texts())
	}
	sidebar, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok || !sidebar.Checked {
		t.Fatalf("status Sidebar switch checked=%v found=%v", sidebar.Checked, ok)
	}
	if got := app.Document().Buffer().String(); got != "# Active\n\nbody\n" {
		t.Fatalf("file tree changed the document source to %q", got)
	}
}

func TestSidebarTabsSwitchAndStatusToggle(t *testing.T) {
	base := filepath.Join(t.TempDir(), "工作区")
	writeWorkspaceFile(t, filepath.Join(base, "笔记.md"), "note")

	app, tr := fileTreeApp(t, base, nil, "")
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles || !app.FileTreeVisible() || app.OutlineVisible() {
		t.Fatalf("initial sidebar visible=%v tab=%q files=%v outline=%v",
			app.SidebarVisible(), app.SidebarTab(), app.FileTreeVisible(), app.OutlineVisible())
	}
	if !tr.HasText("笔记.md") {
		t.Fatalf("CJK file missing from the Files tab: %q", tr.Texts())
	}

	// The Outline tab replaces the Files panel in the same sidebar slot.
	clickSidebarTab(t, tr, "Outline")
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabOutline || !app.OutlineVisible() || app.FileTreeVisible() {
		t.Fatalf("after Outline tab visible=%v tab=%q files=%v outline=%v",
			app.SidebarVisible(), app.SidebarTab(), app.FileTreeVisible(), app.OutlineVisible())
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Outline"); !ok {
		t.Fatal("outline tree missing after choosing the Outline tab")
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Files"); ok {
		t.Fatal("file tree still shows beside the outline tab")
	}
	if tab, ok := tr.AccessByRole(ui.RoleTab, "Outline"); !ok || !tab.Selected {
		t.Fatalf("Outline tab selected=%v found=%v", tab.Selected, ok)
	}

	// Choosing Files brings the tree back; the outline panel leaves.
	clickSidebarTab(t, tr, "Files")
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles || app.OutlineVisible() || !app.FileTreeVisible() {
		t.Fatalf("after Files tab visible=%v tab=%q files=%v outline=%v",
			app.SidebarVisible(), app.SidebarTab(), app.FileTreeVisible(), app.OutlineVisible())
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Files"); !ok {
		t.Fatal("file tree missing after choosing the Files tab")
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Outline"); ok {
		t.Fatal("outline still shows beside the Files tab")
	}
	if tab, ok := tr.AccessByRole(ui.RoleTab, "Files"); !ok || !tab.Selected {
		t.Fatalf("Files tab selected=%v found=%v", tab.Selected, ok)
	}

	// The single status Sidebar switch hides the sidebar and reopens it on
	// the tab that was showing.
	sidebar, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok || !sidebar.Checked {
		t.Fatalf("status Sidebar switch checked=%v found=%v", sidebar.Checked, ok)
	}
	tr.ClickAt(sidebar.Bounds.Center())
	tr.Frame()
	if app.SidebarVisible() || app.OutlineVisible() || app.FileTreeVisible() {
		t.Fatalf("Sidebar switch did not hide the sidebar: visible=%v tab=%q", app.SidebarVisible(), app.SidebarTab())
	}
	if _, ok := tr.AccessByRole(ui.RoleTree, "Files"); ok {
		t.Fatal("file tree remained after hiding the sidebar")
	}
	sidebar, ok = tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok || sidebar.Checked {
		t.Fatalf("hidden status Sidebar switch checked=%v found=%v", sidebar.Checked, ok)
	}
	tr.ClickAt(sidebar.Bounds.Center())
	tr.Frame()
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles || !app.FileTreeVisible() {
		t.Fatalf("Sidebar switch did not reopen the remembered Files tab: visible=%v tab=%q",
			app.SidebarVisible(), app.SidebarTab())
	}

	// ToggleOutline from Files switches tabs without hiding; a second
	// ToggleOutline on the active Outline tab hides the sidebar.
	app.ToggleOutline()
	tr.Frame()
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabOutline {
		t.Fatalf("ToggleOutline from Files: visible=%v tab=%q", app.SidebarVisible(), app.SidebarTab())
	}
	app.ToggleOutline()
	tr.Frame()
	if app.SidebarVisible() {
		t.Fatal("second ToggleOutline did not hide the sidebar")
	}
	app.ToggleFileTree()
	tr.Frame()
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles {
		t.Fatalf("ToggleFileTree from hidden: visible=%v tab=%q", app.SidebarVisible(), app.SidebarTab())
	}
	app.ToggleFileTree()
	tr.Frame()
	if app.SidebarVisible() {
		t.Fatal("second ToggleFileTree did not hide the sidebar")
	}
}

func TestFileTreeExpandsNestedFoldersAndOpensFiles(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "sub", "deep.md"), "deep")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "guide.md"), "guide")
	writeWorkspaceFile(t, filepath.Join(base, "root.md"), "root")

	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	if tr.HasExactText("guide.md") {
		t.Fatalf("subfolder contents shown before expanding: %q", tr.Texts())
	}
	if err := tr.Click("docs"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if !tr.HasExactText("guide.md") || !tr.HasExactText("sub") {
		t.Fatalf("expanding docs did not show children: %q", tr.Texts())
	}
	if err := tr.Click("sub"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if !tr.HasExactText("deep.md") {
		t.Fatalf("expanding nested subfolder did not show deep.md: %q", tr.Texts())
	}
	// Levels include the synthetic workspace root row at level 1.
	guide, ok := tr.AccessByRole(ui.RoleTreeItem, "guide.md")
	if !ok || guide.Level != 3 {
		t.Fatalf("guide.md access = %+v found=%v, want level 3", guide, ok)
	}
	deep, ok := tr.AccessByRole(ui.RoleTreeItem, "deep.md")
	if !ok || deep.Level != 4 {
		t.Fatalf("deep.md access = %+v found=%v, want level 4", deep, ok)
	}

	if err := tr.Click("guide.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	want := filepath.Join(base, "docs", "guide.md")
	if len(host.opened) == 0 || host.opened[0] != want {
		t.Fatalf("opened = %q, want %q", host.opened, want)
	}

	// Clicking the folder row again collapses it.
	if err := tr.Click("docs"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	if tr.HasExactText("guide.md") {
		t.Fatalf("collapsed docs still shows guide.md: %q", tr.Texts())
	}
}

func TestFileTreeHighlightsBoundDocumentFromHostState(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	note := filepath.Join(base, "notes", "sub", "note.md")
	other := filepath.Join(base, "other.md")
	writeWorkspaceFile(t, note, "note")
	writeWorkspaceFile(t, other, "other")

	// Deliberately unclean path proves normalization against the tree.
	unclean := filepath.Join(base, "notes", "sub", "..", "sub", "note.md")
	doc := document.New(unclean, "note")
	app := shell.New(doc)
	fh := &fakeHost{state: shell.FileState{Name: "note.md", Path: unclean}}
	app.Bind(fh)
	app.SetWorkspaceHost(&fakeWorkspaceHost{})
	app.SetPreferences(shell.Preferences{Workspace: base, SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1})
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	tr.Frame()
	settleMotion(tr)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)

	info, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md")
	if !ok {
		t.Fatalf("note.md row missing after expanding ancestors: %q", tr.Texts())
	}
	if !info.Selected {
		t.Fatal("bound document row is not highlighted")
	}
	if info.Level != 4 {
		t.Fatalf("bound document row level = %d, want 4", info.Level)
	}
	if !tr.HasText("Current") {
		t.Fatalf("bound document row lacks the Current badge: %q", tr.Texts())
	}
	if other, ok := tr.AccessByRole(ui.RoleTreeItem, "other.md"); !ok || other.Selected {
		t.Fatalf("other.md selected=%v found=%v, want unselected", other.Selected, ok)
	}

	app.UpdateFileState(shell.FileState{Name: "other.md", Path: filepath.Join(base, "x", "..", "other.md")})
	tr.Frame()
	old, _ := tr.AccessByRole(ui.RoleTreeItem, "note.md")
	cur, ok := tr.AccessByRole(ui.RoleTreeItem, "other.md")
	if !ok || !cur.Selected {
		t.Fatalf("updated bound row not highlighted: %+v found=%v", cur, ok)
	}
	if old.Selected {
		t.Fatal("old bound row remained highlighted")
	}
}

func TestFileTreePromptValidationAndCreate(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "active.md"), "active")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	edits := 0
	app.SetOnWorkspaceEdit(func() { edits++ })

	// Menu-style actions reveal the Files tab even from Outline.
	clickSidebarTab(t, tr, "Outline")
	if app.SidebarTab() != shell.SidebarTabOutline {
		t.Fatalf("tab = %q, want outline before New File", app.SidebarTab())
	}
	app.NewFile()
	tr.Frame()
	if app.SidebarTab() != shell.SidebarTabFiles || !app.FileTreeVisible() {
		t.Fatalf("New File did not reveal the Files tab: visible=%v tab=%q", app.SidebarVisible(), app.SidebarTab())
	}
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Name"); !ok {
		t.Fatalf("name prompt field missing: %q", tr.Texts())
	}
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Type("bad/name")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if !tr.HasText("contains a path separator") {
		t.Fatalf("invalid name error not shown inline: %q", tr.Texts())
	}
	if _, err := os.Stat(filepath.Join(base, "bad")); !os.IsNotExist(err) {
		t.Fatalf("invalid prompt created something: %v", err)
	}

	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("new")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	path := filepath.Join(base, "new.md")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("New File did not create new.md: %v", err)
	}
	if len(host.opened) == 0 || host.opened[0] != path {
		t.Fatalf("new file was not opened through the host: %q", host.opened)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "new.md"); !ok {
		t.Fatalf("tree did not refresh with new.md: %q", tr.Texts())
	}
	if edits != 1 {
		t.Fatalf("workspace edit callback calls after New File = %d, want 1", edits)
	}
	// Deleting the just-created file refreshes the tree and notifies peers.
	host.confirm = true
	if err := tr.Click("new.md"); err != nil {
		t.Fatal(err)
	}
	app.DeleteSelected()
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("DeleteSelected kept newly created file: %v", err)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "new.md"); ok {
		t.Fatalf("tree kept deleted new.md: %q", tr.Texts())
	}
	if edits != 2 {
		t.Fatalf("workspace edit callback calls after delete = %d, want 2", edits)
	}

	// New Folder creates a folder, and Escape cancels another prompt.
	app.NewFolder()
	tr.Frame()
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Type("draft")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if info, err := os.Stat(filepath.Join(base, "draft")); err != nil || !info.IsDir() {
		t.Fatalf("New Folder did not create draft: %v", err)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "draft"); !ok {
		t.Fatalf("tree missing created folder: %q", tr.Texts())
	}

	app.NewFolder()
	tr.Frame()
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Type("canceled")
	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	if _, err := os.Stat(filepath.Join(base, "canceled")); !os.IsNotExist(err) {
		t.Fatalf("Escape still created the folder: %v", err)
	}
}

func TestFileTreeRenameNotifiesPathCallback(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "note.md"), "note")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	var oldPath, newPath string
	app.SetOnWorkspaceRename(func(old, new string) {
		oldPath, newPath = old, new
	})
	if err := tr.Click("note.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	app.RenameSelected()
	tr.Frame()
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("renamed.md")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	wantOld := filepath.Join(base, "note.md")
	wantNew := filepath.Join(base, "renamed.md")
	if filepath.Clean(oldPath) != wantOld || filepath.Clean(newPath) != wantNew {
		t.Fatalf("rename callback = %q -> %q, want %q -> %q", oldPath, newPath, wantOld, wantNew)
	}
}

func TestFileTreeRenameEnforcesMarkdownExtensionForFiles(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "note.md"), "note")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	var oldPath, newPath string
	calls := 0
	app.SetOnWorkspaceRename(func(old, new string) {
		calls++
		oldPath, newPath = old, new
	})
	if err := tr.Click("note.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	app.RenameSelected()
	tr.Frame()
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("notes.txt")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	if _, err := os.Stat(filepath.Join(base, "notes.txt")); !os.IsNotExist(err) {
		t.Fatalf("non-Markdown rename created notes.txt: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "note.md")); err != nil {
		t.Fatalf("rejected rename removed note.md: %v", err)
	}
	if calls != 0 {
		t.Fatalf("rejected rename fired callback %d times", calls)
	}
	if !strings.Contains(app.Status(), "Markdown file names must use .md or .markdown") {
		t.Fatalf("rejected rename status = %q", app.Status())
	}
	if !strings.Contains(strings.Join(tr.Texts(), " "), "note.md") {
		t.Fatalf("rejected rename lost note.md from the tree/prompt: %q", tr.Texts())
	}

	// An extensionless file rename gets .md, consistently with New File.
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("renamed")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if _, err := os.Stat(filepath.Join(base, "renamed.md")); err != nil {
		t.Fatalf("extensionless rename did not create renamed.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "note.md")); !os.IsNotExist(err) {
		t.Fatal("extensionless rename left note.md")
	}
	wantOld := filepath.Join(base, "note.md")
	wantNew := filepath.Join(base, "renamed.md")
	if calls != 1 || filepath.Clean(oldPath) != wantOld || filepath.Clean(newPath) != wantNew {
		t.Fatalf("rename callback calls=%d %q -> %q, want 1 %q -> %q", calls, oldPath, newPath, wantOld, wantNew)
	}
	if app.Status() != "Renamed to renamed.md" {
		t.Fatalf("successful rename status = %q", app.Status())
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "renamed.md"); !ok {
		t.Fatalf("tree missing renamed.md: %q", tr.Texts())
	}
}

func TestFileTreeRenameDeleteAndRefresh(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "note.md"), "note")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")

	if err := tr.Click("note.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	app.RenameSelected()
	tr.Frame()
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("renamed.md")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if _, err := os.Stat(filepath.Join(base, "renamed.md")); err != nil {
		t.Fatalf("rename did not create renamed.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "note.md")); !os.IsNotExist(err) {
		t.Fatal("rename left the old file")
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "renamed.md"); !ok {
		t.Fatalf("tree missing renamed.md: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md"); ok {
		t.Fatalf("tree kept note.md: %q", tr.Texts())
	}

	// Delete is refused while the host declines confirmation.
	if err := tr.Click("renamed.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	app.DeleteSelected()
	tr.Frame()
	if _, err := os.Stat(filepath.Join(base, "renamed.md")); err != nil {
		t.Fatalf("declined delete removed the file: %v", err)
	}
	if len(host.confirmCalls) != 1 {
		t.Fatalf("confirm calls = %d, want 1", len(host.confirmCalls))
	}

	host.confirm = true
	app.DeleteSelected()
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if _, err := os.Stat(filepath.Join(base, "renamed.md")); !os.IsNotExist(err) {
		t.Fatal("confirmed delete kept the file")
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "renamed.md"); ok {
		t.Fatalf("tree kept deleted row: %q", tr.Texts())
	}

	// Refresh notices an external file and reveals the Files tab if the
	// sidebar was hidden.
	writeWorkspaceFile(t, filepath.Join(base, "external.md"), "x")
	app.ToggleSidebar()
	tr.Frame()
	if app.SidebarVisible() {
		t.Fatal("sidebar did not hide before Refresh")
	}
	app.RefreshWorkspace()
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if !app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles {
		t.Fatalf("Refresh did not reveal Files: visible=%v tab=%q", app.SidebarVisible(), app.SidebarTab())
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "external.md"); !ok {
		t.Fatalf("refresh did not pick up external.md: %q", tr.Texts())
	}
}

func TestFileTreeEmptyAndMissingWorkspaceStates(t *testing.T) {
	host := &fakeWorkspaceHost{}
	doc := document.New("", "")
	app := shell.New(doc)
	app.SetWorkspaceHost(host)
	app.SetPreferences(shell.Preferences{SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1})
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	settleMotion(tr)
	tr.Frame()
	if !tr.HasText("Open a folder to browse files") {
		t.Fatalf("empty state hint missing: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "Open Folder"); ok {
		t.Fatal("empty state still has an Open Folder button")
	}

	missing := filepath.Join(t.TempDir(), "gone")
	app.SetPreferences(shell.Preferences{Workspace: missing, SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1})
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if !tr.HasText("Folder not found") {
		t.Fatalf("missing workspace error missing: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "Open Folder"); ok {
		t.Fatal("missing workspace state still has an Open Folder button")
	}

	// Choosing a folder through the Workspace menu action loads it and
	// reports preferences.
	base := filepath.Join(t.TempDir(), "picked")
	writeWorkspaceFile(t, filepath.Join(base, "picked.md"), "p")
	host.chooseDir = base
	var got []shell.Preferences
	app.OnPreferencesChanged(func(p shell.Preferences) { got = append(got, p) })
	app.OpenFolder()
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "picked.md"); !ok {
		t.Fatalf("chosen workspace not listed: %q", tr.Texts())
	}
	if len(got) == 0 || got[len(got)-1].Workspace != base {
		t.Fatalf("preferences callback = %+v, want workspace %q", got, base)
	}
	if last := got[len(got)-1]; !last.SidebarVisible || last.SidebarTab != shell.SidebarTabFiles {
		t.Fatalf("open folder preferences = %+v, want Files sidebar shown", last)
	}
	if app.Document().Buffer().String() != "" {
		t.Fatalf("folder open edited the source: %q", app.Document().Buffer().String())
	}

	// Cancel keeps the workspace and sidebar as they were.
	if app.SidebarVisible() != true || app.SidebarTab() != shell.SidebarTabFiles {
		t.Fatal("sidebar changed before cancel test")
	}
	host.chooseDir = ""
	if err := tr.Click("picked.md"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	app.OpenFolder()
	tr.Frame()
	if app.Preferences().Workspace != base || app.SidebarTab() != shell.SidebarTabFiles {
		t.Fatalf("canceled Open Folder changed state: %+v", app.Preferences())
	}
}

func TestZoomPreferencesAndShortcuts(t *testing.T) {
	doc := document.New("zoom.md", "zoom\n")
	app := shell.New(doc)
	var changes []shell.Preferences
	app.OnPreferencesChanged(func(p shell.Preferences) { changes = append(changes, p) })
	app.SetPreferences(shell.Preferences{Zoom: 1.5})
	if len(changes) != 0 {
		t.Fatalf("SetPreferences reported a user change: %+v", changes)
	}
	if got := app.Zoom(); got != 1.5 {
		t.Fatalf("pre-mount zoom = %v, want 1.5", got)
	}
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	if got := app.Zoom(); got != 1.5 {
		t.Fatalf("mounted zoom = %v, want 1.5", got)
	}

	tr.Key(ui.Cmd|ui.Shift, ui.KeyEqual)
	if got := app.Zoom(); got != 1.75 {
		t.Fatalf("Zoom In gave %v, want 1.75", got)
	}
	tr.Key(ui.Cmd|ui.Shift, ui.KeyMinus)
	if got := app.Zoom(); got != 1.5 {
		t.Fatalf("Zoom Out gave %v, want 1.5", got)
	}
	tr.Key(ui.Cmd|ui.Shift, ui.Key0)
	if got := app.Zoom(); got != 1 {
		t.Fatalf("Actual Size gave %v, want 1", got)
	}
	if len(changes) != 3 {
		t.Fatalf("preference callbacks = %d, want 3: %+v", len(changes), changes)
	}
	if changes[len(changes)-1].Zoom != 1 {
		t.Fatalf("last reported zoom = %v, want 1", changes[len(changes)-1].Zoom)
	}

	// Clamps to the settings range.
	app.SetZoom(9)
	if app.Zoom() != 3 {
		t.Fatalf("high zoom = %v, want 3", app.Zoom())
	}
	app.SetZoom(0.01)
	if app.Zoom() != 0.5 {
		t.Fatalf("low zoom = %v, want 0.5", app.Zoom())
	}
}

func TestPreferencesApplyWithoutCallbackAndSidebarToggleStillWorks(t *testing.T) {
	app := shell.New(document.New("p.md", "# H\n"))
	var changes int
	app.OnPreferencesChanged(func(shell.Preferences) { changes++ })
	app.SetPreferences(shell.Preferences{SidebarVisible: true, SidebarTab: shell.SidebarTabOutline, Zoom: 1.25})
	if changes != 0 {
		t.Fatalf("applying preferences called callback %d times", changes)
	}
	if !app.OutlineVisible() || app.FileTreeVisible() || app.Zoom() != 1.25 {
		t.Fatalf("applied prefs = %+v", app.Preferences())
	}
	// Applying the Files tab while visible switches the panel in place.
	app.SetPreferences(shell.Preferences{SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1.25})
	if !app.FileTreeVisible() || app.OutlineVisible() || changes != 0 {
		t.Fatalf("files prefs = %+v changes=%d", app.Preferences(), changes)
	}
	// Hidden remembers the chosen tab.
	app.SetPreferences(shell.Preferences{SidebarVisible: false, SidebarTab: shell.SidebarTabFiles})
	if app.SidebarVisible() || app.SidebarTab() != shell.SidebarTabFiles {
		t.Fatalf("hidden tab prefs = %+v", app.Preferences())
	}
	app.SetPreferences(shell.Preferences{SidebarVisible: true, SidebarTab: shell.SidebarTabFiles})
	app.ToggleFileTree()
	if app.SidebarVisible() || changes != 1 {
		t.Fatalf("toggle files visible=%v callback count=%d, want hidden and 1", app.SidebarVisible(), changes)
	}
	if !strings.Contains(app.Preferences().SidebarTab, shell.SidebarTabFiles) {
		t.Fatalf("hidden sidebar forgot its tab: %+v", app.Preferences())
	}
}
