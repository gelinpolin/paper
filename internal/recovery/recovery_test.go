package recovery

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/editor"
)

func tempStore(t *testing.T) (*Store, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "recovery")
	s, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s, dir
}

func TestStoreRoundTrip(t *testing.T) {
	s, dir := tempStore(t)
	key := Key("/tmp/note.md")
	if err := s.Save(key, []byte("draft"), Entry{Path: "/tmp/note.md", Size: 3, Mod: 7}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, key+".json"))
	if err != nil {
		t.Fatal(err)
	}
	// Windows does not preserve POSIX file and directory permission bits.
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm != 0o600 {
			t.Fatalf("mode %o, want 600", perm)
		}
		if di, err := os.Stat(dir); err != nil || di.Mode().Perm() != 0o700 {
			t.Fatalf("dir mode %v %v", di, err)
		}
	}
	text, entry, ok := s.Load(key)
	if !ok || string(text) != "draft" || entry.Size != 3 || entry.Path != "/tmp/note.md" {
		t.Fatalf("loaded %q %+v %v", text, entry, ok)
	}
	if err := s.Remove(key); err != nil {
		t.Fatal(err)
	}
	if _, _, ok := s.Load(key); ok {
		t.Fatal("removed copy still loads")
	}
}

func TestMatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := StampOf(path)
	entry := Entry{Path: path, Size: st.Size, Mod: st.Mod}
	if !Matches(entry, path) {
		t.Fatal("a fresh stamp does not match")
	}
	if err := os.WriteFile(path, []byte("one two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if Matches(entry, path) {
		t.Fatal("a changed file still matches")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if Matches(entry, path) {
		t.Fatal("a missing file still matches")
	}
}

func TestRestore(t *testing.T) {
	s, _ := tempStore(t)
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	st := StampOf(path)
	key := Key(path)
	buf := editor.NewBuffer("saved")
	if err := s.Save(key, []byte("draft"), Entry{Path: path, Size: st.Size, Mod: st.Mod}); err != nil {
		t.Fatal(err)
	}
	if !Restore(s, key, buf, path) {
		t.Fatal("a matching copy did not restore")
	}
	if got := buf.String(); got != "draft" {
		t.Fatalf("restored %q", got)
	}
	if !buf.Modified() {
		t.Fatal("a restored copy is not an unsaved edit")
	}

	// A file that changed is not overwritten by the stale draft.
	if err := os.WriteFile(path, []byte("changed elsewhere"), 0o644); err != nil {
		t.Fatal(err)
	}
	buf2 := editor.NewBuffer("changed elsewhere")
	if Restore(s, key, buf2, path) {
		t.Fatal("a stale copy restored over a changed file")
	}
	if got := buf2.String(); got != "changed elsewhere" {
		t.Fatalf("buffer %q", got)
	}
}

func TestKeeperWritesAndClears(t *testing.T) {
	s, _ := tempStore(t)
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("saved")
	buf.Edit(editor.Edit{Start: 0, End: 0, Text: "draft "})
	key := Key(path)
	k := NewKeeper(s, key, buf, path)
	k.tick, k.quiet, k.maxWait = 5*time.Millisecond, 10*time.Millisecond, 100*time.Millisecond
	k.Start()
	defer k.Stop()

	waitFor(t, func() bool {
		text, _, ok := s.Load(key)
		return ok && string(text) == "draft saved"
	}, "a copy of the edit")

	// The user's file was never written by the keeper.
	if got, err := os.ReadFile(path); err != nil || string(got) != "saved" {
		t.Fatalf("file %q %v", got, err)
	}

	buf.MarkSaved()
	waitFor(t, func() bool {
		_, _, ok := s.Load(key)
		return !ok
	}, "the copy to be cleared once the buffer is saved")

	// Clearing the copy never writes the user's file: its bytes are still
	// the ones on disk, not the recovered draft.
	if got, err := os.ReadFile(path); err != nil || string(got) != "saved" {
		t.Fatalf("file after clearing the copy %q %v", got, err)
	}
}

func waitFor(t *testing.T, ok func() bool, what string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if ok() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for %s", what)
}
