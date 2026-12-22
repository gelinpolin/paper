package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/recovery"
)

func TestMigrateLegacyRecovery(t *testing.T) {
	userData := t.TempDir()
	docs := t.TempDir()
	note := filepath.Join(docs, "note.md")
	if err := os.WriteFile(note, []byte("disk"), 0o644); err != nil {
		t.Fatal(err)
	}
	legacyDir := filepath.Join(userData, "recovery")
	store, err := recovery.New(legacyDir)
	if err != nil {
		t.Fatal(err)
	}
	stamp := recovery.StampOf(note)
	entry := recovery.Entry{Path: note, Size: stamp.Size, Mod: stamp.Mod}
	if err := store.Save(recovery.Key(note), []byte("draft 中文\r\n"), entry); err != nil {
		t.Fatal(err)
	}
	// A changed file must not be migrated.
	other := filepath.Join(docs, "changed.md")
	if err := os.WriteFile(other, []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	old := recovery.Entry{Path: other, Size: 1, Mod: 123}
	if err := store.Save(recovery.Key(other), []byte("stale"), old); err != nil {
		t.Fatal(err)
	}

	n, err := migrateLegacyRecovery(userData)
	if err != nil || n != 1 {
		t.Fatalf("migrate = %d, %v; want 1", n, err)
	}
	root := filepath.Join(userData, "Recovery", "Markdown-Document-md")
	sessions, err := os.ReadDir(root)
	if err != nil || len(sessions) != 1 {
		t.Fatalf("sessions = %v, %v", sessions, err)
	}
	dir := filepath.Join(root, sessions[0].Name())
	indexData, err := os.ReadFile(filepath.Join(dir, "index.json"))
	if err != nil {
		t.Fatal(err)
	}
	var entries []mygoRecoveryEntry
	if err := json.Unmarshal(indexData, &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Path != note || entries[0].Stamp.Size != stamp.Size || entries[0].Stamp.ModTime != stamp.Mod {
		t.Fatalf("index = %+v", entries)
	}
	text, err := os.ReadFile(filepath.Join(dir, entries[0].ID))
	if err != nil || string(text) != "draft 中文\r\n" {
		t.Fatalf("migrated text = %q, %v", text, err)
	}
	if _, err := os.Stat(legacyDir); !os.IsNotExist(err) {
		t.Fatalf("legacy dir still present: %v", err)
	}
	backup := filepath.Join(userData, "recovery.legacy")
	if entries, err := os.ReadDir(backup); err != nil || len(entries) != 2 {
		t.Fatalf("legacy backup = %v, %v", entries, err)
	}
	// A second launch has nothing left to migrate.
	if n, err := migrateLegacyRecovery(userData); err != nil || n != 0 {
		t.Fatalf("second migrate = %d, %v; want 0", n, err)
	}
}

func TestMigrateLegacyRecoveryNoDir(t *testing.T) {
	n, err := migrateLegacyRecovery(t.TempDir())
	if err != nil || n != 0 {
		t.Fatalf("migrate missing = %d, %v", n, err)
	}
	if n, err := migrateLegacyRecovery(""); err != nil || n != 0 {
		t.Fatalf("migrate empty = %d, %v", n, err)
	}
	_ = strings.Builder{}
}
