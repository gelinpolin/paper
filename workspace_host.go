package main

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
)

// desktopWorkspaceHost implements shell.WorkspaceHost with MyGo's native
// dialogs and the workbench's tab opener. Opening a file from the tree/footer
// never changes the workspace folder; it opens or focuses a tab.
type desktopWorkspaceHost struct {
	wb *appWorkbench
}

func (h *desktopWorkspaceHost) ChooseFolder() (string, error) {
	if h.wb == nil {
		return "", nil
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    h.wb.win,
		Title:     "Open Folder",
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
		Title:              "Delete " + name + "?",
		Message:            fmt.Sprintf("Delete %q? This cannot be undone.", name),
		Buttons:            []string{"Cancel", "Delete"},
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
			log.Printf("paper: open %s: %v", abs, err)
			mygo.Dialog.Error("Could not open "+filepath.Base(abs), err.Error())
		}
	})
}
