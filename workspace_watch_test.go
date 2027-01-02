package main

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/shell"
)

type watchHarness struct {
	wb     *appWorkbench
	tr     *ui.Tester
	posts  chan func()
	ready  chan struct{}
	closed bool
}

// newWatchedWorkbench builds a workbench whose workspace watch uses the real
// MyGo WatchFiles and posts refreshes into a channel the test drains on its
// own goroutine (the UI thread in production).
func newWatchedWorkbench(t *testing.T, prefs *preferencesStore, store *recovery.Store) (*appWorkbench, *watchHarness) {
	t.Helper()
	wb := newWorkbench(prefs, store)
	h := &watchHarness{wb: wb, posts: make(chan func(), 64), ready: make(chan struct{}, 8)}
	wb.postFn = func(fn func()) { h.posts <- fn }
	wb.watchWorkspace = func(ctx context.Context, root string, opts mygo.FileWatchOptions) (*mygo.FileWatcher, error) {
		w, err := mygo.WatchFiles(ctx, root, opts)
		if err == nil {
			select {
			case h.ready <- struct{}{}:
			default:
			}
		}
		return w, err
	}
	return wb, h
}

func (h *watchHarness) mount(t *testing.T) {
	t.Helper()
	h.tr = ui.NewTester(h.wb.Mount, 900, 700)
	t.Cleanup(h.close)
	h.tr.Frame()
	h.tr.Frame()
	h.waitReady(t)
	h.tr.Frame()
}

func (h *watchHarness) waitReady(t *testing.T) {
	t.Helper()
	select {
	case <-h.ready:
	case <-time.After(5 * time.Second):
		t.Fatal("workspace watcher did not start")
	}
}

func (h *watchHarness) close() {
	if h.tr == nil || h.closed {
		return
	}
	h.closed = true
	h.tr.Close()
}

// drainPosts runs the first queued workspace refresh and any coalesced
// follow-ups until quiet, then draws a frame. It returns how many refresh
// batches ran.
func (h *watchHarness) drainPosts(t *testing.T, label string, quiet time.Duration) int {
	t.Helper()
	n := 0
	select {
	case fn := <-h.posts:
		fn()
		n++
	case <-time.After(6 * time.Second):
		t.Fatalf("%s: timed out waiting for a workspace refresh", label)
	}
	timer := time.NewTimer(quiet)
	defer timer.Stop()
	for {
		select {
		case fn := <-h.posts:
			fn()
			n++
			if !timer.Stop() {
				<-timer.C
			}
			timer.Reset(quiet)
		case <-timer.C:
			h.tr.Frame()
			return n
		}
	}
}

func (h *watchHarness) assertNoPost(t *testing.T, label string, wait time.Duration) {
	t.Helper()
	select {
	case fn := <-h.posts:
		fn()
		t.Fatalf("%s: unexpected workspace refresh", label)
	case <-time.After(wait):
	}
}

func watchTreeItem(t *testing.T, tr *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	info, ok := tr.AccessByRole(ui.RoleTreeItem, name)
	if !ok || info.Bounds.W == 0 || info.Bounds.H == 0 {
		t.Fatalf("tree item %q missing: %q", name, tr.Texts())
	}
	return info
}

func watchClickTreeItem(t *testing.T, tr *ui.Tester, name string) {
	t.Helper()
	tr.ClickAt(watchTreeItem(t, tr, name).Bounds.Center())
	tr.Frame()
}

// settleWorkspaceTree pumps posted directory results until app's lazily
// loaded workspace tree has no listing left in flight.
func settleWorkspaceTree(t *testing.T, tr *ui.Tester, app *shell.App) {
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

type watchLogBuffer struct {
	mu sync.Mutex
	b  strings.Builder
}

func (l *watchLogBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *watchLogBuffer) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.String()
}

