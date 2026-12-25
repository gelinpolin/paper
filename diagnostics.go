package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"

	"github.com/gelinpolin/paper/internal/diag"
	"github.com/gelinpolin/paper/internal/i18n"
)

// diagnosticsState owns the local log location and the host actions behind the
// View menu's diagnostics entries. The opener and clipboard writer are
// replaceable in tests; production uses MyGo Shell and Clipboard once the app
// is ready. Nothing here performs network access or reads document content.
type diagnosticsState struct {
	mu       sync.RWMutex
	logDir   string
	logPath  string
	logErr   error
	openPath func(string) error
	copyText func(string) error
}

var appDiagnostics = newDiagnosticsState()

func newDiagnosticsState() *diagnosticsState {
	return &diagnosticsState{
		openPath: func(dir string) error {
			if dir == "" {
				return errors.New(tr("log folder unavailable"))
			}
			if !mygo.App.IsReady() {
				return errors.New(tr("desktop file opener unavailable"))
			}
			return mygo.Shell.OpenPath(dir)
		},
		copyText: func(text string) error {
			if !mygo.App.IsReady() {
				return errors.New(tr("clipboard unavailable"))
			}
			return mygo.Clipboard.Write(transfer.TextData(text))
		},
	}
}

// SetLog records where local diagnostics are stored. err is the file-logging
// open failure, if any; the logger still mirrors to stderr in that case.
func (d *diagnosticsState) SetLog(dir, path string, err error) {
	d.mu.Lock()
	d.logDir = dir
	d.logPath = path
	d.logErr = err
	d.mu.Unlock()
}

func (d *diagnosticsState) logInfo() (dir, path string, err error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.logDir, d.logPath, d.logErr
}

// initLogging redirects the standard log package to a local rotating file in
// <userDataDir>/logs/paper.log and mirrors every line to stderr. A missing or
// unwritable directory returns an error but still installs a stderr-only
// logger so startup never fails because logging is unavailable.
func initLogging(userDataDir string) (*diag.Logger, error) {
	dir := ""
	if userDataDir != "" {
		dir = filepath.Join(userDataDir, diag.DirName)
	}
	sink, err := diag.Open(diag.Options{Dir: dir, Stderr: os.Stderr})
	log.SetOutput(sink)
	appDiagnostics.SetLog(dir, sink.Path(), err)
	return sink, err
}

// runWithLogging installs local diagnostics for main's post-init body. The
// close defer is registered before the recover defer, so LIFO order logs a
// main-goroutine panic while the log file is still open, then closes the sink
// before re-panicking. Panics before initLogging (CLI validation/path
// resolution) and panics in other goroutines remain stderr-only.
func runWithLogging(userDataDir string, body func(logPath string, logErr error)) {
	sink, err := initLogging(userDataDir)
	defer sink.Close()
	defer func() {
		if r := recover(); r != nil {
			log.Printf("paper: panic: %v\n%s", r, debug.Stack())
			panic(r)
		}
	}()
	body(sink.Path(), err)
}

// logStartup records the build, platform and data/log locations. It never logs
// document content, workspace paths or secrets.
func logStartup(buildVersion, userDataDir, logPath string) {
	log.Printf("paper: start version=%s os=%s arch=%s data=%s log=%s",
		buildVersion, runtime.GOOS, runtime.GOARCH, userDataDir, logPath)
}

func logShutdown() {
	log.Printf("paper: exit")
}

// Summary returns the English plain-text diagnostics copied by Copy
// Diagnostics: build version, OS/architecture and the local log location and
// status only.
func (d *diagnosticsState) Summary() string { return d.SummaryIn(i18n.English) }

// SummaryIn returns the diagnostics summary in lang.
func (d *diagnosticsState) SummaryIn(lang string) string {
	_, path, logErr := d.logInfo()
	var b strings.Builder
	b.WriteString(i18n.T(lang, "Paper diagnostics\n"))
	b.WriteString(i18n.F(lang, "version: %s\n", version))
	b.WriteString(i18n.F(lang, "os: %s\n", runtime.GOOS))
	b.WriteString(i18n.F(lang, "arch: %s\n", runtime.GOARCH))
	b.WriteString(i18n.F(lang, "go: %s\n", runtime.Version()))
	if path == "" {
		b.WriteString(i18n.T(lang, "log file: unavailable\n"))
	} else {
		b.WriteString(i18n.F(lang, "log file: %s\n", path))
	}
	if logErr != nil {
		b.WriteString(i18n.F(lang, "log status: unavailable (%v)\n", logErr))
	} else {
		b.WriteString(i18n.T(lang, "log status: active\n"))
	}
	return b.String()
}

// OpenLogFolder opens the local log directory in the system file manager and
// reports success or failure in the status bar (English wrapper).
func (d *diagnosticsState) OpenLogFolder(setStatus func(string)) {
	d.OpenLogFolderIn(i18n.English, setStatus)
}

// OpenLogFolderIn opens the local log directory and reports status in lang.
func (d *diagnosticsState) OpenLogFolderIn(lang string, setStatus func(string)) {
	dir, _, logErr := d.logInfo()
	d.mu.RLock()
	open := d.openPath
	d.mu.RUnlock()
	unavailable := func() {
		if setStatus != nil {
			setStatus(i18n.T(lang, "Open log folder failed: log folder unavailable"))
		}
	}
	if dir == "" || logErr != nil {
		unavailable()
		return
	}
	// Do not hand the system opener a path that is missing or is not a
	// directory (for example when a regular file blocks the logs path).
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		unavailable()
		return
	}
	if open == nil {
		unavailable()
		return
	}
	if err := open(dir); err != nil {
		log.Printf("paper: open log folder: %v", err)
		if setStatus != nil {
			setStatus(i18n.F(lang, "Open log folder failed: %s", err.Error()))
		}
		return
	}
	if setStatus != nil {
		setStatus(i18n.T(lang, "Opened log folder"))
	}
}

// CopyDiagnostics copies a short version/OS/log-path summary to the clipboard
// and reports success or failure in the status bar (English wrapper).
func (d *diagnosticsState) CopyDiagnostics(setStatus func(string)) {
	d.CopyDiagnosticsIn(i18n.English, setStatus)
}

// CopyDiagnosticsIn copies the summary in lang and reports status in lang.
func (d *diagnosticsState) CopyDiagnosticsIn(lang string, setStatus func(string)) {
	d.mu.RLock()
	copyText := d.copyText
	d.mu.RUnlock()
	if copyText == nil {
		if setStatus != nil {
			setStatus(i18n.T(lang, "Copy diagnostics failed: clipboard unavailable"))
		}
		return
	}
	if err := copyText(d.SummaryIn(lang)); err != nil {
		log.Printf("paper: copy diagnostics: %v", err)
		if setStatus != nil {
			setStatus(i18n.F(lang, "Copy diagnostics failed: %s", err.Error()))
		}
		return
	}
	if setStatus != nil {
		setStatus(i18n.T(lang, "Diagnostics copied"))
	}
}
