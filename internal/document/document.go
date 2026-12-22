// Package document owns the one Markdown file the editor has open.
//
// The buffer is the authority: loading, saving and every edit go through it,
// and nothing here re-writes the source except to store what the user typed.
package document

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/ui/editor"
)

// ErrChangedOnDisk is returned by Save when the file changed since it was
// opened or last saved.
var ErrChangedOnDisk = errors.New("the file changed on disk")

// fileState is what the document remembers of the file on disk.
type fileState struct {
	exists bool
	size   int64
	mod    time.Time
}

func statOf(path string) fileState {
	if path == "" {
		return fileState{}
	}
	info, err := os.Stat(path)
	if err != nil {
		return fileState{}
	}
	return fileState{exists: true, size: info.Size(), mod: info.ModTime()}
}

// Document is a Markdown file and its buffer.
type Document struct {
	path  string
	buf   *editor.Buffer
	saved fileState

	// srcMu guards the derived source snapshot cache. The cache is keyed by
	// the buffer's version, so selection changes and repeated reads do not
	// allocate a new copy while an edit invalidates it at once.
	srcMu      sync.Mutex
	src        string
	srcVersion uint64
	srcValid   bool
}

// New returns a document holding src, which counts as saved.
func New(path, src string) *Document {
	return &Document{path: path, buf: editor.NewBuffer(src), saved: statOf(path)}
}

// Open reads the file at path.
func Open(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return New(path, string(data)), nil
}

// NewFromSnapshot returns a document holding snap's exact bytes, with path
// as its file. The snapshot's content and per-line endings are preserved.
func NewFromSnapshot(path string, snap editor.Snapshot) *Document {
	var b bytes.Buffer
	_, _ = snap.WriteTo(&b)
	return New(path, b.String())
}

// Path returns the file the document was opened from, empty for a new one.
func (d *Document) Path() string { return d.path }

// SetPath changes the file the document belongs to, as a Save As, rename or
// move does, and records the file's current stamp for later saves.
func (d *Document) SetPath(path string) {
	d.path = path
	d.saved = statOf(path)
}

// Buffer returns the authoritative text.
func (d *Document) Buffer() *editor.Buffer { return d.buf }

// Version returns the buffer's source version. It changes on every edit and
// reset, letting derived caches detect an unchanged source without copying it.
func (d *Document) Version() uint64 { return d.buf.Version() }

// Src returns the text as the parser reads it: lines end in "\n", whatever the
// file's own endings are. The snapshot string is cached until the buffer
// version changes, so repeated Apply/selection frames reuse one copy.
func (d *Document) Src() string {
	s, _ := d.SrcVersion()
	return s
}

// SrcVersion returns the normalized source and the buffer version it came
// from as one atomic answer, so a derived cache cannot pair text with a newer
// version.
func (d *Document) SrcVersion() (string, uint64) {
	v := d.buf.Version()
	d.srcMu.Lock()
	if d.srcValid && d.srcVersion == v {
		s := d.src
		d.srcMu.Unlock()
		return s, v
	}
	d.srcMu.Unlock()
	snap := d.buf.Snapshot()
	s := snap.String()
	sv := snap.Version()
	d.srcMu.Lock()
	if !d.srcValid || sv >= d.srcVersion {
		d.src, d.srcVersion, d.srcValid = s, sv, true
	}
	d.srcMu.Unlock()
	return s, sv
}

// Bytes returns the text as the file writes it, each line with its own ending.
func (d *Document) Bytes() []byte {
	var b bytes.Buffer
	if _, err := d.buf.WriteTo(&b); err != nil {
		return nil
	}
	if b.Len() == 0 {
		// nil is Save's "could not read the buffer", and an empty
		// document is not that.
		return []byte{}
	}
	return b.Bytes()
}

// Ending returns the line ending most of the document's lines have.
func (d *Document) Ending() string { return d.buf.LineEnding() }

// Modified reports whether the buffer differs from what was last saved.
func (d *Document) Modified() bool { return d.buf.Modified() }

// Replace replaces the bytes Start to End with text, keeping the document's
// line ending for any line break it inserts, as one undo step.
func (d *Document) Replace(start, end int, text string) {
	d.buf.EditWithLineEndings(editor.Edit{Start: start, End: end, Text: d.withEnding(text)})
}

// withEnding rewrites text's line breaks to the document's ending. The buffer
// stores "\n" and remembers each line's ending, so an edit that carries the
// document's ending keeps a CRLF file CRLF.
func (d *Document) withEnding(text string) string {
	ending := d.Ending()
	if ending == "\n" || !strings.Contains(text, "\n") {
		return text
	}
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\n", ending)
}

// CanSave reports why saving would be unsafe: no path, or a file that changed
// since it was opened or last saved.
func (d *Document) CanSave() error {
	if d.path == "" {
		return errors.New("the document has no path")
	}
	now := statOf(d.path)
	switch {
	case d.saved.exists && !now.exists:
		return errors.New("the file was removed")
	case d.saved.exists && now.exists && (now.size != d.saved.size || !now.mod.Equal(d.saved.mod)):
		return ErrChangedOnDisk
	}
	return nil
}

// Reload reads the file again as a new document, without undo history. It is
// the other half of CanSave: the caller decides what to do with unsaved edits.
func (d *Document) Reload() error {
	if d.path == "" {
		return errors.New("the document has no path")
	}
	data, err := os.ReadFile(d.path)
	if err != nil {
		return err
	}
	d.ResetSource(string(data))
	return nil
}

// ResetSource replaces the buffer with src exactly, as reading the file again
// does: undo history is cleared and the buffer counts as saved. The source's
// content and per-line endings are kept as given.
func (d *Document) ResetSource(src string) {
	d.buf.Reset(src)
	d.saved = statOf(d.path)
}

// ResetSnapshot replaces the buffer with snap's exact bytes, as a reload from
// disk would. It clears undo history and marks the buffer saved.
func (d *Document) ResetSnapshot(snap editor.Snapshot) {
	var b bytes.Buffer
	_, _ = snap.WriteTo(&b)
	d.ResetSource(b.String())
}

// MarkSaved makes the current buffer text the saved one, for a host that
// saved the same snapshot it was given.
func (d *Document) MarkSaved() {
	d.buf.MarkSaved()
	d.saved = statOf(d.path)
}

// Save writes the document back through a temporary file beside it, so a
// failed write never truncates the file the user has. The buffer is marked
// saved only after the rename succeeds.
func (d *Document) Save() error {
	if err := d.CanSave(); err != nil {
		return err
	}
	data := d.Bytes()
	if data == nil {
		return errors.New("cannot read the document")
	}
	dir := filepath.Dir(d.path)
	tmp, err := os.CreateTemp(dir, ".paper-*")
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
	mode := os.FileMode(0o644)
	if info, err := os.Stat(d.path); err == nil {
		mode = info.Mode().Perm()
	}
	if err := os.Chmod(name, mode); err != nil {
		return err
	}
	if err := os.Rename(name, d.path); err != nil {
		return err
	}
	d.buf.MarkSaved()
	d.saved = statOf(d.path)
	return nil
}
