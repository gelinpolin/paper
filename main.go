// Paper is a native Markdown editor whose source is the document.
//
//	paper [flags] [file.md ...]
package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo"
	_ "github.com/egoist/mygo/locales/zh-Hans"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/i18n"
	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/shell"
)

// version is the build version, overridden with
// -ldflags "-X main.version=...".
var version = "dev"

// workbench is the single window and its document tabs.
var workbench *appWorkbench

const usageText = `Paper — native Markdown editor

Usage:
  paper [flags] [file.md ...]

Flags:
  -h, --help      show this help
  -v, --version   show the version

Use -- before a file name that starts with -.`

type cliAction int

const (
	cliRun cliAction = iota
	cliHelp
	cliVersion
)

type cliOptions struct {
	action cliAction
	files  []string
}

// parseArgs separates Paper's flags from the Markdown files MyGo opens.
func parseArgs(args []string) (cliOptions, error) {
	var opts cliOptions
	flags := true
	for _, arg := range args {
		if flags && arg == "--" {
			flags = false
			continue
		}
		if flags {
			switch arg {
			case "-h", "--help":
				return cliOptions{action: cliHelp}, nil
			case "-v", "--version":
				return cliOptions{action: cliVersion}, nil
			}
			if strings.HasPrefix(arg, "-") && arg != "-" {
				return cliOptions{}, fmt.Errorf("unknown flag: %s", arg)
			}
		}
		opts.files = append(opts.files, arg)
	}
	return opts, nil
}

// checkFiles rejects missing files, directories and unsupported extensions up
// front: MyGo's command line scan only opens existing regular files of a
// registered document type.
func checkFiles(files []string) error {
	for _, path := range files {
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if info.IsDir() {
			return fmt.Errorf("%s is a directory", path)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("%s: not a regular file", path)
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".md", ".markdown":
		default:
			return fmt.Errorf("%s: unsupported file type (want .md or .markdown)", path)
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		if err := f.Close(); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "paper: %v\n", err)
		fmt.Fprintln(os.Stderr, "Try 'paper --help' for usage.")
		os.Exit(2)
	}
	switch opts.action {
	case cliHelp:
		fmt.Println(usageText)
		return
	case cliVersion:
		fmt.Printf("paper %s\n", version)
		return
	}
	if err := checkFiles(opts.files); err != nil {
		fmt.Fprintf(os.Stderr, "paper: %v\n", err)
		os.Exit(1)
	}
	// MyGo opens the documents named in os.Args itself; pass only the
	// positional files so flags can never look like document paths.
	os.Args = append([]string{os.Args[0]}, opts.files...)
	mygo.App.SetName("Paper")
	mygo.App.SetVersion(version)
	// MyGo Updater provides the native update window, background checks and
	// the install/relaunch flow backed by the Ed25519 key compiled into the app.
	mygo.Use(updater.Plugin)
	// Local diagnostics live beside the user's other Paper data. Redirecting
	// the standard logger keeps existing failure logs while making them
	// retrievable when a GUI launch hides stderr (for example Windows
	// -H=windowsgui).
	userDataDir := ""
	var userDataErr error
	if dir, err := mygo.App.Path(mygo.PathUserData); err != nil {
		userDataErr = err
	} else {
		userDataDir = dir
	}
	// Local diagnostics are installed around the app body so a main-goroutine
	// panic is logged while paper.log is still open. Panics before logging is
	// initialized (CLI validation/path resolution) and panics in other
	// goroutines remain stderr-only.
	runWithLogging(userDataDir, func(logPath string, logErr error) {
		if userDataErr != nil {
			log.Printf("paper: settings directory: %v", userDataErr)
		}
		if logErr != nil {
			log.Printf("paper: diagnostics: %v", logErr)
		}
		logStartup(version, userDataDir, logPath)
		// Paper ships English and Simplified Chinese. MyGo's own controls,
		// dialogs and editor menus follow the app locale; the System choice
		// matches the desktop's preferred languages through PreferredLanguages
		// before the app loop starts.
		mygo.App.SetLanguages(i18n.English, i18n.Chinese)
		i18n.SetSystemPreferred(func() []string { return mygo.App.PreferredLanguages() })
		// Load persistent view preferences before MyGo's document controller
		// starts, so the first window mounts with the saved workspace, sidebar
		// and zoom. A bad file logs and falls back to defaults.
		settingsPath := ""
		if userDataDir != "" {
			settingsPath = filepath.Join(userDataDir, "settings.json")
		}
		prefs, err := loadPreferences(settingsPath)
		if err != nil {
			log.Printf("paper: settings: %v (using defaults)", err)
		}
		// Mirror the stored language choice into MyGo's own locale so native
		// dialogs/roles/editor menus match Paper's interface language. System
		// clears any previous override and follows the desktop.
		if choice := prefs.Snapshot().Language; i18n.NormalizeChoice(choice) == i18n.System {
			mygo.App.SetLocale("")
		} else {
			mygo.App.SetLocale(i18n.NormalizeChoice(choice))
		}
		mygo.App.OnLocaleChanged(func(string) {
			if workbench != nil && workbench.languageChoice() == i18n.System {
				lang := i18n.Resolve(i18n.System)
				if workbench.shellWin != nil && workbench.shellWin.Language() != lang {
					workbench.applyLanguage(i18n.System)
				}
			}
		})
		var recStore *recovery.Store
		if userDataDir != "" {
			if s, err := recovery.New(filepath.Join(userDataDir, "recovery")); err != nil {
				log.Printf("paper: recovery: %v", err)
			} else {
				recStore = s
			}
		}
		if recStore != nil {
			if n, err := importLegacyRecovery(userDataDir, recStore); err != nil {
				log.Printf("paper: recovery import: %v", err)
			} else if n > 0 {
				log.Printf("paper: imported %d recovery copies", n)
			}
		}

		// One window holds every open document as a tab. Pending table-cell text
		// is flushed into each tab's snapshot before the quit/close prompts decide
		// what to save.
		mygo.App.OnBeforeQuit(func(_ *mygo.QuitEvent) { workbench.flushAll() })
		workbench = newWorkbench(prefs, recStore)
		// The custom File menu is built by Paper itself; document tabs are
		// workbench state rather than MyGo's one-window-per-document controller.
		installAppMenu(makeMenuActions())
		mygo.App.OnOpenFiles(func(paths []string) {
			mygo.App.WhenReady(func() {
				win := workbench.win
				if win == nil {
					return
				}
				win.Update(func() {
					workbench.openFiles(paths)
				})
			})
		})
		mygo.App.WhenReady(func() {
			win := mygo.NewWindow(mygo.WindowOptions{
				Width:    900,
				Height:   700,
				StateKey: "main",
				Content:  ui.View(workbench.Mount),
			})
			workbench.win = win
			win.OnClose(func(e *mygo.CloseEvent) {
				workbench.flushAll()
				if !workbench.closeAll() {
					e.PreventDefault()
				}
			})
			win.OnClosed(func() { unregisterWindowApp(win) })
			win.OnFocus(func() {
				win.Update(func() { workbench.refreshFileStates() })
			})
			win.OnFileDrop(func(e *mygo.FileDropEvent) {
				handleFileDrop(win, workbench, e.Paths)
			})
			workbench.startup(opts.files)
			for _, tab := range workbench.tabs {
				if tab.path != "" {
					_ = mygo.App.AddRecentDocument(tab.path)
				}
			}
			workbench.refreshMenu()
		})
		if err := mygo.App.Run(); err != nil {
			log.Fatal(err)
		}
		logShutdown()
	})
}

