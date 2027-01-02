package shell_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func treeItemInfo(t *testing.T, tr *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tr.AccessByRole(ui.RoleTreeItem, name)
	if !ok || info.Bounds.W == 0 || info.Bounds.H == 0 {
		t.Fatalf("tree item %q missing or hidden: %+v found=%v texts=%q", name, info, ok, tr.Texts())
	}
	return info
}

func rightClickTreeItem(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	tr.RightClickAt(treeItemInfo(t, tr, name).Bounds.Center())
	tr.Frame()
}

func clickTreeItem(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	tr.ClickAt(treeItemInfo(t, tr, name).Bounds.Center())
	tr.Frame()
}

func dragTreeItem(t *testing.T, tr *ui.Tester, from, to string) {
	t.Helper()
	tr.Drag(treeItemInfo(t, tr, from).Bounds.Center(), treeItemInfo(t, tr, to).Bounds.Center())
	tr.Frame()
}

// treeItemAtLevel finds a tree item by label and depth, for duplicate names
// at different levels (for example b.md at root and under docs).
func treeItemAtLevel(t *testing.T, tr *ui.Tester, name string, level int) ui.AccessInfo {
	t.Helper()
	for _, a := range tr.AccessAll() {
		if a.Role == ui.RoleTreeItem && a.Name == name && a.Level == level && a.Bounds.W > 0 && a.Bounds.H > 0 {
			return a
		}
	}
	t.Fatalf("tree item %q at level %d missing: %q", name, level, tr.Texts())
	return ui.AccessInfo{}
}

func menuItemState(t *testing.T, tr *ui.Tester, label string) (enabled bool, tip string, found bool) {
	t.Helper()
	m := tr.SystemMenu()
	if m == nil {
		t.Fatalf("no system menu open; want item %q", label)
	}
	for _, it := range m.Items {
		if it.Label == label {
			return it.Enabled, it.ToolTip, true
		}
	}
	return false, "", false
}

func requireMenuLabels(t *testing.T, tr *ui.Tester, want ...string) {
	t.Helper()
	got := tr.Menu()
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("menu = %q, want %q", got, want)
	}
}

func requireMenuItem(t *testing.T, tr *ui.Tester, label string, enabled bool, tipPart string) {
	t.Helper()
	enabledGot, tip, found := menuItemState(t, tr, label)
	if !found {
		t.Fatalf("menu item %q missing from %q", label, tr.Menu())
	}
	if enabledGot != enabled {
		t.Fatalf("menu item %q enabled=%v, want %v (tip %q)", label, enabledGot, enabled, tip)
	}
	if tipPart != "" && !strings.Contains(tip, tipPart) {
		t.Fatalf("menu item %q tooltip = %q, want it to contain %q", label, tip, tipPart)
	}
}

func chooseMenu(t *testing.T, tr *ui.Tester, labels ...string) error {
	t.Helper()
	err := tr.ChooseMenuItem(labels...)
	tr.Frame()
	return err
}

func closeOpenMenu(tr *ui.Tester) {
	if tr.SystemMenu() != nil {
		tr.CloseMenu()
	}
}

