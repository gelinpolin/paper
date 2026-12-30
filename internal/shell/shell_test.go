package shell_test

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

// render draws a frame of the app without a window, which mounts the editor.
func render(a *shell.App) { ui.Render(a.Mount, 900, 700, 1) }

func newApp(t *testing.T, src string) *shell.App {
	t.Helper()
	a := shell.New(document.New("t.md", src))
	render(a)
	a.Apply()
	render(a)
	return a
}

// The projection hides exactly the markers, so the editor's own caret
// behaviour carries the user across them as one step each.
func TestCaretsStepOverMarkers(t *testing.T) {
	a := newApp(t, "a **b** c")
	st := a.State()
	if got := len(st.Replacements()); got != 2 {
		t.Fatalf("%d replacements, want 2", got)
	}
	st.Select(1, 1)
	for _, want := range []int{4, 7, 8} {
		if ok := st.Run(editor.MoveRight); !ok {
			t.Fatalf("MoveRight at %d did nothing", st.Cursor())
		}
		if got := st.Cursor(); got != want {
			t.Fatalf("right went to %d, want %d", got, want)
		}
	}
	for _, want := range []int{5, 2, 1} {
		st.Run(editor.MoveLeft)
		if got := st.Cursor(); got != want {
			t.Fatalf("left went to %d, want %d", got, want)
		}
	}
}

func TestSelectionCoversHiddenMarkers(t *testing.T) {
	a := newApp(t, "a **b** c")
	st := a.State()
	st.Select(1, 1)
	st.Run(editor.SelectRight)
	if sel := st.Selection(); sel != (editor.Selection{Anchor: 1, Head: 4}) {
		t.Fatalf("selection %+v", sel)
	}
}

// Deleting beside a hidden marker deletes the visible character, not the
// Markdown syntax.
func TestBackspaceSkipsHiddenMarker(t *testing.T) {
	a := newApp(t, "a **b** c")
	st := a.State()
	st.Select(4, 4)
	st.Run(editor.Backspace)
	if got := a.Document().Buffer().String(); got != "a**b** c" {
		t.Fatalf("backspace left %q", got)
	}
}

// A formatting command is one undo step, and undoing it restores the source,
// the selection and the document's saved state.
func TestToggleBoldIsOneUndoStep(t *testing.T) {
	a := newApp(t, "abc")
	st := a.State()
	st.Select(0, 3)
	a.ToggleBold()
	if got := a.Document().Buffer().String(); got != "**abc**" {
		t.Fatalf("toggled to %q", got)
	}
	if sel := st.Selection(); sel != (editor.Selection{Anchor: 2, Head: 5}) {
		t.Fatalf("selection after toggle %+v", sel)
	}
	if !a.Document().Modified() {
		t.Fatal("the document is not modified after a toggle")
	}
	st.Run(editor.Undo)
	if got := a.Document().Buffer().String(); got != "abc" {
		t.Fatalf("one undo left %q", got)
	}
	if sel := st.Selection(); sel != (editor.Selection{Anchor: 0, Head: 3}) {
		t.Fatalf("selection after undo %+v", sel)
	}
	if a.Document().Modified() {
		t.Fatal("undo back to the saved text left the document modified")
	}
}

// The strikethrough command is one undo step, restores the selection and
// leaves the document unmodified after undo, matching bold.
func TestToggleStrikethroughIsOneUndoStep(t *testing.T) {
	a := newApp(t, "abc")
	st := a.State()
	st.Select(0, 3)
	a.ToggleStrikethrough()
	if got := a.Document().Buffer().String(); got != "~~abc~~" {
		t.Fatalf("toggled to %q", got)
	}
	if sel := st.Selection(); sel != (editor.Selection{Anchor: 2, Head: 5}) {
		t.Fatalf("selection after toggle %+v", sel)
	}
	if !a.Document().Modified() {
		t.Fatal("the document is not modified after a toggle")
	}
	st.Run(editor.Undo)
	if got := a.Document().Buffer().String(); got != "abc" {
		t.Fatalf("one undo left %q", got)
	}
	if sel := st.Selection(); sel != (editor.Selection{Anchor: 0, Head: 3}) {
		t.Fatalf("selection after undo %+v", sel)
	}
	if a.Document().Modified() {
		t.Fatal("undo back to the saved text left the document modified")
	}
}