// readSnapshot saves the exact bytes of the file: per-line endings and all
// characters stay in the editor buffer's immutable snapshot.
func readSnapshot(r io.Reader) (editor.Snapshot, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return editor.Snapshot{}, err
	}
	if !utf8.Valid(data) {
		return editor.Snapshot{}, errors.New("file is not valid UTF-8 text")
	}
	if bytes.IndexByte(data, 0) >= 0 {
		return editor.Snapshot{}, errors.New("file contains binary NUL bytes")
	}
	return editor.NewBuffer(string(data)).Snapshot(), nil
}

// writeSnapshot writes the snapshot's exact bytes, each line with its own
// ending.
func writeSnapshot(w io.Writer, snap editor.Snapshot) error {
	_, err := snap.WriteTo(w)
	return err
}

// snapshotsEqual compares the source text byte for byte and each line's
// ending. Snapshot.String keeps only LF, so endings are compared separately.
func snapshotsEqual(a, b editor.Snapshot) bool {
	if a.Len() != b.Len() {
		return false
	}
	if !snapshotContentEqual(a, b) {
		return false
	}
	lines := a.LineCount()
	if b.LineCount() != lines {
		return false
	}
	for i := 0; i < lines; i++ {
		if a.LineEndingAt(i) != b.LineEndingAt(i) {
			return false
		}
	}
	return true
}

// snapshotContentEqual compares the normalized text chunk by chunk without
// copying either snapshot into one string.
func snapshotContentEqual(a, b editor.Snapshot) bool {
	same, off := true, 0
	a.Chunks(0, a.Len(), func(sa string) bool {
		pos := 0
		b.Chunks(off, off+len(sa), func(sb string) bool {
			if len(sb) > len(sa)-pos || sa[pos:pos+len(sb)] != sb {
				same = false
				return false
			}
			pos += len(sb)
			return true
		})
		if same && pos != len(sa) {
			same = false
		}
		off += len(sa)
		return same
	})
	return same && off == a.Len()
}

func fileStateOf(s mygo.DocumentState) shell.FileState {
	return shell.FileState{
		Name:     s.Name,
		Path:     s.Path,
		Edited:   s.Edited,
		ReadOnly: s.ReadOnly,
		Conflict: s.Conflict,
		Deleted:  s.Deleted,
	}
}