func TestWorkspaceWatchIgnoreNodeModulesEntryAndCase(t *testing.T) {
	cases := []struct {
		rel   string
		isDir bool
		want  bool
	}{
		{"node_modules", true, false},
		{"docs/node_modules", true, false},
		{"NODE_MODULES", true, false},
		{"docs/Node_Modules", true, false},
		{"node_modules", false, true},
		{"node_modules/pkg", true, true},
		{"node_modules/pkg/x.md", false, true},
		{"docs/NODE_MODULES/pkg", true, true},
		{"docs/Node_Modules/pkg/note.md", false, true},
		{".hidden", true, true},
		{".git", true, true},
		{"docs/.hidden/note.md", false, true},
		{"notes.txt", false, true},
		{"notes.txt", true, false},
		{"note.md", false, false},
		{"docs", true, false},
		{"README.MD", false, false},
		{"", true, false},
	}
	for _, tc := range cases {
		if got := workspaceWatchIgnore(tc.rel, tc.isDir); got != tc.want {
			t.Errorf("workspaceWatchIgnore(%q, %v) = %v, want %v", tc.rel, tc.isDir, got, tc.want)
		}
	}
}

func TestWorkspaceWatcherRefreshesTreesWithDebounceAndPreservesState(t *testing.T) {
	ws := t.TempDir()
	active := filepath.Join(ws, "active.md")
	writeTestDoc(t, active, "# Active\n\nbody\n")
	writeTestDoc(t, filepath.Join(ws, "root.md"), "root")
	writeTestDoc(t, filepath.Join(ws, "docs", "note.md"), "note")
	writeTestDoc(t, filepath.Join(ws, "extra", "inside.md"), "inside")
	prefs := testWorkbenchPrefs(t, ws)
	wb, h := newWatchedWorkbench(t, prefs, nil)
	if err := wb.OpenFile(active); err != nil {
		t.Fatal(err)
	}
	h.mount(t)
	const source = "# Active\n\nbody\n"
	app := wb.ActiveApp()

	// Expand two folders and leave the second chosen; keep the bound document
	// active and give the tab a status that a watcher refresh must not change.
	watchClickTreeItem(t, h.tr, "docs")
	watchClickTreeItem(t, h.tr, "extra")
	if !watchTreeItem(t, h.tr, "docs").Expanded || !watchTreeItem(t, h.tr, "extra").Expanded {
		t.Fatalf("folders not expanded before watch refresh: %q", h.tr.Texts())
	}
	if !watchTreeItem(t, h.tr, "extra").Selected {
		t.Fatal("extra folder not selected before watch refresh")
	}
	if !h.tr.HasText("Current") {
		t.Fatalf("current badge missing before watch refresh: %q", h.tr.Texts())
	}
	app.SetStatus("keep status")

	// A burst of external creates is coalesced by the watcher debounce into
	// one refresh batch, and every new entry appears.
	writeTestDoc(t, filepath.Join(ws, "burst1.md"), "1")
	writeTestDoc(t, filepath.Join(ws, "burst2.md"), "2")
	writeTestDoc(t, filepath.Join(ws, "created", "child.md"), "c")
	if n := h.drainPosts(t, "burst create", 300*time.Millisecond); n != 1 {
		t.Fatalf("burst refresh batches = %d, want 1 debounced batch", n)
	}
	for _, want := range []string{"burst1.md", "burst2.md", "created", "docs", "extra"} {
		watchTreeItem(t, h.tr, want)
	}
	if !watchTreeItem(t, h.tr, "docs").Expanded || !watchTreeItem(t, h.tr, "extra").Expanded {
		t.Fatal("watch refresh collapsed expanded folders")
	}
	if !watchTreeItem(t, h.tr, "extra").Selected {
		t.Fatal("watch refresh lost chosen row")
	}
	if !h.tr.HasText("Current") {
		t.Fatalf("watch refresh lost current badge: %q", h.tr.Texts())
	}
	if app.Status() != "keep status" {
		t.Fatalf("watch refresh changed status to %q", app.Status())
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("watch refresh edited document source to %q", got)
	}
	if wb.ActiveApp() != app {
		t.Fatal("watch refresh switched the active tab")
	}

	// External rename.
	if err := os.Rename(filepath.Join(ws, "burst1.md"), filepath.Join(ws, "renamed.md")); err != nil {
		t.Fatal(err)
	}
	h.drainPosts(t, "rename", 300*time.Millisecond)
	watchTreeItem(t, h.tr, "renamed.md")
	if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, "burst1.md"); ok {
		t.Fatalf("renamed old row remained: %q", h.tr.Texts())
	}
	if !watchTreeItem(t, h.tr, "docs").Expanded || !watchTreeItem(t, h.tr, "extra").Expanded || !watchTreeItem(t, h.tr, "extra").Selected {
		t.Fatal("rename refresh lost expansion/selection")
	}

	// External modify keeps the row and state.
	writeTestDoc(t, filepath.Join(ws, "burst2.md"), "modified")
	h.drainPosts(t, "modify", 300*time.Millisecond)
	watchTreeItem(t, h.tr, "burst2.md")
	if !watchTreeItem(t, h.tr, "extra").Selected || !watchTreeItem(t, h.tr, "docs").Expanded {
		t.Fatal("modify refresh lost expansion/selection")
	}

	// External delete.
	if err := os.RemoveAll(filepath.Join(ws, "created")); err != nil {
		t.Fatal(err)
	}
	h.drainPosts(t, "delete", 300*time.Millisecond)
	if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, "created"); ok {
		t.Fatalf("deleted row remained: %q", h.tr.Texts())
	}
	if !h.tr.HasText("Current") || app.Status() != "keep status" {
		t.Fatalf("delete refresh changed highlight/status: current=%v status=%q", h.tr.HasText("Current"), app.Status())
	}
	if got := app.Document().Buffer().String(); got != source {
		t.Fatalf("watch events edited document source to %q", got)
	}
	if !watchTreeItem(t, h.tr, "extra").Selected || !watchTreeItem(t, h.tr, "extra").Expanded {
		t.Fatal("delete refresh lost expansion/selection")
	}

	// Unmounting stops the watch goroutine and leaves no live refresh.
	ww := wb.workspaceWatch
	if ww == nil {
		t.Fatal("workspace watcher not running before close")
	}
	h.close()
	select {
	case <-ww.done:
	case <-time.After(5 * time.Second):
		t.Fatal("workspace watcher goroutine did not stop on unmount")
	}
	if wb.workspaceWatch != nil {
		t.Fatal("workspaceWatch not cleared on unmount")
	}
	writeTestDoc(t, filepath.Join(ws, "after-close.md"), "x")
	h.assertNoPost(t, "after unmount", 400*time.Millisecond)
}

