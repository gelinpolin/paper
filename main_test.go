package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/recovery"
)

// A clean exit saves the edits, so reopening shows the file rather than a
// recovery copy, and the copy is dropped.
func TestFinishSavesAndDiscardsOnCleanExit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	doc.Replace(0, 0, "x")
	store, err := recovery.New(filepath.Join(dir, "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	key := recovery.Key(path)
	keeper := recovery.NewKeeper(store, key, doc.Buffer(), path)
	if err := store.Save(key, []byte("xone"), recovery.Entry{Path: path}); err != nil {
		t.Fatal(err)
	}

	if err := finish(doc, keeper); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "xone" {
		t.Fatalf("file %q %v", got, err)
	}
	if _, _, ok := store.Load(key); ok {
		t.Fatal("a clean exit left the recovery copy")
	}
	if doc.Modified() {
		t.Fatal("the saved document is still modified")
	}
}

// A refused save keeps the copy: the app must not overwrite another writer's
// file, and the unsaved edits should still be recoverable.
func TestFinishKeepsCopyWhenSaveIsRefused(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	doc.Replace(0, 0, "x")
	store, err := recovery.New(filepath.Join(dir, "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	key := recovery.Key(path)
	keeper := recovery.NewKeeper(store, key, doc.Buffer(), path)
	if err := store.Save(key, []byte("xone"), recovery.Entry{Path: path}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := finish(doc, keeper); err == nil {
		t.Fatal("finish overwrote a file that changed on disk")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "other" {
		t.Fatalf("file %q %v", got, err)
	}
	if _, _, ok := store.Load(key); !ok {
		t.Fatal("a refused save discarded the recovery copy")
	}
}

// A file removed under the editor also refuses the clean-exit save, and the
// recovery copy stays for the next launch.
func TestFinishKeepsCopyWhenFileIsRemoved(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	doc.Replace(0, 0, "x")
	store, err := recovery.New(filepath.Join(dir, "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	key := recovery.Key(path)
	keeper := recovery.NewKeeper(store, key, doc.Buffer(), path)
	if err := store.Save(key, []byte("xone"), recovery.Entry{Path: path}); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	if err := finish(doc, keeper); err == nil {
		t.Fatal("finish saved a file that was removed under it")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("finish created the removed file: %v", err)
	}
	if _, _, ok := store.Load(key); !ok {
		t.Fatal("a refused save discarded the recovery copy")
	}
}

// An unmodified document drops a stale copy and leaves the file alone.
func TestFinishDropsCopyWhenUnmodified(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	store, err := recovery.New(filepath.Join(dir, "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	key := recovery.Key(path)
	keeper := recovery.NewKeeper(store, key, doc.Buffer(), path)
	if err := store.Save(key, []byte("draft"), recovery.Entry{Path: path}); err != nil {
		t.Fatal(err)
	}

	if err := finish(doc, keeper); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := store.Load(key); ok {
		t.Fatal("a clean exit left a stale copy")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "one" {
		t.Fatalf("file %q %v", got, err)
	}
}
