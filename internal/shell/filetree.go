package shell

import (
	"errors"
	"log"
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
	// filePanel fills the area above the bottom sidebar tabs: the Files
	// header, the tree (rooted at the workspace folder) and the Add Folder
	// footer. The sidebar pane supplies the width, surface and motion.
	filePanel = s.Of(s.Direction(s.Vertical), s.Gap(0),
		s.Grow(1), s.Width(s.Fill), s.MinHeight(0),
		s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border))
	treeHeader = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(2), s.NoShrink(true), s.Padding(6, 10, 4, 10))
	treeTitle  = s.Of(s.FontSize(15), s.FontWeight(s.Semibold), s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.TextColor(s.Palette.Text))
	iconButton = s.Of(s.Padding(4), s.Radius(4), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	iconGlyph    = s.Of(s.Width(16), s.Height(16))
	treeRule     = s.Of(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border), s.NoShrink(true))
	treeEmpty    = s.Of(s.Direction(s.Vertical), s.Align(s.Center), s.Gap(8), s.Padding(16, 8))
	treeHint     = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.Wrap(true), s.TextAlign(s.Center))
	treeList     = s.Of(s.Grow(1), s.MinHeight(0), s.Width(s.Fill), s.Padding(4, 6))
	treeRow      = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(5), s.Grow(1), s.Width(s.Fill), s.MinWidth(0), s.Padding(4, 2), s.Radius(5))
	treeIcon     = s.Of(s.Width(15), s.Height(15), s.NoShrink(true), s.TextColor(s.Palette.TextMuted))
	treeName     = s.Of(s.FontSize(13), s.SingleLine(true), s.Grow(1), s.MinWidth(0))
	currentBadge = s.Of(s.Padding(1, 5), s.Radius(9), s.FontSize(10), s.FontWeight(s.Semibold),
		s.SingleLine(true), s.NoShrink(true),
		s.Background(s.LightDark(s.RGBA(34, 160, 90, 0.16), s.RGBA(90, 204, 133, 0.20))),
		s.TextColor(s.LightDark(s.RGBA(23, 122, 66, 1), s.RGBA(122, 217, 158, 1))))
	rowMore = s.Of(s.Padding(2), s.Radius(4), s.Cursor(s.CursorPointer), s.NoShrink(true),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)))
	addFolderRow = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(8), s.NoShrink(true),
		s.Width(s.Fill), s.Padding(6, 12), s.Cursor(s.CursorPointer),
		s.TextColor(s.Palette.TextMuted),
		s.Hover(s.Background(s.Palette.SurfaceHover)),
		s.Pressed(s.Background(s.Palette.SurfacePressed)))
	addFolderText = s.Of(s.FontSize(12), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))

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

// SetOnWorkspaceEdit sets what runs after a successful workspace tree edit
// (new file/folder, rename, delete or refresh), so other tabs sharing the
// workspace can reload their own trees.
func (a *App) SetOnWorkspaceEdit(fn func()) { a.onWorkspaceEdit = fn }

// SetOnWorkspaceRename sets what runs after a successful Files-panel rename,
// with the old and new absolute paths, so open documents and their session
// entries follow the renamed file or folder.
func (a *App) SetOnWorkspaceRename(fn func(oldPath, newPath string)) {
	a.onWorkspaceRename = fn
}

func (a *App) workspaceEdited() {
	if a.onWorkspaceEdit != nil {
		a.onWorkspaceEdit()
	}
}

// ReloadWorkspaceTree re-reads the configured workspace folder into this
// app's tree without changing status text, sidebar selection or preferences.
// It is used to keep sibling tabs in sync after another tab edits the tree.
func (a *App) ReloadWorkspaceTree() {
	if normalizePath(a.workspaceRoot.Peek()) == "" {
		return
	}
	a.loadWorkspace()
	a.syncCurrentFile(a.currentFile())
}

// FileTreeVisible reports whether the Files tab is the shown sidebar panel.
func (a *App) FileTreeVisible() bool {
	return a.SidebarVisible() && a.sidebarTab.Peek() == sidebarTabFilesIndex
}

// ToggleFileTree shows the Files tab, or hides the sidebar when Files already
// is the shown panel.
func (a *App) ToggleFileTree() {
	if a.FileTreeVisible() {
		a.hideSidebar()
		return
	}
	a.showSidebarTab(sidebarTabFilesIndex)
}

