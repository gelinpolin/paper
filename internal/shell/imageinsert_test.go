package shell_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/assets"
	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func insertTestPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.SetRGBA(0, 0, color.RGBA{R: 200, G: 40, B: 40, A: 255})
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func writeInsertPNG(t *testing.T, path string) []byte {
	t.Helper()
	data := insertTestPNG(t, 4, 3)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return data
}

func insertApp(t *testing.T, path, src string) (*shell.App, *ui.Tester) {
	t.Helper()
	a := shell.New(document.New(path, src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	return a, tr
}

type fakeMediaHost struct {
	path  string
	err   error
	calls int
}

func (f *fakeMediaHost) PickImage() (string, error) {
	f.calls++
	return f.path, f.err
}

func TestInsertImagePickerInDocumentFolderReferencesInPlace(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	imgPath := filepath.Join(dir, "pics", "land.png")
	writeInsertPNG(t, imgPath)

	a, tr := insertApp(t, docPath, "hello")
	a.State().Select(1, 4)
	a.Apply()
	tr.Frame()

	host := &fakeMediaHost{path: imgPath}
	a.BindMedia(host)
	a.InsertImage()
	tr.Frame()

	want := "h![land](pics/land.png)o"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	if host.calls != 1 {
		t.Fatalf("picker called %d times, want 1", host.calls)
	}
	if got := a.Status(); got != "Image inserted" {
		t.Fatalf("status = %q, want Image inserted", got)
	}
	markdown := "![land](pics/land.png)"
	if got, want := a.State().Selection(), (editor.Selection{Anchor: 1 + len(markdown), Head: 1 + len(markdown)}); got != want {
		t.Fatalf("selection after insert = %+v, want %+v", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
		t.Fatalf("in-folder image was copied to assets: %v", err)
	}

	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "hello" {
		t.Fatalf("undo restored %q, want hello", got)
	}
	// Undo restores the source and settles the caret at the end of the
	// selection the image replaced.
	if got, want := a.State().Selection(), (editor.Selection{Anchor: 4, Head: 4}); got != want {
		t.Fatalf("selection after undo = %+v, want %+v", got, want)
	}
}

func TestInsertImageShortcutUsesBoundMediaHost(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	imgPath := filepath.Join(dir, "pic.png")
	writeInsertPNG(t, imgPath)

	a, tr := insertApp(t, docPath, "ab")
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	host := &fakeMediaHost{path: imgPath}
	a.BindMedia(host)
	if runtime.GOOS == "darwin" {
		tr.Key(ui.Cmd|ui.Ctrl, ui.KeyI)
	} else {
		tr.Key(ui.Cmd|ui.Shift, ui.KeyI)
	}
	tr.Frame()
	if host.calls != 1 {
		t.Fatalf("shortcut called picker %d times, want 1", host.calls)
	}
	if got, want := a.Document().Buffer().String(), "ab![pic](pic.png)"; got != want {
		t.Fatalf("shortcut inserted %q, want %q", got, want)
	}
}

func TestInsertImagePickerCopiesOutsideAndNamesCollisions(t *testing.T) {
	docDir := t.TempDir()
	docPath := filepath.Join(docDir, "note.md")
	outside := filepath.Join(t.TempDir(), "shot.png")
	data := writeInsertPNG(t, outside)

	a, tr := insertApp(t, docPath, "x")
	host := &fakeMediaHost{path: outside}
	a.BindMedia(host)
	a.InsertImage()
	a.InsertImage()
	tr.Frame()

	md1 := "![shot](assets/shot.png)"
	md2 := "![shot](assets/shot-2.png)"
	want := md1 + md2 + "x"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	for _, name := range []string{"shot.png", "shot-2.png"} {
		got, err := os.ReadFile(filepath.Join(docDir, "assets", name))
		if err != nil {
			t.Fatalf("asset %s: %v", name, err)
		}
		if !bytes.Equal(got, data) {
			t.Fatalf("asset %s bytes differ", name)
		}
	}
	// Each insertion is one undo step: the second undo restores the source.
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != md1+"x" {
		t.Fatalf("one undo = %q, want %q", got, md1+"x")
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "x" {
		t.Fatalf("two undos = %q, want x", got)
	}
}

func TestInsertImagePickerCJKAltAndSelectionOffsets(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	imgPath := filepath.Join(dir, "图片 1.png")
	writeInsertPNG(t, imgPath)

	const src = "中文abc"
	a, tr := insertApp(t, docPath, src)
	a.State().Select(0, len("中文"))
	a.Apply()
	tr.Frame()

	a.BindMedia(&fakeMediaHost{path: imgPath})
	a.InsertImage()
	tr.Frame()

	md := "![图片 1](<图片 1.png>)"
	if got, want := a.Document().Buffer().String(), md+"abc"; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	wantSel := editor.Selection{Anchor: len(md), Head: len(md)}
	if got := a.State().Selection(); got != wantSel {
		t.Fatalf("selection = %+v, want %+v", got, wantSel)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo = %q, want %q", got, src)
	}
	if got, want := a.State().Selection(), (editor.Selection{Anchor: len("中文"), Head: len("中文")}); got != want {
		t.Fatalf("selection after undo = %+v, want %+v", got, want)
	}
}

func TestInsertImagePickerCancelIsSilentNoOp(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	a, _ := insertApp(t, docPath, "hello")
	host := &fakeMediaHost{path: ""}
	a.BindMedia(host)
	a.SetStatus("ready")
	a.InsertImage()
	if host.calls != 1 {
		t.Fatalf("picker called %d times, want 1", host.calls)
	}
	if got := a.Status(); got != "ready" {
		t.Fatalf("cancel changed status to %q", got)
	}
	if got := a.Document().Buffer().String(); got != "hello" {
		t.Fatalf("cancel changed source to %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
		t.Fatalf("cancel created assets: %v", err)
	}
}

func TestInsertImagePickerUntitledRejected(t *testing.T) {
	img := filepath.Join(t.TempDir(), "pic.png")
	writeInsertPNG(t, img)
	a, _ := insertApp(t, "", "hello")
	host := &fakeMediaHost{path: img}
	a.BindMedia(host)
	a.SetStatus("ready")
	a.InsertImage()
	if host.calls != 0 {
		t.Fatalf("untitled insert called picker %d times, want 0", host.calls)
	}
	if got := a.Status(); got != "Save the document before inserting images" {
		t.Fatalf("status = %q", got)
	}
	if got := a.Document().Buffer().String(); got != "hello" {
		t.Fatalf("untitled insert changed source to %q", got)
	}
}

func TestInsertImagePickerFailuresLeaveSourceUnchanged(t *testing.T) {
	makeDoc := func(t *testing.T) (string, *shell.App, *ui.Tester, *fakeMediaHost) {
		t.Helper()
		docDir := t.TempDir()
		docPath := filepath.Join(docDir, "note.md")
		a, tr := insertApp(t, docPath, "hello")
		a.State().Select(1, 4)
		a.Apply()
		tr.Frame()
		return docDir, a, tr, &fakeMediaHost{}
	}
	cases := []struct {
		name  string
		setup func(t *testing.T, host *fakeMediaHost)
		want  string
	}{
		{
			name: "unsupported extension",
			setup: func(t *testing.T, host *fakeMediaHost) {
				p := filepath.Join(t.TempDir(), "note.txt")
				if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
					t.Fatal(err)
				}
				host.path = p
			},
			want: "unsupported image file",
		},
		{
			name: "not an image",
			setup: func(t *testing.T, host *fakeMediaHost) {
				p := filepath.Join(t.TempDir(), "bad.png")
				if err := os.WriteFile(p, []byte("not an image"), 0o644); err != nil {
					t.Fatal(err)
				}
				host.path = p
			},
			want: "not a supported PNG/JPEG/GIF/WebP/SVG image",
		},
		{
			name: "oversized",
			setup: func(t *testing.T, host *fakeMediaHost) {
				p := filepath.Join(t.TempDir(), "big.png")
				f, err := os.Create(p)
				if err != nil {
					t.Fatal(err)
				}
				if err := f.Truncate(assets.MaxImageBytes + 1); err != nil {
					f.Close()
					t.Fatal(err)
				}
				if err := f.Close(); err != nil {
					t.Fatal(err)
				}
				host.path = p
			},
			want: "image is too large",
		},
		{
			name: "missing file",
			setup: func(t *testing.T, host *fakeMediaHost) {
				host.path = filepath.Join(t.TempDir(), "missing.png")
			},
			want: "no such file",
		},
		{
			name: "dialog error",
			setup: func(t *testing.T, host *fakeMediaHost) {
				host.err = errors.New("dialog exploded")
			},
			want: "dialog exploded",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			docDir, a, tr, host := makeDoc(t)
			tc.setup(t, host)
			a.BindMedia(host)
			a.SetStatus("ready")
			a.InsertImage()
			tr.Frame()
			if got := a.Document().Buffer().String(); got != "hello" {
				t.Fatalf("failure changed source to %q", got)
			}
			if got, want := a.State().Selection(), (editor.Selection{Anchor: 1, Head: 4}); got != want {
				t.Fatalf("failure changed selection to %+v, want %+v", got, want)
			}
			status := a.Status()
			if !strings.HasPrefix(status, "Insert image failed: ") || !strings.Contains(status, tc.want) {
				t.Fatalf("status = %q, want prefix and %q", status, tc.want)
			}
			if _, err := os.Stat(filepath.Join(docDir, "assets")); !os.IsNotExist(err) {
				t.Fatalf("failure created assets: %v", err)
			}
		})
	}
}

func TestInsertImagePickerResolvesPathAfterSaveAs(t *testing.T) {
	oldDir, newDir := t.TempDir(), t.TempDir()
	oldPath := filepath.Join(oldDir, "old.md")
	newPath := filepath.Join(newDir, "moved.md")
	app, _, tr := boundApp(t, oldPath, "hi", shell.FileState{Name: "old.md", Path: oldPath})
	writeInsertPNG(t, filepath.Join(newDir, "pic.png"))
	app.UpdateFileState(shell.FileState{Name: "moved.md", Path: newPath})
	tr.Frame()
	app.State().Select(2, 2)
	app.Apply()
	tr.Frame()

	app.BindMedia(&fakeMediaHost{path: filepath.Join(newDir, "pic.png")})
	app.InsertImage()
	tr.Frame()
	if got, want := app.Document().Buffer().String(), "hi![pic](pic.png)"; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	for _, dir := range []string{oldDir, newDir} {
		if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
			t.Fatalf("path after Save As did not resolve against the new folder (%s): %v", dir, err)
		}
	}
}

func TestInsertImageInActiveTableCell(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	writeInsertPNG(t, filepath.Join(dir, "pic.png"))
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	a, tr := insertApp(t, docPath, src)
	if err := tr.Click("1"); err != nil {
		t.Fatalf("click cell: %v", err)
	}
	tr.Frame()
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("cell field did not take focus: %v", tr.Texts())
	}
	a.BindMedia(&fakeMediaHost{path: filepath.Join(dir, "pic.png")})
	a.SetStatus("ready")
	a.InsertImage()
	tr.Frame()
	want := "| a | b |\n| --- | --- |\n| 1![pic](pic.png) | 2 |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("cell insert source = %q, want %q", got, want)
	}
	if got := a.Status(); got != "Image inserted" {
		t.Fatalf("status = %q", got)
	}
	if !tr.Focused("Row 2, column 1") {
		t.Fatalf("insert left the active cell: %v", tr.Texts())
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("undo of cell image insert = %q, want %q", got, src)
	}
}

