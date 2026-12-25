// Package recovery keeps a sidecar copy of unsaved edits.
//
// It never writes the user's file: the copy lives in the app's own directory,
// and only a save by the user writes the document. A copy is restored only when
// the file it was made from still has the same size and modification time, so
// an edit made in another program is never overwritten by a stale draft.
package recovery

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui/editor"
)

// untitledKeyPrefix distinguishes sidecars for untitled (no-path) drafts from
// the hex keys of file-backed documents in the same store directory.
const untitledKeyPrefix = "untitled-"

// MaxUntitledBytes caps an untitled draft sidecar. Untitled drafts have no
// file on disk to compare against, so they are bounded to keep the recovery
// store small and reject oversized or accidental binary content safely.
// Larger drafts need an explicit Save As to be protected.
const MaxUntitledBytes = 1 << 20

// Entry is what a copy remembers of the file it was made from. For an
// untitled draft Path is empty, Name is its display name, and Size/Mod are
// zero; older sidecars simply leave Name empty, which decodes compatibly.
type Entry struct {
	Path    string `json:"path"`
	Name    string `json:"name,omitempty"`
	Size    int64  `json:"size"`
	Mod     int64  `json:"mod"`     // UnixNano
	SavedAt int64  `json:"savedAt"` // UnixNano
}

type record struct {
	Entry
	Text []byte `json:"text"`
}

// Store is a directory of copies, one file per document.
type Store struct{ dir string }

// New makes the directory private to the user, creating it if needed.
func New(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	return &Store{dir: dir}, nil
}

// Key names a document's copy: stable for the absolute path, short, and free of
// the path's own characters.
func Key(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	sum := sha256.Sum256([]byte(path))
	return hex.EncodeToString(sum[:8])
}

// NewUntitledKey returns a fresh, stable key for an untitled draft. The key is
// kept by the tab and sidecar across updates and restarts so it never collides
// with file-backed keys or with another untitled draft.
func NewUntitledKey() (string, error) {
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return untitledKeyPrefix + hex.EncodeToString(b[:]), nil
}

// IsUntitledKey reports whether key is a well-formed untitled draft key.
func IsUntitledKey(key string) bool {
	if !strings.HasPrefix(key, untitledKeyPrefix) {
		return false
	}
	rest := key[len(untitledKeyPrefix):]
	if len(rest) != 16 {
		return false
	}
	_, err := hex.DecodeString(rest)
	return err == nil
}

// ValidUntitledDraft reports whether text may be stored or restored as an
// untitled draft: non-empty, bounded, valid UTF-8 and free of NUL bytes.
func ValidUntitledDraft(text []byte) bool {
	if len(text) == 0 || len(text) > MaxUntitledBytes {
		return false
	}
	return utf8.Valid(text) && bytes.IndexByte(text, 0) < 0
}

// Stamp is a file's size and modification time.
type Stamp struct {
	Size   int64
	Mod    int64
	Exists bool
}

// StampOf reads the file's stamp.
func StampOf(path string) Stamp {
	info, err := os.Stat(path)
	if err != nil {
		return Stamp{}
	}
	return Stamp{Size: info.Size(), Mod: info.ModTime().UnixNano(), Exists: true}
}

// Matches reports whether the file still is the one the entry was made from.
func Matches(e Entry, path string) bool {
	s := StampOf(path)
	return s.Exists && s.Size == e.Size && s.Mod == e.Mod
}

func (s *Store) file(key string) string { return filepath.Join(s.dir, key+".json") }

// Save writes a copy atomically, with mode 0600.
func (s *Store) Save(key string, text []byte, e Entry) error {
	data, err := json.Marshal(record{Entry: e, Text: text})
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".rec-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(name, s.file(key))
}

// Load reads a copy, if there is one.
func (s *Store) Load(key string) ([]byte, Entry, bool) {
	data, err := os.ReadFile(s.file(key))
	if err != nil {
		return nil, Entry{}, false
	}
	var rec record
	if json.Unmarshal(data, &rec) != nil {
		return nil, Entry{}, false
	}
	return rec.Text, rec.Entry, true
}

