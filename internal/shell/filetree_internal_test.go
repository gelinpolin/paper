package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

type internalWorkspaceHost struct {
	confirmCalls []string
	confirm      bool
}

func (f *internalWorkspaceHost) ChooseFolder() (string, error) { return "", nil }
func (f *internalWorkspaceHost) ConfirmDelete(path, name string) bool {
	f.confirmCalls = append(f.confirmCalls, path)
	return f.confirm
}
func (f *internalWorkspaceHost) OpenFile(path string) {}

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
	host := &internalWorkspaceHost{confirm: true}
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