func TestWorkspaceWatcherRestartsOnWorkspaceChangeAndStopsWhenCleared(t *testing.T) {
	ws1 := filepath.Join(t.TempDir(), "one")
	ws2 := filepath.Join(t.TempDir(), "two")
	writeTestDoc(t, filepath.Join(ws1, "active1.md"), "one")
	writeTestDoc(t, filepath.Join(ws1, "only1.md"), "only one")
	writeTestDoc(t, filepath.Join(ws2, "active2.md"), "two")
	writeTestDoc(t, filepath.Join(ws2, "only2.md"), "only two")
	prefs := testWorkbenchPrefs(t, ws1)
	wb, h := newWatchedWorkbench(t, prefs, nil)
	if err := wb.OpenFile(filepath.Join(ws1, "active1.md")); err != nil {
		t.Fatal(err)
	}
	h.mount(t)
	oldWW := wb.workspaceWatch
	if oldWW == nil {
		t.Fatal("initial workspace watcher missing")
	}

	// Switching the configured workspace stops the old watcher, loads the new
	// tree and starts a watcher rooted at the new workspace.
	p2 := shell.Preferences{
		Workspace:      ws2,
		SidebarVisible: true,
		SidebarTab:     shell.SidebarTabFiles,
		Zoom:           1,
	}
	wb.tabs[0].app.SetPreferences(p2)
	wb.applyPreferencesFrom(wb.tabs[0], p2)
	select {
	case <-oldWW.done:
	default:
		t.Fatal("old workspace watcher still running after switch")
	}
	h.waitReady(t)
	h.tr.Frame()
	newWW := wb.workspaceWatch
	if newWW == nil || newWW == oldWW || newWW.root != normalizeWatchRoot(ws2) {
		t.Fatalf("new watcher = %+v, want root %q", newWW, normalizeWatchRoot(ws2))
	}
	watchTreeItem(t, h.tr, "only2.md")
	if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, "only1.md"); ok {
		t.Fatalf("old workspace row remained after switch: %q", h.tr.Texts())
	}

	// Changes in the old workspace no longer refresh; changes in the new do.
	writeTestDoc(t, filepath.Join(ws1, "old-change.md"), "old")
	h.assertNoPost(t, "old workspace after switch", 400*time.Millisecond)
	writeTestDoc(t, filepath.Join(ws2, "new-change.md"), "new")
	h.drainPosts(t, "new workspace create", 300*time.Millisecond)
	watchTreeItem(t, h.tr, "new-change.md")
	if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, "old-change.md"); ok {
		t.Fatalf("old workspace change leaked into tree: %q", h.tr.Texts())
	}

	// Clearing the workspace stops the watcher cleanly.
	p3 := shell.Preferences{
		Workspace:      "",
		SidebarVisible: true,
		SidebarTab:     shell.SidebarTabFiles,
		Zoom:           1,
	}
	wb.tabs[0].app.SetPreferences(p3)
	wb.applyPreferencesFrom(wb.tabs[0], p3)
	select {
	case <-newWW.done:
	default:
		t.Fatal("workspace watcher still running after workspace cleared")
	}
	if wb.workspaceWatch != nil {
		t.Fatalf("workspaceWatch = %+v after clearing workspace", wb.workspaceWatch)
	}
	writeTestDoc(t, filepath.Join(ws2, "after-clear.md"), "x")
	h.assertNoPost(t, "after clearing workspace", 400*time.Millisecond)
}

