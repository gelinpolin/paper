package shell

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	work "github.com/gelinpolin/paper/internal/workspace"
)

// maxTreeDepth bounds how deep the file tree reads a workspace. Folders past
// it keep no children; the normal project tree is far shallower.
const maxTreeDepth = 32

var (
	// filePane is the file tree's 220 DIP sidebar slot, the same width and
	// border as the outline pane.
	filePane = s.Of(s.Width(outlineWidth), s.Height(s.Fill), s.NoShrink(true),
		s.Direction(s.Vertical), s.Gap(2), s.Padding(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border),
		ui.Animate(controlTransition),
		s.Enter(s.Opacity(0), s.X(-8)), s.Exit(s.Opacity(0), s.X(-8)))
	treeHeader  = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(2, 4))
	treeTitle   = s.Of(s.FontSize(13), s.FontWeight(s.Semibold), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
	treeButtons = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(4), s.Padding(0, 4))
	treeButton  = s.Of(s.FontSize(11), s.Padding(3, 6), s.Radius(4),
		s.Cursor(s.CursorPointer), s.TextColor(s.Palette.TextMuted), s.NoShrink(true),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)), ui.Animate(quickTransition))
	treeButtonText = s.Of(s.FontSize(11), s.SingleLine(true))
	treeEmpty      = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(8), s.Padding(16, 8))
	treeHint       = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Wrap(true), s.TextAlign(s.Center))
	treeRow        = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Grow(1), s.MinWidth(0), s.Padding(4, 6), s.Radius(4))
	treeName       = s.Of(s.FontSize(13), s.SingleLine(true))

	promptPanel = s.Of(s.Width(360), s.Direction(s.Vertical), s.Gap(10), s.Padding(16),
		s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(8))
	promptHeading = s.Of(s.FontSize(14), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
	promptInput   = s.Of(s.Width(s.Fill))
	promptError   = s.Of(s.FontSize(12), s.TextColor(s.Palette.Danger), s.Wrap(true))
	promptRow     = s.Of(s.Direction(s.Horizontal), s.Justify(s.End), s.Gap(8))
)

// WorkspaceHost is the desktop integration the file tree needs: native folder
// selection, destructive-delete confirmation, and opening a Markdown file in
// the editor's document lifecycle. main implements it with MyGo; tests use
// fakes, so the shell never needs MyGo's app, dialogs or document package.
type WorkspaceHost interface {
	ChooseFolder() (string, error)
	ConfirmDelete(path, name string) bool
	OpenFile(path string)
}

// SetWorkspaceHost installs the file tree's host integration.
func (a *App) SetWorkspaceHost(h WorkspaceHost) { a.workspaceHost = h }

// FileTreeVisible reports whether the file tree sidebar is shown.
func (a *App) FileTreeVisible() bool { return a.fileTreeVisible.Peek() }

// ToggleFileTree shows or hides the file tree sidebar. The file tree and the
// outline share one sidebar slot, so showing the tree hides the outline.
func (a *App) ToggleFileTree() {
	visible := !a.fileTreeVisible.Peek()
	a.fileTreeVisible.Set(visible)
	if visible {
		a.outlineVisible.Set(false)
		a.outlineChosen.Set("")
		a.outlinePressed = ""
		if root := normalizePath(a.workspaceRoot.Peek()); root != "" &&
			len(a.treeRoots) == 0 && a.workspaceError.Peek() == "" {
			a.loadWorkspace()
			a.syncCurrentFile(a.currentFile())
		}
	} else if a.mounted {
		a.editor.Focus()
	}
	a.notifyPreferences()
}