func TestFileTreeRowContextMenuActionsAndRootGuards(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "active.md"), "# Active\n\nbody\n")
	writeWorkspaceFile(t, filepath.Join(base, "root.md"), "root")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "note.md"), "note")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	const source = "# Active\n\nbody\n"

	// Expand docs so its file row and the folder row are both visible.
	clickTreeItem(t, tr, "docs")
	settleWorkspaceTree(t, app, tr)
	if !tr.HasExactText("note.md") {
		t.Fatalf("docs did not expand: %q", tr.Texts())
	}

	// A file row offers Open and management actions, not New File/New Folder.
	rightClickTreeItem(t, tr, "note.md")
	requireMenuLabels(t, tr, "Open", "-", "Rename…", "Delete…", "Move to…", "-", "Copy Path", "Reveal in File Manager", "Refresh")
	for _, label := range []string{"Open", "Rename…", "Delete…", "Move to…", "Copy Path", "Reveal in File Manager", "Refresh"} {
		requireMenuItem(t, tr, label, true, "")
	}
	if err := chooseMenu(t, tr, "Open"); err != nil {
		t.Fatal(err)
	}
	wantNote := filepath.Join(base, "docs", "note.md")
	if len(host.opened) == 0 || host.opened[len(host.opened)-1] != wantNote {
		t.Fatalf("context Open opened %q, want %q", host.opened, wantNote)
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("context Open edited source to %q", got)
	}

	// A folder row offers New File…/New Folder… and management actions, not Open.
	rightClickTreeItem(t, tr, "docs")
	requireMenuLabels(t, tr, "New File…", "New Folder…", "-", "Rename…", "Delete…", "Move to…", "-", "Copy Path", "Reveal in File Manager", "Refresh")
	for _, label := range []string{"New File…", "New Folder…", "Rename…", "Delete…", "Move to…", "Copy Path", "Reveal in File Manager", "Refresh"} {
		requireMenuItem(t, tr, label, true, "")
	}
	if err := chooseMenu(t, tr, "Copy Path"); err != nil {
		t.Fatal(err)
	}
	wantDocs := filepath.Join(base, "docs")
	if len(host.copied) == 0 || host.copied[len(host.copied)-1] != wantDocs {
		t.Fatalf("Copy Path copied %q, want %q", host.copied, wantDocs)
	}
	if app.Status() != "Copied path" {
		t.Fatalf("Copy Path status = %q", app.Status())
	}

	rightClickTreeItem(t, tr, "docs")
	if err := chooseMenu(t, tr, "Reveal in File Manager"); err != nil {
		t.Fatal(err)
	}
	if len(host.revealed) == 0 || host.revealed[len(host.revealed)-1] != wantDocs {
		t.Fatalf("Reveal revealed %q, want %q", host.revealed, wantDocs)
	}
	if app.Status() != "Revealed docs" {
		t.Fatalf("Reveal status = %q", app.Status())
	}

	// New File… from a folder row targets that folder even when another row is
	// selected, and never edits the document source.
	rightClickTreeItem(t, tr, "docs")
	if err := chooseMenu(t, tr, "New File…"); err != nil {
		t.Fatal(err)
	}
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Type("child")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	child := filepath.Join(base, "docs", "child.md")
	if _, err := os.Stat(child); err != nil {
		t.Fatalf("context New File did not create %s: %v", child, err)
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("context New File edited source to %q", got)
	}

	// New Folder… likewise targets the clicked folder.
	rightClickTreeItem(t, tr, "docs")
	if err := chooseMenu(t, tr, "New Folder…"); err != nil {
		t.Fatal(err)
	}
	if err := tr.Focus("Name"); err != nil {
		t.Fatal(err)
	}
	tr.Type("sub")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if info, err := os.Stat(filepath.Join(base, "docs", "sub")); err != nil || !info.IsDir() {
		t.Fatalf("context New Folder did not create docs/sub: %v", err)
	}

	// The workspace root row cannot be renamed, moved or deleted; its menu
	// shows those actions disabled with an explanation, and still offers
	// New File/New Folder, path actions, Refresh and Open Folder.
	rightClickTreeItem(t, tr, "ws")
	requireMenuLabels(t, tr, "New File…", "New Folder…", "-", "Rename…", "Delete…", "Move to…", "-", "Copy Path", "Reveal in File Manager", "Refresh", "-", "Open Folder…")
	for _, label := range []string{"New File…", "New Folder…", "Copy Path", "Reveal in File Manager", "Refresh", "Open Folder…"} {
		requireMenuItem(t, tr, label, true, "")
	}
	for _, label := range []string{"Rename…", "Delete…", "Move to…"} {
		requireMenuItem(t, tr, label, false, "workspace folder cannot be modified")
	}
	if err := chooseMenu(t, tr, "Rename…"); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("choosing disabled root Rename = %v, want disabled error", err)
	}
	closeOpenMenu(tr)
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Name"); ok {
		t.Fatal("choosing a disabled root action opened the rename prompt")
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("root context menu edited source to %q", got)
	}
}

