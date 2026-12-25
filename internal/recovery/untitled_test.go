package recovery

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui/editor"
)

func shortUntitledKeeper(store copyStore, key, name string, buf *editor.Buffer) *Keeper {
	k := newKeeper(store, key, buf, "")
	k.untitled = true
	k.name = name
	k.tick, k.quiet, k.maxWait = time.Millisecond, 0, time.Millisecond
	return k
}

func snapshotString(t *testing.T, buf *editor.Buffer) string {
	t.Helper()
	var b bytes.Buffer
	if _, err := buf.Snapshot().WriteTo(&b); err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func TestUntitledKeyHelpers(t *testing.T) {
	k1, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	k2, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	if !IsUntitledKey(k1) || !IsUntitledKey(k2) {
		t.Fatalf("generated keys are not untitled keys: %q %q", k1, k2)
	}
	if k1 == k2 {
		t.Fatalf("two generated untitled keys collided: %q", k1)
	}
	for _, bad := range []string{Key("/tmp/note.md"), "untitled-", "untitled-xyz", "untitled-" + strings.Repeat("a", 15), "untitled-" + strings.Repeat("z", 16)} {
		if IsUntitledKey(bad) {
			t.Fatalf("IsUntitledKey(%q) = true", bad)
		}
	}
	if !IsUntitledKey("untitled-0123456789abcdef") {
		t.Fatal("well-formed untitled key rejected")
	}

	for _, ok := range [][]byte{[]byte("a"), []byte("中文\r\n第二行\r\nthird\n"), bytes.Repeat([]byte("a"), MaxUntitledBytes)} {
		if !ValidUntitledDraft(ok) {
			t.Fatalf("ValidUntitledDraft(%d bytes) = false", len(ok))
		}
	}
	for _, bad := range [][]byte{nil, {}, []byte{0xff, 0xfe, 'a'}, []byte("a\x00b"), bytes.Repeat([]byte("a"), MaxUntitledBytes+1)} {
		if ValidUntitledDraft(bad) {
			t.Fatalf("ValidUntitledDraft(%d bytes) = true", len(bad))
		}
	}
}

func TestUntitledKeeperWritesExactBytesAndClears(t *testing.T) {
	s, _ := tempStore(t)
	key, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	const text = "第一行\r\nsecond\r\nthird\nlast 中文"
	buf := editor.NewBuffer("")
	buf.Set(text)
	if got := snapshotString(t, buf); got != text {
		t.Fatalf("buffer snapshot = %q, want exact input", got)
	}
	k := NewUntitledKeeper(s, key, "Untitled", buf)
	k.tick, k.quiet, k.maxWait = time.Millisecond, 0, time.Millisecond
	k.Start()
	defer k.Stop()

	waitFor(t, func() bool {
		got, entry, ok := s.Load(key)
		return ok && bytes.Equal(got, []byte(text)) && entry.Path == "" && entry.Name == "Untitled" && entry.SavedAt != 0
	}, "untitled draft copy")

	// Marking the buffer saved (what a save does) clears the copy; no user
	// file is ever involved.
	buf.MarkSaved()
	waitFor(t, func() bool {
		_, _, ok := s.Load(key)
		return !ok
	}, "the untitled copy to clear once saved")

	// A restored draft can hold an existing sidecar before this keeper writes
	// one. Returning to the saved baseline must still clear that sidecar.
	buf2 := editor.NewBuffer("")
	buf2.Set("restored draft")
	if err := s.Save(key, []byte("restored draft"), Entry{Name: "Untitled", SavedAt: time.Now().UnixNano()}); err != nil {
		t.Fatal(err)
	}
	k2 := NewUntitledKeeper(s, key, "Untitled", buf2)
	k2.tick, k2.quiet, k2.maxWait = time.Millisecond, 0, time.Millisecond
	k2.NoteExistingCopy()
	k2.Start()
	defer k2.Stop()
	buf2.MarkSaved()
	waitFor(t, func() bool {
		_, _, ok := s.Load(key)
		return !ok
	}, "a pre-existing untitled copy to clear")
}

func TestUntitledKeeperSkipsEmptyUnmodifiedTabs(t *testing.T) {
	s, _ := tempStore(t)
	key, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("")
	k := NewUntitledKeeper(s, key, "Untitled", buf)
	k.tick, k.quiet, k.maxWait = time.Millisecond, 0, time.Millisecond
	k.Start()
	time.Sleep(25 * time.Millisecond)
	k.Stop()
	if _, _, ok := s.Load(key); ok {
		t.Fatal("an untouched empty untitled tab wrote a recovery copy")
	}
}

func TestUntitledKeeperRejectsInvalidAndOversizedDrafts(t *testing.T) {
	store := &faultStore{}
	key, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("")
	k := shortUntitledKeeper(store, key, "Untitled", buf)
	now := time.Unix(1000, 0)
	var lastWrite time.Time

	cases := []struct {
		name string
		text string
	}{
		{"nul", "a\x00b"},
		{"invalid utf-8", string([]byte{0xff, 0xfe, 'a'})},
		{"oversized", strings.Repeat("a", MaxUntitledBytes+1)},
	}
	for i, tc := range cases {
		buf.Set(tc.text)
		if err := k.updateCopy(now.Add(time.Duration(i+1)*time.Second), now, &lastWrite); err != nil {
			t.Fatalf("%s: updateCopy error: %v", tc.name, err)
		}
		if store.saved || store.saves != 0 || k.wrote {
			t.Fatalf("%s: wrote a sidecar (saved=%v saves=%d wrote=%v)", tc.name, store.saved, store.saves, k.wrote)
		}
	}

	buf.Set("有效\r\n")
	if err := k.updateCopy(now.Add(time.Minute), now, &lastWrite); err != nil {
		t.Fatal(err)
	}
	if !store.saved || store.text == nil || string(store.text) != "有效\r\n" {
		t.Fatalf("valid draft after rejected ones wrote %q (saved=%v)", store.text, store.saved)
	}
	if !k.wrote || k.writtenVersion != buf.Version() {
		t.Fatalf("valid draft recorded wrote=%v version=%d", k.wrote, k.writtenVersion)
	}
}

func TestStoreUntitledEntryCompatibilityAndCorruptSkip(t *testing.T) {
	s, dir := tempStore(t)
	key, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Save(key, []byte("草稿\r\n"), Entry{Name: "Untitled 2", SavedAt: 42}); err != nil {
		t.Fatal(err)
	}
	text, entry, ok := s.Load(key)
	if !ok || string(text) != "草稿\r\n" || entry.Path != "" || entry.Name != "Untitled 2" || entry.SavedAt != 42 {
		t.Fatalf("untitled round trip = %q %+v ok=%v", text, entry, ok)
	}

	// A sidecar written before Entry gained Name (a file-backed copy) still
	// decodes, and missing Name decodes as empty.
	oldKey := Key("/tmp/old.md")
	oldJSON := `{"path":"/tmp/old.md","size":1,"mod":2,"savedAt":3,"text":"b2xk"}`
	if err := os.WriteFile(filepath.Join(dir, oldKey+".json"), []byte(oldJSON), 0o600); err != nil {
		t.Fatal(err)
	}
	oldText, oldEntry, ok := s.Load(oldKey)
	if !ok || string(oldText) != "old" || oldEntry.Path != "/tmp/old.md" || oldEntry.Name != "" {
		t.Fatalf("legacy entry = %q %+v ok=%v", oldText, oldEntry, ok)
	}

	// Malformed and hidden files are skipped by All so one damaged sidecar
	// cannot hide the others.
	if err := os.WriteFile(filepath.Join(dir, "untitled-bad.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".rec-hidden.json"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	copies, err := s.All()
	if err != nil {
		t.Fatal(err)
	}
	if len(copies) != 2 {
		t.Fatalf("All returned %d copies, want the two valid ones: %+v", len(copies), copies)
	}
}

// When a stored untitled draft becomes unstorable (oversized, NUL or invalid
// UTF-8), the keeper removes the earlier valid copy so a crash cannot restore
// stale content; a later valid edit restores recoverability, and an untouched
// empty buffer still clears the copy.
func TestUntitledKeeperRemovesStaleCopyForUnstorableDrafts(t *testing.T) {
	s, _ := tempStore(t)
	key, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	buf := editor.NewBuffer("")
	k := NewUntitledKeeper(s, key, "Untitled", buf)
	k.tick, k.quiet, k.maxWait = time.Millisecond, 0, time.Millisecond
	k.Start()
	defer k.Stop()

	buf.Set("valid draft\r\n")
	waitFor(t, func() bool {
		text, _, ok := s.Load(key)
		return ok && string(text) == "valid draft\r\n"
	}, "initial valid untitled copy")

	cases := []struct {
		name string
		text string
	}{
		{"oversized", strings.Repeat("a", MaxUntitledBytes+1)},
		{"nul", "a\x00b"},
		{"invalid utf-8", string([]byte{0xff, 0xfe, 'a'})},
	}
	for _, tc := range cases {
		buf.Set(tc.text)
		waitFor(t, func() bool {
			_, _, ok := s.Load(key)
			return !ok
		}, "stale copy removal for "+tc.name)

		valid := "valid after " + tc.name + "\r\n"
		buf.Set(valid)
		waitFor(t, func() bool {
			text, _, ok := s.Load(key)
			return ok && string(text) == valid
		}, "recovery after valid "+tc.name)
	}

	// Clearing to the empty saved baseline removes the copy, then a valid edit
	// writes a fresh one, and one last unstorable edit removes it again.
	buf.Set("")
	waitFor(t, func() bool {
		_, _, ok := s.Load(key)
		return !ok
	}, "copy cleared for empty baseline")
	buf.Set("fresh valid")
	waitFor(t, func() bool {
		text, _, ok := s.Load(key)
		return ok && string(text) == "fresh valid"
	}, "fresh copy after empty baseline")
	buf.Set("a\x00b")
	waitFor(t, func() bool {
		_, _, ok := s.Load(key)
		return !ok
	}, "final stale copy removal")
}

// A draft of exactly MaxUntitledBytes is still stored and read back intact.
func TestUntitledKeeperExactMaxDraftRoundTrips(t *testing.T) {
	s, _ := tempStore(t)
	key, err := NewUntitledKey()
	if err != nil {
		t.Fatal(err)
	}
	const size = MaxUntitledBytes
	text := strings.Repeat("b", size)
	buf := editor.NewBuffer("")
	buf.Set(text)
	k := NewUntitledKeeper(s, key, "Untitled", buf)
	k.tick, k.quiet, k.maxWait = time.Millisecond, 0, time.Millisecond
	k.Start()
	defer k.Stop()
	waitFor(t, func() bool {
		got, entry, ok := s.Load(key)
		return ok && len(got) == size && bytes.Equal(got, []byte(text)) && entry.Name == "Untitled" && entry.Path == ""
	}, "exact MaxUntitledBytes copy")
}