// fileTreeView builds the workspace sidebar: the folder's base name, the
// file-operation controls, and the collapsible tree of folders and Markdown
// files. It is navigation only and never edits the document source.
func (a *App) fileTreeView() {
	ui.Column().Style(filePane).Children(func() {
		ui.Row().Style(treeHeader).Children(func() {
			ui.Text(func() string { return a.workspaceTitle() }).Style(treeTitle)
			a.treeButton("Open Folder", "Open…", a.openFolderDialog)
		})
		ui.Row().Style(treeButtons).Children(func() {
			a.treeButton("New File", "New File", a.promptNewFile)
			a.treeButton("New Folder", "New Folder", a.promptNewFolder)
		})
		ui.Row().Style(treeButtons).Children(func() {
			a.treeButton("Rename", "Rename", a.promptRename)
			a.treeButton("Delete", "Delete", a.promptDelete)
			a.treeButton("Refresh", "Refresh", a.RefreshWorkspace)
		})
		ui.Show(func() bool { return a.workspaceRoot.Get() == "" && a.workspaceError.Get() == "" }, func() {
			ui.Column().Style(treeEmpty).Children(func() {
				ui.Text("Open a folder to browse files").Style(treeHint)
				a.treeButton("Open Folder", "Open Folder…", a.openFolderDialog)
			})
		})
		ui.Show(func() bool { return a.workspaceError.Get() != "" }, func() {
			ui.Column().Style(treeEmpty).Children(func() {
				ui.Text(func() string { return a.workspaceError.Get() }).Style(treeHint)
				a.treeButton("Open Folder", "Open Folder…", a.openFolderDialog)
			})
		})
		ui.Show(func() bool {
			return a.workspaceRoot.Get() != "" && a.workspaceError.Get() == ""
		}, func() {
			ui.Tree(
				func() []work.Entry {
					a.treeVersion.Get()
					return a.treeRoots
				},
				func(e work.Entry) string { return e.Path },
				func(e work.Entry) []work.Entry {
					if !e.IsDir {
						return nil
					}
					return e.Children
				},
				func(e work.Entry, r ui.TreeRow) { a.fileTreeRow(e, r) },
			).
				Expanded(a.treeExpanded).
				Select(a.treeChosen).
				RowLabel(func(e work.Entry) string { return e.Name }).
				OnActivate(func(e work.Entry) {
					if !e.IsDir {
						a.openEntry(e)
					}
				}).
				Style(s.Of(s.Grow(1), s.MinHeight(0), s.Width(s.Fill))).
				Label("Files")
		})
	})
}

// workspaceTitle is the header's name: the workspace folder's base name, or
// "Files" before one is chosen.
func (a *App) workspaceTitle() string {
	root := a.workspaceRoot.Get()
	if root == "" {
		return "Files"
	}
	if base := filepath.Base(root); base != "" && base != "." && base != string(filepath.Separator) {
		return base
	}
	return root
}

func (a *App) treeButton(label, text string, fn func()) {
	ui.ButtonBase().Style(treeButton).Label(label).Tooltip(label).OnClick(fn).Children(func() {
		ui.Text(text).Style(treeButtonText)
	})
}

// fileTreeRow renders one entry. A single pointer click toggles a folder or
// opens a Markdown file; the tree's arrow and keyboard keys still expand and
// collapse. The bound document's row is tinted so it stays identifiable when
// another row is selected for Rename or Delete.
func (a *App) fileTreeRow(e work.Entry, r ui.TreeRow) {
	entry := e
	r.Element().OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.Clicks != 1 {
			return
		}
		a.activateTreeEntry(entry)
	})
	ui.Row().Style(s.Of(treeRow, s.Dynamic(func() s.Attr {
		if a.isCurrentFile(entry.Path) {
			return s.Of(s.Background(s.Palette.SurfacePressed))
		}
		return s.Of()
	}))).Children(func() {
		ui.Text(entry.Name).Style(s.Of(treeName, s.Dynamic(func() s.Attr {
			if a.isCurrentFile(entry.Path) {
				return s.Of(s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold))
			}
			return s.Of(s.TextColor(s.Palette.Text))
		})))
	})
}

func (a *App) activateTreeEntry(e work.Entry) {
	if e.IsDir {
		a.treeExpanded.Toggle(e.Path)
		return
	}
	a.openEntry(e)
}

// openEntry asks the host to open or focus a Markdown file through the MyGo
// document lifecycle. It changes no buffer in this window.
func (a *App) openEntry(e work.Entry) {
	if e.IsDir {
		return
	}
	root := normalizePath(a.workspaceRoot.Peek())
	p := normalizePath(e.Path)
	if root == "" || !withinRoot(root, p) {
		a.SetStatus("Refusing to open a file outside the workspace")
		return
	}
	if a.workspaceHost == nil {
		a.SetStatus("Opening files is unavailable")
		return
	}
	a.workspaceHost.OpenFile(p)
	a.SetStatus("Opening " + e.Name)
}