func TestInsertImageFilesMultipleAsOneUndoStep(t *testing.T) {
	docDir := t.TempDir()
	docPath := filepath.Join(docDir, "note.md")
	incoming := t.TempDir()
	aPath := filepath.Join(incoming, "a.png")
	bPath := filepath.Join(incoming, "b.png")
	aData := writeInsertPNG(t, aPath)
	bData := writeInsertPNG(t, bPath)

	a, tr := insertApp(t, docPath, "X")
	a.State().Select(1, 1)
	a.Apply()
	tr.Frame()
	a.InsertImageFiles([]string{aPath, bPath})
	tr.Frame()

	want := "X![a](assets/a.png)\n![b](assets/b.png)"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	if got := a.Status(); got != "2 images inserted" {
		t.Fatalf("status = %q", got)
	}
	if got, err := os.ReadFile(filepath.Join(docDir, "assets", "a.png")); err != nil || !bytes.Equal(got, aData) {
		t.Fatalf("assets/a.png = %v, %v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(docDir, "assets", "b.png")); err != nil || !bytes.Equal(got, bData) {
		t.Fatalf("assets/b.png = %v, %v", got, err)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "X" {
		t.Fatalf("one undo = %q, want X", got)
	}
}

func TestInsertImageFilesFailureAndUntitled(t *testing.T) {
	t.Run("failure leaves source unchanged", func(t *testing.T) {
		docDir := t.TempDir()
		a, tr := insertApp(t, filepath.Join(docDir, "note.md"), "hello")
		bad := filepath.Join(t.TempDir(), "bad.png")
		if err := os.WriteFile(bad, []byte("nope"), 0o644); err != nil {
			t.Fatal(err)
		}
		good := filepath.Join(t.TempDir(), "ok.png")
		writeInsertPNG(t, good)
		a.SetStatus("ready")
		a.InsertImageFiles([]string{good, bad})
		tr.Frame()
		if got := a.Document().Buffer().String(); got != "hello" {
			t.Fatalf("failed drop changed source to %q", got)
		}
		if got := a.Status(); !strings.HasPrefix(got, "Insert image failed: ") {
			t.Fatalf("status = %q", got)
		}
	})
	t.Run("untitled", func(t *testing.T) {
		img := filepath.Join(t.TempDir(), "ok.png")
		writeInsertPNG(t, img)
		a, _ := insertApp(t, "", "hello")
		a.SetStatus("ready")
		a.InsertImageFiles([]string{img})
		if got := a.Document().Buffer().String(); got != "hello" {
			t.Fatalf("untitled drop changed source to %q", got)
		}
		if got := a.Status(); got != "Save the document before inserting images" {
			t.Fatalf("status = %q", got)
		}
	})
}

func TestPasteClipboardImageCreatesAssetAndUndoesAsOneStep(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	a, tr := insertApp(t, docPath, "abc")
	a.State().Select(1, 2)
	a.Apply()
	tr.Frame()
	data := insertTestPNG(t, 5, 4)
	tr.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.PNG, data),
		transfer.Bytes(transfer.Text, []byte("caption")),
	)))
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()

	md := "![pasted image](<assets/pasted image.png>)"
	if got, want := a.Document().Buffer().String(), "a"+md+"c"; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	if got := a.Status(); got != "Image pasted" {
		t.Fatalf("status = %q, want Image pasted", got)
	}
	asset, err := os.ReadFile(filepath.Join(dir, "assets", "pasted image.png"))
	if err != nil {
		t.Fatalf("asset: %v", err)
	}
	if !bytes.Equal(asset, data) {
		t.Fatal("pasted asset bytes differ from clipboard PNG")
	}
	if got, want := a.State().Selection(), (editor.Selection{Anchor: 1 + len(md), Head: 1 + len(md)}); got != want {
		t.Fatalf("selection = %+v, want %+v", got, want)
	}
	if strings.Contains(a.Document().Buffer().String(), "caption") {
		t.Fatal("text beside PNG was pasted instead of the image")
	}

	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "abc" {
		t.Fatalf("undo = %q, want abc", got)
	}
	if got, want := a.State().Selection(), (editor.Selection{Anchor: 2, Head: 2}); got != want {
		t.Fatalf("selection after undo = %+v, want %+v", got, want)
	}
}