func TestWorkspaceWatcherFiltersAndSymlinkContainment(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	base := t.TempDir()
	ws := filepath.Join(base, "ws")
	outside := filepath.Join(base, "outside")
	writeTestDoc(t, filepath.Join(ws, "active.md"), "active")
	writeTestDoc(t, filepath.Join(outside, "secret.md"), "secret")
	if err := os.Symlink(outside, filepath.Join(ws, "linkdir")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(ws, "link.md")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	prefs := testWorkbenchPrefs(t, ws)
	wb, h := newWatchedWorkbench(t, prefs, nil)
	if err := wb.OpenFile(filepath.Join(ws, "active.md")); err != nil {
		t.Fatal(err)
	}
	h.mount(t)

	// Hidden entries, .git subtrees, non-Markdown files and changes reached
	// through symlinks must not trigger tree refreshes.
	writeTestDoc(t, filepath.Join(ws, ".hidden.md"), "h")
	writeTestDoc(t, filepath.Join(ws, ".hidden", "inside.md"), "h")
	writeTestDoc(t, filepath.Join(ws, ".git", "config"), "git")
	writeTestDoc(t, filepath.Join(ws, "notes.txt"), "txt")
	writeTestDoc(t, filepath.Join(ws, "image.png"), "png")
	writeTestDoc(t, filepath.Join(outside, "secret.md"), "changed")
	writeTestDoc(t, filepath.Join(outside, "added.md"), "added")
	h.assertNoPost(t, "ignored and symlinked changes", 500*time.Millisecond)

	// The node_modules directory row itself is rendered by the tree, so its
	// creation/removal refreshes the tree; its children stay ignored and the
	// tree never descends into them.
	writeTestDoc(t, filepath.Join(ws, "node_modules", "pkg", "x.md"), "nm")
	h.drainPosts(t, "node_modules create", 300*time.Millisecond)
	watchTreeItem(t, h.tr, "node_modules")
	for _, gone := range []string{"pkg", "x.md"} {
		if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, gone); ok {
			t.Fatalf("node_modules child %q appeared in tree: %q", gone, h.tr.Texts())
		}
	}
	// Changes inside (or direct file children of) node_modules do not refresh.
	writeTestDoc(t, filepath.Join(ws, "node_modules", "pkg", "y.md"), "nm")
	writeTestDoc(t, filepath.Join(ws, "node_modules", "top.md"), "nm")
	h.assertNoPost(t, "node_modules child changes", 450*time.Millisecond)

	if err := os.RemoveAll(filepath.Join(ws, "node_modules")); err != nil {
		t.Fatal(err)
	}
	h.drainPosts(t, "node_modules remove", 300*time.Millisecond)
	if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, "node_modules"); ok {
		t.Fatalf("removed node_modules row remained: %q", h.tr.Texts())
	}

	// The node_modules filter is case-insensitive like workspace.tree: a
	// mixed-case directory row appears/refreshes while its children are not
	// watched or descended into.
	writeTestDoc(t, filepath.Join(ws, "Node_Modules", "Cache.md"), "nm")
	h.drainPosts(t, "mixed-case node_modules create", 300*time.Millisecond)
	watchTreeItem(t, h.tr, "Node_Modules")
	for _, gone := range []string{"Cache.md"} {
		if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, gone); ok {
			t.Fatalf("mixed-case node_modules child %q appeared in tree: %q", gone, h.tr.Texts())
		}
	}
	if err := os.RemoveAll(filepath.Join(ws, "Node_Modules")); err != nil {
		t.Fatal(err)
	}
	h.drainPosts(t, "mixed-case node_modules remove", 300*time.Millisecond)
	if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, "Node_Modules"); ok {
		t.Fatalf("removed Node_Modules row remained: %q", h.tr.Texts())
	}

	// A real Markdown file in the workspace still refreshes the tree, while
	// the filtered entries stay out.
	writeTestDoc(t, filepath.Join(ws, "visible.md"), "v")
	h.drainPosts(t, "visible create", 300*time.Millisecond)
	watchTreeItem(t, h.tr, "visible.md")
	for _, gone := range []string{".hidden.md", "inside.md", "x.md", "notes.txt", "image.png", "added.md"} {
		if _, ok := h.tr.AccessByRole(ui.RoleTreeItem, gone); ok {
			t.Fatalf("filtered entry %q appeared in tree: %q", gone, h.tr.Texts())
		}
	}
}