// normalizePath returns an absolute, cleaned path for comparisons, or the
// cleaned path when it cannot be made absolute.
func normalizePath(p string) string {
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		return filepath.Clean(abs)
	}
	return filepath.Clean(p)
}

// withinRoot reports whether path is root or a descendant of it. It works on
// cleaned absolute paths and does not let ".." escape the root.
func withinRoot(root, path string) bool {
	root, path = normalizePath(root), normalizePath(path)
	if root == "" || path == "" {
		return false
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// currentFile is the bound document's normalized path from host state. In
// standalone tests it falls back to the document's own path.
func (a *App) currentFile() string {
	p := a.hostState.Get().Path
	if p == "" && a.host == nil {
		p = a.doc.Path()
	}
	return normalizePath(p)
}

// isCurrentFile reports whether path is the bound document. It is a reactive
// binding when read inside a binding, so hostState changes redraw the row.
func (a *App) isCurrentFile(path string) bool {
	cur := a.currentFile()
	return cur != "" && normalizePath(path) == cur
}

// syncCurrentFile selects the bound file in the tree and expands its parent
// folders so the highlighted row is visible.
func (a *App) syncCurrentFile(path string) {
	root := normalizePath(a.workspaceRoot.Peek())
	cur := normalizePath(path)
	if root == "" || cur == "" || !withinRoot(root, cur) {
		return
	}
	if findEntry(a.treeRoots, cur) == nil {
		return
	}
	a.expandAncestors(cur)
	a.treeChosen.Set(cur)
}

func (a *App) expandAncestors(path string) {
	root := normalizePath(a.workspaceRoot.Peek())
	rel, err := filepath.Rel(root, normalizePath(path))
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return
	}
	dir := filepath.Dir(rel)
	if dir == "." || dir == "" {
		return
	}
	acc := root
	for _, part := range strings.Split(dir, string(filepath.Separator)) {
		if part == "" || part == "." || part == ".." {
			continue
		}
		acc = filepath.Join(acc, part)
		a.treeExpanded.Add(acc)
	}
}

func findEntry(entries []work.Entry, target string) *work.Entry {
	if target == "" {
		return nil
	}
	for i := range entries {
		if normalizePath(entries[i].Path) == target {
			return &entries[i]
		}
		if entries[i].IsDir && len(entries[i].Children) > 0 {
			if found := findEntry(entries[i].Children, target); found != nil {
				return found
			}
		}
	}
	return nil
}

func (a *App) selectedEntry() *work.Entry {
	target := normalizePath(a.treeChosen.Peek())
	if target == "" {
		return nil
	}
	return findEntry(a.treeRoots, target)
}

func (a *App) selectedDirectory() string {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		return ""
	}
	if sel := a.selectedEntry(); sel != nil {
		p := normalizePath(sel.Path)
		if withinRoot(root, p) {
			if sel.IsDir {
				return p
			}
			return filepath.Dir(p)
		}
	}
	return root
}

// loadWorkspace reads the workspace folder into the tree. A missing or
// unreadable folder leaves an empty error state rather than crashing the UI.
func (a *App) loadWorkspace() {
	root := normalizePath(a.workspaceRoot.Peek())
	var roots []work.Entry
	errMsg := ""
	if root == "" {
		roots = nil
	} else if info, err := os.Stat(root); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			errMsg = "Folder not found"
		} else {
			errMsg = "Could not open folder: " + err.Error()
		}
	} else if !info.IsDir() {
		errMsg = "Not a folder"
	} else if entries, err := work.Tree(root, maxTreeDepth); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			errMsg = "Folder not found"
		} else {
			errMsg = "Could not read folder: " + err.Error()
		}
	} else {
		roots = entries
	}
	if errMsg != "" {
		a.treeExpanded.Clear()
	}
	a.treeRoots = roots
	a.workspaceError.Set(errMsg)
	a.treeVersion.Set(a.treeVersion.Peek() + 1)
}

