package shell

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	work "github.com/gelinpolin/paper/internal/workspace"
)

type internalWorkspaceHost struct {
	confirmCalls []string
	confirm      bool
	trashDir     string
	trashErr     error
	trashed      []string
}

func (f *internalWorkspaceHost) ChooseFolder() (string, error) { return "", nil }
func (f *internalWorkspaceHost) ConfirmDelete(path, name string) bool {
	f.confirmCalls = append(f.confirmCalls, path)
	return f.confirm
}
func (f *internalWorkspaceHost) OpenFile(path string) {}

func (f *internalWorkspaceHost) TrashItem(path string) error {
	if f.trashErr != nil {
		return f.trashErr
	}
	if err := os.MkdirAll(f.trashDir, 0o755); err != nil {
		return err
	}
	dest := filepath.Join(f.trashDir, filepath.Base(path))
	if err := os.Rename(path, dest); err != nil {
		return err
	}
	f.trashed = append(f.trashed, dest)
	return nil
}

func TestNormalizeAndContainment(t *testing.T) {
	root := t.TempDir()
	if got, want := normalizePath(filepath.Join(root, "a", "..", "b")), filepath.Join(root, "b"); got != want {
		t.Fatalf("normalizePath = %q, want %q", got, want)
	}
	if normalizePath("") != "" {
		t.Fatal("empty path normalized to non-empty")
	}
	for _, tc := range []struct {
		path string
		want bool
	}{
		{root, true},
		{filepath.Join(root, "a", "b.md"), true},
		{filepath.Join(filepath.Dir(root), "sibling.md"), false},
		{filepath.Join(root, "..", "escape.md"), false},
		{"", false},
	} {
		if got := withinRoot(root, tc.path); got != tc.want {
			t.Errorf("withinRoot(%q, %q) = %v, want %v", root, tc.path, got, tc.want)
		}
	}
}

func TestWorkspaceRootAndOutsideOperationsRefused(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "ws")
	if err := os.MkdirAll(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "sub", "note.md"), []byte("n"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "outside.md")
	if err := os.WriteFile(outside, []byte("o"), 0o644); err != nil {
		t.Fatal(err)
	}
	host := &internalWorkspaceHost{confirm: true, trashDir: t.TempDir()}
	app := New(document.New(filepath.Join(root, "sub", "note.md"), "n"))
	app.SetWorkspaceHost(host)
	app.SetPreferences(Preferences{Workspace: root, SidebarVisible: true, SidebarTab: SidebarTabFiles, Zoom: 1})

	if err := app.deleteEntry(root, "ws"); err == nil || !strings.Contains(err.Error(), "workspace folder itself") {
		t.Fatalf("delete root err = %v", err)
	}
	if err := app.deleteEntry(outside, "outside.md"); err == nil || !strings.Contains(err.Error(), "outside the workspace") {
		t.Fatalf("delete outside err = %v", err)
	}
	if err := app.renameEntry(root, "renamed"); err == nil {
		t.Fatal("rename root succeeded")
	}
	if err := app.renameEntry(outside, "renamed.md"); err == nil {
		t.Fatal("rename outside succeeded")
	}
	if len(host.confirmCalls) != 0 {
		t.Fatalf("containment violations reached confirmation: %q", host.confirmCalls)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatalf("outside file was removed: %v", err)
	}

	// A normal inside file is affected only after confirmation.
	if err := app.deleteEntry(filepath.Join(root, "sub", "note.md"), "note.md"); err != nil {
		t.Fatalf("delete inside: %v", err)
	}
	if len(host.confirmCalls) != 1 {
		t.Fatalf("inside confirmation calls = %d, want 1", len(host.confirmCalls))
	}
	if _, err := os.Stat(filepath.Join(root, "sub", "note.md")); !os.IsNotExist(err) {
		t.Fatal("confirmed inside file still exists")
	}
	if len(host.trashed) != 1 {
		t.Fatalf("trash calls = %d, want 1", len(host.trashed))
	}
	if got, err := os.ReadFile(host.trashed[0]); err != nil || string(got) != "n" {
		t.Fatalf("trashed content = %q %v, want original bytes", got, err)
	}
}

