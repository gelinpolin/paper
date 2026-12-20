package shell_test

import (
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func keyedApp(t *testing.T, src string, a, b int) (*shell.App, *ui.Tester) {
	t.Helper()
	app := shell.New(document.New("t.md", src))
	tr := ui.NewTester(app.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	app.State().Select(a, b)
	app.Apply()
	tr.Frame()
	return app, tr
}

func pressTypora(tr *ui.Tester, macMods, pcMods ui.Modifiers, key ui.Key) {
	if runtime.GOOS == "darwin" {
		tr.Key(macMods, key)
		return
	}
	tr.Key(pcMods, key)
}

func TestTyporaFormatShortcuts(t *testing.T) {
	cases := []struct {
		name    string
		src     string
		a, b    int
		macM    ui.Modifiers
		pcM     ui.Modifiers
		key     ui.Key
		want    string
		wantSel editor.Selection
	}{
		{"strong", "abc", 0, 3, ui.Cmd, ui.Cmd, ui.KeyB, "**abc**", editor.Selection{Anchor: 2, Head: 5}},
		{"emphasis", "abc", 0, 3, ui.Cmd, ui.Cmd, ui.KeyI, "*abc*", editor.Selection{Anchor: 1, Head: 4}},
		{"underline", "abc", 0, 3, ui.Cmd, ui.Cmd, ui.KeyU, "<u>abc</u>", editor.Selection{Anchor: 3, Head: 6}},
		{"code", "abc", 0, 3, ui.Cmd | ui.Shift, ui.Cmd | ui.Shift, ui.KeyBackquote, "\x60abc\x60", editor.Selection{Anchor: 1, Head: 4}},
		{"strike", "abc", 0, 3, ui.Ctrl | ui.Shift, ui.Alt | ui.Shift, ui.KeyBackquote, "~~abc~~", editor.Selection{Anchor: 2, Head: 5}},
		{"link", "abc", 0, 3, ui.Cmd, ui.Cmd, ui.KeyK, "[abc]()", editor.Selection{Anchor: 6, Head: 6}},
		{"image", "abc", 0, 3, ui.Cmd | ui.Ctrl, ui.Cmd | ui.Shift, ui.KeyI, "![abc]()", editor.Selection{Anchor: 7, Head: 7}},
		{"clear format", "**abc**", 2, 5, ui.Cmd, ui.Cmd, ui.KeyBackslash, "abc", editor.Selection{Anchor: 0, Head: 3}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.name == "strike" {
				app, tr := keyedApp(t, tc.src, tc.a, tc.b)
				if runtime.GOOS == "darwin" {
					tr.Key(ui.Ctrl|ui.Shift, ui.KeyBackquote)
				} else {
					tr.Key(ui.Alt|ui.Shift, ui.Key5)
				}
				tr.Frame()
				if got := app.Document().Buffer().String(); got != tc.want {
					t.Fatalf("got %q, want %q", got, tc.want)
				}
				if got := app.State().Selection(); got != tc.wantSel {
					t.Fatalf("selection %+v, want %+v", got, tc.wantSel)
				}
				return
			}
			app, tr := keyedApp(t, tc.src, tc.a, tc.b)
			pressTypora(tr, tc.macM, tc.pcM, tc.key)
			tr.Frame()
			if got := app.Document().Buffer().String(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
			if got := app.State().Selection(); got != tc.wantSel {
				t.Fatalf("selection %+v, want %+v", got, tc.wantSel)
			}
		})
	}
}

func TestTyporaParagraphShortcuts(t *testing.T) {
	for level, key := range map[int]ui.Key{1: ui.Key1, 2: ui.Key2, 3: ui.Key3, 4: ui.Key4, 5: ui.Key5, 6: ui.Key6} {
		app, tr := keyedApp(t, "title", 0, 0)
		tr.Key(ui.Cmd, key)
		tr.Frame()
		want := ""
		for i := 0; i < level; i++ {
			want += "#"
		}
		want += " title"
		if got := app.Document().Buffer().String(); got != want {
			t.Errorf("heading %d got %q, want %q", level, got, want)
		}
	}
	app, tr := keyedApp(t, "## title", 2, 2)
	tr.Key(ui.Cmd, ui.Key0)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "title" {
		t.Errorf("paragraph got %q", got)
	}
	app, tr = keyedApp(t, "title", 0, 0)
	tr.Key(ui.Cmd, ui.KeyEqual)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "# title" {
		t.Errorf("increase got %q", got)
	}
	tr.Key(ui.Cmd, ui.KeyMinus)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "## title" {
		t.Errorf("decrease got %q", got)
	}
	app, tr = keyedApp(t, "a\nb\n", 0, 4)
	pressTypora(tr, ui.Cmd|ui.Alt, ui.Cmd|ui.Shift, ui.KeyQ)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "> a\n> b\n" {
		t.Errorf("quote got %q", got)
	}
	app, tr = keyedApp(t, "a\nb\n", 0, 4)
	pressTypora(tr, ui.Cmd|ui.Alt, ui.Cmd|ui.Shift, ui.KeyBracketLeft)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "1. a\n2. b\n" {
		t.Errorf("ordered list got %q", got)
	}
	app, tr = keyedApp(t, "a\nb\n", 0, 4)
	pressTypora(tr, ui.Cmd|ui.Alt, ui.Cmd|ui.Shift, ui.KeyBracketRight)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "- a\n- b\n" {
		t.Errorf("unordered list got %q", got)
	}
	app, tr = keyedApp(t, "code\n", 0, 0)
	pressTypora(tr, ui.Cmd|ui.Alt, ui.Cmd|ui.Shift, ui.KeyK)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "\x60\x60\x60\ncode\n\x60\x60\x60\n" {
		t.Errorf("code fence got %q", got)
	}
	app, tr = keyedApp(t, "x = 1\n", 0, 0)
	pressTypora(tr, ui.Cmd|ui.Alt, ui.Cmd|ui.Shift, ui.KeyM)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "$$\nx = 1\n$$\n" {
		t.Errorf("math block got %q", got)
	}
	app, tr = keyedApp(t, "", 0, 0)
	pressTypora(tr, ui.Cmd|ui.Alt, ui.Cmd, ui.KeyT)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "|  |  |\n| --- | --- |\n|  |  |\n" {
		t.Errorf("table got %q", got)
	}
}

func TestTyporaEditingAndViewShortcuts(t *testing.T) {
	app, tr := keyedApp(t, "hello world", 2, 2)
	tr.Key(ui.Cmd, ui.KeyD)
	tr.Frame()
	if got := app.State().Selection(); got != (editor.Selection{Anchor: 0, Head: 5}) {
		t.Fatalf("select word %+v", got)
	}
	if got := app.Document().Buffer().String(); got != "hello world" {
		t.Fatalf("select word changed source %q", got)
	}
	app, tr = keyedApp(t, "hello\nworld\n", 2, 2)
	tr.Key(ui.Cmd, ui.KeyJ)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "hello\nworld\n" {
		t.Fatalf("jump changed source %q", got)
	}
	app, tr = keyedApp(t, "# One\n\ntext\n", 0, 0)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyL)
	tr.Frame()
	if !app.OutlineVisible() {
		t.Fatal("sidebar shortcut did not show the outline")
	}
	tr.Key(ui.Cmd|ui.Shift, ui.KeyL)
	tr.Frame()
	if app.OutlineVisible() {
		t.Fatal("sidebar shortcut did not hide the outline")
	}
	app, tr = keyedApp(t, "abc", 0, 0)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyV)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "abc" {
		t.Fatalf("paste plain changed source to %q", got)
	}
}