// The strike chord toggles strikethrough on the editor selection:
// Alt+Shift+5 on Linux/Windows and Ctrl+Shift+` on macOS.
func TestStrikethroughShortcutTogglesSelection(t *testing.T) {
	a := shell.New(document.New("t.md", "abc"))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(0, 3)
	a.Apply()
	tr.Frame()
	if runtime.GOOS == "darwin" {
		tr.Key(ui.Ctrl|ui.Shift, ui.KeyBackquote)
	} else {
		tr.Key(ui.Alt|ui.Shift, ui.Key5)
	}
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "~~abc~~" {
		t.Fatalf("strike shortcut left %q", got)
	}
}

// The caret's own line decides what shows when the editor reports a caret:
// a heading's "# " hides while the caret is elsewhere.
func TestProjectionFollowsCaret(t *testing.T) {
	a := newApp(t, "# Title\n\nbody\n")
	st := a.State()
	st.Select(len("# Title\n\nbody\n"), len("# Title\n\nbody\n"))
	a.Apply()
	if got := len(st.Replacements()); got != 1 {
		t.Fatalf("%d replacements away from the heading, want 1", got)
	}
	st.Select(0, 0)
	a.Apply()
	if got := len(st.Replacements()); got != 0 {
		t.Fatalf("%d replacements on the heading, want 0", got)
	}
}

// Clearing a heading's text and pressing Backspace once more removes the
// whole ATX prefix as one undoable edit, like Typora; the empty heading's
// markers are revealed while the caret is on its line.
func TestHeadingBackspaceClearsPrefix(t *testing.T) {
	for _, level := range []int{1, 2, 3, 6} {
		marker := strings.Repeat("#", level) + " "
		t.Run(strings.Repeat("#", level), func(t *testing.T) {
			a, tr := blockApp(t, "")
			st := a.State()
			st.Select(0, 0)
			tr.Frame()
			tr.Type(marker)
			tr.Type("hello")
			tr.Frame()
			if got := a.Document().Buffer().String(); got != marker+"hello" {
				t.Fatalf("typed source = %q, want %q", got, marker+"hello")
			}
			for i := 0; i < len("hello"); i++ {
				tr.Key(0, ui.KeyBackspace)
				tr.Frame()
			}
			if got := a.Document().Buffer().String(); got != marker {
				t.Fatalf("after clearing text source = %q, want %q", got, marker)
			}
			if rs := st.Replacements(); len(rs) != 0 {
				t.Fatalf("empty heading markers stayed hidden: %+v", rs)
			}
			tr.Key(0, ui.KeyBackspace)
			tr.Frame()
			if got := a.Document().Buffer().String(); got != "" {
				t.Fatalf("Backspace at empty heading source = %q, want empty", got)
			}
			if cur := st.Cursor(); cur != 0 {
				t.Fatalf("caret = %d, want 0", cur)
			}
			if rs := st.Replacements(); len(rs) != 0 {
				t.Fatalf("replacements after clearing heading: %+v", rs)
			}
			tr.Key(ui.Cmd, ui.KeyZ)
			tr.Frame()
			if got := a.Document().Buffer().String(); got != marker {
				t.Fatalf("undo restored %q, want %q", got, marker)
			}
			if cur := st.Cursor(); cur != len(marker) {
				t.Fatalf("undo caret = %d, want %d", cur, len(marker))
			}
			tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
			tr.Frame()
			if got := a.Document().Buffer().String(); got != "" {
				t.Fatalf("redo restored %q, want empty", got)
			}
			if cur := st.Cursor(); cur != 0 {
				t.Fatalf("redo caret = %d, want 0", cur)
			}
		})
	}
}

