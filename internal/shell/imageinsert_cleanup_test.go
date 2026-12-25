package shell_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/shell"
)

func assetNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	return names
}

// Inserting WebP and SVG files through the picker copies them into assets and
// writes ordinary Markdown references.
func TestInsertImagePickerWebPAndSVG(t *testing.T) {
	docDir := t.TempDir()
	docPath := filepath.Join(docDir, "note.md")
	outside := t.TempDir()
	webpPath := filepath.Join(outside, "照片.webp")
	svgPath := filepath.Join(outside, "图标.svg")
	if err := os.WriteFile(webpPath, webpFixture(t), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(svgPath, []byte(svgRect(24, 12, "#ff0000")), 0o644); err != nil {
		t.Fatal(err)
	}
	a, tr := insertApp(t, docPath, "x")
	host := &fakeMediaHost{path: webpPath}
	a.BindMedia(host)
	a.InsertImage()
	host.path = svgPath
	a.InsertImage()
	tr.Frame()
	want := "![照片](assets/照片.webp)![图标](assets/图标.svg)x"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	if got, err := os.ReadFile(filepath.Join(docDir, "assets", "照片.webp")); err != nil || !bytes.Equal(got, webpFixture(t)) {
		t.Fatalf("webp asset = %q err=%v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(docDir, "assets", "图标.svg")); err != nil || !strings.Contains(string(got), "<svg") {
		t.Fatalf("svg asset = %q err=%v", got, err)
	}
}

// A failed multi-image batch removes only the files that batch copied. An
// in-folder source and a pre-existing colliding asset are never touched.
func TestInsertImageFilesRollsBackOnlyCreatedAssets(t *testing.T) {
	docDir := t.TempDir()
	docPath := filepath.Join(docDir, "note.md")
	assetsDir := filepath.Join(docDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	preexisting := filepath.Join(assetsDir, "ok.png")
	preData := []byte("pre-existing user asset")
	if err := os.WriteFile(preexisting, preData, 0o644); err != nil {
		t.Fatal(err)
	}
	incoming := t.TempDir()
	okPath := filepath.Join(incoming, "ok.png")
	writeInsertPNG(t, okPath)
	inside := filepath.Join(docDir, "pics", "inside.png")
	writeInsertPNG(t, inside)
	bad := filepath.Join(incoming, "bad.png")
	if err := os.WriteFile(bad, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}

	a, tr := insertApp(t, docPath, "hello")
	a.SetStatus("ready")
	// First file collides with the pre-existing asset and is copied as
	// ok-2.png; second is in-folder (never copied); third fails validation.
	a.InsertImageFiles([]string{okPath, inside, bad})
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "hello" {
		t.Fatalf("failed batch changed source to %q", got)
	}
	if got := a.Status(); !strings.HasPrefix(got, "Insert image failed: ") {
		t.Fatalf("status = %q", got)
	}
	if got, err := os.ReadFile(preexisting); err != nil || !bytes.Equal(got, preData) {
		t.Fatalf("pre-existing asset changed: %q %v", got, err)
	}
	if _, err := os.Stat(inside); err != nil {
		t.Fatalf("in-folder source removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(assetsDir, "ok-2.png")); !os.IsNotExist(err) {
		t.Fatalf("batch copy survived rollback: %v", err)
	}
	if names := assetNames(t, assetsDir); len(names) != 1 || names[0] != "ok.png" {
		t.Fatalf("assets after rollback = %v, want only pre-existing ok.png", names)
	}
	if a.Document().Buffer().CanUndo() {
		t.Fatal("failed batch created an undo entry")
	}
}

// Undoing an insertion keeps the copied asset on disk so redo (and later
// re-reference) never shows a broken image; the source and redo are exact.
func TestInsertImageUndoRedoKeepsAsset(t *testing.T) {
	docDir := t.TempDir()
	docPath := filepath.Join(docDir, "note.md")
	outside := filepath.Join(t.TempDir(), "shot.png")
	data := writeInsertPNG(t, outside)
	a, tr := insertApp(t, docPath, "X")
	a.State().Select(1, 1)
	a.Apply()
	tr.Frame()
	a.InsertImageFiles([]string{outside})
	tr.Frame()
	md := "![shot](assets/shot.png)"
	if got, want := a.Document().Buffer().String(), "X"+md; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	asset := filepath.Join(docDir, "assets", "shot.png")
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "X" {
		t.Fatalf("undo = %q, want X", got)
	}
	if got, err := os.ReadFile(asset); err != nil || !bytes.Equal(got, data) {
		t.Fatalf("undo deleted or changed asset: %q %v", got, err)
	}
	tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "X"+md {
		t.Fatalf("redo = %q, want %q", got, "X"+md)
	}
	if _, err := os.Stat(asset); err != nil {
		t.Fatalf("redo asset missing: %v", err)
	}
}

// bindUntitledSave makes a bound Untitled app's Save perform Save As to path,
// as the workbench host does.
func bindUntitledSave(host *fakeHost, docPath string) {
	host.onSave = func() {
		host.state = shell.FileState{Name: filepath.Base(docPath), Path: docPath}
	}
}

func TestInsertImageUntitledPromptsSaveAsFirst(t *testing.T) {
	t.Run("picker saves then imports", func(t *testing.T) {
		docDir := t.TempDir()
		docPath := filepath.Join(docDir, "note.md")
		outside := filepath.Join(t.TempDir(), "pic.png")
		data := writeInsertPNG(t, outside)
		a, host, tr := boundApp(t, "", "hello", shell.FileState{Name: "Untitled"})
		bindUntitledSave(host, docPath)
		a.State().Select(1, 4)
		a.Apply()
		tr.Frame()
		media := &fakeMediaHost{path: outside}
		a.BindMedia(media)
		a.InsertImage()
		tr.Frame()
		if host.saves != 1 {
			t.Fatalf("Save As calls = %d, want 1", host.saves)
		}
		if media.calls != 1 {
			t.Fatalf("picker calls = %d, want 1", media.calls)
		}
		if got, want := a.Document().Buffer().String(), "h![pic](assets/pic.png)o"; got != want {
			t.Fatalf("source = %q, want %q", got, want)
		}
		if got, err := os.ReadFile(filepath.Join(docDir, "assets", "pic.png")); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("asset = %q err=%v", got, err)
		}
		if got := a.Status(); got != "Image inserted" {
			t.Fatalf("status = %q", got)
		}
	})

	t.Run("picker cancel aborts before picker", func(t *testing.T) {
		docDir := t.TempDir()
		outside := filepath.Join(t.TempDir(), "pic.png")
		writeInsertPNG(t, outside)
		a, host, tr := boundApp(t, "", "hello", shell.FileState{Name: "Untitled"})
		host.saveErr = shell.ErrSaveCanceled
		media := &fakeMediaHost{path: outside}
		a.BindMedia(media)
		a.SetStatus("ready")
		a.InsertImage()
		tr.Frame()
		if host.saves != 1 {
			t.Fatalf("Save As calls = %d, want 1", host.saves)
		}
		if media.calls != 0 {
			t.Fatalf("picker called %d times after canceled save", media.calls)
		}
		if got := a.Document().Buffer().String(); got != "hello" {
			t.Fatalf("source changed to %q", got)
		}
		if got := a.Status(); got != "Save the document before inserting images" {
			t.Fatalf("status = %q", got)
		}
		if _, err := os.Stat(filepath.Join(docDir, "assets")); !os.IsNotExist(err) {
			t.Fatalf("canceled save created assets: %v", err)
		}
	})

	t.Run("save error is preserved", func(t *testing.T) {
		outside := filepath.Join(t.TempDir(), "pic.png")
		writeInsertPNG(t, outside)
		a, host, tr := boundApp(t, "", "hello", shell.FileState{Name: "Untitled"})
		host.saveErr = errors.New("disk full")
		media := &fakeMediaHost{path: outside}
		a.BindMedia(media)
		a.InsertImage()
		tr.Frame()
		if media.calls != 0 {
			t.Fatalf("picker called %d times after save error", media.calls)
		}
		if got := a.Document().Buffer().String(); got != "hello" {
			t.Fatalf("source changed to %q", got)
		}
		if got := a.Status(); !strings.HasPrefix(got, "Save failed: disk full") {
			t.Fatalf("status = %q, want preserved save error", got)
		}
	})

	t.Run("multi drop saves once and inserts all", func(t *testing.T) {
		docDir := t.TempDir()
		docPath := filepath.Join(docDir, "note.md")
		incoming := t.TempDir()
		one := filepath.Join(incoming, "one.png")
		two := filepath.Join(incoming, "two.svg")
		writeInsertPNG(t, one)
		if err := os.WriteFile(two, []byte(svgRect(10, 10, "#ff0000")), 0o644); err != nil {
			t.Fatal(err)
		}
		a, host, tr := boundApp(t, "", "X", shell.FileState{Name: "Untitled"})
		bindUntitledSave(host, docPath)
		a.State().Select(1, 1)
		a.Apply()
		tr.Frame()
		a.InsertImageFiles([]string{one, two})
		tr.Frame()
		if host.saves != 1 {
			t.Fatalf("Save As calls = %d, want 1", host.saves)
		}
		want := "X![one](assets/one.png)\n![two](assets/two.svg)"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("source = %q, want %q", got, want)
		}
		for _, name := range []string{"one.png", "two.svg"} {
			if _, err := os.Stat(filepath.Join(docDir, "assets", name)); err != nil {
				t.Fatalf("asset %s missing: %v", name, err)
			}
		}
		if got := a.Status(); got != "2 images inserted" {
			t.Fatalf("status = %q", got)
		}
		tr.Key(ui.Cmd, ui.KeyZ)
		tr.Frame()
		if got := a.Document().Buffer().String(); got != "X" {
			t.Fatalf("undo = %q, want X", got)
		}
		for _, name := range []string{"one.png", "two.svg"} {
			if _, err := os.Stat(filepath.Join(docDir, "assets", name)); err != nil {
				t.Fatalf("undo removed asset %s: %v", name, err)
			}
		}
		tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
		tr.Frame()
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("redo = %q, want %q", got, want)
		}
	})

	t.Run("paste saves then imports", func(t *testing.T) {
		docDir := t.TempDir()
		docPath := filepath.Join(docDir, "note.md")
		a, host, tr := boundApp(t, "", "abc", shell.FileState{Name: "Untitled"})
		bindUntitledSave(host, docPath)
		a.State().Select(3, 3)
		a.Apply()
		tr.Frame()
		data := insertTestPNG(t, 4, 3)
		tr.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
		tr.Key(ui.Cmd, ui.KeyV)
		tr.Frame()
		if host.saves != 1 {
			t.Fatalf("Save As calls = %d, want 1", host.saves)
		}
		md := "![pasted image](<assets/pasted image.png>)"
		if got, want := a.Document().Buffer().String(), "abc"+md; got != want {
			t.Fatalf("source = %q, want %q", got, want)
		}
		if got, err := os.ReadFile(filepath.Join(docDir, "assets", "pasted image.png")); err != nil || !bytes.Equal(got, data) {
			t.Fatalf("pasted asset = %q err=%v", got, err)
		}
		if got := a.Status(); got != "Image pasted" {
			t.Fatalf("status = %q", got)
		}
	})

	t.Run("paste canceled save consumes event without editing", func(t *testing.T) {
		a, host, tr := boundApp(t, "", "abc", shell.FileState{Name: "Untitled"})
		host.saveErr = shell.ErrSaveCanceled
		data := insertTestPNG(t, 2, 2)
		tr.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.PNG, data),
			transfer.Bytes(transfer.Text, []byte("text")),
		)))
		tr.Key(ui.Cmd, ui.KeyV)
		tr.Frame()
		if got := a.Document().Buffer().String(); got != "abc" {
			t.Fatalf("canceled paste changed source to %q", got)
		}
		if got := a.Status(); got != "Save the document before pasting images" {
			t.Fatalf("status = %q", got)
		}
	})
}

// A bound Untitled tab with no media host still reports the save-first hint
// and leaves the source byte-identical.
func TestUntitledNoHostStillSaveFirst(t *testing.T) {
	img := filepath.Join(t.TempDir(), "pic.png")
	writeInsertPNG(t, img)
	a, tr := insertApp(t, "", "中文")
	a.SetStatus("ready")
	a.InsertImageFiles([]string{img})
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "中文" {
		t.Fatalf("untitled insert changed source to %q", got)
	}
	if got := a.Status(); got != "Save the document before inserting images" {
		t.Fatalf("status = %q", got)
	}
}
