package shell

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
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