// RefreshWorkspace reloads the workspace tree from disk and reports any error
// in the status bar.
func (a *App) RefreshWorkspace() {
	a.loadWorkspace()
	if errMsg := a.workspaceError.Peek(); errMsg != "" {
		a.SetStatus(errMsg)
		return
	}
	if root := a.workspaceRoot.Peek(); root != "" {
		a.SetStatus("Refreshed " + filepath.Base(root))
	}
}

func (a *App) openFolderDialog() {
	if a.workspaceHost == nil {
		a.SetStatus("Open folder is unavailable")
		return
	}
	dir, err := a.workspaceHost.ChooseFolder()
	if err != nil {
		a.SetStatus("Open folder failed: " + err.Error())
		return
	}
	if strings.TrimSpace(dir) == "" {
		return
	}
	a.openWorkspace(dir)
}

func (a *App) openWorkspace(dir string) {
	root := normalizePath(dir)
	if root == "" {
		return
	}
	a.workspaceRoot.Set(root)
	a.treeExpanded.Clear()
	a.loadWorkspace()
	if errMsg := a.workspaceError.Peek(); errMsg != "" {
		a.SetStatus(errMsg)
	} else {
		a.SetStatus("Opened " + filepath.Base(root))
		a.syncCurrentFile(a.currentFile())
	}
	a.notifyPreferences()
}

// checkedWorkspacePath guards an operation to an existing workspace entry
// other than the workspace root itself.
func (a *App) checkedWorkspacePath(path string) (string, error) {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		return "", errors.New("open a folder first")
	}
	p := normalizePath(path)
	if p == "" {
		return "", errors.New("no entry selected")
	}
	if p == root {
		return "", errors.New("cannot modify the workspace folder itself")
	}
	if !withinRoot(root, p) {
		return "", errors.New("path is outside the workspace")
	}
	return p, nil
}

func (a *App) ensureWorkspaceDir(dir string) (string, error) {
	root := normalizePath(a.workspaceRoot.Peek())
	if root == "" {
		return "", errors.New("open a folder first")
	}
	dir = normalizePath(dir)
	if dir == "" || !withinRoot(root, dir) {
		return "", errors.New("target folder is outside the workspace")
	}
	info, err := os.Stat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", errors.New("target is not a folder")
	}
	return dir, nil
}

type promptMode int

const (
	promptNone promptMode = iota
	promptNewFile
	promptNewFolder
	promptRename
)

func (a *App) openPrompt(mode promptMode, title, confirm, initial, target string) {
	a.promptMode = mode
	a.promptTarget = target
	a.promptError.Set("")
	a.promptTitle.Set(title)
	a.promptConfirm.Set(confirm)
	a.promptValue.Set(initial)
	a.promptOpen.Set(true)
}

func (a *App) cancelPrompt() {
	a.promptError.Set("")
	a.promptOpen.Set(false)
}

func (a *App) promptView(backdrop, panel ui.Element) {
	backdrop.Style(s.Of(s.Background(s.RGBA(0, 0, 0, 0.35))))
	panel.Style(promptPanel)
	panel.Children(func() {
		ui.Text(func() string { return a.promptTitle.Get() }).Style(promptHeading)
		ui.TextInput(a.promptValue).
			Placeholder("Name").
			OnSubmit(a.confirmPrompt).
			OnTextKey(func(k ui.TextKey) bool {
				if k.Key == ui.KeyEscape {
					a.cancelPrompt()
					return true
				}
				return false
			}).
			Label("Name").
			Style(promptInput)
		ui.Show(func() bool { return a.promptError.Get() != "" }, func() {
			ui.Text(func() string { return a.promptError.Get() }).Style(promptError)
		})
		ui.Row().Style(promptRow).Children(func() {
			ui.Button("Cancel").OnClick(a.cancelPrompt)
			ui.Button(func() string { return a.promptConfirm.Get() }).OnClick(a.confirmPrompt)
		})
	})
}

func (a *App) promptFail(op string, err error) {
	if err == nil {
		return
	}
	a.promptError.Set(err.Error())
	a.SetStatus(op + " failed: " + err.Error())
}