func TestPasteClipboardImagePlatformCommands(t *testing.T) {
	for _, cmd := range []string{"paste", "pasteAndMatchStyle"} {
		t.Run(cmd, func(t *testing.T) {
			dir := t.TempDir()
			docPath := filepath.Join(dir, "note.md")
			a, tr := insertApp(t, docPath, "hi")
			a.State().Select(2, 2)
			a.Apply()
			tr.Frame()
			data := insertTestPNG(t, 3, 3)
			tr.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
			if !tr.Command(cmd) {
				t.Fatalf("%s was not consumed for a clipboard image", cmd)
			}
			tr.Frame()
			md := "![pasted image](<assets/pasted image.png>)"
			if got, want := a.Document().Buffer().String(), "hi"+md; got != want {
				t.Fatalf("source = %q, want %q", got, want)
			}
			if got := a.Status(); got != "Image pasted" {
				t.Fatalf("status = %q", got)
			}
		})
	}
}

func TestPasteClipboardTextStillPastesNormally(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	a, tr := insertApp(t, docPath, "ab")
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	tr.SetClipboard("XY")
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "abXY" {
		t.Fatalf("text paste source = %q, want abXY", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
		t.Fatalf("text paste created assets: %v", err)
	}
}

func TestPasteClipboardImageWinsOverTextInSameItem(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	a, tr := insertApp(t, docPath, "body")
	a.State().Select(4, 4)
	a.Apply()
	tr.Frame()
	data := insertTestPNG(t, 2, 2)
	// Text comes first in the item; the receiver still prefers PNG.
	tr.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte("SHOULD NOT PASTE")),
		transfer.Bytes(transfer.PNG, data),
	)))
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()
	md := "![pasted image](<assets/pasted image.png>)"
	if got, want := a.Document().Buffer().String(), "body"+md; got != want {
		t.Fatalf("source = %q, want %q", got, want)
	}
	if strings.Contains(a.Document().Buffer().String(), "SHOULD NOT PASTE") {
		t.Fatal("text was pasted even though a PNG representation was present")
	}
	if _, err := os.Stat(filepath.Join(dir, "assets", "pasted image.png")); err != nil {
		t.Fatalf("PNG asset missing: %v", err)
	}
}

