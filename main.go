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
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// version is the build version, overridden with
// -ldflags "-X main.version=...".
var version = "dev"

// documents is the MyGo document controller, captured so file drops can open
// Markdown documents through the shared instance.
var documents *mygo.Documents[editor.Snapshot]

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
	// Load persistent view preferences before MyGo's document controller
	// starts, so the first window mounts with the saved workspace, sidebar
	// and zoom. A bad file logs and falls back to defaults.
	settingsPath := ""
	userDataDir := ""
	if dir, err := mygo.App.Path(mygo.PathUserData); err != nil {
		log.Printf("paper: settings directory: %v", err)
	} else {
		userDataDir = dir
		settingsPath = filepath.Join(dir, "settings.json")
	}
	prefs, err := loadPreferences(settingsPath)
	if err != nil {
		log.Printf("paper: settings: %v (using defaults)", err)
	}
	if n, err := migrateLegacyRecovery(userDataDir); err != nil {
		log.Printf("paper: legacy recovery migration failed: %v", err)
	} else if n > 0 {
		log.Printf("paper: migrated %d legacy recovery copies", n)
	}

	// Register before NewDocuments: MyGo runs OnBeforeQuit listeners in
	// order, and its document controller's listener saves; pending table-cell
	// text must be flushed into the snapshot first.
	mygo.App.OnBeforeQuit(func(_ *mygo.QuitEvent) { flushAllWindowApps() })
	documents = mygo.NewDocuments(documentOptions(prefs))
	// The application menu expands RoleFileMenu from MyGo's document
	// controller, so install it after NewDocuments and before Run.
	installAppMenu(makeMenuActions())
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

// documentOptions configures the desktop document controller. Autosave is off:
// an edited document is written to disk only by an explicit File > Save or
// after the close/quit save prompt (Save / Don't Save / Cancel). MyGo still
// keeps recovery copies of unsaved edits for crash recovery. AskOnQuit makes
// quitting prompt for every edited document instead of writing it silently.
func documentOptions(prefs *preferencesStore) mygo.DocumentsOptions[editor.Snapshot] {
	return mygo.DocumentsOptions[editor.Snapshot]{
		Types: []mygo.DocumentType{
			{Name: "Markdown Document", Extensions: []string{"md", "markdown"}},
		},
		New:   func() editor.Snapshot { return editor.NewBuffer("").Snapshot() },
		Read:  readSnapshot,
		Write: writeSnapshot,
		// Undoing back to what the file holds makes the document unedited.
		Equal:     snapshotsEqual,
		Autosave:  mygo.AutosaveOff,
		AskOnQuit: true,
		Window: func(doc *mygo.Document[editor.Snapshot]) *mygo.Window {
			return newDocumentWindow(doc, documents, prefs)
		},
	}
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

// documentHost adapts MyGo's Document to the shell's FileHost interface.
type documentHost struct {
	doc *mygo.Document[editor.Snapshot]
}

func (h *documentHost) SetSnapshot(snap editor.Snapshot) { h.doc.Set(snap) }

func (h *documentHost) Save() error {
	if err := h.doc.Save(); err != nil {
		if errors.Is(err, mygo.ErrCanceled) {
			return shell.ErrSaveCanceled
		}
		return err
	}
	return nil
}

func (h *documentHost) State() shell.FileState { return fileStateOf(h.doc.State()) }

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

// newDocumentWindow builds the shell app for a MyGo document. MyGo sets the
// window title, represented file and edited state; the shell binds its
// status bar and source buffer to the document's content and state.
func newDocumentWindow(doc *mygo.Document[editor.Snapshot], docs *mygo.Documents[editor.Snapshot], prefs *preferencesStore) *mygo.Window {
	state := doc.State()
	d := document.NewFromSnapshot(state.Path, doc.Content())
	app := shell.New(d)
	if prefs != nil {
		app.SetPreferences(shellPreferencesFromSettings(prefs.Snapshot()))
	}
	app.Bind(&documentHost{doc: doc})
	var win *mygo.Window
	win = mygo.NewWindow(mygo.WindowOptions{
		Width:    900,
		Height:   700,
		StateKey: "main",
		Content:  ui.View(app.Mount),
	})
	// Registered before MyGo's document close listener: commit any pending
	// table-cell text so the close prompt/save sees the user's latest edit.
	win.OnClose(func(_ *mygo.CloseEvent) { app.FlushPending() })
	app.SetWorkspaceHost(&desktopWorkspaceHost{win: win, docs: docs})
	registerWindowApp(win, app)
	win.OnClosed(func() { unregisterWindowApp(win) })
	if prefs != nil {
		app.OnPreferencesChanged(func(p shell.Preferences) {
			if err := prefs.ApplyShellPreferences(p); err != nil {
				log.Printf("paper: settings: %v", err)
			}
			broadcastPreferences(win, app, shellPreferencesFromSettings(prefs.Snapshot()))
		})
	}
	doc.OnStateChange(func(s mygo.DocumentState) {
		win.Update(func() { app.UpdateFileState(fileStateOf(s)) })
	})
	doc.OnReload(func() {
		snap := doc.Content()
		win.Update(func() { app.Reload(snap) })
	})
	app.BindMedia(&dialogMediaHost{win: win})
	win.OnFileDrop(func(e *mygo.FileDropEvent) {
		handleFileDrop(win, app, documents, e.Paths)
	})
	return win
}