func TestFileTreeContextMenuDisabledWithoutWorkspaceSelectionOrCapabilities(t *testing.T) {
	// No workspace: every action except Open Folder… is disabled.
	host := &fakeWorkspaceHost{trashDir: t.TempDir()}
	doc := document.New("", "")
	app := shell.New(doc)
	app.SetWorkspaceHost(host)
	app.SetPreferences(shell.Preferences{SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1})
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	tr.Frame()
	if err := tr.RightClick("Open a folder to browse files"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	requireMenuLabels(t, tr, "New File…", "New Folder…", "-", "Rename…", "Delete…", "Move to…", "-", "Copy Path", "Reveal in File Manager", "Refresh", "-", "Open Folder…")
	for _, label := range []string{"New File…", "New Folder…", "Rename…", "Delete…", "Move to…", "Copy Path", "Reveal in File Manager", "Refresh"} {
		requireMenuItem(t, tr, label, false, "Open a folder first")
	}
	requireMenuItem(t, tr, "Open Folder…", true, "")
	if err := chooseMenu(t, tr, "New File…"); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("choosing disabled New File = %v, want disabled error", err)
	}
	closeOpenMenu(tr)
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Name"); ok {
		t.Fatal("disabled New File opened a prompt")
	}
	if app.Document().Buffer().String() != "" {
		t.Fatalf("disabled context action edited source: %q", app.Document().Buffer().String())
	}

	// Workspace with no selected row: selection actions are disabled while
	// New File/New Folder and Refresh remain usable at the workspace root.
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "other.md"), "other")
	doc2 := document.New(filepath.Join(base, "missing-bound.md"), "")
	app2 := shell.New(doc2)
	host2 := &fakeWorkspaceHost{trashDir: t.TempDir()}
	app2.SetWorkspaceHost(host2)
	app2.SetPreferences(shell.Preferences{Workspace: base, SidebarVisible: true, SidebarTab: shell.SidebarTabFiles, Zoom: 1})
	tr2 := ui.NewTester(app2.Mount, 900, 700)
	t.Cleanup(tr2.Close)
	tr2.Frame()
	tr2.Frame()
	if err := tr2.RightClick("Add Folder"); err != nil {
		t.Fatal(err)
	}
	tr2.Frame()
	requireMenuLabels(t, tr2, "New File…", "New Folder…", "-", "Rename…", "Delete…", "Move to…", "-", "Copy Path", "Reveal in File Manager", "Refresh", "-", "Open Folder…")
	for _, label := range []string{"New File…", "New Folder…", "Refresh", "Open Folder…"} {
		requireMenuItem(t, tr2, label, true, "")
	}
	for _, label := range []string{"Rename…", "Delete…", "Move to…", "Copy Path", "Reveal in File Manager"} {
		requireMenuItem(t, tr2, label, false, "Select a file or folder")
	}
	closeOpenMenu(tr2)

	// A host without trash/reveal/copy capabilities disables those actions
	// instead of permanently deleting or pretending they worked.
	base3 := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base3, "active.md"), "a")
	writeWorkspaceFile(t, filepath.Join(base3, "note.md"), "n")
	core := &fakeWorkspaceHost{trashDir: t.TempDir()}
	app3, tr3 := fileTreeApp(t, base3, &coreOnlyWorkspaceHost{base: core}, "")
	rightClickTreeItem(t, tr3, "note.md")
	requireMenuItem(t, tr3, "Open", true, "")
	requireMenuItem(t, tr3, "Rename…", true, "")
	requireMenuItem(t, tr3, "Move to…", true, "")
	requireMenuItem(t, tr3, "Delete…", false, "Move to Trash is unavailable")
	requireMenuItem(t, tr3, "Copy Path", false, "Clipboard unavailable")
	requireMenuItem(t, tr3, "Reveal in File Manager", false, "File manager unavailable")
	if err := chooseMenu(t, tr3, "Delete…"); err == nil || !strings.Contains(err.Error(), "disabled") {
		t.Fatalf("choosing disabled Delete = %v, want disabled error", err)
	}
	closeOpenMenu(tr3)
	if len(core.confirmCalls) != 0 || len(core.trashed) != 0 {
		t.Fatalf("disabled Delete reached host: confirm=%q trashed=%q", core.confirmCalls, core.trashed)
	}
	if _, err := os.Stat(filepath.Join(base3, "note.md")); err != nil {
		t.Fatalf("disabled Delete removed note.md: %v", err)
	}
	if app3.Document().Buffer().String() != "# Active\n\nbody\n" {
		t.Fatalf("host without capabilities edited source: %q", app3.Document().Buffer().String())
	}
}

