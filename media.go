package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"github.com/gelinpolin/paper/internal/assets"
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
		Title:    tr("Insert Image"),
		Filters:  []mygo.FileFilter{{Name: tr("Images"), Extensions: []string{"png", "jpg", "jpeg", "gif", "webp", "svg"}}},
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
	return assets.SupportedExt(path)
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
		return trf("File not found: %s", r.path)
	case dropDirectory:
		return trf("Folders are not supported: %s", r.path)
	default:
		return trf("Unsupported file type: %s", r.path)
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
				notes = append(notes, trf("Open failed: %s", err.Error()))
			}
		}
	}
	for _, r := range batch.rejected {
		notes = append(notes, rejectionMessage(r))
	}
	if len(batch.images) > 0 && insert != nil {
		insert(batch.images)
		if status != nil {
			if msg := status(); strings.HasPrefix(msg, tr("Insert image failed")) {
				notes = append(notes, msg)
			}
		}
	}
	if len(notes) > 0 && setStatus != nil {
		setStatus(strings.Join(notes, tr("; ")))
	}
}

// handleFileDrop routes dropped paths for the window: Markdown files open as
// tabs in the workbench, images insert through the active tab's shell App,
// and unsupported, missing or folder paths report on the active document.
func handleFileDrop(win *mygo.Window, wb *appWorkbench, paths []string) {
	batch := classifyDropPaths(paths, os.Stat)
	if len(batch.documents) == 0 && len(batch.images) == 0 && len(batch.rejected) == 0 {
		return
	}
	run := func() {
		app := wb.ActiveApp()
		var insert func([]string)
		var setStatus func(string)
		var getStatus func() string
		if app != nil {
			insert = app.InsertImageFiles
			setStatus = app.SetStatus
			getStatus = func() string { return app.Status() }
		}
		runDropDispatch(batch,
			func(path string) error {
				if wb == nil {
					return errors.New(tr("documents unavailable"))
				}
				return wb.OpenFile(path)
			},
			insert,
			setStatus,
			getStatus,
		)
	}
	if win != nil {
		win.Update(run)
		return
	}
	run()
}
