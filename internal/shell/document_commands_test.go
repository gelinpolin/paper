package shell_test

import (
	"reflect"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func TestDocumentCommandsShortcutsLeaveSourceUntouched(t *testing.T) {
	app := shell.New(document.New("note.md", "hello\nworld\n"))
	var calls []string
	app.SetDocumentCommands(shell.DocumentCommands{
		QuickOpen:       func() { calls = append(calls, "quick") },
		NextTab:         func() { calls = append(calls, "next") },
		PreviousTab:     func() { calls = append(calls, "prev") },
		ReopenClosedTab: func() { calls = append(calls, "reopen") },
	})
	tr := ui.NewTester(app.Mount, 800, 600)
	defer tr.Close()
	tr.Frame()
	app.State().Select(1, 4)
	app.Apply()
	tr.Frame()
	src := app.Document().Buffer().String()
	version := app.Document().Buffer().Version()
	sel := app.State().Selection()

	tr.Key(ui.Cmd, ui.KeyP)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyT)
	tr.Key(ui.Ctrl, ui.KeyTab)
	tr.Key(ui.Ctrl|ui.Shift, ui.KeyTab)
	tr.Frame()

	want := []string{"quick", "reopen", "next", "prev"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("document command calls = %v, want %v", calls, want)
	}
	if got := app.Document().Buffer().String(); got != src {
		t.Fatalf("document commands changed source to %q", got)
	}
	if got := app.Document().Buffer().Version(); got != version {
		t.Fatalf("document commands changed buffer version to %d, want %d", got, version)
	}
	if got := app.State().Selection(); got != sel {
		t.Fatalf("document commands changed selection to %+v, want %+v", got, sel)
	}
	if app.Document().Buffer().Modified() {
		t.Fatal("document commands marked the buffer modified")
	}
}
