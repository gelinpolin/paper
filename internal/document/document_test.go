package document_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
)

// Saving and reopening must give back the bytes the file had: line endings,
// a missing final newline and every kind of character included.
func TestRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"lf", "a\nb\n"},
		{"crlf", "a\r\nb\r\n"},
		{"cr", "a\rb\r"},
		{"mixed", "a\r\nb\nc\rd"},
		{"no final newline", "abc"},
		{"empty", ""},
		{"cjk", "中文\n粗体\n"},
		{"combining", "e\u0301\n"},
		{"zwj", "\U0001F468\u200D\U0001F469\u200D\U0001F467\u200D\U0001F466\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			doc := document.New("t.md", tc.src)
			if got := doc.Bytes(); !bytes.Equal(got, []byte(tc.src)) {
				t.Fatalf("wrote %q, want %q", got, tc.src)
			}
		})
	}
}

func TestSaveAndReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	src := "# Title\r\n\r\nbody **bold**\r\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Modified() {
		t.Fatal("a freshly opened document is modified")
	}
	doc.Replace(9, 9, "and\n")
	if !doc.Modified() {
		t.Fatal("an edit left the document unmodified")
	}
	if err := doc.Save(); err != nil {
		t.Fatal(err)
	}
	if doc.Modified() {
		t.Fatal("saving left the document modified")
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := "# Title\r\n\r\nand\r\nbody **bold**\r\n"
	if string(got) != want {
		t.Fatalf("file is %q, want %q", got, want)
	}
}

// An inserted line break takes the document's ending, so a CRLF file stays
// CRLF through editing.
func TestReplaceKeepsLineEnding(t *testing.T) {
	for _, tc := range []struct {
		ending string
		want   string
	}{
		{"\r\n", "a\r\nb"},
		{"\n", "a\nb"},
	} {
		doc := document.New("t.md", "x"+tc.ending+"y"+tc.ending)
		doc.Replace(0, 0, "a\nb\n")
		got := string(doc.Bytes())
		if want := tc.want + tc.ending + "x" + tc.ending + "y" + tc.ending; got != want {
			t.Fatalf("wrote %q, want %q", got, want)
		}
	}
}

func TestSaveWithoutPathFails(t *testing.T) {
	doc := document.New("", "text")
	if err := doc.Save(); err == nil {
		t.Fatal("saving a document with no path succeeded")
	}
	if doc.Modified() {
		t.Fatal("a failed save changed the modified state")
	}
}

// An empty file is a document like any other: opening and saving it leaves it
// empty, rather than reporting that the buffer cannot be read.
func TestSaveEmptyDocument(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.md")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if doc.Modified() {
		t.Fatal("a freshly opened empty document is modified")
	}
	if err := doc.CanSave(); err != nil {
		t.Fatalf("an empty document cannot save: %v", err)
	}
	if err := doc.Save(); err != nil {
		t.Fatalf("saving an empty document: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 0 {
		t.Fatalf("the file is %d bytes, want 0", info.Size())
	}
	if doc.Modified() {
		t.Fatal("saving left an empty document modified")
	}
	if got := doc.Bytes(); len(got) != 0 {
		t.Fatalf("Bytes() = %q, want empty", got)
	}
}

