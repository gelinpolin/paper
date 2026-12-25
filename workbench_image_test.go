package main

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type wbImagePicker struct {
	path  string
	calls int
}

func (p *wbImagePicker) PickImage() (string, error) {
	p.calls++
	return p.path, nil
}

func writeWBImage(t *testing.T, path string) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 6, 4))
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 200, G: 40, B: 40, A: 255})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// End-to-end through the real workbench host: an Untitled tab's picker and
// drop insert both trigger Save As first, write the current document to the
// chosen path, copy the asset beside it, and insert Markdown into the source
// as an unsaved edit.
func TestWorkbenchUntitledImageInsertSaveAsEndToEnd(t *testing.T) {
	dir1, dir2 := t.TempDir(), t.TempDir()
	target1 := filepath.Join(dir1, "saved.md")
	target2 := filepath.Join(dir2, "dropped.md")
	pic1 := filepath.Join(t.TempDir(), "picker.png")
	pic2 := filepath.Join(t.TempDir(), "drop.png")
	data1 := writeWBImage(t, pic1)
	data2 := writeWBImage(t, pic2)

	wb := newWorkbench(testWorkbenchPrefs(t, dir1), nil)
	t.Cleanup(func() { stopWorkbenchTabs(wb) })
	var defaults []string
	targets := []string{target1, target2}
	index := 0
	wb.chooseSavePath = func(defaultPath string) (string, error) {
		defaults = append(defaults, filepath.Base(defaultPath))
		if index >= len(targets) {
			return "", errors.New("unexpected extra Save As")
		}
		target := targets[index]
		index++
		return target, nil
	}

	// Picker path: Untitled -> Save As -> media picker -> asset + Markdown.
	wb.NewDocument()
	tab1 := wb.activeTab()
	tab1.app.Document().Replace(0, 0, "hello")
	tab1.app.FlushPending()
	picker := &wbImagePicker{path: pic1}
	tab1.app.BindMedia(picker)
	tab1.app.InsertImage()
	if picker.calls != 1 {
		t.Fatalf("picker calls = %d, want 1", picker.calls)
	}
	if tab1.path != target1 || tab1.app.Document().Path() != target1 {
		t.Fatalf("tab path = %q app path = %q, want %q", tab1.path, tab1.app.Document().Path(), target1)
	}
	if saved, err := os.ReadFile(target1); err != nil || string(saved) != "hello" {
		t.Fatalf("Save As file = %q err=%v, want pre-insertion content hello", saved, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir1, "assets", "picker.png")); err != nil || !bytes.Equal(got, data1) {
		t.Fatalf("picker asset = %q err=%v", got, err)
	}
	if got := tab1.app.Document().Buffer().String(); !strings.Contains(got, "![picker](assets/picker.png)") || !strings.Contains(got, "hello") {
		t.Fatalf("source after untitled picker insert = %q", got)
	}
	if got := tab1.app.Status(); got != "Image inserted" {
		t.Fatalf("picker status = %q", got)
	}

	// Drop path: second Untitled tab -> one Save As -> all dropped assets.
	wb.NewDocument()
	tab2 := wb.activeTab()
	tab2.app.Document().Replace(0, 0, "body")
	tab2.app.FlushPending()
	tab2.app.InsertImageFiles([]string{pic2})
	if tab2.path != target2 || tab2.app.Document().Path() != target2 {
		t.Fatalf("drop tab path = %q app path = %q, want %q", tab2.path, tab2.app.Document().Path(), target2)
	}
	if saved, err := os.ReadFile(target2); err != nil || string(saved) != "body" {
		t.Fatalf("drop Save As file = %q err=%v, want pre-insertion content body", saved, err)
	}
	if got, err := os.ReadFile(filepath.Join(dir2, "assets", "drop.png")); err != nil || !bytes.Equal(got, data2) {
		t.Fatalf("drop asset = %q err=%v", got, err)
	}
	if got := tab2.app.Document().Buffer().String(); !strings.Contains(got, "![drop](assets/drop.png)") || !strings.Contains(got, "body") {
		t.Fatalf("source after untitled drop insert = %q", got)
	}
	if got := tab2.app.Status(); got != "Image inserted" {
		t.Fatalf("drop status = %q", got)
	}
	// The first tab became file-backed, so the second free Untitled tab also
	// gets the plain default name.
	if len(defaults) != 2 || defaults[0] != "Untitled.md" || defaults[1] != "Untitled.md" {
		t.Fatalf("Save As defaults = %v, want [Untitled.md Untitled.md]", defaults)
	}
	// The unsaved insertions remain edits after Save As (the user saves later).
	if !tab1.app.Document().Modified() || !tab2.app.Document().Modified() {
		t.Fatal("insertions after Save As did not remain modified")
	}
}
