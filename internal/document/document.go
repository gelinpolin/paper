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

	"github.com/egoist/mygo/ui/editor"
)

// Document is a Markdown file and its buffer.
type Document struct {
	path string
	buf  *editor.Buffer
}

// New returns a document holding src, which counts as saved.
func New(path, src string) *Document {
	return &Document{path: path, buf: editor.NewBuffer(src)}
}

// Open reads the file at path.
func Open(path string) (*Document, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return New(path, string(data)), nil
}

// Path returns the file the document was opened from, empty for a new one.
func (d *Document) Path() string { return d.path }

// Buffer returns the authoritative text.
func (d *Document) Buffer() *editor.Buffer { return d.buf }

// Src returns the text as the parser reads it: lines end in "\n", whatever the
// file's own endings are.
func (d *Document) Src() string { return d.buf.Snapshot().String() }

// Bytes returns the text as the file writes it, each line with its own ending.
func (d *Document) Bytes() []byte {
	var b bytes.Buffer
	if _, err := d.buf.WriteTo(&b); err != nil {
		return nil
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

// Save writes the document back through a temporary file beside it, so a
// failed write never truncates the file the user has. The buffer is marked
// saved only after the rename succeeds.
func (d *Document) Save() error {
	if d.path == "" {
		return errors.New("document has no path")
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
	return nil
}