func TestTyporaSourceModeShortcut(t *testing.T) {
	const src = "# Title\n\n**bold** and `code`\n\n```go\nx := 1\n```\n"
	app, tr := keyedApp(t, src, len(src), len(src))
	if len(app.State().Replacements()) == 0 {
		t.Fatal("live preview did not build replacements")
	}
	tr.Key(ui.Cmd, ui.KeySlash)
	tr.Frame()
	if len(app.State().Replacements()) != 0 || len(app.State().Blocks()) != 0 {
		t.Fatalf("source mode kept derived decorations: repl=%d blocks=%d",
			len(app.State().Replacements()), len(app.State().Blocks()))
	}
	if got := app.Document().Buffer().String(); got != src {
		t.Fatalf("source mode changed source to %q", got)
	}
	tr.Key(ui.Cmd, ui.KeySlash)
	tr.Frame()
	if len(app.State().Replacements()) == 0 {
		t.Fatal("leaving source mode did not restore live preview")
	}
	if got := app.Document().Buffer().String(); got != src {
		t.Fatalf("leaving source mode changed source to %q", got)
	}
}

func TestTyporaEditingHelpers(t *testing.T) {
	app, tr := keyedApp(t, "hello world", 2, 2)
	tr.Key(ui.Cmd|ui.Shift, ui.KeyD)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != " world" {
		t.Fatalf("delete word got %q", got)
	}
	app, tr = keyedApp(t, "abc\ndef\n", 2, 2)
	tr.Key(ui.Cmd, ui.KeyE)
	tr.Frame()
	if got := app.State().Selection(); got != (editor.Selection{Anchor: 0, Head: 3}) {
		t.Fatalf("select scope %+v", got)
	}
	app, tr = keyedApp(t, "- a\n", 2, 2)
	tr.Key(ui.Cmd, ui.KeyBracketLeft)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "  - a\n" {
		t.Fatalf("indent list got %q", got)
	}
	tr.Key(ui.Cmd, ui.KeyBracketRight)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "- a\n" {
		t.Fatalf("outdent list got %q", got)
	}
	app, tr = keyedApp(t, "abc", 0, 0)
	tr.SetClipboard("**raw**")
	tr.Key(ui.Cmd|ui.Shift, ui.KeyV)
	tr.Frame()
	if got := app.Document().Buffer().String(); got != "**raw**abc" {
		t.Fatalf("paste plain got %q", got)
	}
}

