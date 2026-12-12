// Paper is a native Markdown editor whose source is the document.
//
//	go run . README.md
package main

import (
	"fmt"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func main() {
	doc, err := open(os.Args[1:])
	if err != nil {
		log.Fatal(err)
	}
	app := shell.New(doc)
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   title(doc),
			Width:   900,
			Height:  700,
			Content: ui.View(app.Mount),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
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
