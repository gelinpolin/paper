package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/gelinpolin/paper/internal/shell"
)

// Print preview fallback. MyGo v1.0.0-beta.14 exposes printing only for web
// views (Page.Print), not for a native ui/editor document, so Paper cannot
// show the OS print dialog from this window. File > Print (PDF Preview)…
// instead rasterizes/vector-typesets the current Markdown with the existing
// pure-Go A4 PDF pipeline into a private temporary file and opens that PDF
// with the system file opener, where the user can print it. This is a
// generated PDF preview, not an OS-native print dialog.
const (
	menuPrintLabel       = "Print (PDF Preview)…"
	printPreviewPrefix   = "paper-print-"
	printPreviewFileName = "preview.pdf"
	// Bounded retention: keep the newest printPreviewKeep snapshots in the
	// temp root and remove any older than printPreviewMaxAge.
	printPreviewKeep   = 8
	printPreviewMaxAge = 24 * time.Hour
)

// printPreviewAction is the print preview flow with its snapshot, writer,
// system opener and status sink injected, so tests exercise success, failure,
// cleanup and async behavior without native windows or a running desktop.
type printPreviewAction struct {
	source    func() shell.ExportData
	tempRoot  string
	write     func(dest string, snap shell.ExportData) (string, error)
	open      func(path string) error
	setStatus func(string)
}

// runPrintPreviewWindow snapshots the active document on the UI thread through
// ExportSource (read-only; active-cell text is flushed as for Save/export) and
// hands PDF rendering, temp-file write and system open to a background
// goroutine so a large document or Mermaid diagrams never freeze the window.
func runPrintPreviewWindow(win *mygo.Window, app *shell.App) {
	if app == nil {
		return
	}
	setStatus := func(msg string) {
		if win == nil {
			app.SetStatus(msg)
			return
		}
		win.Update(func() { app.SetStatus(msg) })
	}
	startPrintPreviewAction(printPreviewAction{
		source:    app.ExportSource,
		write:     writePDFForDocument,
		open:      openPrintPreviewFile,
		setStatus: setStatus,
	}, func(fn func()) { go fn() })
}

// openPrintPreviewFile opens the generated PDF with the desktop's system file
// opener (the user's PDF viewer), never a WebView, network service or script.
func openPrintPreviewFile(path string) error {
	if !mygo.App.IsReady() {
		return errors.New(tr("desktop file opener unavailable"))
	}
	return mygo.Shell.OpenPath(path)
}

// startPrintPreviewAction snapshots the document on the calling thread, then
// launches the render/open work. launch must invoke the function exactly once;
// nil runs it inline. The snapshot is taken before launching so UI-thread state
// is read safely and later edits do not change the preview's source.
func startPrintPreviewAction(a printPreviewAction, launch func(func())) {
	if a.source == nil || a.write == nil || a.open == nil {
		return
	}
	snap := a.source()
	work := func() {
		written, err := renderAndOpenPrintPreview(a, snap)
		if err != nil {
			log.Printf("paper: print preview: %v", err)
			if a.setStatus != nil {
				a.setStatus(trf("Print preview failed: %s", err.Error()))
			}
			return
		}
		if a.setStatus != nil {
			a.setStatus(trf("Print preview PDF opened: %s (print from the system PDF viewer)", filepath.Base(written)))
		}
	}
	if launch == nil {
		work()
		return
	}
	launch(work)
}

// renderAndOpenPrintPreview renders snap into a private per-print temp
// directory, opens the written PDF, and prunes old snapshots. A canceled or
// failed render/write/open removes the temporary directory before returning.
// On success the PDF stays in the OS temp directory for the system viewer and
// is retained by the bounded pruning policy.
func renderAndOpenPrintPreview(a printPreviewAction, snap shell.ExportData) (string, error) {
	root := a.tempRoot
	if root == "" {
		root = os.TempDir()
	}
	if err := os.MkdirAll(root, 0o700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(root, printPreviewPrefix)
	if err != nil {
		return "", err
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(dir)
		}
	}()
	dest := filepath.Join(dir, printPreviewFileName)
	written, err := a.write(dest, snap)
	if err != nil {
		return "", err
	}
	if written == "" {
		return "", errors.New(tr("no PDF preview was written"))
	}
	if info, err := os.Stat(written); err != nil {
		return "", err
	} else if info.IsDir() {
		return "", errors.New(tr("PDF preview path is a directory"))
	}
	if err := a.open(written); err != nil {
		return "", err
	}
	keep = true
	prunePrintPreviews(root, dir)
	return written, nil
}

// prunePrintPreviews bounds the temp root: it deletes print snapshots older
// than printPreviewMaxAge and keeps at most printPreviewKeep snapshots, always
// preserving the just-opened directory. Directories that do not match Paper's
// print prefix are never touched.
func prunePrintPreviews(root, current string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	cleanCurrent := filepath.Clean(current)
	type snapshot struct {
		path string
		mod  time.Time
	}
	now := time.Now()
	var keepable []snapshot
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), printPreviewPrefix) {
			continue
		}
		path := filepath.Clean(filepath.Join(root, e.Name()))
		if path == cleanCurrent {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		if now.Sub(info.ModTime()) > printPreviewMaxAge {
			_ = os.RemoveAll(path)
			continue
		}
		keepable = append(keepable, snapshot{path: path, mod: info.ModTime()})
	}
	sort.Slice(keepable, func(i, j int) bool { return keepable[i].mod.After(keepable[j].mod) })
	limit := printPreviewKeep - 1
	if limit < 0 {
		limit = 0
	}
	for i, s := range keepable {
		if i >= limit {
			_ = os.RemoveAll(s.path)
		}
	}
}