// Remove deletes a copy, if there is one.
func (s *Store) Remove(key string) error {
	err := os.Remove(s.file(key))
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// Copy is one stored sidecar copy: its key, metadata and text.
type Copy struct {
	Key   string
	Entry Entry
	Text  []byte
}

// All returns every well-formed copy in the store, sorted by key. Malformed
// or foreign files are skipped so one damaged sidecar cannot hide the others.
func (s *Store) All() ([]Copy, error) {
	items, err := os.ReadDir(s.dir)
	if err != nil {
		return nil, err
	}
	var out []Copy
	for _, item := range items {
		name := item.Name()
		if item.IsDir() || !strings.HasSuffix(name, ".json") || strings.HasPrefix(name, ".") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.dir, name))
		if err != nil {
			continue
		}
		var rec record
		if json.Unmarshal(data, &rec) != nil {
			continue
		}
		out = append(out, Copy{
			Key:   strings.TrimSuffix(name, ".json"),
			Entry: rec.Entry,
			Text:  rec.Text,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out, nil
}

// Restore loads a copy into the buffer as an unsaved edit, when the file is
// still the one it was made from. It reports whether it restored anything.
func Restore(s *Store, key string, buf *editor.Buffer, path string) bool {
	text, entry, ok := s.Load(key)
	if !ok || !Matches(entry, path) {
		return false
	}
	buf.Set(string(text))
	return true
}

// copyStore is the part of Store the keeper needs. Tests interpose on it to
// hold a write open while Discard runs; nothing else uses it.
type copyStore interface {
	Save(key string, text []byte, e Entry) error
	Remove(key string) error
}

// Keeper writes a copy while the buffer holds unsaved edits.
type Keeper struct {
	store    copyStore
	key      string
	buf      *editor.Buffer
	path     string
	name     string
	untitled bool

	tick, quiet, maxWait time.Duration
	onError              func(error)

	// mu guards wrote and writtenVersion, and the write/remove sequence. A
	// Discard therefore waits for an in-flight write and never races it.
	mu             sync.Mutex
	wrote          bool
	writtenVersion uint64

	stop, done chan struct{}
	// life guards started and stopped; stopOnce and doneOnce make Stop safe
	// to call more than once and before Start.
	life     sync.Mutex
	started  bool
	stopped  bool
	stopOnce sync.Once
	doneOnce sync.Once
}

// NewKeeper writes a copy of buf, whose file is path, into store under key.
func NewKeeper(store *Store, key string, buf *editor.Buffer, path string) *Keeper {
	return newKeeper(store, key, buf, path)
}

// NewUntitledKeeper writes a copy of an untitled draft buffer into store under
// key, remembering its display name. Unlike a file-backed keeper it needs no
// file on disk, but it only stores valid, bounded drafts.
func NewUntitledKeeper(store *Store, key, name string, buf *editor.Buffer) *Keeper {
	k := newKeeper(store, key, buf, "")
	k.untitled = true
	k.name = name
	return k
}

// newKeeper is NewKeeper with only the store operations the keeper uses, so a
// test can interpose on them.
func newKeeper(store copyStore, key string, buf *editor.Buffer, path string) *Keeper {
	return &Keeper{
		store: store, key: key, buf: buf, path: path,
		tick: 200 * time.Millisecond, quiet: time.Second, maxWait: 5 * time.Second,
		stop: make(chan struct{}), done: make(chan struct{}),
	}
}

// OnError sets what reports a failed write, for a status line. Set it before
// Start. The callback runs on the keeper goroutine; a caller that touches UI
// state must marshal to the main thread (main.go uses Window.Update).
func (k *Keeper) OnError(fn func(error)) {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.onError = fn
}

// Start runs the keeper until Stop. A second Start, or a Start after Stop,
// does nothing.
func (k *Keeper) Start() {
	k.life.Lock()
	if k.started || k.stopped {
		k.life.Unlock()
		return
	}
	k.started = true
	k.life.Unlock()
	go k.run()
}

// Stop ends the keeper and waits for it to return, so no write happens after
// Stop returns. It is safe to call more than once, concurrently, and before
// Start.
func (k *Keeper) Stop() {
	k.life.Lock()
	k.stopped = true
	started := k.started
	k.life.Unlock()

	k.stopOnce.Do(func() { close(k.stop) })
	if !started {
		// No keeper goroutine will close done.
		k.doneOnce.Do(func() { close(k.done) })
	}
	<-k.done
}

// NoteExistingCopy tells the keeper that a copy already exists in the store,
// as it does for a restored draft. The keeper then clears that copy when the
// buffer returns to its saved baseline, even if this keeper has not written
// one itself yet.
func (k *Keeper) NoteExistingCopy() {
	k.mu.Lock()
	defer k.mu.Unlock()
	k.wrote = true
}

// Discard deletes the copy, as a successful save does. It waits for an
// in-flight write to finish and stops the keeper from writing the saved
// version again.
func (k *Keeper) Discard() {
	k.mu.Lock()
	defer k.mu.Unlock()
	if err := k.store.Remove(k.key); err == nil {
		k.wrote = false
	}
	k.writtenVersion = k.buf.Version()
}

func (k *Keeper) run() {
	defer close(k.done)
	t := time.NewTicker(k.tick)
	defer t.Stop()
	var lastVersion uint64
	var lastChange, lastWrite time.Time
	for {
		select {
		case <-k.stop:
			return
		case now := <-t.C:
			v := k.buf.Version()
			if v != lastVersion {
				lastVersion, lastChange = v, now
			}
			k.mu.Lock()
			err := k.updateCopy(now, lastChange, &lastWrite)
			k.mu.Unlock()
			if err != nil {
				k.report(err)
			}
		}
	}
}

// updateCopy writes or clears the copy when this tick calls for it. The keeper's
// mutex is held for the whole decision and the write, so a concurrent Discard
// either finishes before the write starts or waits for it to finish; the
// version is read under the same lock, so a saved version is never rewritten.
func (k *Keeper) updateCopy(now time.Time, lastChange time.Time, lastWrite *time.Time) error {
	v := k.buf.Version()
	if !k.buf.Modified() {
		if !k.wrote {
			return nil
		}
		if err := k.store.Remove(k.key); err != nil {
			return err
		}
		k.wrote = false
		return nil
	}
	if v == k.writtenVersion {
		return nil
	}
	if k.untitled {
		return k.updateUntitled(now, lastChange, lastWrite, v)
	}
	if now.Sub(lastChange) < k.quiet && now.Sub(*lastWrite) < k.maxWait {
		return nil
	}
	snap := k.buf.Snapshot()
	var b bytes.Buffer
	if _, err := snap.WriteTo(&b); err != nil {
		return err
	}
	st := StampOf(k.path)
	if !st.Exists {
		return nil
	}
	entry := Entry{Path: k.path, Size: st.Size, Mod: st.Mod, SavedAt: now.UnixNano()}
	if err := k.store.Save(k.key, b.Bytes(), entry); err != nil {
		return err
	}
	// Record the version of the text actually written, in case an edit
	// landed between the checks above and the snapshot.
	k.writtenVersion, k.wrote, *lastWrite = snap.Version(), true, now
	return nil
}

// updateUntitled writes an untitled draft's copy, or removes any existing copy
// on the next tick when the live draft becomes unstorable, so a crash/restart
// after that tick cannot restore stale earlier content (a crash during the
// ≤200 ms tick window may still restore the previous copy). Removal is not
// debounced; valid writes keep the usual quiet/maxWait debounce.
func (k *Keeper) updateUntitled(now time.Time, lastChange time.Time, lastWrite *time.Time, v uint64) error {
	if k.buf.Len() > MaxUntitledBytes {
		// Normalized length never exceeds raw bytes, so this is certainly
		// over the cap; skip snapshotting a huge buffer just to reject it.
		return k.clearUntitled(v)
	}
	snap := k.buf.Snapshot()
	var b bytes.Buffer
	if _, err := snap.WriteTo(&b); err != nil {
		return err
	}
	if !ValidUntitledDraft(b.Bytes()) {
		return k.clearUntitled(snap.Version())
	}
	if now.Sub(lastChange) < k.quiet && now.Sub(*lastWrite) < k.maxWait {
		return nil
	}
	entry := Entry{Name: k.name, SavedAt: now.UnixNano()}
	if err := k.store.Save(k.key, b.Bytes(), entry); err != nil {
		return err
	}
	k.writtenVersion, k.wrote, *lastWrite = snap.Version(), true, now
	return nil
}

// clearUntitled removes any untitled sidecar and records version so an
// unchanged unstorable buffer is not re-read (or removed) on every tick.
func (k *Keeper) clearUntitled(version uint64) error {
	if err := k.store.Remove(k.key); err != nil {
		return err
	}
	k.wrote = false
	k.writtenVersion = version
	return nil
}

func (k *Keeper) report(err error) {
	k.mu.Lock()
	fn := k.onError
	k.mu.Unlock()
	if fn != nil {
		fn(err)
	}
}