func TestTyporaHardBreakShortcut(t *testing.T) {
	app, tr := keyedApp(t, "abc", 3, 3)
	tr.Key(ui.Shift, ui.KeyEnter)
	tr.Frame()
	if got, want := app.Document().Buffer().String(), "abc\\\n"; got != want {
		t.Fatalf("Shift+Enter got %q, want %q", got, want)
	}
	if got := app.State().Selection(); got != (editor.Selection{Anchor: 5, Head: 5}) {
		t.Fatalf("caret %+v, want 5", got)
	}
	// Inside a fenced code block a hard-break backslash would be literal
	// source; Shift+Enter falls back to the editor's plain newline.
	app, tr = keyedApp(t, "```\nx\n```\n", 4, 4)
	tr.Key(ui.Shift, ui.KeyEnter)
	tr.Frame()
	if strings.Contains(app.Document().Buffer().String(), "\\") {
		t.Fatalf("Shift+Enter in code block inserted a hard break: %q", app.Document().Buffer().String())
	}
	// Source Code Mode keeps the raw key's plain newline as well.
	app, tr = keyedApp(t, "abc", 3, 3)
	tr.Key(ui.Cmd, ui.KeySlash)
	tr.Frame()
	tr.Key(ui.Shift, ui.KeyEnter)
	tr.Frame()
	if got := app.Document().Buffer().String(); got == "abc\\\n" {
		t.Fatalf("Shift+Enter in source mode inserted a hard break: %q", got)
	}
}
