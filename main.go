// Paper is a native Markdown editor whose source is the document.
//
//	go run . README.md
package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/recovery"
	"github.com/gelinpolin/paper/internal/shell"
)

func main() {
	doc, err := open(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	app := shell.New(doc)
	var keeper *recovery.Keeper
	mygo.App.WhenReady(func() {
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:   title(doc),
			Width:   900,
			Height:  700,
			Content: ui.View(app.Mount),
		})
		keeper = startRecovery(app, doc, win)
	})
	err = mygo.App.Run()
	if keeper != nil {
		keeper.Stop()
	}
	if err != nil {
		// An abnormal exit keeps the recovery copy: nothing was saved, and
		// the next launch should offer it back.
		log.Fatal(err)
	}
	if err := finish(doc, keeper); err != nil {
		log.Printf("not saved on exit: %v", err)
	}
}

// finish saves a clean exit's unsaved edits, so the file and the window agree,
// then drops the recovery copy. If the save is refused, the copy stays for the
// next launch; the .md is never written over another writer's change.
func finish(doc *document.Document, keeper *recovery.Keeper) error {
	if doc.Modified() {
		if err := doc.Save(); err != nil {
			return err
		}
	}
	if keeper != nil {
		keeper.Discard()
	}
	return nil
}

// startRecovery restores the copy of unsaved edits a previous run left, when
// the file is still the one it was made from, and starts writing a new copy
// while the buffer is dirty. It returns nil when there is nothing to recover.
// The keeper's error callback runs on the keeper goroutine, so it reaches the
// status line through win.Update.
func startRecovery(app *shell.App, doc *document.Document, win *mygo.Window) *recovery.Keeper {
	path := doc.Path()
	if path == "" {
		return nil
	}
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		app.SetStatus("Recovery unavailable: " + err.Error())
		return nil
	}
	store, err := recovery.New(filepath.Join(dir, "recovery"))
	if err != nil {
		app.SetStatus("Recovery unavailable: " + err.Error())
		return nil
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	key := recovery.Key(path)
	if recovery.Restore(store, key, doc.Buffer(), path) {
		app.SetStatus("Restored unsaved changes")
	}
	k := recovery.NewKeeper(store, key, doc.Buffer(), path)
	k.OnError(func(err error) {
		win.Update(func() { app.SetStatus("Recovery failed: " + err.Error()) })
	})
	k.Start()
	app.SetOnSaved(k.Discard)
	return k
}

func open(args []string) (*document.Document, error) {
	switch len(args) {
	case 0:
		return document.New("", ""), nil
	case 1:
		return document.Open(args[0])
	default:
		return nil, fmt.Errorf("usage: paper [file.md]")
	}
}

func title(doc *document.Document) string {
	if path := doc.Path(); path != "" {
		return path
	}
	return "Untitled — Paper"
}
