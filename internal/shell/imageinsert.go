package shell

import (
	"errors"
	"log"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/assets"
)

// MediaHost is the desktop integration used to pick an image file natively.
// The shell does not import the MyGo root package; main supplies a dialog
// implementation and tests supply a fake.
type MediaHost interface {
	// PickImage shows the native open dialog and returns the chosen path, or
	// "" when the user canceled.
	PickImage() (string, error)
}

const (
	statusSaveBeforeInserting = "Save the document before inserting images"
	statusSaveBeforePasting   = "Save the document before pasting images"
	statusImageInserted       = "Image inserted"
	statusImagePasted         = "Image pasted"
	statusInsertImageFailed   = "Insert image failed: "
)

// BindMedia connects the app to the host that chooses image files. Without a
// media host, InsertImage keeps its inline ![]() placeholder behavior.
func (a *App) BindMedia(host MediaHost) { a.media = host }

// prepareImageInsert ensures the document has a path before importing an
// image. A bound Untitled tab first runs the normal Save/Save As flow, which
// asks for a location; cancel or failure leaves the source untouched. An
// unbound Untitled document (or a canceled/failed save) reports statusMsg and
// returns false.
func (a *App) prepareImageInsert(statusMsg string) bool {
	if a.doc.Path() != "" {
		return true
	}
	if a.host != nil {
		a.Save()
		if a.doc.Path() != "" {
			return true
		}
		// Preserve a concrete save error instead of hiding it behind the
		// save-first hint; a canceled save falls through to the hint.
		if strings.HasPrefix(a.Status(), a.t("Save failed")) {
			return false
		}
	}
	a.status.Set(a.t(statusMsg))
	return false
}

// insertImageWithPicker asks the bound media host for one image file and
// inserts a Markdown image reference at the selection as one undo step.
func (a *App) insertImageWithPicker() {
	if !a.prepareImageInsert(statusSaveBeforeInserting) {
		return
	}
	path, err := a.media.PickImage()
	if err != nil {
		log.Printf("paper: image insert: %v", err)
		a.status.Set(a.tf("Insert image failed: %s", err.Error()))
		return
	}
	if path == "" {
		// Canceled: silent no-op, leaving any previous status alone.
		return
	}
	markdown, _, err := a.imageFileMarkdown(a.doc.Path(), path)
	if err != nil {
		log.Printf("paper: image insert: %v", err)
		a.status.Set(a.tf("Insert image failed: %s", err.Error()))
		return
	}
	a.insertMarkdownAtSelection(markdown)
	a.status.Set(a.t(statusImageInserted))
}

// InsertImageFiles imports image files in paths and inserts their Markdown
// references at the selection as one undo step. It is the drag-and-drop entry
// point; a failure leaves the source unchanged and reports it in the status
// bar.
func (a *App) InsertImageFiles(paths []string) {
	if len(paths) == 0 {
		return
	}
	if !a.prepareImageInsert(statusSaveBeforeInserting) {
		return
	}
	docPath := a.doc.Path()
	parts := make([]string, 0, len(paths))
	var created []string
	for _, path := range paths {
		markdown, made, err := a.imageFileMarkdown(docPath, path)
		if err != nil {
			log.Printf("paper: image insert: %v", err)
			// Roll back only the files this batch copied; in-folder sources
			// and files that predate the batch are never in created. Surface
			// cleanup errors after (never instead of) the import failure.
			msg := a.tf("Insert image failed: %s", err.Error())
			if cleanupErrs := a.removeCreatedAssets(docPath, created); len(cleanupErrs) > 0 {
				notes := make([]string, 0, len(cleanupErrs))
				for _, cerr := range cleanupErrs {
					notes = append(notes, cerr.Error())
				}
				msg += a.tf("; cleanup failed: %s", strings.Join(notes, "; "))
			}
			a.status.Set(msg)
			return
		}
		if made != "" {
			created = append(created, made)
		}
		parts = append(parts, markdown)
	}
	a.insertMarkdownAtSelection(strings.Join(parts, "\n"))
	if len(parts) == 1 {
		a.status.Set(a.t(statusImageInserted))
	} else {
		a.status.Set(a.tf("%d images inserted", len(parts)))
	}
}

// removeCreatedAssets rolls back files created by a failed batch through the
// test seam when installed, else assets.RemoveCreated.
func (a *App) removeCreatedAssets(docPath string, created []string) []error {
	if a.removeCreated != nil {
		return a.removeCreated(docPath, created)
	}
	return assets.RemoveCreated(docPath, created)
}

// imageFileMarkdown validates the image file extension, imports the file
// beside the document (referencing it in place when it already lies inside the
// document folder) and builds its Markdown image reference with the file stem
// as alt text. created is the absolute path of a newly copied asset, or ""
// when the file was referenced in place.
func (a *App) imageFileMarkdown(docPath, srcPath string) (markdown, created string, err error) {
	if !assets.SupportedExt(srcPath) {
		return "", "", errors.New(a.tf("unsupported image file %q (want .png, .jpg, .jpeg, .gif, .webp or .svg)", filepath.Base(srcPath)))
	}
	imp, err := assets.ImportFileTracked(docPath, srcPath)
	if err != nil {
		return "", "", err
	}
	base := filepath.Base(srcPath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if stem == "" {
		stem = "image"
	}
	return assets.MarkdownImage(stem, imp.Path), imp.Created, nil
}

// pasteClipboardImage pastes a PNG image from the UI clipboard as a Markdown
// image reference at the selection, as one undo step. It reports whether the
// paste consumed the event; when the clipboard holds no PNG, or reading the
// PNG fails, it returns false so the normal text paste proceeds.
func (a *App) pasteClipboardImage() bool {
	if a.ctx == nil {
		return false
	}
	data := a.ctx.Clipboard().Data(transfer.PNG, transfer.Text)
	format, ok := data.Preferred(transfer.PNG, transfer.Text)
	if !ok || format != transfer.PNG {
		return false
	}
	png, err := data.Read(transfer.PNG)
	if err != nil {
		// Clipboard read failure falls back to the normal text paste.
		return false
	}
	if !a.prepareImageInsert(statusSaveBeforePasting) {
		return true
	}
	rel, err := assets.ImportBytes(a.doc.Path(), "pasted image.png", png)
	if err != nil {
		log.Printf("paper: image paste: %v", err)
		a.status.Set(a.tf("Insert image failed: %s", err.Error()))
		return true
	}
	a.insertMarkdownAtSelection(assets.MarkdownImage("pasted image", rel))
	a.status.Set(a.t(statusImagePasted))
	return true
}

// insertMarkdownAtSelection replaces the selection with text as one undo step
// and puts the caret after it. It routes through applyInlineEdit so an active
// table cell receives the Markdown in its cell buffer, like the other inline
// commands.
func (a *App) insertMarkdownAtSelection(text string) {
	a.applyInlineEdit(func(buf *editor.Buffer, sel editor.Selection) editor.Selection {
		start, end := sel.Start(), sel.End()
		if start < 0 {
			start = 0
		}
		if end < start {
			end = start
		}
		if start > buf.Len() {
			start = buf.Len()
		}
		if end > buf.Len() {
			end = buf.Len()
		}
		buf.Transact(func() {
			buf.Edit(editor.Edit{Start: start, End: end, Text: text})
		})
		pos := start + len(text)
		return editor.Selection{Anchor: pos, Head: pos}
	})
}