func TestFileTreeContextMenuKeyboardAndMovePrompt(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "active.md"), "# Active\n\nbody\n")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "note.md"), "note")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	renameCalls := 0
	var renamedOld, renamedNew string
	app.SetOnWorkspaceRename(func(old, new string) {
		renameCalls++
		renamedOld, renamedNew = old, new
	})
	edits := 0
	app.SetOnWorkspaceEdit(func() { edits++ })
	const source = "# Active\n\nbody\n"

	// Clicking the bound row focuses/selects the tree item; the context-menu
	// key (and Shift+F10) then opens that row's menu below it.
	clickTreeItem(t, tr, "active.md")
	tr.Key(0, ui.KeyContextMenu)
	tr.Frame()
	if tr.SystemMenu() == nil {
		t.Fatalf("context-menu key opened no menu: %q", tr.Texts())
	}
	requireMenuItem(t, tr, "Open", true, "")
	requireMenuItem(t, tr, "Rename…", true, "")
	requireMenuItem(t, tr, "Move to…", true, "")
	if err := chooseMenu(t, tr, "Copy Path"); err != nil {
		t.Fatal(err)
	}
	if got := filepath.Join(base, "active.md"); len(host.copied) == 0 || host.copied[len(host.copied)-1] != got {
		t.Fatalf("keyboard menu Copy Path = %q, want %q", host.copied, got)
	}

	// Keyboard alternative: Move to… opens an in-window prompt with a Folder
	// field relative to the workspace; Enter moves the selected entry.
	app.MoveSelected()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Folder"); !ok {
		t.Fatalf("Move prompt lacks Folder field: %q", tr.Texts())
	}
	if err := tr.Focus("Folder"); err != nil {
		t.Fatal(err)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("docs")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	moved := filepath.Join(base, "docs", "active.md")
	if data, err := os.ReadFile(moved); err != nil || string(data) != source {
		t.Fatalf("moved file = %q %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(base, "active.md")); !os.IsNotExist(err) {
		t.Fatalf("old file still exists: %v", err)
	}
	if renameCalls != 1 || renamedOld != filepath.Join(base, "active.md") || renamedNew != moved {
		t.Fatalf("move callback calls=%d %q -> %q", renameCalls, renamedOld, renamedNew)
	}
	if edits != 1 {
		t.Fatalf("workspace edit callbacks = %d, want 1", edits)
	}
	if app.Status() != "Moved to docs/active.md" {
		t.Fatalf("move status = %q", app.Status())
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("move edited source to %q", got)
	}
	// The moved row exists under docs; the root row is gone.
	rootRow, rootOK := tr.AccessByRole(ui.RoleTreeItem, "active.md")
	docsInfo := treeItemInfo(t, tr, "docs")
	if !rootOK || rootRow.Level != docsInfo.Level+1 {
		t.Fatalf("moved active.md row level = %d (found=%v), want child of docs level %d: %q", rootRow.Level, rootOK, docsInfo.Level, tr.Texts())
	}

	// Invalid destinations keep the prompt open, report inline/status and
	// never move the file.
	for _, bad := range []string{"../escape", "/tmp", "missing"} {
		clickTreeItem(t, tr, "active.md")
		app.MoveSelected()
		tr.Frame()
		if err := tr.Focus("Folder"); err != nil {
			t.Fatal(err)
		}
		tr.Key(ui.Cmd, ui.KeyA)
		tr.Type(bad)
		tr.Key(0, ui.KeyEnter)
		tr.Frame()
		if _, ok := tr.AccessByRole(ui.RoleTextField, "Folder"); !ok {
			t.Fatalf("invalid move %q closed the prompt", bad)
		}
		if !strings.Contains(app.Status(), "Move failed:") {
			t.Fatalf("invalid move %q status = %q", bad, app.Status())
		}
		if _, err := os.Stat(moved); err != nil {
			t.Fatalf("invalid move %q damaged source: %v", bad, err)
		}
		tr.Key(0, ui.KeyEscape)
		tr.Frame()
	}
	if renameCalls != 1 || edits != 1 {
		t.Fatalf("invalid moves fired callbacks: rename=%d edits=%d", renameCalls, edits)
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("invalid moves edited source to %q", got)
	}
}

func TestFileTreeDragDropMovesWithCollisionAndGuards(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "active.md"), "# Active\n\nbody\n")
	writeWorkspaceFile(t, filepath.Join(base, "a.md"), "A")
	writeWorkspaceFile(t, filepath.Join(base, "b.md"), "B")
	writeWorkspaceFile(t, filepath.Join(base, "c.md"), "C")
	writeWorkspaceFile(t, filepath.Join(base, "d.md"), "D")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "existing.md"), "existing")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "b.md"), "existing B")
	writeWorkspaceFile(t, filepath.Join(base, "folder", "child.md"), "child")
	writeWorkspaceFile(t, filepath.Join(base, "parent", "inner", "keep.md"), "keep")
	writeWorkspaceFile(t, filepath.Join(base, "parent", "child.md"), "parent child")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	const source = "# Active\n\nbody\n"
	var moves [][2]string
	app.SetOnWorkspaceRename(func(old, new string) {
		moves = append(moves, [2]string{old, new})
	})
	edits := 0
	app.SetOnWorkspaceEdit(func() { edits++ })

	// Drag a file onto a folder row: one rename, tree refresh, callback once.
	dragTreeItem(t, tr, "a.md", "docs")
	settleWorkspaceTree(t, app, tr)
	movedA := filepath.Join(base, "docs", "a.md")
	if data, err := os.ReadFile(movedA); err != nil || string(data) != "A" {
		t.Fatalf("dragged file = %q %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(base, "a.md")); !os.IsNotExist(err) {
		t.Fatalf("drag left a.md at root: %v", err)
	}
	if len(moves) != 1 || moves[0][0] != filepath.Join(base, "a.md") || moves[0][1] != movedA {
		t.Fatalf("moves = %v, want single root/a.md -> docs/a.md", moves)
	}
	if edits != 1 {
		t.Fatalf("workspace edits = %d, want 1", edits)
	}
	if app.Status() != "Moved to docs/a.md" {
		t.Fatalf("drag status = %q", app.Status())
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "a.md"); !ok {
		t.Fatalf("moved row not visible under expanded docs: %q", tr.Texts())
	}

	// Collision uses UniquePath instead of overwriting the existing entry.
	// docs already shows its own b.md, so drag the root-level b.md explicitly.
	tr.Drag(treeItemAtLevel(t, tr, "b.md", 2).Bounds.Center(), treeItemInfo(t, tr, "docs").Bounds.Center())
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	uniqueB := filepath.Join(base, "docs", "b 2.md")
	if data, err := os.ReadFile(uniqueB); err != nil || string(data) != "B" {
		t.Fatalf("collision move = %q %v", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(base, "docs", "b.md")); err != nil || string(data) != "existing B" {
		t.Fatalf("existing target overwritten: %q %v", data, err)
	}
	if app.Status() != "Moved to docs/b 2.md" {
		t.Fatalf("collision status = %q", app.Status())
	}
	if len(moves) != 2 || moves[1][1] != uniqueB || edits != 2 {
		t.Fatalf("collision callbacks = moves %v edits %d", moves, edits)
	}

	// Drag back onto the workspace root row.
	dragTreeItem(t, tr, "b 2.md", "ws")
	settleWorkspaceTree(t, app, tr)
	if data, err := os.ReadFile(filepath.Join(base, "b 2.md")); err != nil || string(data) != "B" {
		t.Fatalf("root drop = %q %v", data, err)
	}
	if _, err := os.Stat(uniqueB); !os.IsNotExist(err) {
		t.Fatalf("root drop left docs/b 2.md: %v", err)
	}
	if len(moves) != 3 || moves[2][0] != uniqueB || moves[2][1] != filepath.Join(base, "b 2.md") || edits != 3 {
		t.Fatalf("root move callbacks = moves %v edits %d", moves, edits)
	}

	// Drag a folder with contents onto another folder.
	dragTreeItem(t, tr, "folder", "docs")
	settleWorkspaceTree(t, app, tr)
	movedFolder := filepath.Join(base, "docs", "folder")
	if data, err := os.ReadFile(filepath.Join(movedFolder, "child.md")); err != nil || string(data) != "child" {
		t.Fatalf("moved folder content = %q %v", data, err)
	}
	if _, err := os.Stat(filepath.Join(base, "folder")); !os.IsNotExist(err) {
		t.Fatalf("old folder remains: %v", err)
	}

	// Dropping onto a plain file row does nothing (no folder/root target).
	beforeMoves, beforeEdits := len(moves), edits
	dragTreeItem(t, tr, "c.md", "d.md")
	if _, err := os.Stat(filepath.Join(base, "c.md")); err != nil {
		t.Fatalf("drop on file moved c.md: %v", err)
	}
	if len(moves) != beforeMoves || edits != beforeEdits {
		t.Fatalf("drop on file fired callbacks: moves=%d edits=%d", len(moves), edits)
	}

	// Dragging the workspace root row is not a drag source.
	dragTreeItem(t, tr, "ws", "docs")
	if _, err := os.Stat(filepath.Join(base, "docs")); err != nil {
		t.Fatalf("root drag damaged workspace: %v", err)
	}
	if len(moves) != beforeMoves {
		t.Fatalf("root drag fired move callbacks: %v", moves)
	}

	// Moving a folder into itself or a descendant is refused with a clear
	// status and leaves the tree untouched.
	clickTreeItem(t, tr, "parent")
	settleWorkspaceTree(t, app, tr)
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "inner"); !ok {
		t.Fatalf("parent did not expand: %q", tr.Texts())
	}
	clickTreeItem(t, tr, "inner")
	settleWorkspaceTree(t, app, tr)
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "keep.md"); !ok {
		t.Fatalf("inner did not expand: %q", tr.Texts())
	}
	dragTreeItem(t, tr, "parent", "inner")
	if !strings.Contains(app.Status(), "Move failed:") || !strings.Contains(app.Status(), "cannot move a folder into itself") {
		t.Fatalf("self/descendant move status = %q", app.Status())
	}
	if _, err := os.Stat(filepath.Join(base, "parent", "inner", "keep.md")); err != nil {
		t.Fatalf("refused move damaged parent/inner: %v", err)
	}
	if len(moves) != beforeMoves || edits != beforeEdits {
		t.Fatalf("refused move fired callbacks: moves=%d edits=%d", len(moves), edits)
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("drag/move edited document source to %q", got)
	}
}