func TestZoomUsesNativeContext(t *testing.T) {
	app := New(document.New("z.md", "z"))
	app.SetPreferences(Preferences{Zoom: 1.5})
	tr := ui.NewTester(app.Mount, 300, 200)
	t.Cleanup(tr.Close)
	tr.Frame()
	if app.ctx == nil || app.ctx.Zoom() != 1.5 {
		t.Fatalf("ui.Context zoom = %v, want 1.5", app.ctx.Zoom())
	}
	app.ZoomIn()
	if app.ctx.Zoom() != 1.75 {
		t.Fatalf("after ZoomIn context zoom = %v", app.ctx.Zoom())
	}
	app.ResetZoom()
	if app.ctx.Zoom() != 1 {
		t.Fatalf("after ResetZoom context zoom = %v", app.ctx.Zoom())
	}
}

func TestDeleteEntryRefusesSymlinkAndKeepsSourceOnTrashFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	base := t.TempDir()
	root := filepath.Join(base, "ws")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(base, "outside.md")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link.md")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	real := filepath.Join(root, "real.md")
	if err := os.WriteFile(real, []byte("real"), 0o644); err != nil {
		t.Fatal(err)
	}
	host := &internalWorkspaceHost{confirm: true, trashDir: t.TempDir()}
	app := New(document.New(filepath.Join(root, "real.md"), "real"))
	app.SetWorkspaceHost(host)
	app.SetPreferences(Preferences{Workspace: root, SidebarVisible: true, SidebarTab: SidebarTabFiles, Zoom: 1})
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	for i := 0; i < 1000; i++ {
		app.WaitWorkspaceTree()
		tr.Frame()
		if app.WorkspaceTreeSettled() {
			break
		}
	}

	if err := app.deleteEntry(link, "link.md"); err == nil || !strings.Contains(err.Error(), "symbolic link") {
		t.Fatalf("delete symlink err = %v, want symbolic link refusal", err)
	}
	if len(host.confirmCalls) != 0 || len(host.trashed) != 0 {
		t.Fatalf("symlink delete reached host: confirm=%q trashed=%q", host.confirmCalls, host.trashed)
	}
	if data, err := os.ReadFile(outside); err != nil || string(data) != "outside" {
		t.Fatalf("symlink delete damaged target: %q %v", data, err)
	}

	// A host trash failure leaves the real file and tree in place.
	host.trashErr = errors.New("trash full")
	if err := app.deleteEntry(real, "real.md"); err == nil || !strings.Contains(err.Error(), "trash full") {
		t.Fatalf("trash failure err = %v", err)
	}
	if data, err := os.ReadFile(real); err != nil || string(data) != "real" {
		t.Fatalf("failed trash lost real.md: %q %v", data, err)
	}
	if len(host.confirmCalls) != 1 || len(host.trashed) != 0 {
		t.Fatalf("failed trash host state: confirm=%q trashed=%q", host.confirmCalls, host.trashed)
	}
	if findEntry(app.treeRoots, normalizePath(real)) == nil {
		t.Fatalf("failed trash removed tree row: %+v", app.treeRoots)
	}
}