func (a *App) promptNewFile() {
	if a.workspaceRoot.Peek() == "" {
		a.SetStatus("Open a folder first")
		return
	}
	a.openPrompt(promptNewFile, "New File", "Create", "", a.selectedDirectory())
}

func (a *App) promptNewFolder() {
	if a.workspaceRoot.Peek() == "" {
		a.SetStatus("Open a folder first")
		return
	}
	a.openPrompt(promptNewFolder, "New Folder", "Create", "", a.selectedDirectory())
}

func (a *App) promptRename() {
	entry := a.selectedEntry()
	if entry == nil {
		a.SetStatus("Select a file or folder to rename")
		return
	}
	if _, err := a.checkedWorkspacePath(entry.Path); err != nil {
		a.SetStatus("Rename: " + err.Error())
		return
	}
	a.openPrompt(promptRename, "Rename", "Rename", entry.Name, normalizePath(entry.Path))
}

func (a *App) promptDelete() {
	entry := a.selectedEntry()
	if entry == nil {
		if a.workspaceRoot.Peek() == "" {
			a.SetStatus("Open a folder first")
		} else {
			a.SetStatus("Select a file or folder to delete")
		}
		return
	}
	if err := a.deleteEntry(entry.Path, entry.Name); err != nil {
		a.SetStatus("Delete failed: " + err.Error())
	}
}

func (a *App) confirmPrompt() {
	name := strings.TrimSpace(a.promptValue.Get())
	if err := work.ValidateName(name); err != nil {
		a.promptFail("Name", err)
		return
	}
	switch a.promptMode {
	case promptNewFile:
		dir, err := a.ensureWorkspaceDir(a.promptTarget)
		var path string
		if err == nil {
			path, err = work.CreateMarkdownFile(dir, name, "")
		}
		if err != nil {
			a.promptFail("New File", err)
			return
		}
		a.promptOpen.Set(false)
		a.expandAncestors(path)
		a.loadWorkspace()
		a.treeChosen.Set(normalizePath(path))
		a.SetStatus("Created " + filepath.Base(path))
		if a.workspaceHost != nil {
			a.workspaceHost.OpenFile(normalizePath(path))
		}
	case promptNewFolder:
		dir, err := a.ensureWorkspaceDir(a.promptTarget)
		var path string
		if err == nil {
			path, err = work.CreateFolder(dir, name)
		}
		if err != nil {
			a.promptFail("New Folder", err)
			return
		}
		a.promptOpen.Set(false)
		a.expandAncestors(path)
		a.loadWorkspace()
		a.treeChosen.Set(normalizePath(path))
		a.SetStatus("Created folder " + name)
	case promptRename:
		if err := a.renameEntry(a.promptTarget, name); err != nil {
			a.promptFail("Rename", err)
			return
		}
		a.promptOpen.Set(false)
	case promptNone:
		a.promptOpen.Set(false)
	}
}

func (a *App) renameEntry(oldPath, newName string) error {
	old, err := a.checkedWorkspacePath(oldPath)
	if err != nil {
		return err
	}
	newName = strings.TrimSpace(newName)
	if err := work.ValidateName(newName); err != nil {
		return err
	}
	newPath, err := work.Rename(old, newName)
	if err != nil {
		return err
	}
	newPath = normalizePath(newPath)
	if normalizePath(a.treeChosen.Peek()) == old {
		a.treeChosen.Set(newPath)
	}
	a.expandAncestors(newPath)
	a.loadWorkspace()
	a.SetStatus("Renamed to " + filepath.Base(newPath))
	return nil
}

func (a *App) deleteEntry(path, name string) error {
	p, err := a.checkedWorkspacePath(path)
	if err != nil {
		return err
	}
	if a.workspaceHost == nil {
		return errors.New("delete is unavailable")
	}
	if !a.workspaceHost.ConfirmDelete(p, name) {
		return nil
	}
	if err := work.Remove(p); err != nil {
		return err
	}
	if normalizePath(a.treeChosen.Peek()) == p {
		a.treeChosen.Set("")
	}
	a.treeExpanded.Delete(p)
	a.loadWorkspace()
	a.SetStatus("Deleted " + name)
	return nil
}