func TestFileTreeDeleteMovesToTrashAndIsRestorable(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "active.md"), "# Active\n\nbody\n")
	writeWorkspaceFile(t, filepath.Join(base, "note.md"), "keep me")
	writeWorkspaceFile(t, filepath.Join(base, "root.md"), "root keep")
	host := &fakeWorkspaceHost{
		confirm:  true,
		trashErr: nil,
	}
	app, tr := fileTreeApp(t, base, host, "")
	const source = "# Active\n\nbody\n"

	// Declining the confirmation calls neither trash nor changes anything.
	host.confirm = false
	rightClickTreeItem(t, tr, "root.md")
	if err := chooseMenu(t, tr, "Delete…"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(base, "root.md")); err != nil {
		t.Fatalf("declined delete removed root.md: %v", err)
	}
	if len(host.trashed) != 0 {
		t.Fatalf("declined delete called trash: %q", host.trashed)
	}
	if len(host.confirmCalls) != 1 || host.confirmCalls[0] != filepath.Join(base, "root.md") {
		t.Fatalf("confirm calls = %q", host.confirmCalls)
	}

	// Confirmed delete moves the entry to the trash (not permanent removal),
	// keeps its bytes, refreshes the tree and does not edit the document.
	host.confirm = true
	rightClickTreeItem(t, tr, "note.md")
	if err := chooseMenu(t, tr, "Delete…"); err != nil {
		t.Fatal(err)
	}
	settleWorkspaceTree(t, app, tr)
	note := filepath.Join(base, "note.md")
	if _, err := os.Stat(note); !os.IsNotExist(err) {
		t.Fatalf("trashed note.md still at original path: %v", err)
	}
	if len(host.trashed) != 1 || host.trashed[0] != note {
		t.Fatalf("trash calls = %q, want [%s]", host.trashed, note)
	}
	trashed := host.trashPaths[0]
	if data, err := os.ReadFile(trashed); err != nil || string(data) != "keep me" {
		t.Fatalf("trashed content = %q %v, want original bytes", data, err)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md"); ok {
		t.Fatalf("tree kept trashed note.md: %q", tr.Texts())
	}
	if app.Status() != "Moved to Trash: note.md" {
		t.Fatalf("trash status = %q", app.Status())
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("delete edited source to %q", got)
	}

	// The trashed entry can be restored to its original path; a tree refresh
	// sees it again.
	if err := os.Rename(trashed, note); err != nil {
		t.Fatalf("restore from trash: %v", err)
	}
	app.RefreshWorkspaceTree()
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if data, err := os.ReadFile(note); err != nil || string(data) != "keep me" {
		t.Fatalf("restored content = %q %v", data, err)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md"); !ok {
		t.Fatalf("tree missing restored note.md: %q", tr.Texts())
	}

	// A trash failure leaves the file and tree row in place and reports it.
	host.trashErr = errors.New("trash unavailable")
	host.confirm = true
	rightClickTreeItem(t, tr, "root.md")
	if err := chooseMenu(t, tr, "Delete…"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(app.Status(), "Delete failed: trash unavailable") {
		t.Fatalf("trash failure status = %q", app.Status())
	}
	if data, err := os.ReadFile(filepath.Join(base, "root.md")); err != nil || string(data) != "root keep" {
		t.Fatalf("failed trash damaged root.md: %q %v", data, err)
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "root.md"); !ok {
		t.Fatalf("failed trash removed tree row: %q", tr.Texts())
	}
}

