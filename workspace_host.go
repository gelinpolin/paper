package main

import (
	"errors"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
)

// desktopWorkspaceHost implements shell.WorkspaceHost with MyGo's native
// dialogs, system trash, file manager reveal, clipboard and the workbench's
// tab opener. Opening a file from the tree/footer never changes the workspace
// folder; it opens or focuses a tab.
type desktopWorkspaceHost struct {
	wb *appWorkbench
}

func (h *desktopWorkspaceHost) ChooseFolder() (string, error) {
	if h.wb == nil {
		return "", nil
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    h.wb.win,
		Title:     tr("Open Folder"),
		Directory: true,
		Multiple:  false,
	})
	if err != nil || len(paths) == 0 {
		return "", err
	}
	return paths[0], nil
}

func (h *desktopWorkspaceHost) ConfirmDelete(path, name string) bool {
	if h.wb == nil {
		return false
	}
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             h.wb.win,
		Type:               mygo.MessageWarning,
		Title:              trf("Move %s to Trash?", name),
		Message:            trf("Move %q to the Trash? You can restore it from the system Trash or Recycle Bin.", name),
		Buttons:            []string{tr("Cancel"), tr("Move to Trash")},
		DefaultButton:      0,
		CancelButton:       0,
		DestructiveButtons: []int{1},
	})
	if err != nil {
		log.Printf("paper: delete confirmation: %v", err)
		return false
	}
	return res.Button == 1
}

// TrashItem moves a workspace entry to the system Trash/Recycle Bin. It fails
// without deleting anything when the system cannot trash the item.
func (h *desktopWorkspaceHost) TrashItem(path string) error {
	if !mygo.App.IsReady() {
		return errors.New(tr("trash is unavailable"))
	}
	return mygo.Shell.TrashItem(path)
}

// RevealItem selects a workspace entry in the system file manager.
func (h *desktopWorkspaceHost) RevealItem(path string) error {
	if !mygo.App.IsReady() {
		return errors.New(tr("file manager is unavailable"))
	}
	return mygo.Shell.RevealItem(path)
}

// CopyPath puts the entry's absolute path on the clipboard.
func (h *desktopWorkspaceHost) CopyPath(path string) error {
	if !mygo.App.IsReady() {
		return errors.New(tr("clipboard is unavailable"))
	}
	mygo.Clipboard.WriteText(path)
	return nil
}

func (h *desktopWorkspaceHost) OpenFile(path string) {
	if h.wb == nil {
		return
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	h.wb.post(func() {
		if err := h.wb.OpenFile(abs); err != nil {
			mygo.Dialog.Error(trf("Could not open %s", filepath.Base(abs)), err.Error())
		}
	})
}
