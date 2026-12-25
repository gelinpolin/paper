package main

import (
	"errors"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// setupTestLogging points the standard logger at a temporary user-data dir
// and restores everything when the test ends.
func setupTestLogging(t *testing.T) (dataDir string, sinkPath string, cleanup func()) {
	t.Helper()
	prevOut := log.Writer()
	prevDiag := appDiagnostics
	appDiagnostics = newDiagnosticsState()
	dataDir = t.TempDir()
	sink, err := initLogging(dataDir)
	if err != nil {
		log.SetOutput(prevOut)
		appDiagnostics = prevDiag
		t.Fatalf("initLogging: %v", err)
	}
	cleanup = func() {
		_ = sink.Close()
		log.SetOutput(prevOut)
		appDiagnostics = prevDiag
	}
	return dataDir, sink.Path(), cleanup
}

func readLog(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read log %s: %v", path, err)
	}
	return string(data)
}

func TestInitLoggingTempDataDirStartupAndShutdown(t *testing.T) {
	prevOut := log.Writer()
	prevDiag := appDiagnostics
	appDiagnostics = newDiagnosticsState()
	defer func() {
		log.SetOutput(prevOut)
		appDiagnostics = prevDiag
	}()

	dataDir := t.TempDir()
	sink, err := initLogging(dataDir)
	if err != nil {
		t.Fatalf("initLogging: %v", err)
	}
	defer sink.Close()

	wantPath := filepath.Join(dataDir, "logs", "paper.log")
	if got := sink.Path(); got != wantPath {
		t.Fatalf("log path = %q, want %q", got, wantPath)
	}
	dir, path, logErr := appDiagnostics.logInfo()
	if dir != filepath.Join(dataDir, "logs") || path != wantPath || logErr != nil {
		t.Fatalf("diagnostics state = (%q, %q, %v)", dir, path, logErr)
	}

	logStartup("v-test", dataDir, sink.Path())
	log.Printf("paper: test failure entry")
	logShutdown()

	got := readLog(t, wantPath)
	for _, want := range []string{
		"paper: start version=v-test",
		"os=" + runtime.GOOS,
		"arch=" + runtime.GOARCH,
		"data=" + dataDir,
		"log=" + wantPath,
		"paper: test failure entry",
		"paper: exit",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("log missing %q:\n%s", want, got)
		}
	}
	if runtime.GOOS != "windows" {
		di, err := os.Stat(filepath.Join(dataDir, "logs"))
		if err != nil {
			t.Fatal(err)
		}
		if got := di.Mode().Perm(); got != 0o700 {
			t.Errorf("logs dir mode = %o, want 700", got)
		}
		fi, err := os.Stat(wantPath)
		if err != nil {
			t.Fatal(err)
		}
		if got := fi.Mode().Perm(); got != 0o600 {
			t.Errorf("log file mode = %o, want 600", got)
		}
	}
}

func TestInitLoggingUnwritableFallsBackWithoutBlocking(t *testing.T) {
	prevOut := log.Writer()
	prevDiag := appDiagnostics
	appDiagnostics = newDiagnosticsState()
	defer func() {
		log.SetOutput(prevOut)
		appDiagnostics = prevDiag
	}()

	dataDir := t.TempDir()
	// A regular file where the logs directory should be makes file logging
	// unavailable deterministically (even when tests run as root).
	if err := os.WriteFile(filepath.Join(dataDir, "logs"), []byte("blocked"), 0o600); err != nil {
		t.Fatal(err)
	}
	sink, err := initLogging(dataDir)
	if err == nil {
		t.Fatal("initLogging succeeded with a file blocking the logs directory")
	}
	if sink == nil {
		t.Fatal("initLogging returned a nil sink")
	}
	defer sink.Close()
	log.Printf("paper: fallback entry")
	summary := appDiagnostics.Summary()
	if !strings.Contains(summary, "log status: unavailable") {
		t.Fatalf("summary missing unavailable status:\n%s", summary)
	}
	if !strings.Contains(summary, "version: "+version) || !strings.Contains(summary, "os: "+runtime.GOOS) {
		t.Fatalf("summary missing version/os:\n%s", summary)
	}
}