// With more than one cursor Backspace keeps MyGo's own multi-cursor edit;
// the heading-prefix command only runs for a single caret.
func TestHeadingPrefixBackspaceLeavesMultiCursorToEditor(t *testing.T) {
	a, tr := blockApp(t, "## \nfoo\n")
	st := a.State()
	st.SetSelections(editor.Selection{Anchor: 3, Head: 3}, editor.Selection{Anchor: 7, Head: 7})
	tr.Frame()
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "##\nfo\n" {
		t.Fatalf("multi-cursor Backspace source = %q, want %q", got, "##\nfo\n")
	}
	if sels := st.Selections(); len(sels) != 2 {
		t.Fatalf("multi-cursor Backspace left selections %+v, want 2", sels)
	}
}

func TestBackspaceAtHeadingContentStartKeepsText(t *testing.T) {
	a, tr := blockApp(t, "## hello")
	st := a.State()
	st.Select(3, 3)
	tr.Frame()
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "hello" {
		t.Fatalf("source = %q, want hello", got)
	}
	if cur := st.Cursor(); cur != 0 {
		t.Fatalf("caret = %d, want 0", cur)
	}
	tr.Key(ui.Cmd, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "## hello" {
		t.Fatalf("undo source = %q, want %q", got, "## hello")
	}
	if cur := st.Cursor(); cur != 3 {
		t.Fatalf("undo caret = %d, want 3", cur)
	}
	tr.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "hello" {
		t.Fatalf("redo source = %q, want hello", got)
	}
	if cur := st.Cursor(); cur != 0 {
		t.Fatalf("redo caret = %d, want 0", cur)
	}
}

func TestHeadingBackspacePrefixTabAndClosingHashes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		src       string
		caret     int
		want      string
		wantCaret int
	}{
		{"tab separator", "##\tTitle", 3, "Title", 0},
		{"quoted closing hashes", "> ## ##\n", 5, "> \n", 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.src)
			a.State().Select(tc.caret, tc.caret)
			tr.Frame()
			tr.Key(0, ui.KeyBackspace)
			tr.Frame()
			if got := a.Document().Buffer().String(); got != tc.want {
				t.Fatalf("source = %q, want %q", got, tc.want)
			}
			if cur := a.State().Cursor(); cur != tc.wantCaret {
				t.Fatalf("caret = %d, want %d", cur, tc.wantCaret)
			}
		})
	}
}

func TestHeadingBackspacePrefixPreservesCRLFLineEndings(t *testing.T) {
	a := shell.New(document.New("t.md", "## \r\nnext\r\n"))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	a.State().Select(3, 3)
	tr.Frame()
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "\nnext\n" {
		t.Fatalf("buffer source = %q, want %q", got, "\nnext\n")
	}
	if got := string(a.Document().Bytes()); got != "\r\nnext\r\n" {
		t.Fatalf("written bytes = %q, want CRLF preserved", got)
	}
}

func TestHeadingPrefixBackspaceSkipsSourceMode(t *testing.T) {
	a, tr := blockApp(t, "## hello")
	a.ToggleSourceMode()
	a.State().Select(3, 3)
	tr.Frame()
	tr.Key(0, ui.KeyBackspace)
	tr.Frame()
	if got := a.Document().Buffer().String(); got != "##hello" {
		t.Fatalf("source mode Backspace = %q, want ##hello", got)
	}
}

// Projection is derived state: dropping it and rebuilding from the buffer
// gives the same result, and never touches the source.
func TestApplyRebuildsFromSource(t *testing.T) {
	a := newApp(t, "# Title\n\nA **bold** and *it*.\n")
	first := a.State().Replacements()
	before := a.Document().Buffer().String()

	a.State().SetReplacements(nil)
	a.State().SetLineStyles(nil)
	a.Apply()

	if got := a.State().Replacements(); !reflect.DeepEqual(first, got) {
		t.Fatalf("rebuild differs:\n%+v\n%+v", first, got)
	}
	if got := a.Document().Buffer().String(); got != before {
		t.Fatalf("projecting changed the source: %q", got)
	}
}

