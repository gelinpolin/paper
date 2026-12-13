package document_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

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