func settleTestWorkspaceTree(t *testing.T, app *App, tr *ui.Tester) {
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

// A workspace tree only reads the root up front; nested folders are read when
// they expand, so opening a large workspace does not walk its whole tree.
func TestWorkspaceTreeLoadsOnlyRootUntilExpanded(t *testing.T) {
	base := t.TempDir()
	for _, rel := range []string{"root.md", "docs/guide.md", "docs/sub/deep.md"} {
		path := filepath.Join(base, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := New(document.New(filepath.Join(base, "root.md"), "x"))
	app.SetPreferences(Preferences{Workspace: base, SidebarVisible: true, SidebarTab: SidebarTabFiles, Zoom: 1})
	var mu sync.Mutex
	calls := map[string]int{}
	app.listDir = func(dir string) ([]work.Entry, error) {
		mu.Lock()
		calls[filepath.Clean(dir)]++
		mu.Unlock()
		return work.ListDir(dir)
	}
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	settleTestWorkspaceTree(t, app, tr)

	mu.Lock()
	got := make(map[string]int, len(calls))
	for k, v := range calls {
		got[k] = v
	}
	mu.Unlock()
	root := filepath.Clean(base)
	if len(got) != 1 || got[root] != 1 {
		t.Fatalf("initial listing calls = %v, want only root %s", got, root)
	}
	if tr.HasExactText("guide.md") || tr.HasExactText("deep.md") {
		t.Fatalf("nested files appeared before expanding: %q", tr.Texts())
	}

	if err := tr.Click("docs"); err != nil {
		t.Fatal(err)
	}
	settleTestWorkspaceTree(t, app, tr)
	mu.Lock()
	docsCalls := calls[filepath.Join(base, "docs")]
	subCalls := calls[filepath.Join(base, "docs", "sub")]
	mu.Unlock()
	if docsCalls != 1 {
		t.Fatalf("docs listing calls = %d, want 1", docsCalls)
	}
	if subCalls != 0 {
		t.Fatalf("sub listing calls = %d before expanding it, want 0", subCalls)
	}
	if !tr.HasExactText("guide.md") || !tr.HasExactText("sub") {
		t.Fatalf("expanding docs did not list its children: %q", tr.Texts())
	}

	if err := tr.Click("sub"); err != nil {
		t.Fatal(err)
	}
	settleTestWorkspaceTree(t, app, tr)
	if !tr.HasExactText("deep.md") {
		t.Fatalf("expanding sub did not show deep.md: %q", tr.Texts())
	}
}

// While a directory listing is blocked on disk, mounting and drawing the main
// window still complete; the tree fills in when the listing returns.
func TestWorkspaceMountDoesNotBlockOnListing(t *testing.T) {
	base := filepath.Join(t.TempDir(), "ws")
	if err := os.MkdirAll(base, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "note.md"), []byte("note"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := New(document.New("", ""))
	app.SetPreferences(Preferences{Workspace: base, SidebarVisible: true, SidebarTab: SidebarTabFiles, Zoom: 1})
	started := make(chan struct{})
	release := make(chan struct{})
	var startOnce, releaseOnce sync.Once
	app.listDir = func(dir string) ([]work.Entry, error) {
		startOnce.Do(func() { close(started) })
		<-release
		return work.ListDir(dir)
	}
	defer releaseOnce.Do(func() { close(release) })

	type mounted struct{ tr *ui.Tester }
	done := make(chan mounted, 1)
	go func() {
		done <- mounted{tr: ui.NewTester(app.Mount, 900, 700)}
	}()
	var tr *ui.Tester
	select {
	case m := <-done:
		tr = m.tr
	case <-time.After(2 * time.Second):
		releaseOnce.Do(func() { close(release) })
		t.Fatal("Mount blocked on the workspace listing")
	}
	t.Cleanup(tr.Close)

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		releaseOnce.Do(func() { close(release) })
		t.Fatal("workspace listing never started")
	}
	// The main window is drawn and interactive while the worker is blocked.
	tr.Frame()
	if !tr.HasText("ws") {
		t.Fatalf("workspace title missing while listing was blocked: %q", tr.Texts())
	}
	if app.WorkspaceTreeSettled() {
		t.Fatal("tree settled while its root listing was still blocked")
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md"); ok {
		t.Fatalf("unlisted note.md already in tree: %q", tr.Texts())
	}

	releaseOnce.Do(func() { close(release) })
	settleTestWorkspaceTree(t, app, tr)
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "note.md"); !ok {
		t.Fatalf("note.md missing after listing completed: %q", tr.Texts())
	}
}

// A listing that finishes after the workspace switched belongs to the old
// root and must not replace or mix into the new tree.
func TestWorkspaceStaleListingIsIgnoredAfterSwitch(t *testing.T) {
	ws1 := filepath.Join(t.TempDir(), "one")
	ws2 := filepath.Join(t.TempDir(), "two")
	for _, p := range []string{filepath.Join(ws1, "old.md"), filepath.Join(ws2, "new.md")} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	app := New(document.New("", ""))
	app.SetPreferences(Preferences{Workspace: ws1, SidebarVisible: true, SidebarTab: SidebarTabFiles, Zoom: 1})
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	ws2Listed := make(chan struct{})
	var ws2Once sync.Once
	app.listDir = func(dir string) ([]work.Entry, error) {
		if filepath.Clean(dir) == filepath.Clean(ws1) {
			once.Do(func() { close(started) })
			<-release
		}
		entries, err := work.ListDir(dir)
		if filepath.Clean(dir) == filepath.Clean(ws2) {
			ws2Once.Do(func() { close(ws2Listed) })
		}
		return entries, err
	}
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("old workspace listing never started")
	}

	app.SetPreferences(Preferences{Workspace: ws2, SidebarVisible: true, SidebarTab: SidebarTabFiles, Zoom: 1})
	select {
	case <-ws2Listed:
	case <-time.After(2 * time.Second):
		close(release)
		t.Fatal("new workspace listing never ran")
	}
	close(release)
	settleTestWorkspaceTree(t, app, tr)
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "new.md"); !ok {
		t.Fatalf("new workspace row missing: %q", tr.Texts())
	}
	if _, ok := tr.AccessByRole(ui.RoleTreeItem, "old.md"); ok {
		t.Fatalf("stale old workspace row leaked after switch: %q", tr.Texts())
	}
}