// A save is refused when the file changed under the buffer, and the file is
// left exactly as the other writer left it.
func TestCanSaveDetectsExternalChange(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := doc.CanSave(); err != nil {
		t.Fatalf("fresh document cannot save: %v", err)
	}
	if err := os.WriteFile(path, []byte("one two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := doc.CanSave(); !errors.Is(err, document.ErrChangedOnDisk) {
		t.Fatalf("CanSave = %v, want ErrChangedOnDisk", err)
	}
	if err := doc.Save(); !errors.Is(err, document.ErrChangedOnDisk) {
		t.Fatalf("Save = %v, want ErrChangedOnDisk", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "one two" {
		t.Fatalf("a refused save wrote %q", got)
	}
}

func TestCanSaveDetectsRemoval(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := doc.CanSave(); err == nil || errors.Is(err, document.ErrChangedOnDisk) {
		t.Fatalf("CanSave = %v, want a removal error", err)
	}
}

func TestReloadReadsTheFileAgain(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("first"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("second\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := doc.Reload(); err != nil {
		t.Fatal(err)
	}
	if got := doc.Src(); got != "second\n" {
		t.Fatalf("reloaded %q", got)
	}
	if doc.Modified() {
		t.Fatal("a reload left the document modified")
	}
	if err := doc.CanSave(); err != nil {
		t.Fatalf("after a reload: %v", err)
	}
}

// AC-6: what the document does when the file changes under it. A save is
// allowed while the file is as it was; a change refuses the save and keeps the
// other writer's bytes; a reload is the way forward, and saving after it writes
// the text the file now holds.
func TestExternalChangeTable(t *testing.T) {
	write := func(text string) func(*testing.T, string) {
		return func(t *testing.T, path string) {
			t.Helper()
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	remove := func(t *testing.T, path string) {
		t.Helper()
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name      string
		change    func(*testing.T, string) // what the other writer does, nil for none
		edit      string                   // bytes the buffer takes first, "" for none
		canSave   string                   // "ok", "changed" or "removed"
		saveFails bool
		external  string // the file after the other writer, "" when it is gone
		reload    bool
		wantSrc   string
	}{
		{name: "unchanged", canSave: "ok", external: "one", wantSrc: "one"},
		{name: "changed while unmodified", change: write("one, changed"), canSave: "changed",
			saveFails: true, external: "one, changed", reload: true, wantSrc: "one, changed"},
		{name: "changed while modified", change: write("one, changed"), edit: "x", canSave: "changed",
			saveFails: true, external: "one, changed", reload: true, wantSrc: "one, changed"},
		{name: "removed", change: remove, edit: "x", canSave: "removed",
			saveFails: true, wantSrc: "xone"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "note.md")
			if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
				t.Fatal(err)
			}
			doc, err := document.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			if tc.change != nil {
				tc.change(t, path)
			}
			if tc.edit != "" {
				doc.Replace(0, 0, tc.edit)
			}

			switch tc.canSave {
			case "ok":
				if err := doc.CanSave(); err != nil {
					t.Fatalf("CanSave = %v", err)
				}
			case "changed":
				if err := doc.CanSave(); !errors.Is(err, document.ErrChangedOnDisk) {
					t.Fatalf("CanSave = %v, want ErrChangedOnDisk", err)
				}
			case "removed":
				if err := doc.CanSave(); err == nil || errors.Is(err, document.ErrChangedOnDisk) {
					t.Fatalf("CanSave = %v, want a removal error", err)
				}
			}

			if err := doc.Save(); (err != nil) != tc.saveFails {
				t.Fatalf("Save = %v, want failure %v", err, tc.saveFails)
			} else if tc.saveFails && tc.canSave == "changed" && !errors.Is(err, document.ErrChangedOnDisk) {
				t.Fatalf("Save = %v, want ErrChangedOnDisk", err)
			}
			if tc.saveFails {
				// A refused save writes nothing: the other writer's
				// file is still exactly as that writer left it.
				if tc.canSave == "changed" {
					got, err := os.ReadFile(path)
					if err != nil {
						t.Fatal(err)
					}
					if string(got) != tc.external {
						t.Fatalf("a refused save wrote %q, want %q", got, tc.external)
					}
				}
				if tc.canSave == "removed" {
					if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
						t.Fatalf("a refused save created the file: %v", err)
					}
				}
			}

			if !tc.reload {
				if got := doc.Src(); got != tc.wantSrc {
					t.Fatalf("buffer %q, want %q", got, tc.wantSrc)
				}
				return
			}

			if err := doc.Reload(); err != nil {
				t.Fatalf("Reload: %v", err)
			}
			if got := doc.Src(); got != tc.wantSrc {
				t.Fatalf("reloaded %q, want %q", got, tc.wantSrc)
			}
			if doc.Modified() {
				t.Fatal("Reload left the document modified")
			}
			if err := doc.CanSave(); err != nil {
				t.Fatalf("after Reload, CanSave = %v", err)
			}
			if err := doc.Save(); err != nil {
				t.Fatalf("Save after Reload: %v", err)
			}
			got, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tc.wantSrc {
				t.Fatalf("after Reload, Save wrote %q, want %q", got, tc.wantSrc)
			}
		})
	}
}

// A snapshot carries the exact source bytes: per-line endings, a missing
// final newline, empty content and CJK all survive a document built from it.
func TestNewFromSnapshot(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"lf", "a\nb\n"},
		{"crlf", "a\r\nb\r\n"},
		{"cr", "a\rb\r"},
		{"mixed", "a\r\nb\nc\rd"},
		{"no final newline", "abc"},
		{"empty", ""},
		{"cjk", "中文\r\n粗体\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snap := editor.NewBuffer(tc.src).Snapshot()
			doc := document.NewFromSnapshot("note.md", snap)
			if doc.Path() != "note.md" {
				t.Fatalf("path %q", doc.Path())
			}
			if got := doc.Bytes(); !bytes.Equal(got, []byte(tc.src)) {
				t.Fatalf("bytes %q, want %q", got, tc.src)
			}
			if doc.Modified() {
				t.Fatal("a document from a snapshot is modified")
			}
		})
	}
}

// Reloading a snapshot replaces the buffer with its exact bytes and clears
// undo history, as a file read does.
func TestResetSnapshot(t *testing.T) {
	doc := document.New("note.md", "old")
	doc.Replace(0, 3, "dirty")
	snap := editor.NewBuffer("中文\r\nbody\r\n").Snapshot()
	doc.ResetSnapshot(snap)
	if got := string(doc.Bytes()); got != "中文\r\nbody\r\n" {
		t.Fatalf("bytes %q", got)
	}
	if doc.Modified() {
		t.Fatal("a reset document is modified")
	}
	if doc.Buffer().CanUndo() {
		t.Fatal("reset kept undo history")
	}
}

// SetPath retargets later saves to the new file.
func TestSetPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "moved.md")
	doc := document.New("", "text")
	doc.SetPath(path)
	if doc.Path() != path {
		t.Fatalf("path %q, want %q", doc.Path(), path)
	}
	if err := doc.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "text" {
		t.Fatalf("wrote %q", got)
	}
}

func TestSourceVersionCache(t *testing.T) {
	d := document.New("t.md", "one\ntwo\n")
	v0 := d.Version()
	if got := d.Src(); got != "one\ntwo\n" {
		t.Fatalf("Src = %q", got)
	}
	if got := d.Src(); got != "one\ntwo\n" {
		t.Fatalf("second Src = %q", got)
	}
	if d.Version() != v0 {
		t.Fatalf("reading Src changed version %d -> %d", v0, d.Version())
	}
	d.Replace(0, 3, "ONE")
	if d.Version() == v0 {
		t.Fatal("Replace did not change the version")
	}
	if got := d.Src(); got != "ONE\ntwo\n" {
		t.Fatalf("Src after edit = %q", got)
	}
	s, v := d.SrcVersion()
	if s != "ONE\ntwo\n" || v != d.Version() {
		t.Fatalf("SrcVersion = %q, %d; want current source/version", s, v)
	}
}
