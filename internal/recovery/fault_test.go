package recovery

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/editor"
)

// faultStore is a copyStore whose Save and Remove can fail on demand, with no
// filesystem or timer involved: updateCopy is called directly.
type faultStore struct {
	saveErr, removeErr error
	saves, removes     int
	saved              bool
	text               []byte
}

func (f *faultStore) Save(_ string, text []byte, _ Entry) error {
	f.saves++
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved, f.text = true, append([]byte(nil), text...)
	return nil
}

func (f *faultStore) Remove(string) error {
	f.removes++
	if f.removeErr != nil {
		return f.removeErr
	}
	f.saved = false
	return nil
}

// A failed copy write is reported for that tick and retried on the next one,
// with the version recorded only for the text that was actually written.
func TestKeeperRetriesFailedWrite(t *testing.T) {
	buf, path, key := testDoc(t)
	diskFull := errors.New("disk full")
	store := &faultStore{saveErr: diskFull}
	k := newKeeper(store, key, buf, path)
	k.quiet, k.maxWait = 0, 0
	now := time.Unix(1000, 0)
	var lastWrite time.Time

	if err := k.updateCopy(now, now, &lastWrite); !errors.Is(err, diskFull) {
		t.Fatalf("updateCopy error %v, want the store's failure", err)
	}
	if store.saved || k.wrote || k.writtenVersion != 0 {
		t.Fatalf("a failed write left saved=%v wrote=%v version=%d", store.saved, k.wrote, k.writtenVersion)
	}

	store.saveErr = nil
	if err := k.updateCopy(now.Add(time.Second), now, &lastWrite); err != nil {
		t.Fatalf("the retry failed: %v", err)
	}
	if !store.saved || string(store.text) != "draft saved" {
		t.Fatalf("the retry wrote %q, want the buffer", store.text)
	}
	if !k.wrote || k.writtenVersion != buf.Version() {
		t.Fatalf("a successful write recorded wrote=%v version=%d, want %d", k.wrote, k.writtenVersion, buf.Version())
	}
	if got := store.saves; got != 2 {
		t.Fatalf("%d write attempts, want 2", got)
	}

	if err := k.updateCopy(now.Add(2*time.Second), now, &lastWrite); err != nil {
		t.Fatal(err)
	}
	if got := store.saves; got != 2 {
		t.Fatalf("an unchanged version was written again: %d attempts", got)
	}
}

// A failed removal while clearing a saved copy is retried, and the keeper does
// not pretend the copy is gone.
func TestKeeperRetriesFailedClear(t *testing.T) {
	buf, path, key := testDoc(t)
	store := &faultStore{}
	k := newKeeper(store, key, buf, path)
	k.quiet, k.maxWait = 0, 0
	now := time.Unix(1000, 0)
	var lastWrite time.Time

	if err := k.updateCopy(now, now, &lastWrite); err != nil {
		t.Fatal(err)
	}
	if !store.saved || !k.wrote {
		t.Fatal("the first tick did not write a copy")
	}

	busy := errors.New("copy is busy")
	buf.MarkSaved()
	store.removeErr = busy
	if err := k.updateCopy(now.Add(time.Second), now, &lastWrite); !errors.Is(err, busy) {
		t.Fatalf("clear error %v, want the store's failure", err)
	}
	if !store.saved || !k.wrote {
		t.Fatal("a failed clear made the keeper think the copy was gone")
	}

	store.removeErr = nil
	if err := k.updateCopy(now.Add(2*time.Second), now, &lastWrite); err != nil {
		t.Fatal(err)
	}
	if store.saved || k.wrote {
		t.Fatalf("the retry left saved=%v wrote=%v", store.saved, k.wrote)
	}
	if got := store.removes; got != 2 {
		t.Fatalf("%d removal attempts, want 2", got)
	}
}

// A store whose directory disappeared fails its write instead of panicking or
// leaving a copy behind.
func TestStoreWriteFailureLeavesNoCopy(t *testing.T) {
	s, dir := tempStore(t)
	key := Key("/tmp/note.md")
	if err := os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	if err := s.Save(key, []byte("draft"), Entry{Path: "/tmp/note.md"}); err == nil {
		t.Fatal("a write into a removed directory succeeded")
	}
	if _, _, ok := s.Load(key); ok {
		t.Fatal("a failed write left a loadable copy")
	}
}

// A copy whose file is corrupt is ignored, and the buffer keeps the saved
// text rather than a decoded zero value.
func TestRestoreIgnoresCorruptCopy(t *testing.T) {
	s, dir := tempStore(t)
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	key := Key(path)
	if err := os.WriteFile(filepath.Join(dir, key+".json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("saved")
	if Restore(s, key, buf, path) {
		t.Fatal("a corrupt copy restored")
	}
	if got := buf.String(); got != "saved" {
		t.Fatalf("buffer %q after a corrupt copy", got)
	}
}

// A copy is stale when the file's size matches but its modification time does
// not: the restore leaves the other writer's bytes alone.
func TestRestoreRefusesStaleModTime(t *testing.T) {
	s, _ := tempStore(t)
	path := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(path, []byte("saved"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := time.Unix(2000, 0)
	if err := os.Chtimes(path, before, before); err != nil {
		t.Fatal(err)
	}
	st := StampOf(path)
	key := Key(path)
	if err := s.Save(key, []byte("draft"), Entry{Path: path, Size: st.Size, Mod: st.Mod}); err != nil {
		t.Fatal(err)
	}

	// Same length, different bytes and a newer timestamp: the stamp check
	// refuses the draft even though the size alone would match.
	if err := os.WriteFile(path, []byte("other"), 0o644); err != nil {
		t.Fatal(err)
	}
	after := time.Unix(3000, 0)
	if err := os.Chtimes(path, after, after); err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("other")
	if Restore(s, key, buf, path) {
		t.Fatal("a stale copy restored over a changed file")
	}
	if got := buf.String(); got != "other" {
		t.Fatalf("buffer %q, want the file's text", got)
	}
}
