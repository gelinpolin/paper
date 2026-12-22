package main

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"
)

// desktopWorkspaceHost implements shell.WorkspaceHost with MyGo's native
// dialogs and the MyGo Documents controller. All file opens go through
// Documents.Open so MyGo owns the window, watcher, autosave and recovery.
type desktopWorkspaceHost struct {
	win  *mygo.Window
	docs *mygo.Documents[editor.Snapshot]
}

func (h *desktopWorkspaceHost) ChooseFolder() (string, error) {
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    h.win,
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
	res, err := mygo.Dialog.Message(mygo.MessageOptions{
		Parent:             h.win,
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
	if h.docs == nil {
		return
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		abs = path
	}
	go func() {
		if _, err := h.docs.Open(abs); err != nil {
			log.Printf("paper: open %s: %v", abs, err)
			mygo.Dialog.Error("Could not open "+filepath.Base(abs), err.Error())
		}
	}()
}
