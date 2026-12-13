package shell_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func blockApp(t *testing.T, src string) (*shell.App, *ui.Tester) {
	t.Helper()
	a := shell.New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	a.Apply()
	tr.Frame()
	return a, tr
}

// The quote prefixes reach the editor as drawn bars, one per level, with the
// source untouched.
func TestQuoteBarsReachEditor(t *testing.T) {
	const src = "> one\n> > two\n\nx\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	rs := a.State().Replacements()
	if len(rs) != 3 {
		t.Fatalf("%d replacements: %+v", len(rs), rs)
	}
	for _, r := range rs {
		if r.Text != "│ " {
			t.Fatalf("replacement %+v is no bar", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
}

// A task item draws its box in place of the source marker, and the caret in
// the item brings the source back.
func TestTaskBoxesReachEditor(t *testing.T) {
	const src = "- [ ] a\n- [x] b\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	rs := a.State().Replacements()
	if len(rs) != 2 || rs[0].Text != "☐ " || rs[1].Text != "☑ " {
		t.Fatalf("replacements %+v", rs)
	}
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	if rs := a.State().Replacements(); len(rs) != 1 || rs[0].Start != 8 {
		t.Fatalf("caret in the first item left %+v", rs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
}

// A setext heading gets the heading style on its title line and hides its
// underline; the caret in the heading brings the underline back.
func TestSetextUnderlineReachesEditor(t *testing.T) {
	const src = "Title\n===\n\ntext\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	styled := false
	for _, s := range a.State().LineStyles() {
		if s.Line == 0 && s.Font.Size > 20 {
			styled = true
		}
	}
	if !styled {
		t.Fatalf("the title line is not styled: %+v", a.State().LineStyles())
	}
	rs := a.State().Replacements()
	if len(rs) != 1 || rs[0].Start != 6 || rs[0].End != 10 {
		t.Fatalf("underline replacements %+v", rs)
	}
	a.State().Select(2, 2)
	a.Apply()
	tr.Frame()
	if rs := a.State().Replacements(); len(rs) != 0 {
		t.Fatalf("caret in the heading left %+v", rs)
	}
}

// A thematic break becomes one block in place of its hidden line, and the
// caret on the line shows the source instead.
func TestThematicBreakBlock(t *testing.T) {
	const src = "***\n\ntext\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()
	blocks := a.State().Blocks()
	if len(blocks) != 1 || blocks[0].Line != 0 || blocks[0].Label != "Thematic break" {
		t.Fatalf("blocks %+v", blocks)
	}
	if rs := a.State().Replacements(); len(rs) != 1 || rs[0].Start != 0 || rs[0].End != 4 {
		t.Fatalf("replacements %+v", rs)
	}
	a.State().Select(1, 1)
	a.Apply()
	tr.Frame()
	if blocks := a.State().Blocks(); len(blocks) != 0 {
		t.Fatalf("caret on the rule left blocks %+v", blocks)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("buffer changed to %q", got)
	}
}

// A rule that starts a list item or a quote still hides its whole line and
// shows exactly one rule block; the bullet, task box or bar is not drawn too.
func TestRuleOverridesItemMarks(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		end  int
	}{
		{"bullet", "- ***\n\ntext\n", 6},
		{"task", "- [ ] ***\n\ntext\n", 10},
		{"quote", "> ***\n\ntext\n", 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := blockApp(t, tc.src)
			a.State().Select(len(tc.src), len(tc.src))
			a.Apply()
			tr.Frame()
			blocks := a.State().Blocks()
			if len(blocks) != 1 || blocks[0].Line != 0 || blocks[0].Label != "Thematic break" {
				t.Fatalf("blocks %+v", blocks)
			}
			rs := a.State().Replacements()
			if len(rs) != 1 || rs[0].Start != 0 || rs[0].End != tc.end || rs[0].Text != "" {
				t.Fatalf("replacements %+v", rs)
			}
			if got := a.Document().Buffer().String(); got != tc.src {
				t.Fatalf("buffer changed to %q", got)
			}
		})
	}
}
