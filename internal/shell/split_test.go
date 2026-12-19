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

func TestCtrlEnterSplitsHeadingInContainer(t *testing.T) {
	for _, tc := range []struct {
		name, src     string
		caret         int
		want, caretAt string
	}{
		{"quoted heading", "> # Head\n", 6, "> # He\n\n> # ad\n", "ad\n"},
		{"listed heading", "- # Head\n", 6, "- # He\n\n- # ad\n", "ad\n"},
		{"ordered heading", "1. # Head\n", 6, "1. # H\n\n2. # ead\n", "ead\n"},
		{"nested heading", "> - # Head\n", 8, "> - # He\n\n> - # ad\n", "ad\n"},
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
				t.Fatalf("after Ctrl+Enter: got %q, want %q", got, tc.want)
			}
			at := strings.Index(got, tc.caretAt)
			if at < 0 || a.State().Cursor() != at {
				t.Fatalf("caret at %d, want %d (%q)", a.State().Cursor(), at, tc.caretAt)
			}
			tr.Key(ui.Cmd, ui.KeyZ)
			tr.Frame()
			if back := a.Document().Buffer().String(); back != tc.src {
				t.Fatalf("one undo restored %q, want %q", back, tc.src)
			}
		})
	}
}

// Cmd/Ctrl+Enter at the end of an unclosed fence closes the fence before
// opening a paragraph inside the same container; typing stays out of code.
func TestCtrlEnterOnOpenFenceClosesBlock(t *testing.T) {
	for _, tc := range []struct {
		name, src, split, typed string
		caret                   int
	}{
		{"top opening fence", "```go\nx := 1\n", "```go\nx := 1\n```\n\n", "```go\nx := 1\n```\nnew\n", 1},
		{"top end", "```go\nx := 1\n", "```go\nx := 1\n```\n\n", "```go\nx := 1\n```\nnew\n", 13},
		{"quoted", "> ```go\n> x := 1\n", "> ```go\n> x := 1\n> ```\n> \n", "> ```go\n> x := 1\n> ```\n> new\n", 3},
		{"listed", "- ```go\n  x := 1\n", "- ```go\n  x := 1\n  ```\n  \n", "- ```go\n  x := 1\n  ```\n  new\n", 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.src)
			a.State().Select(tc.caret, tc.caret)
			a.Apply()
			tr.Frame()
			tr.Key(ui.Cmd, ui.KeyEnter)
			tr.Frame()
			got := a.Document().Buffer().String()
			if got != tc.split {
				t.Fatalf("after Ctrl+Enter: got %q, want %q", got, tc.split)
			}
			if cur := a.State().Cursor(); cur != len(got)-1 {
				t.Fatalf("caret at %d, want %d before the final newline in %q", cur, len(got)-1, got)
			}
			tr.Type("new")
			tr.Frame()
			if typed := a.Document().Buffer().String(); typed != tc.typed {
				t.Fatalf("typing after split wrote %q, want %q", typed, tc.typed)
			}
			tr.Key(ui.Cmd, ui.KeyZ)
			tr.Frame()
			tr.Key(ui.Cmd, ui.KeyZ)
			tr.Frame()
			if back := a.Document().Buffer().String(); back != tc.src {
				t.Fatalf("two undos restored %q, want %q", back, tc.src)
			}
		})
	}
}

// Closed code blocks inside a quote or list open the new paragraph inside the
// same container.
func TestCtrlEnterOnContainerFenceLine(t *testing.T) {
	for _, tc := range []struct {
		name, src, want, typed string
		caret                  int
	}{
		{
			"quoted fence", "> ```go\n> x := 1\n> ```\n",
			"> ```go\n> x := 1\n> ```\n> \n",
			"> ```go\n> x := 1\n> ```\n> new\n", 2,
		},
		{
			"listed fence", "- ```go\n  x := 1\n  ```\n",
			"- ```go\n  x := 1\n  ```\n  \n",
			"- ```go\n  x := 1\n  ```\n  new\n", 2,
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
				t.Fatalf("after Ctrl+Enter: got %q, want %q", got, tc.want)
			}
			tr.Type("new")
			tr.Frame()
			if typed := a.Document().Buffer().String(); typed != tc.typed {
				t.Fatalf("typing after split wrote %q, want %q", typed, tc.typed)
			}
		})
	}
}

// Cmd/Ctrl+Enter on a setext heading opens a paragraph after it instead of
// cutting the heading or its underline.
func TestCtrlEnterOnSetextHeading(t *testing.T) {
	a, tr := blockApp(t, "Title\n=====\n")
	a.State().Select(5, 5)
	a.Apply()
	tr.Frame()
	tr.Key(ui.Cmd, ui.KeyEnter)
	tr.Frame()
	got := a.Document().Buffer().String()
	if want := "Title\n=====\n\n"; got != want {
		t.Fatalf("setext line-end split = %q, want %q", got, want)
	}
	tr.Type("new")
	tr.Frame()
	if typed := a.Document().Buffer().String(); typed != "Title\n=====\nnew\n" {
		t.Fatalf("typing after setext split wrote %q", typed)
	}
}

// Cmd/Ctrl+Enter inside a marker is refused and leaves the source untouched.
func TestCtrlEnterRefusedInMarkers(t *testing.T) {
	for _, tc := range []struct {
		src   string
		caret int
	}{
		{"- abc\n", 1},
		{"- [ ] abc\n", 3},
		{"## abc\n", 2},
		{"> abc\n", 1},
		{"Title\n=====\n", 8},
	} {
		a, tr := blockApp(t, tc.src)
		a.State().Select(tc.caret, tc.caret)
		a.Apply()
		tr.Frame()
		tr.Key(ui.Cmd, ui.KeyEnter)
		tr.Frame()
		if got := a.Document().Buffer().String(); got != tc.src {
			t.Errorf("Ctrl+Enter at %d in %q changed source to %q", tc.caret, tc.src, got)
		}
	}
}
