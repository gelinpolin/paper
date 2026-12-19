package shell_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCtrlEnterSplitsBlocksAndUndoesOneStep(t *testing.T) {
	for _, tc := range []struct {
		name    string
		src     string
		caret   int
		want    string
		caretAt string
	}{
		{
			name: "paragraph", src: "abcdef", caret: 3,
			want: "abc\n\ndef", caretAt: "def",
		},
		{
			name: "quote", src: "> abcdef", caret: 5,
			want: "> abc\n\n> def", caretAt: "def",
		},
		{
			name: "list item", src: "- abcdef", caret: 5,
			want: "- abc\n\n- def", caretAt: "def",
		},
		{
			name: "ordered item", src: "1. abcdef", caret: 6,
			want: "1. abc\n\n2. def", caretAt: "def",
		},
		{
			name: "heading", src: "## abcdef", caret: 6,
			want: "## abc\n\n## def", caretAt: "def",
		},
		{
			name: "fenced code", src: "```go title=x\nabcdef\n```\n", caret: len("```go title=x\nabc"),
			want:    "```go title=x\nabc\n```\n```go title=x\ndef\n```\n",
			caretAt: "def\n```\n",
		},
		{
			name: "quoted code", src: "> ```rust\n> let x = 1\n> ```\n",
			caret:   len("> ```rust\n> let "),
			want:    "> ```rust\n> let \n> ```\n> ```rust\n> x = 1\n> ```\n",
			caretAt: "x = 1\n> ```\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.src)
			a.State().Select(tc.caret, tc.caret)
			a.Apply()
			tr.Frame()
			tr.Key(ui.Cmd, ui.KeyEnter)
			tr.Frame()
			got := a.Document().Buffer().String()
			if got != tc.want {
				t.Fatalf("after Ctrl+Enter:\n got %q\nwant %q", got, tc.want)
			}
			at := strings.Index(got, tc.caretAt)
			if at < 0 {
				t.Fatalf("caret target %q missing from %q", tc.caretAt, got)
			}
			if cur := a.State().Cursor(); cur != at {
				t.Fatalf("caret at %d, want %d (%q)", cur, at, tc.caretAt)
			}
			// One undo puts the whole block back.
			tr.Key(ui.Cmd, ui.KeyZ)
			tr.Frame()
			if back := a.Document().Buffer().String(); back != tc.src {
				t.Fatalf("one undo restored %q, want %q", back, tc.src)
			}
		})
	}
}

func TestCtrlEnterOnFenceLineOpensParagraphAfterBlock(t *testing.T) {
	const src = "```go\nx := 1\n```\n\ntail\n"
	a, tr := blockApp(t, src)
	a.State().Select(1, 1) // on the opening fence line
	a.Apply()
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyEnter)
	tr.Frame()
	got := a.Document().Buffer().String()
	if !strings.HasPrefix(got, "```go\nx := 1\n```\n\n\n") || !strings.HasSuffix(got, "\ntail\n") {
		t.Fatalf("fence-line split changed block/tail wrongly: %q", got)
	}
	// The caret is on the empty line after the block; typing starts a new
	// paragraph there without touching the code block.
	tr.Type("new")
	tr.Frame()
	want := "```go\nx := 1\n```\nnew\n\ntail\n"
	if typed := a.Document().Buffer().String(); typed != want {
		t.Fatalf("typing after fence-line split wrote %q, want %q", typed, want)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if back := a.Document().Buffer().String(); back != src {
		t.Fatalf("undo after typing restored %q, want %q", back, src)
	}
}
