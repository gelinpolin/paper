package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gelinpolin/paper/internal/recovery"
)

type mygoTestSession struct {
	dir     string
	entries []mygoRecoveryEntry
	copies  map[string][]byte
}

func writeMygoRecoverySession(t *testing.T, userData, name string, entries []mygoRecoveryEntry, copies map[string][]byte) string {
	t.Helper()
	dir := filepath.Join(userData, "Recovery", mygoRecoveryKind, name)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(entries)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	for id, text := range copies {
		if err := os.WriteFile(filepath.Join(dir, id), text, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func writeTestFile(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestImportLegacyRecoveryMygoLayout(t *testing.T) {
	userData := t.TempDir()
	dir := t.TempDir()
	note := filepath.Join(dir, "note.md")
	writeTestFile(t, note, "saved\n")
	stamp := recovery.StampOf(note)
	other := filepath.Join(dir, "other.md")
	writeTestFile(t, other, "other\n")
	otherStamp := recovery.StampOf(other)
	badText := filepath.Join(dir, "badtext.md")
	writeTestFile(t, badText, "bad text\n")
	badStamp := recovery.StampOf(badText)

	session := writeMygoRecoverySession(t, userData, "sess-1", []mygoRecoveryEntry{
		{ID: "good", Path: note, Stamp: mygoRecoveryStamp{ModTime: stamp.Mod, Size: stamp.Size}},
		{ID: "untitled", Name: "Untitled", Stamp: mygoRecoveryStamp{Size: 4}},
		{ID: "stale", Path: other, Stamp: mygoRecoveryStamp{ModTime: otherStamp.Mod, Size: otherStamp.Size + 1}},
		{ID: "badtext", Path: badText, Stamp: mygoRecoveryStamp{ModTime: badStamp.Mod, Size: badStamp.Size}},
		{ID: "../escape", Path: note, Stamp: mygoRecoveryStamp{ModTime: stamp.Mod, Size: stamp.Size}},
	}, map[string][]byte{
		"good":     []byte("draft\n"),
		"untitled": []byte("untitled draft"),
		"stale":    []byte("stale draft\n"),
		"badtext":  []byte{0xff, 0xfe},
	})

	store, err := recovery.New(filepath.Join(userData, "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	n, err := importLegacyRecovery(userData, store)
	if err != nil || n != 1 {
		t.Fatalf("import = %d, %v; want 1, nil", n, err)
	}
	text, entry, ok := store.Load(recovery.Key(note))
	if !ok || string(text) != "draft\n" {
		t.Fatalf("imported copy = %q ok=%v, want draft", text, ok)
	}
	if entry.Path != note || entry.Size != stamp.Size || entry.Mod != stamp.Mod {
		t.Fatalf("imported entry = %+v, want path/size/mod of %s", entry, note)
	}
	if _, _, ok := store.Load(recovery.Key(other)); ok {
		t.Fatal("stale copy was imported")
	}
	if _, _, ok := store.Load(recovery.Key(badText)); ok {
		t.Fatal("invalid UTF-8 copy was imported")
	}
	if _, err := os.Stat(filepath.Join(session, "good")); err != nil {
		t.Fatalf("source copy was removed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(userData, recoveryImportMarker)); err != nil {
		t.Fatalf("import marker missing: %v", err)
	}
	if n, err := importLegacyRecovery(userData, store); err != nil || n != 0 {
		t.Fatalf("second import = %d, %v; want 0, nil", n, err)
	}
}

func TestImportLegacyRecoveryLegacyStoreAndExistingWins(t *testing.T) {
	userData := t.TempDir()
	dir := t.TempDir()
	newer := filepath.Join(dir, "newer.md")
	writeTestFile(t, newer, "saved\n")
	stamp := recovery.StampOf(newer)
	older := filepath.Join(dir, "older.md")
	writeTestFile(t, older, "old saved\n")
	oldStamp := recovery.StampOf(older)
	older2 := filepath.Join(dir, "older2.md")
	writeTestFile(t, older2, "old saved 2\n")
	oldStamp2 := recovery.StampOf(older2)

	store, err := recovery.New(filepath.Join(userData, "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Save(recovery.Key(newer), []byte("current draft\n"), recovery.Entry{Path: newer, Size: stamp.Size, Mod: stamp.Mod}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"recovery.legacy", "recovery.legacy.2"} {
		legacy, err := recovery.New(filepath.Join(userData, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := legacy.Save(recovery.Key(newer), []byte("older draft\n"), recovery.Entry{Path: newer, Size: stamp.Size, Mod: stamp.Mod, SavedAt: time.Now().UnixNano()}); err != nil {
			t.Fatal(err)
		}
		if err := legacy.Save(recovery.Key(older), []byte("legacy draft\n"), recovery.Entry{Path: older, Size: oldStamp.Size, Mod: oldStamp.Mod}); err != nil {
			t.Fatal(err)
		}
		if name == "recovery.legacy.2" {
			if err := legacy.Save(recovery.Key(older2), []byte("legacy draft 2\n"), recovery.Entry{Path: older2, Size: oldStamp2.Size, Mod: oldStamp2.Mod}); err != nil {
				t.Fatal(err)
			}
		}
	}

	n, err := importLegacyRecovery(userData, store)
	if err != nil || n != 2 {
		t.Fatalf("import = %d, %v; want 2, nil", n, err)
	}
	if text, _, _ := store.Load(recovery.Key(newer)); string(text) != "current draft\n" {
		t.Fatalf("existing destination copy overwritten: %q", text)
	}
	if text, _, ok := store.Load(recovery.Key(older)); !ok || string(text) != "legacy draft\n" {
		t.Fatalf("legacy copy = %q ok=%v", text, ok)
	}
	if text, _, ok := store.Load(recovery.Key(older2)); !ok || string(text) != "legacy draft 2\n" {
		t.Fatalf("second legacy store copy = %q ok=%v", text, ok)
	}
}

func TestImportLegacyRecoverySkipsMalformedSessions(t *testing.T) {
	userData := t.TempDir()
	root := filepath.Join(userData, "Recovery", mygoRecoveryKind, "bad")
	if err := os.MkdirAll(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "index.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := recovery.New(filepath.Join(userData, "recovery"))
	if err != nil {
		t.Fatal(err)
	}
	if n, err := importLegacyRecovery(userData, store); err != nil || n != 0 {
		t.Fatalf("malformed session import = %d, %v; want 0, nil", n, err)
	}
	if _, err := os.Stat(filepath.Join(userData, recoveryImportMarker)); err != nil {
		t.Fatalf("import marker missing after safe skip: %v", err)
	}
}