func TestPanicLoggedBeforeLogFileCloses(t *testing.T) {
	prevOut := log.Writer()
	prevDiag := appDiagnostics
	appDiagnostics = newDiagnosticsState()
	defer func() {
		log.SetOutput(prevOut)
		appDiagnostics = prevDiag
	}()

	dataDir := t.TempDir()
	var openErr error
	var recovered any
	func() {
		defer func() { recovered = recover() }()
		runWithLogging(dataDir, func(logPath string, logErr error) {
			openErr = logErr
			panic("diagnostic-panic-sentinel")
		})
	}()
	if openErr != nil {
		t.Fatalf("runWithLogging open error: %v", openErr)
	}
	if recovered == nil {
		t.Fatal("panic was not re-raised after logging")
	}
	logPath := filepath.Join(dataDir, "logs", "paper.log")
	got := readLog(t, logPath)
	for _, want := range []string{
		"paper: panic: diagnostic-panic-sentinel",
		"goroutine ",
		"diagnostics_test.go",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("paper.log missing panic detail %q:\n%s", want, got)
		}
	}
}

func TestOpenLogFolderRequiresUsableDirectory(t *testing.T) {
	prevDiag := appDiagnostics
	appDiagnostics = newDiagnosticsState()
	defer func() { appDiagnostics = prevDiag }()
	d := appDiagnostics

	app := shell.New(document.NewFromSnapshot("", editor.NewBuffer("").Snapshot()))
	defer app.Close()

	var opened []string
	d.mu.Lock()
	d.openPath = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	d.mu.Unlock()

	existing := t.TempDir()
	cases := []struct {
		name    string
		dir     string
		logErr  error
		wantErr string
	}{
		{
			name:   "open failure recorded",
			dir:    existing,
			logErr: errors.New("diag: open failed"),
		},
		{
			name: "missing directory",
			dir:  filepath.Join(t.TempDir(), "missing"),
		},
		{
			name: "regular file blocks directory",
			dir: func() string {
				path := filepath.Join(t.TempDir(), "logs")
				if err := os.WriteFile(path, []byte("blocked"), 0o600); err != nil {
					t.Fatal(err)
				}
				return path
			}(),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			opened = nil
			d.SetLog(tc.dir, filepath.Join(tc.dir, "paper.log"), tc.logErr)
			app.SetStatus("")
			d.OpenLogFolder(app.SetStatus)
			if len(opened) != 0 {
				t.Fatalf("opener called with %v, want no call", opened)
			}
			if got := app.Status(); got != "Open log folder failed: log folder unavailable" {
				t.Fatalf("status = %q, want unavailable", got)
			}
		})
	}

	// A usable existing directory still opens normally.
	opened = nil
	d.SetLog(existing, filepath.Join(existing, "paper.log"), nil)
	app.SetStatus("")
	d.OpenLogFolder(app.SetStatus)
	if len(opened) != 1 || opened[0] != existing {
		t.Fatalf("opened = %v, want [%s]", opened, existing)
	}
	if got := app.Status(); got != "Opened log folder" {
		t.Fatalf("status = %q, want Opened log folder", got)
	}
}

