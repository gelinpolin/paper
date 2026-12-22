package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/shell"
)

// dialogMediaHost implements shell.MediaHost with MyGo's native open dialog.
type dialogMediaHost struct {
	win *mygo.Window
}

// PickImage opens a single-selection image picker attached to the document
// window. It returns "" when the user cancels.
func (h *dialogMediaHost) PickImage() (string, error) {
	paths, err := mygo.Dialog.Open(imageOpenOptions(h.win))
	if err != nil {
		return "", err
	}
	if len(paths) == 0 {
		return "", nil
	}
	return paths[0], nil
}

func imageOpenOptions(parent *mygo.Window) mygo.OpenDialogOptions {
	return mygo.OpenDialogOptions{
		Parent:   parent,
		Title:    "Insert Image",
		Filters:  []mygo.FileFilter{{Name: "Images", Extensions: []string{"png", "jpg", "jpeg", "gif"}}},
		Multiple: false,
	}
}

type dropRejectKind int

const (
	dropMissing dropRejectKind = iota
	dropDirectory
	dropUnsupported
)

type dropRejection struct {
	path string
	kind dropRejectKind
}

type dropBatch struct {
	documents []string
	images    []string
	rejected  []dropRejection
}

func isMarkdownFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown":
		return true
	}
	return false
}

func isImageFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".png", ".jpg", ".jpeg", ".gif":
		return true
	}
	return false
}

// classifyDropPaths sorts dropped paths by what can be done with them. stat
// is injectable for tests; production passes os.Stat.
func classifyDropPaths(paths []string, stat func(string) (os.FileInfo, error)) dropBatch {
	var batch dropBatch
	for _, path := range paths {
		info, err := stat(path)
		if err != nil {
			batch.rejected = append(batch.rejected, dropRejection{path: path, kind: dropMissing})
			continue
		}
		if info.IsDir() {
			batch.rejected = append(batch.rejected, dropRejection{path: path, kind: dropDirectory})
			continue
		}
		switch {
		case isMarkdownFile(path):
			batch.documents = append(batch.documents, path)
		case isImageFile(path):
			batch.images = append(batch.images, path)
		default:
			batch.rejected = append(batch.rejected, dropRejection{path: path, kind: dropUnsupported})
		}
	}
	return batch
}

func rejectionMessage(r dropRejection) string {
	switch r.kind {
	case dropMissing:
		return "File not found: " + r.path
	case dropDirectory:
		return "Folders are not supported: " + r.path
	default:
		return "Unsupported file type: " + r.path
	}
}

// runDropDispatch performs the classified drop actions through callbacks so
// the dispatch policy is testable without a window. Documents open first,
// then images insert in the dropping window, then rejected paths and failures
// collect into one status message.
func runDropDispatch(batch dropBatch, open func(string) error, insert func([]string), setStatus func(string), status func() string) {
	var notes []string
	if open != nil {
		for _, path := range batch.documents {
			if err := open(path); err != nil {
				notes = append(notes, "Open failed: "+err.Error())
			}
		}
	}
	for _, r := range batch.rejected {
		notes = append(notes, rejectionMessage(r))
	}
	if len(batch.images) > 0 && insert != nil {
		insert(batch.images)
		if status != nil {
			if msg := status(); strings.HasPrefix(msg, "Insert image failed: ") {
				notes = append(notes, msg)
			}
		}
	}
	if len(notes) > 0 && setStatus != nil {
		setStatus(strings.Join(notes, "; "))
	}
}

// handleFileDrop routes dropped paths for one document window: Markdown files
// open/focus through Documents, images insert through that window's shell App,
// and unsupported, missing or folder paths report on the dropping window.
// Dispatch runs inside win.Update, on the main thread with this window's
// context, and never touches another window's editor.
func handleFileDrop(win *mygo.Window, app *shell.App, docs *mygo.Documents[editor.Snapshot], paths []string) {
	batch := classifyDropPaths(paths, os.Stat)
	if len(batch.documents) == 0 && len(batch.images) == 0 && len(batch.rejected) == 0 {
		return
	}
	run := func() {
		runDropDispatch(batch,
			func(path string) error {
				if docs == nil {
					return errors.New("documents unavailable")
				}
				_, err := docs.Open(path)
				return err
			},
			app.InsertImageFiles,
			app.SetStatus,
			app.Status,
		)
	}
	if win != nil {
		win.Update(run)
		return
	}
	run()
}