func TestRefreshWorkspaceTreePreservesExpansionSelectionAndHighlight(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	writeWorkspaceFile(t, filepath.Join(base, "active.md"), "# Active\n\nbody\n")
	writeWorkspaceFile(t, filepath.Join(base, "root.md"), "root")
	writeWorkspaceFile(t, filepath.Join(base, "docs", "note.md"), "note")
	writeWorkspaceFile(t, filepath.Join(base, "extra", "inside.md"), "inside")
	host := &fakeWorkspaceHost{}
	app, tr := fileTreeApp(t, base, host, "")
	const source = "# Active\n\nbody\n"

	clickTreeItem(t, tr, "docs")
	settleWorkspaceTree(t, app, tr)
	clickTreeItem(t, tr, "extra")
	settleWorkspaceTree(t, app, tr)
	clickTreeItem(t, tr, "root.md")
	if !tr.HasText("Current") {
		t.Fatalf("current badge missing before refresh: %q", tr.Texts())
	}
	if info, ok := tr.AccessByRole(ui.RoleTreeItem, "root.md"); !ok || !info.Selected {
		t.Fatalf("root.md not selected before refresh: %+v found=%v", info, ok)
	}
	app.SetStatus("keep status")

	// External changes appear without clearing expansion, the chosen row,
	// current-document highlight, status or source; the Files tab state stays.
	writeWorkspaceFile(t, filepath.Join(base, "new.md"), "new")
	writeWorkspaceFile(t, filepath.Join(base, "created", "child.md"), "child")
	writeWorkspaceFile(t, filepath.Join(base, "active.md"), "changed on disk only")
	app.RefreshWorkspaceTree()
	tr.Frame()
	settleWorkspaceTree(t, app, tr)

	for _, want := range []string{"new.md", "created", "docs", "extra"} {
		treeItemInfo(t, tr, want)
	}
	if info := treeItemInfo(t, tr, "docs"); !info.Expanded {
		t.Fatal("docs collapsed by refresh")
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md"); !ok {
		t.Fatalf("docs child hidden after refresh: %q", tr.Texts())
	}
	if info := treeItemInfo(t, tr, "extra"); !info.Expanded {
		t.Fatal("extra collapsed by refresh")
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "inside.md"); !ok {
		t.Fatalf("extra child hidden after refresh: %q", tr.Texts())
	}
	if info := treeItemInfo(t, tr, "root.md"); !info.Selected {
		t.Fatal("chosen root.md lost by refresh")
	}
	if !tr.HasText("Current") {
		t.Fatalf("current highlight badge lost by refresh: %q", tr.Texts())
	}
	if app.Status() != "keep status" {
		t.Fatalf("refresh changed status to %q", app.Status())
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("refresh reloaded/edited source to %q", got)
	}
	if app.SidebarTab() != shell.SidebarTabFiles || !app.SidebarVisible() {
		t.Fatalf("refresh changed sidebar state: visible=%v tab=%q", app.SidebarVisible(), app.SidebarTab())
	}

	// A chosen row that disappears clears the choice, while the bound
	// document's badge stays.
	if err := os.Remove(filepath.Join(base, "root.md")); err != nil {
		t.Fatal(err)
	}
	app.RefreshWorkspaceTree()
	tr.Frame()
	settleWorkspaceTree(t, app, tr)
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "root.md"); ok {
		t.Fatalf("deleted root.md row remained: %q", tr.Texts())
	}
	if !tr.HasText("Current") {
		t.Fatalf("current badge lost after chosen row disappeared: %q", tr.Texts())
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("external delete changed source to %q", got)
	}
}
