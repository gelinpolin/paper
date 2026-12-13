// Package recovery keeps a sidecar copy of unsaved edits.
//
// It never writes the user's file: the copy lives in the app's own directory,
// and only a save by the user writes the document. A copy is restored only when
// the file it was made from still has the same size and modification time, so
// an edit made in another program is never overwritten by a stale draft.
package recovery

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui/editor"
)

// Entry is what a copy remembers of the file it was made from.
type Entry struct {
	Path    string `json:"path"`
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

// Keeper writes a copy while the buffer holds unsaved edits.
type Keeper struct {
	store *Store
	key   string
	buf   *editor.Buffer
	path  string

	tick, quiet, maxWait time.Duration
	onError              func(error)

	stop, done     chan struct{}
	wrote          bool
	writtenVersion uint64
}

// NewKeeper writes a copy of buf, whose file is path, into store under key.
func NewKeeper(store *Store, key string, buf *editor.Buffer, path string) *Keeper {
	return &Keeper{
		store: store, key: key, buf: buf, path: path,
		tick: 200 * time.Millisecond, quiet: time.Second, maxWait: 5 * time.Second,
		stop: make(chan struct{}), done: make(chan struct{}),
	}
}

// OnError reports a failed write, for a status line.
func (k *Keeper) OnError(fn func(error)) { k.onError = fn }

// Start runs the keeper until Stop.
func (k *Keeper) Start() { go k.run() }

// Stop ends the keeper and waits for it.
func (k *Keeper) Stop() {
	select {
	case <-k.stop:
	default:
		close(k.stop)
	}
	<-k.done
}

// Discard deletes the copy, as a save does.
func (k *Keeper) Discard() {
	k.store.Remove(k.key)
	k.wrote = false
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
			if !k.buf.Modified() {
				if k.wrote {
					k.store.Remove(k.key)
					k.wrote = false
				}
				continue
			}
			if v == k.writtenVersion {
				continue
			}
			if now.Sub(lastChange) < k.quiet && now.Sub(lastWrite) < k.maxWait {
				continue
			}
			var b bytes.Buffer
			if _, err := k.buf.Snapshot().WriteTo(&b); err != nil {
				k.report(err)
				continue
			}
			st := StampOf(k.path)
			if !st.Exists {
				continue
			}
			entry := Entry{Path: k.path, Size: st.Size, Mod: st.Mod, SavedAt: now.UnixNano()}
			if err := k.store.Save(k.key, b.Bytes(), entry); err != nil {
				k.report(err)
				continue
			}
			k.writtenVersion, k.wrote, lastWrite = v, true, now
		}
	}
}

func (k *Keeper) report(err error) {
	if k.onError != nil {
		k.onError(err)
	}
}