func TestWorkbenchFailuresLoggedWithoutDocumentContent(t *testing.T) {
	dataDir, logPath, cleanup := setupTestLogging(t)
	defer cleanup()
	_ = dataDir

	dir := t.TempDir()
	const secret = "TOP_SECRET_DOCUMENT_BODY_9f3a"
	docPath := filepath.Join(dir, "note.md")
	writeTestDoc(t, docPath, "# Safe\n\n"+secret+"\n")

	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	if err := wb.OpenFile(docPath); err != nil {
		t.Fatal(err)
	}
	// Make the file read-only after opening so Save fails deterministically
	// before any save dialog or disk write. (Opening a read-only file would set
	// the shell's read-only state and make saveTab open Save As instead.)
	if err := os.Chmod(docPath, 0o444); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(docPath, 0o644)
	tab := wb.activeTab()
	if tab == nil {
		t.Fatal("no active tab")
	}
	tab.app.Document().Buffer().Edit(editor.Edit{Start: 0, End: 0, Text: "x"})
	tab.app.FlushPending()
	if !tab.host.State().Edited {
		t.Fatal("document did not become edited")
	}
	wb.promptClose = func(*docTab) closeDecision { return closeSave }
	if wb.confirmCloseTab(tab) {
		t.Fatal("close confirmed despite a failed save")
	}
	if got := tab.app.Status(); !strings.HasPrefix(got, "Save failed: ") {
		t.Fatalf("status = %q, want Save failed", got)
	}

	// Missing-file open also logs its path/error.
	missing := filepath.Join(dir, "missing.md")
	if err := wb.OpenFile(missing); err == nil {
		t.Fatal("OpenFile succeeded for a missing file")
	}

	// HTML export failure logs the error and never the source text.
	exportSecret := "EXPORT_SECRET_BODY_7b2c"
	runExportAction(exportAction{
		source: func() shell.ExportData {
			return shell.ExportData{Source: exportSecret, Title: "x", Path: docPath}
		},
		save: func(mygo.SaveDialogOptions) (string, error) {
			return filepath.Join(dir, "out.html"), nil
		},
		write: func(dest, source, title string) (string, error) {
			return "", errors.New("disk full")
		},
	})

	got := readLog(t, logPath)
	for _, want := range []string{
		"paper: save note.md",
		"read-only",
		"paper: open " + missing,
		"paper: export html: disk full",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("log missing %q:\n%s", want, got)
		}
	}
	for _, secretText := range []string{secret, exportSecret} {
		if strings.Contains(got, secretText) {
			t.Errorf("log leaked document content %q:\n%s", secretText, got)
		}
	}
}

func TestDiagnosticsMenuActions(t *testing.T) {
	prevDiag := appDiagnostics
	appDiagnostics = newDiagnosticsState()
	defer func() { appDiagnostics = prevDiag }()
	d := appDiagnostics

	dir := t.TempDir()
	logPath := filepath.Join(dir, "paper.log")
	d.SetLog(dir, logPath, nil)

	app := shell.New(document.NewFromSnapshot("", editor.NewBuffer("").Snapshot()))
	defer app.Close()

	var opened []string
	d.mu.Lock()
	d.openPath = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	d.mu.Unlock()
	d.OpenLogFolder(app.SetStatus)
	if len(opened) != 1 || opened[0] != dir {
		t.Fatalf("opened = %v, want [%s]", opened, dir)
	}
	if got := app.Status(); got != "Opened log folder" {
		t.Fatalf("success status = %q", got)
	}

	d.mu.Lock()
	d.openPath = func(string) error { return errors.New("no file manager") }
	d.mu.Unlock()
	d.OpenLogFolder(app.SetStatus)
	if got := app.Status(); got != "Open log folder failed: no file manager" {
		t.Fatalf("failure status = %q", got)
	}

	d.SetLog("", "", nil)
	opened = nil
	d.mu.Lock()
	d.openPath = func(path string) error {
		opened = append(opened, path)
		return nil
	}
	d.mu.Unlock()
	d.OpenLogFolder(app.SetStatus)
	if len(opened) != 0 {
		t.Fatalf("opener called without a log dir: %v", opened)
	}
	if got := app.Status(); got != "Open log folder failed: log folder unavailable" {
		t.Fatalf("missing-dir status = %q", got)
	}

	d.SetLog(dir, logPath, nil)
	var copied string
	d.mu.Lock()
	d.copyText = func(text string) error {
		copied = text
		return nil
	}
	d.mu.Unlock()
	d.CopyDiagnostics(app.SetStatus)
	if got := app.Status(); got != "Diagnostics copied" {
		t.Fatalf("copy success status = %q", got)
	}
	for _, want := range []string{
		"Paper diagnostics",
		"version: " + version,
		"os: " + runtime.GOOS,
		"arch: " + runtime.GOARCH,
		"log file: " + logPath,
		"log status: active",
	} {
		if !strings.Contains(copied, want) {
			t.Errorf("copied diagnostics missing %q:\n%s", want, copied)
		}
	}

	d.mu.Lock()
	d.copyText = func(string) error { return errors.New("clipboard unavailable") }
	d.mu.Unlock()
	d.CopyDiagnostics(app.SetStatus)
	if got := app.Status(); got != "Copy diagnostics failed: clipboard unavailable" {
		t.Fatalf("copy failure status = %q", got)
	}
}