func TestPasteClipboardImageUntitledRejected(t *testing.T) {
	a, tr := insertApp(t, "", "abc")
	a.State().Select(3, 3)
	a.Apply()
	tr.Frame()
	data := insertTestPNG(t, 2, 2)
	tr.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "abc" {
		t.Fatalf("untitled paste changed source to %q", got)
	}
	if got := a.Status(); got != "Save the document before pasting images" {
		t.Fatalf("status = %q", got)
	}
}

func TestPasteClipboardImageReadFailureFallsBackToText(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	a, tr := insertApp(t, docPath, "ab")
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	data := transfer.New(transfer.NewItem(
		transfer.Lazy(transfer.PNG, func() ([]byte, error) {
			return nil, errors.New("clipboard provider failed")
		}),
		transfer.Bytes(transfer.Text, []byte("fallback")),
	))
	tr.SetClipboardData(data)
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "abfallback" {
		t.Fatalf("source = %q, want abfallback", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
		t.Fatalf("failed image read created assets: %v", err)
	}
}

func TestPasteClipboardCorruptPNGLeavesSourceUnchanged(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	a, tr := insertApp(t, docPath, "abc")
	a.State().Select(3, 3)
	a.Apply()
	tr.Frame()
	tr.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, []byte("not a png")))))
	tr.Key(ui.Cmd, ui.KeyV)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "abc" {
		t.Fatalf("corrupt PNG paste changed source to %q", got)
	}
	if got := a.Status(); !strings.HasPrefix(got, "Insert image failed: ") {
		t.Fatalf("status = %q", got)
	}
	if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
		t.Fatalf("corrupt PNG paste created assets: %v", err)
	}
}

