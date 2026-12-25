package main

import (
	"log"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"

	"github.com/gelinpolin/paper/internal/export"
	"github.com/gelinpolin/paper/internal/shell"
)

const (
	exportMenuItemID    = "file.export-html"
	exportMenuItemLabel = "Export to HTML…"
	exportDialogTitle   = "Export to HTML"
)

// exportDialogOptions builds the native Save dialog options for snap. MyGo's
// desktop save dialogs treat a DefaultPath that is not an existing directory
// as a full path: its parent is the initial folder and its base is the
// suggested file name. The HTML filter covers both usual extensions.
func exportDialogOptions(parent *mygo.Window, snap shell.ExportData, documentsDir string) mygo.SaveDialogOptions {
	return mygo.SaveDialogOptions{
		Parent:      parent,
		Title:       tr(exportDialogTitle),
		DefaultPath: exportDefaultPath(snap.Path, documentsDir),
		Filters: []mygo.FileFilter{{
			Name:       tr("HTML"),
			Extensions: []string{"html", "htm"},
		}},
	}
}

// exportDefaultPath suggests the HTML export file: the Markdown file's path
// with its extension replaced by ".html", or "Untitled.html" in the user's
// documents folder when the document is untitled.
func exportDefaultPath(docPath, documentsDir string) string {
	return exportDefaultPathExt(docPath, documentsDir, ".html")
}

// exportDefaultPathExt replaces the Markdown extension with ext, preserving
// the document folder; an untitled document suggests "Untitled"+ext in the
// user's documents folder.
func exportDefaultPathExt(docPath, documentsDir, ext string) string {
	if docPath != "" {
		dir := filepath.Dir(docPath)
		base := filepath.Base(docPath)
		stem := strings.TrimSuffix(base, filepath.Ext(base))
		if stem == "" || stem == "." {
			stem = "Untitled"
		}
		return filepath.Join(dir, stem+ext)
	}
	name := "Untitled" + ext
	if documentsDir != "" {
		return filepath.Join(documentsDir, name)
	}
	return name
}

// exportAction is the export flow with its dialog, writer and status sink
// injected, so tests exercise cancel, failure and success without native
// windows or dialogs.
type exportAction struct {
	source       func() shell.ExportData
	parent       *mygo.Window
	documentsDir string
	save         func(mygo.SaveDialogOptions) (string, error)
	write        func(dest, source, title string) (string, error)
	setStatus    func(string)
}

// runExportAction shows the save dialog and writes the export. A canceled
// dialog (empty path, no error) leaves the status unchanged and writes
// nothing; dialog and write errors show "Export failed: …"; success shows
// "Exported to <basename>".
func runExportAction(a exportAction) string {
	if a.source == nil || a.save == nil || a.write == nil {
		return ""
	}
	snap := a.source()
	dest, err := a.save(exportDialogOptions(a.parent, snap, a.documentsDir))
	if err != nil {
		log.Printf("paper: export html: %v", err)
		if a.setStatus != nil {
			a.setStatus(trf("Export failed: %s", err.Error()))
		}
		return ""
	}
	if dest == "" {
		return ""
	}
	written, err := a.write(dest, snap.Source, snap.Title)
	if err != nil {
		log.Printf("paper: export html: %v", err)
		if a.setStatus != nil {
			a.setStatus(trf("Export failed: %s", err.Error()))
		}
		return ""
	}
	if a.setStatus != nil {
		a.setStatus(trf("Exported to %s", filepath.Base(written)))
	}
	return written
}

// runExportWindow runs the export flow for win's shell app on the UI thread.
func runExportWindow(win *mygo.Window, app *shell.App) {
	if app == nil {
		return
	}
	runExportAction(exportAction{
		source:       app.ExportSource,
		parent:       win,
		documentsDir: exportDocumentsDir(),
		save:         mygo.Dialog.Save,
		write:        export.WriteFile,
		setStatus:    app.SetStatus,
	})
}

// exportDocumentsDir is the default folder for an untitled export, matching
// MyGo's own untitled Save dialog.
func exportDocumentsDir() string {
	dir, err := mygo.App.Path(mygo.PathDocuments)
	if err != nil {
		return ""
	}
	return dir
}
