package main

import (
	"errors"
	"fmt"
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
				return errors.New("log folder unavailable")
			}
			if !mygo.App.IsReady() {
				return errors.New("desktop file opener unavailable")
			}
			return mygo.Shell.OpenPath(dir)
		},
		copyText: func(text string) error {
			if !mygo.App.IsReady() {
				return errors.New("clipboard unavailable")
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

// Summary returns the plain-text diagnostics copied by Copy Diagnostics: build
// version, OS/architecture and the local log location/status only.
func (d *diagnosticsState) Summary() string {
	_, path, logErr := d.logInfo()
	var b strings.Builder
	b.WriteString("Paper diagnostics\n")
	fmt.Fprintf(&b, "version: %s\n", version)
	fmt.Fprintf(&b, "os: %s\n", runtime.GOOS)
	fmt.Fprintf(&b, "arch: %s\n", runtime.GOARCH)
	fmt.Fprintf(&b, "go: %s\n", runtime.Version())
	if path == "" {
		b.WriteString("log file: unavailable\n")
	} else {
		fmt.Fprintf(&b, "log file: %s\n", path)
	}
	if logErr != nil {
		fmt.Fprintf(&b, "log status: unavailable (%v)\n", logErr)
	} else {
		b.WriteString("log status: active\n")
	}
	return b.String()
}

// OpenLogFolder opens the local log directory in the system file manager and
// reports success or failure in the status bar.
func (d *diagnosticsState) OpenLogFolder(setStatus func(string)) {
	dir, _, logErr := d.logInfo()
	d.mu.RLock()
	open := d.openPath
	d.mu.RUnlock()
	unavailable := func() {
		if setStatus != nil {
			setStatus("Open log folder failed: log folder unavailable")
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
			setStatus("Open log folder failed: " + err.Error())
		}
		return
	}
	if setStatus != nil {
		setStatus("Opened log folder")
	}
}

// CopyDiagnostics copies a short version/OS/log-path summary to the clipboard
// and reports success or failure in the status bar.
func (d *diagnosticsState) CopyDiagnostics(setStatus func(string)) {
	d.mu.RLock()
	copyText := d.copyText
	d.mu.RUnlock()
	if copyText == nil {
		if setStatus != nil {
			setStatus("Copy diagnostics failed: clipboard unavailable")
		}
		return
	}
	if err := copyText(d.Summary()); err != nil {
		log.Printf("paper: copy diagnostics: %v", err)
		if setStatus != nil {
			setStatus("Copy diagnostics failed: " + err.Error())
		}
		return
	}
	if setStatus != nil {
		setStatus("Diagnostics copied")
	}
}
