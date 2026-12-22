package shell_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

type fakeHost struct {
	snaps   []editor.Snapshot
	saves   int
	saveErr error
	state   shell.FileState
	// onSave updates the fake's state as a successful MyGo save would.
	onSave func()
}

func (f *fakeHost) SetSnapshot(snap editor.Snapshot) {
	f.snaps = append(f.snaps, snap)
}

func (f *fakeHost) Save() error {
	f.saves++
	if f.saveErr != nil {
		return f.saveErr
	}
	if f.onSave != nil {
		f.onSave()
	}
	return nil
}

func (f *fakeHost) State() shell.FileState { return f.state }

func snapText(t *testing.T, snap editor.Snapshot) string {
	t.Helper()
	var b bytes.Buffer
	if _, err := snap.WriteTo(&b); err != nil {
		t.Fatalf("WriteTo: %v", err)
	}
	return b.String()
}

func boundApp(t *testing.T, path, src string, state shell.FileState) (*shell.App, *fakeHost, *ui.Tester) {
	t.Helper()
	doc := document.New(path, src)
	app := shell.New(doc)
	host := &fakeHost{state: state}
	app.Bind(host)
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	app.Apply()
	tr.Frame()
	return app, host, tr
}

// The bound status bar follows the host's DocumentState: name, dirty mark
// and conflict/deleted/read-only warnings.
func TestBoundStatusFollowsFileState(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	state := shell.FileState{Name: "note.md", Path: path}
	app, _, tr := boundApp(t, path, "hi", state)
	if !tr.HasText("note.md") || tr.HasText("note.md •") {
		t.Fatalf("initial filename wrong: %q", tr.Texts())
	}

	state.Edited = true
	app.UpdateFileState(state)
	tr.Frame()
	if !tr.HasText("note.md •") {
		t.Fatalf("edited filename not marked: %q", tr.Texts())
	}

	state.Conflict = true
	app.UpdateFileState(state)
	tr.Frame()
	if !tr.HasText("File changed on disk — Save asks or use File > Revert") {
		t.Fatalf("conflict warning missing: %q", tr.Texts())
	}

	state = shell.FileState{Name: "note.md", Path: path, Deleted: true}
	app.UpdateFileState(state)
	tr.Frame()
	if !tr.HasText("File deleted on disk — Save writes it again") {
		t.Fatalf("deleted warning missing: %q", tr.Texts())
	}

	state = shell.FileState{Name: "note.md", Path: path, ReadOnly: true}
	app.UpdateFileState(state)
	tr.Frame()
	if !tr.HasText("Read-only file — Save asks for another file") {
		t.Fatalf("read-only warning missing: %q", tr.Texts())
	}
}

// A path change from Save As/Rename/MoveTo retargets the document so relative
// images and links resolve in the new folder.
func TestBoundStatePathUpdate(t *testing.T) {
	oldPath := filepath.Join(t.TempDir(), "old.md")
	state := shell.FileState{Name: "old.md", Path: oldPath}
	app, _, tr := boundApp(t, oldPath, "body", state)
	newPath := filepath.Join(t.TempDir(), "moved.md")
	state.Name, state.Path = "moved.md", newPath
	app.UpdateFileState(state)
	tr.Frame()
	if got := app.Document().Path(); got != newPath {
		t.Fatalf("document path %q, want %q", got, newPath)
	}
	if !tr.HasText("moved.md") {
		t.Fatalf("status filename did not follow path change: %q", tr.Texts())
	}
}

// Reload puts the snapshot's exact bytes back into the existing buffer,
// clearing undo history and without pushing the snapshot back as an edit.
func TestBoundReloadResetsBufferExactly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	app, host, tr := boundApp(t, path, "old", shell.FileState{Name: "note.md", Path: path})
	app.Document().Replace(0, 3, "dirty")
	app.Apply()
	if len(host.snaps) != 1 {
		t.Fatalf("edit pushed %d snapshots, want 1", len(host.snaps))
	}

	snap := editor.NewBuffer("中文\r\nbody\r\n").Snapshot()
	app.Reload(snap)
	tr.Frame()
	if got := string(app.Document().Bytes()); got != "中文\r\nbody\r\n" {
		t.Fatalf("reloaded bytes %q", got)
	}
	if got := app.Document().Src(); got != "中文\nbody\n" {
		t.Fatalf("reloaded normalized source %q", got)
	}
	if app.Document().Modified() {
		t.Fatal("reloaded document is modified")
	}
	if app.Document().Buffer().CanUndo() {
		t.Fatal("reload kept undo history")
	}
	if len(host.snaps) != 1 {
		t.Fatalf("reload pushed %d snapshots back, want the previous 1", len(host.snaps))
	}
}

// Edits are pushed once per source version, and undo pushes the restored
// snapshot.
func TestBoundEditPushesSnapshotPerVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	app, host, _ := boundApp(t, path, "old", shell.FileState{Name: "note.md", Path: path})
	app.Document().Replace(0, 0, "a")
	app.Apply()
	if len(host.snaps) != 1 {
		t.Fatalf("pushed %d snapshots, want 1", len(host.snaps))
	}
	if got := snapText(t, host.snaps[0]); got != "aold" {
		t.Fatalf("pushed %q", got)
	}
	app.Apply()
	if len(host.snaps) != 1 {
		t.Fatalf("an unchanged Apply pushed another snapshot: %d", len(host.snaps))
	}
	app.Document().Buffer().Undo()
	app.Apply()
	if len(host.snaps) != 2 {
		t.Fatalf("undo pushed %d snapshots, want 2", len(host.snaps))
	}
	if got := snapText(t, host.snaps[1]); got != "old" {
		t.Fatalf("undo pushed %q", got)
	}
}

// Bound Save delegates to the host, pushes pending edits first, reports the
// outcome and adopts the host's resulting path/state.
func TestBoundSaveDelegation(t *testing.T) {
	oldPath := filepath.Join(t.TempDir(), "old.md")
	newPath := filepath.Join(t.TempDir(), "saved.md")
	app, host, _ := boundApp(t, oldPath, "old", shell.FileState{Name: "old.md", Path: oldPath})

	host.saveErr = shell.ErrSaveCanceled
	app.Save()
	if got := app.Status(); got != "Not saved" {
		t.Fatalf("cancel status %q", got)
	}
	if host.saves != 1 {
		t.Fatalf("cancelled save called host.Save %d times", host.saves)
	}

	host.saveErr = errors.New("disk full")
	app.Save()
	if got := app.Status(); got != "Save failed: disk full" {
		t.Fatalf("error status %q", got)
	}
	if host.saves != 2 {
		t.Fatalf("failed save called host.Save %d times", host.saves)
	}

	host.saveErr = nil
	host.onSave = func() {
		host.state = shell.FileState{Name: "saved.md", Path: newPath, Edited: false}
	}
	app.Document().Replace(0, 0, "x")
	app.Save()
	if got := app.Status(); got != "Saved" {
		t.Fatalf("success status %q", got)
	}
	if host.saves != 3 {
		t.Fatalf("successful save called host.Save %d times", host.saves)
	}
	if len(host.snaps) == 0 || snapText(t, host.snaps[len(host.snaps)-1]) != "xold" {
		t.Fatalf("save did not push the latest edit first")
	}
	if got := app.Document().Path(); got != newPath {
		t.Fatalf("save did not adopt the new path: %q", got)
	}
	if app.Document().Modified() {
		t.Fatal("a saved document is still modified")
	}
}