func TestWorkspaceWatcherRootDeleteLogsAndResyncsAfterRefresh(t *testing.T) {
	ws := t.TempDir()
	active := filepath.Join(ws, "active.md")
	writeTestDoc(t, active, "active")
	prefs := testWorkbenchPrefs(t, ws)
	wb, h := newWatchedWorkbench(t, prefs, nil)
	if err := wb.OpenFile(active); err != nil {
		t.Fatal(err)
	}
	h.mount(t)
	oldWW := wb.workspaceWatch
	if oldWW == nil {
		t.Fatal("workspace watcher missing before root delete")
	}

	buf := &watchLogBuffer{}
	oldWriter, oldFlags := log.Writer(), log.Flags()
	log.SetOutput(buf)
	defer func() {
		log.SetOutput(oldWriter)
		log.SetFlags(oldFlags)
	}()

	if err := os.RemoveAll(ws); err != nil {
		t.Fatal(err)
	}
	h.drainPosts(t, "root delete", 300*time.Millisecond)
	if !h.tr.HasText("Folder not found") {
		t.Fatalf("deleted root did not show Folder not found: %q", h.tr.Texts())
	}
	select {
	case <-oldWW.done:
	case <-time.After(5 * time.Second):
		t.Fatal("workspace watcher did not stop after root deletion")
	}
	if !oldWW.stopped() {
		t.Fatal("old watcher still reports running after root deletion")
	}
	if got := buf.String(); !strings.Contains(got, "watch workspace") || !strings.Contains(got, ws) {
		t.Fatalf("runtime watch error was not logged: %q", got)
	}

	// Recreate the same root and run manual Refresh: syncWorkspaceWatch sees
	// the stopped watcher (closed done) and restarts a fresh watch on the same
	// root instead of short-circuiting forever.
	if err := os.MkdirAll(ws, 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestDoc(t, active, "active again")
	wb.ActiveApp().RefreshWorkspace()
	h.waitReady(t)
	h.tr.Frame()
	newWW := wb.workspaceWatch
	if newWW == nil || newWW == oldWW || newWW.root != normalizeWatchRoot(ws) {
		t.Fatalf("watcher after same-root Refresh = %+v, want new watch rooted at %q", newWW, normalizeWatchRoot(ws))
	}
	writeTestDoc(t, filepath.Join(ws, "after-resync.md"), "after")
	h.drainPosts(t, "after resync create", 300*time.Millisecond)
	watchTreeItem(t, h.tr, "after-resync.md")

	// Closing unmounts/stops the replacement watch cleanly.
	h.close()
	select {
	case <-newWW.done:
	case <-time.After(5 * time.Second):
		t.Fatal("replacement watcher did not stop on unmount")
	}
	if wb.workspaceWatch != nil {
		t.Fatalf("workspaceWatch = %+v after unmount", wb.workspaceWatch)
	}
}

func TestWorkspaceWatcherFailureKeepsManualRefresh(t *testing.T) {
	ws := t.TempDir()
	active := filepath.Join(ws, "active.md")
	writeTestDoc(t, active, "active")
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, nil)
	if err := wb.OpenFile(active); err != nil {
		t.Fatal(err)
	}
	wb.watchWorkspace = func(context.Context, string, mygo.FileWatchOptions) (*mygo.FileWatcher, error) {
		return nil, errors.New("watch limit exceeded")
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	tr.Frame()
	ww := wb.workspaceWatch
	if ww == nil {
		t.Fatal("failed watcher was never recorded")
	}
	select {
	case <-ww.done:
	case <-time.After(5 * time.Second):
		t.Fatal("failed watcher goroutine did not exit")
	}

	// External changes stay unseen until the manual Refresh fallback runs,
	// which still works and does not edit the document.
	writeTestDoc(t, filepath.Join(ws, "manual.md"), "manual")
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "manual.md"); ok {
		t.Fatalf("failed watcher somehow refreshed the tree: %q", tr.Texts())
	}
	wb.ActiveApp().RefreshWorkspace()
	tr.Frame()
	settleWorkspaceTree(t, tr, wb.ActiveApp())
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "manual.md"); !ok {
		t.Fatalf("manual Refresh did not pick up manual.md: %q", tr.Texts())
	}
	if !strings.Contains(wb.ActiveApp().Status(), "Refreshed") {
		t.Fatalf("manual Refresh status = %q", wb.ActiveApp().Status())
	}
	if got := wb.ActiveApp().Document().Buffer().String(); got != "active" {
		t.Fatalf("manual Refresh edited source to %q", got)
	}
}