// Copy takes the source bytes, markers included: a replacement hides text
// without removing it from the buffer. ADR 0004 records the decision this
// leaves open for M1, when copied text may need to lose its markers.
// The buffer's selection is source, markers included; what Copy puts on the
// clipboard is decided in ADR 0007 and covered by TestCopyFiltered.
func TestSelectionHoldsSource(t *testing.T) {
	a := newApp(t, "A **bold** word.\n")
	st := a.State()
	st.Select(2, 10)
	if got := st.SelectedText(); got != "**bold**" {
		t.Fatalf("selection %q", got)
	}
}

// Saving refuses to overwrite a file someone else changed, and says why.
func TestSaveRefusesWhenFileChanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := shell.New(doc)
	render(a)
	a.Apply()
	render(a)

	if err := os.WriteFile(path, []byte("one, changed"), 0o644); err != nil {
		t.Fatal(err)
	}
	a.Save()
	if got := a.Status(); !strings.Contains(got, "changed on disk") {
		t.Fatalf("status %q", got)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "one, changed" {
		t.Fatalf("a refused save wrote %q", got)
	}
}

// The bullet reaches the editor as drawn text, not as a hidden range.
func TestBulletTextReachesEditor(t *testing.T) {
	a := newApp(t, "- one\n- two\n")
	st := a.State()
	st.Select(len("- one\n- two\n"), len("- one\n- two\n"))
	a.Apply()
	rs := st.Replacements()
	if len(rs) != 2 {
		t.Fatalf("%d replacements", len(rs))
	}
	for _, r := range rs {
		if r.Text != "• " {
			t.Fatalf("replacement %+v, want a bullet", r)
		}
	}
}

// A fenced block keeps its code in the text, in a monospace face, and hides
// the two fence lines while the caret is elsewhere.
func TestFencedCodeBlock(t *testing.T) {
	a := newApp(t, "# T\n\n```go\nx := 1\n```\n")
	styles := a.State().LineStyles()
	found := false
	for _, s := range styles {
		if s.Line == 3 && s.Font.Family == "monospace" {
			found = true
		}
	}
	if !found {
		t.Fatalf("code line is not monospace: %+v", styles)
	}
	hides := 0
	for _, r := range a.State().Replacements() {
		if r.Start >= 5 {
			hides++
		}
	}
	if hides != 2 {
		t.Fatalf("fence replacements %+v", a.State().Replacements())
	}
	if got := a.Document().Buffer().String(); got != "# T\n\n```go\nx := 1\n```\n" {
		t.Fatalf("buffer changed to %q", got)
	}
}

// A table becomes one block in place of its lines, and the source stays.
func TestTableRendersAsBlock(t *testing.T) {
	src := "| a | b |\n|---|---|\n| 1 | 2 |\n\nx\n"
	a := newApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	blocks := a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Line != 0 {
		t.Fatalf("blocks %+v", blocks)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
}

// The filename marks an unsaved document, and a successful save drops the
// mark. Buffer.MarkSaved does not change the version the mark would otherwise
// follow, so the filename also reads the app's save revision.
func TestFilenameDropsUnsavedMarkAfterSave(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("one\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	doc, err := document.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	a := shell.New(doc)
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	if tr.HasText("note.md •") {
		t.Fatalf("a clean document is marked modified: %q", tr.Texts())
	}

	a.Document().Replace(0, 0, "x")
	tr.Frame()
	if !tr.HasText("note.md •") {
		t.Fatalf("the filename does not mark the edit: %q", tr.Texts())
	}

	a.Save()
	tr.Frame()
	if tr.HasText("note.md •") {
		t.Fatalf("the filename still marks a saved document: %q", tr.Texts())
	}
	if !tr.HasText("note.md") {
		t.Fatalf("the filename is not shown: %q", tr.Texts())
	}
}