// fileTreeView builds the Files tab panel: a Files header with new-file,
// new-folder and workspace actions, the collapsible tree rooted at the
// workspace folder with a current-file badge, and an Add Folder footer that
// opens or switches the workspace. The panel never edits the document source.
func (a *App) fileTreeView() {
	ui.Column().Style(filePanel).Children(func() {
		ui.Row().Style(treeHeader).Children(func() {
			ui.Text("Files").Style(treeTitle)
			a.iconButton("New File", filePlusIcon, a.NewFile)
			a.iconButton("New Folder", folderPlusIcon, a.NewFolder)
			a.workspaceMoreButton("Workspace actions")
		})
		ui.Box().Style(treeRule)
		ui.Show(func() bool { return a.workspaceRoot.Get() == "" && a.workspaceError.Get() == "" }, func() {
			ui.Column().Style(treeEmpty).Children(func() {
				ui.Text("Open a folder to browse files").Style(treeHint)
			})
		})
		ui.Show(func() bool { return a.workspaceError.Get() != "" }, func() {
			ui.Column().Style(treeEmpty).Children(func() {
				ui.Text(func() string { return a.workspaceError.Get() }).Style(treeHint)
			})
		})
		ui.Show(func() bool {
			return a.workspaceRoot.Get() != "" && a.workspaceError.Get() == ""
		}, func() {
			ui.Tree(
				func() []work.Entry {
					a.treeVersion.Get()
					root := normalizePath(a.workspaceRoot.Get())
					if root == "" || a.workspaceError.Get() != "" {
						return nil
					}
					return []work.Entry{{
						Path:     root,
						Name:     a.workspaceTitle(),
						IsDir:    true,
						Children: a.treeRoots,
					}}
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
				Indent(12).
				Style(treeList).
				Label("Files")
		})
		ui.Box().Style(treeRule)
		ui.Box().Style(addFolderRow).Role(ui.RoleButton).Label("Add Folder").
			OnClick(a.OpenFolder).Children(func() {
			ui.Icon(folderPlusIcon).Style(iconGlyph)
			ui.Text("Add Folder").Style(addFolderText)
		})
	})
}

// iconButton is a compact icon-only action for the Files header.
func (a *App) iconButton(label string, icon *ui.SVG, fn func()) ui.Element {
	return ui.Box().Style(iconButton).Role(ui.RoleButton).Label(label).OnClick(fn).
		Children(func() {
			ui.Icon(icon).Style(iconGlyph)
		})
}

// workspaceMoreButton opens the workspace/file actions menu from an ellipsis
// icon, used in the Files header and on the workspace root row.
func (a *App) workspaceMoreButton(label string) ui.Element {
	return ui.Box().Style(iconButton).Role(ui.RoleButton).Label(label).
		PopoverMenuButton(func(m *ui.Menu) {
			m.Item("New File…").OnClick(a.NewFile)
			m.Item("New Folder…").OnClick(a.NewFolder)
			m.Separator()
			m.Item("Rename…").OnClick(a.RenameSelected)
			m.Item("Delete…").OnClick(a.DeleteSelected)
			m.Separator()
			m.Item("Refresh").OnClick(a.RefreshWorkspace)
			m.Item("Open Folder…").OnClick(a.OpenFolder)
		}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}}).
		Children(func() {
			ui.Icon(ellipsisIcon).Style(iconGlyph)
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

// fileTreeRow renders one entry: an icon, its name and, for the active
// document, a rounded highlight and a Current badge. The workspace root also
// carries an ellipsis workspace-actions button. A single pointer click
// toggles a folder or opens a Markdown file; the tree's arrow and keyboard
// keys still expand and collapse.
func (a *App) fileTreeRow(e work.Entry, r ui.TreeRow) {
	entry := e
	isRoot := entry.IsDir && normalizePath(entry.Path) == normalizePath(a.workspaceRoot.Peek())
	r.Element().OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerRelease || ev.Button != 0 || ev.Clicks != 1 {
			return
		}
		// Clicks on the root row's ellipsis button open its menu; they must
		// not also toggle the workspace folder.
		if isRoot && ev.X >= r.Element().Size().Peek().Width-28 {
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
		icon := fileTextIcon
		if entry.IsDir {
			icon = folderIcon
		}
		ui.Icon(icon).Style(treeIcon)
		ui.Text(entry.Name).Style(s.Of(treeName, s.Dynamic(func() s.Attr {
			if a.isCurrentFile(entry.Path) {
				return s.Of(s.TextColor(s.Palette.Text), s.FontWeight(s.Semibold))
			}
			return s.Of(s.TextColor(s.Palette.Text))
		})))
		ui.Show(func() bool { return !entry.IsDir && a.isCurrentFile(entry.Path) }, func() {
			ui.Box().Style(currentBadge).Children(func() {
				ui.Text("Current")
			})
		})
		if isRoot {
			ui.Box().Style(rowMore).Role(ui.RoleButton).Label("Workspace folder actions").
				PopoverMenuButton(func(m *ui.Menu) {
					m.Item("New File…").OnClick(a.NewFile)
					m.Item("New Folder…").OnClick(a.NewFolder)
					m.Separator()
					m.Item("Refresh").OnClick(a.RefreshWorkspace)
					m.Item("Open Folder…").OnClick(a.OpenFolder)
				}, ui.PopoverMenuButtonOptions{Placement: ui.Placement{Align: s.End}}).
				Children(func() {
					ui.Icon(ellipsisIcon).Style(s.Of(s.Width(14), s.Height(14)))
				})
		}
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

// fileOutsideWorkspace reports whether the active document is saved inside a
// configured workspace folder. Untitled documents and no-workspace states do
// not count as outside; the status bar shows a persistent notice otherwise.
func (a *App) fileOutsideWorkspace() bool {
	root := normalizePath(a.workspaceRoot.Get())
	cur := a.currentFile()
	return root != "" && cur != "" && !withinRoot(root, cur)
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
		log.Printf("paper: workspace %s: %s", root, errMsg)
	}
	if root != "" && errMsg == "" {
		// The synthetic root row is open by default so the workspace
		// contents are visible as soon as a folder is chosen or loaded.
		a.treeExpanded.Add(root)
	}
	a.treeRoots = roots
	a.workspaceError.Set(errMsg)
	a.treeVersion.Set(a.treeVersion.Peek() + 1)
}

// OpenFolder shows the workspace host's folder picker and, when a folder is
// chosen, loads it and reveals the Files tab. Canceling leaves state and the
// sidebar as they were.
func (a *App) OpenFolder() { a.openFolderDialog() }

// RefreshWorkspace reloads the workspace tree from disk, reveals the Files
// tab when a workspace is configured, and reports any error in the status bar.
func (a *App) RefreshWorkspace() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.loadWorkspace()
	if errMsg := a.workspaceError.Peek(); errMsg != "" {
		a.SetStatus(errMsg)
		return
	}
	if root := a.workspaceRoot.Peek(); root != "" {
		a.SetStatus("Refreshed " + filepath.Base(root))
	}
	a.workspaceEdited()
}

func (a *App) openFolderDialog() {
	if a.workspaceHost == nil {
		a.SetStatus("Open folder is unavailable")
		return
	}
	dir, err := a.workspaceHost.ChooseFolder()
	if err != nil {
		log.Printf("paper: open folder: %v", err)
		a.SetStatus("Open folder failed: " + err.Error())
		return
	}
	if strings.TrimSpace(dir) == "" {
		return
	}
	a.openWorkspace(dir)
	a.showSidebarTab(sidebarTabFilesIndex)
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
	log.Printf("paper: %s failed: %v", op, err)
	a.promptError.Set(err.Error())
	a.SetStatus(op + " failed: " + err.Error())
}

// NewFile opens the in-window New File prompt for the selected tree entry's
// directory (or the workspace root) and reveals the Files tab.
func (a *App) NewFile() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptNewFile()
}

// NewFolder opens the New Folder prompt and reveals the Files tab.
func (a *App) NewFolder() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptNewFolder()
}

// RenameSelected opens the rename prompt for the selected tree entry and
// reveals the Files tab.
func (a *App) RenameSelected() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptRename()
}

// DeleteSelected confirms and deletes the selected tree entry after revealing
// the Files tab.
func (a *App) DeleteSelected() {
	if a.workspaceRoot.Peek() != "" {
		a.showSidebarTab(sidebarTabFilesIndex)
	}
	a.promptDelete()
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
		a.workspaceEdited()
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
		a.workspaceEdited()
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
	info, err := os.Stat(old)
	if err != nil {
		return err
	}
	newName = strings.TrimSpace(newName)
	if err := work.ValidateName(newName); err != nil {
		return err
	}
	if !info.IsDir() {
		// Files-panel files are Markdown documents; keep that true so an open
		// tab's session path is restored on the next launch. Extensionless
		// names get .md like New File; other extensions are rejected clearly.
		switch {
		case filepath.Ext(newName) == "":
			newName += ".md"
		case !work.MarkdownExt(newName):
			return errors.New("Markdown file names must use .md or .markdown")
		}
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
	if a.onWorkspaceRename != nil {
		a.onWorkspaceRename(old, newPath)
	}
	a.workspaceEdited()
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
	a.workspaceEdited()
	return nil
}