func TestWorkbenchMoveRetargetsTabsSessionRecoveryAndReopen(t *testing.T) {
	ws := t.TempDir()
	oldDir := filepath.Join(ws, "old")
	x := filepath.Join(oldDir, "x.md")
	y := filepath.Join(oldDir, "sub", "y.md")
	z := filepath.Join(oldDir, "z.md")
	writeTestDoc(t, x, "# X\n")
	writeTestDoc(t, y, "# Y\n")
	writeTestDoc(t, z, "# Z\n")
	archive := filepath.Join(ws, "archive")
	if err := os.Mkdir(archive, 0o755); err != nil {
		t.Fatal(err)
	}
	store, err := recovery.New(filepath.Join(t.TempDir(), "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	prefs := testWorkbenchPrefs(t, ws)
	wb := newWorkbench(prefs, store)
	for _, p := range []string{x, y, z} {
		if err := wb.OpenFile(p); err != nil {
			t.Fatal(err)
		}
	}
	tabX := wbTabByPath(t, wb, x)
	editWorkbenchTab(t, tabX, "draft ")
	// Stop x's keeper so the seeded sidecar stays deterministic during the move.
	wb.stopTab(tabX)
	oldSt := recovery.StampOf(x)
	if err := store.Save(recovery.Key(x), []byte("draft sidecar\n"), recovery.Entry{Path: x, Size: oldSt.Size, Mod: oldSt.Mod}); err != nil {
		t.Fatal(err)
	}
	tabZ := wbTabByPath(t, wb, z)
	if !wb.closeTab(tabZ.id) {
		t.Fatal("close z.md failed")
	}
	if len(wb.reopenClosed) != 1 || wb.reopenClosed[0] != z {
		t.Fatalf("reopen stack before move = %v, want [%s]", wb.reopenClosed, z)
	}

	tr := ui.NewTester(wb.Mount, 900, 700)
	t.Cleanup(tr.Close)
	defer func() {
		for _, tab := range wb.tabs {
			wb.stopTab(tab)
		}
	}()
	tr.Frame()
	tr.Frame()
	// Choose the old folder in the active tab's tree and move it into archive
	// through the keyboard/Move to… prompt (the same moveEntry path as drag).
	if info, ok := tr.AccessByRole(ui.RoleTreeItem, "old"); !ok || info.Bounds.W == 0 {
		t.Fatalf("old folder row missing: %q", tr.Texts())
	}
	oldRow, _ := tr.AccessByRole(ui.RoleTreeItem, "old")
	tr.ClickAt(oldRow.Bounds.Center())
	tr.Frame()
	settleWorkspaceTree(t, tr, wb.ActiveApp())
	wb.ActiveApp().MoveSelected()
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Folder"); !ok {
		t.Fatalf("Move prompt missing: %q", tr.Texts())
	}
	if err := tr.Focus("Folder"); err != nil {
		t.Fatal(err)
	}
	tr.Key(ui.Cmd, ui.KeyA)
	tr.Type("archive")
	tr.Key(0, ui.KeyEnter)
	tr.Frame()

	newDir := filepath.Join(archive, "old")
	newX := filepath.Join(newDir, "x.md")
	newY := filepath.Join(newDir, "sub", "y.md")
	newZ := filepath.Join(newDir, "z.md")
	if _, err := os.Stat(newX); err != nil {
		t.Fatalf("move did not create %s: %v", newX, err)
	}
	if _, err := os.Stat(oldDir); !os.IsNotExist(err) {
		t.Fatalf("old folder still exists: %v", err)
	}
	if _, err := os.Stat(newZ); err != nil {
		t.Fatalf("closed tab's file not moved on disk: %v", err)
	}

	// Open tabs follow the moved folder, keep their unsaved draft, and do not
	// rewrite the file on disk.
	tabY := wbTabByPath(t, wb, newY)
	if tabX.path != newX || tabY.path != newY {
		t.Fatalf("remapped paths = %q, %q; want %q, %q", tabX.path, tabY.path, newX, newY)
	}
	if !tabX.host.State().Edited || tabX.app.Document().Buffer().String() != "draft # X\n" {
		t.Fatalf("move lost x draft: edited=%v buffer=%q", tabX.host.State().Edited, tabX.app.Document().Buffer().String())
	}
	if data, err := os.ReadFile(newX); err != nil || string(data) != "# X\n" {
		t.Fatalf("move rewrote disk x.md: %q %v", data, err)
	}
	assertSession(t, prefs, []string{newX, newY}, 1)

	// Recovery sidecar migrated and keeper restarted on the new path.
	if _, _, ok := store.Load(recovery.Key(x)); ok {
		t.Fatal("old recovery sidecar remained after move")
	}
	text, entry, ok := store.Load(recovery.Key(newX))
	if !ok || string(text) != "draft sidecar\n" {
		t.Fatalf("new recovery sidecar = %q ok=%v", text, ok)
	}
	if filepath.Clean(entry.Path) != newX || !recovery.Matches(entry, newX) {
		t.Fatalf("new recovery entry = %+v, want path/stamp for %s", entry, newX)
	}
	if tabX.keeper == nil {
		t.Fatal("keeper was not restarted on moved path")
	}

	// The reopen stack follows the moved folder too.
	if len(wb.reopenClosed) != 1 || wb.reopenClosed[0] != newZ {
		t.Fatalf("reopen stack = %v, want [%s]", wb.reopenClosed, newZ)
	}
	wb.ReopenClosedTab()
	if wb.activeTab().path != newZ {
		t.Fatalf("reopened path = %q, want %q", wb.activeTab().path, newZ)
	}
	assertSession(t, prefs, []string{newX, newY, newZ}, 2)

	// The moved tree row is visible under archive (expanded by the move).
	tr.Frame()
	settleWorkspaceTree(t, tr, wb.ActiveApp())
	if info, ok := tr.AccessByRole(ui.RoleTreeItem, "old"); !ok || info.Level != 3 {
		t.Fatalf("moved folder row = %+v found=%v, want level 3 under archive: %q", info, ok, tr.Texts())
	}
}