func tableInsertApp(t *testing.T, path, src string) (*shell.App, *ui.Tester) {
	t.Helper()
	a, tr := insertApp(t, path, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	pumpFrames(tr, 2)
	return a, tr
}

func TestPasteImageDoesNotOverrideTableSelectionPaste(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	a, tr := tableInsertApp(t, docPath, src)
	selectTableCells(t, tr, "1", "2")
	data := insertTestPNG(t, 2, 2)
	// A PNG plus TSV text pasted over a grid selection must still take the TSV.
	tr.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.PNG, data),
		transfer.Bytes(transfer.Text, []byte("X\tY")),
	)))
	tr.Key(ui.Cmd, ui.KeyV)
	pumpFrames(tr, 2)
	want := "| a | b |\n| --- | --- |\n| X | Y |\n\nend\n"
	if got := a.Document().Buffer().String(); got != want {
		t.Fatalf("table selection paste source = %q, want %q", got, want)
	}
	if got := a.Status(); got == "Image pasted" {
		t.Fatal("table selection paste was overridden by image paste")
	}
	if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
		t.Fatalf("table selection paste created assets: %v", err)
	}
}

func TestPasteImageDoesNotOverrideActiveCellPaste(t *testing.T) {
	const src = "| a | b |\n| --- | --- |\n| 1 | 2 |\n\nend\n"
	t.Run("keydown with PNG and text pastes cell text", func(t *testing.T) {
		dir := t.TempDir()
		a, tr := tableInsertApp(t, filepath.Join(dir, "note.md"), src)
		if err := tr.Click("1"); err != nil {
			t.Fatalf("click cell: %v", err)
		}
		tr.Frame()
		data := insertTestPNG(t, 2, 2)
		tr.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.PNG, data),
			transfer.Bytes(transfer.Text, []byte("XY")),
		)))
		tr.Key(ui.Cmd, ui.KeyV)
		pumpFrames(tr, 2)
		want := "| a | b |\n| --- | --- |\n| 1XY | 2 |\n\nend\n"
		if got := a.Document().Buffer().String(); got != want {
			t.Fatalf("cell paste source = %q, want %q", got, want)
		}
		if !tr.Focused("Row 2, column 1") {
			t.Fatalf("cell paste left the cell: %v", tr.Texts())
		}
		if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
			t.Fatalf("cell paste created assets: %v", err)
		}
	})
	t.Run("platform command with PNG only is a no-op in the cell", func(t *testing.T) {
		dir := t.TempDir()
		a, tr := tableInsertApp(t, filepath.Join(dir, "note.md"), src)
		if err := tr.Click("1"); err != nil {
			t.Fatalf("click cell: %v", err)
		}
		tr.Frame()
		data := insertTestPNG(t, 2, 2)
		tr.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, data))))
		tr.Command("paste")
		pumpFrames(tr, 2)
		if got := a.Document().Buffer().String(); got != src {
			t.Fatalf("PNG-only cell paste changed source to %q", got)
		}
		if !tr.Focused("Row 2, column 1") {
			t.Fatalf("PNG-only cell paste left the cell: %v", tr.Texts())
		}
		if _, err := os.Stat(filepath.Join(dir, "assets")); !os.IsNotExist(err) {
			t.Fatalf("PNG-only cell paste created assets: %v", err)
		}
	})
}
