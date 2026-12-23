package shell_test

import (
	"image/color"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// The outline is a named tree, and each row's accessible level is its heading
// level: indentation alone told assistive technology nothing before M4. The
// chosen row is Selectable and Selected, and the status switch is a pressed
// button.
func TestAccessibilityOutlineTree(t *testing.T) {
	const src = "# One\n\n## Two\n\n### Three\n\n#### Four\n\n##### Five\n\n###### Six\n\nbody\n"
	_, tr := outlineApp(t, src)

	tree, ok := tr.AccessByRole(ui.RoleTree, "Outline")
	if !ok {
		t.Fatal("the outline tree has no accessible name")
	}
	if tree.Bounds.W != 220 {
		t.Fatalf("the outline tree is %.1f DIPs wide, want 220", tree.Bounds.W)
	}
	for _, want := range []struct {
		label string
		level int
	}{{"One", 1}, {"Two", 2}, {"Three", 3}, {"Four", 4}, {"Five", 5}, {"Six", 6}} {
		info, ok := tr.AccessByRole(ui.RoleTreeItem, want.label)
		if !ok {
			t.Fatalf("no tree item %q", want.label)
		}
		if info.Level != want.level {
			t.Fatalf("row %q has level %d, want %d", want.label, info.Level, want.level)
		}
		if !info.Selectable {
			t.Fatalf("row %q is not selectable", want.label)
		}
	}

	if err := tr.Click("Two"); err != nil {
		t.Fatal(err)
	}
	tr.Frame()
	chosen, ok := tr.AccessByRole(ui.RoleTreeItem, "Two")
	if !ok || !chosen.Selected {
		t.Fatalf("the clicked row is not selected: %+v (found %v)", chosen, ok)
	}
	if chosen.Level != 2 {
		t.Fatalf("the selected row's level is %d, want 2", chosen.Level)
	}
	if first, _ := tr.AccessByRole(ui.RoleTreeItem, "One"); first.Selected {
		t.Fatal("an unclicked row is selected")
	}

	button, ok := tr.AccessByRole(ui.RoleButton, "Sidebar")
	if !ok {
		t.Fatal("the status Outline switch has no accessible name")
	}
	if !button.Checked {
		t.Fatal("the Sidebar switch does not read as pressed while the pane shows")
	}
	if tab, ok := tr.AccessByRole(ui.RoleTab, "Outline"); !ok || !tab.Selected {
		t.Fatalf("Outline tab selected=%v found=%v, want chosen", tab.Selected, ok)
	}
	if tab, ok := tr.AccessByRole(ui.RoleTab, "Files"); !ok || tab.Selected {
		t.Fatalf("Files tab selected=%v found=%v, want unchosen", tab.Selected, ok)
	}
}

// A task box is a named check box with its checked state and the task's own
// text, and an image block is named by its alt text, or "Image" when it has
// none.
func TestAccessibilityTasksAndImages(t *testing.T) {
	const src = "- [ ] todo\n- [x] done\n\n![diagram](missing.png)\n\n![](missing.png)\n"
	a, tr := imageApp(t, filepath.Join(t.TempDir(), "note.md"), src)

	for _, want := range []struct {
		label   string
		checked bool
	}{{"Not done: todo", false}, {"Done: done", true}} {
		info, ok := tr.AccessByRole(ui.RoleCheckBox, want.label)
		if !ok {
			t.Fatalf("no check box %q", want.label)
		}
		if info.Checked != want.checked {
			t.Fatalf("check box %q is checked=%v, want %v", want.label, info.Checked, want.checked)
		}
	}

	image, ok := tr.AccessByRole(ui.RoleImage, "diagram")
	if !ok {
		t.Fatal("the image block has no accessible name from its alt text")
	}
	if image.Bounds.W == 0 || image.Bounds.H == 0 {
		t.Fatalf("the image block has no bounds: %+v", image.Bounds)
	}
	unnamed, ok := tr.AccessByRole(ui.RoleImage, "Image")
	if !ok {
		t.Fatal("an image block with an empty alt has no fallback name")
	}
	if unnamed.Bounds.W == 0 || unnamed.Bounds.H == 0 {
		t.Fatalf("the unnamed image block has no bounds: %+v", unnamed.Bounds)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reading the tree changed the source to %q", got)
	}
}

// A loaded HTML-block image keeps its alt text as the accessible name, using
// the same "Image" fallback as a placeholder when alt is empty.
func TestAccessibilityLoadedHTMLBlockImageAlt(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 40, 20, color.RGBA{210, 30, 30, 255})
	const src = "<div><img src=\"pic.png\" width=\"40\" alt=\"替代图\"></div>\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	info, ok := tr.AccessByRole(ui.RoleImage, "替代图")
	if !ok {
		t.Fatal("loaded HTML block image has no accessible name from its alt text")
	}
	if info.Bounds.W <= 0 || info.Bounds.H <= 0 {
		t.Fatalf("loaded HTML block image has no bounds: %+v", info.Bounds)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reading the tree changed the source to %q", got)
	}
}

// A task whose text is only Unicode space keeps the bare action as its name:
// the text is trimmed, and the checked state still distinguishes the rows.
func TestAccessibilityTaskNameWithoutText(t *testing.T) {
	const src = "- [ ] \u00a0\n- [x] \u2003\n"
	a, tr := blockApp(t, src)
	a.State().Select(len(src), len(src))
	a.Apply()
	tr.Frame()

	for _, want := range []struct {
		label   string
		checked bool
	}{{"Not done", false}, {"Done", true}} {
		info, ok := tr.AccessByRole(ui.RoleCheckBox, want.label)
		if !ok {
			t.Fatalf("no check box named %q", want.label)
		}
		if info.Checked != want.checked {
			t.Fatalf("check box %q is checked=%v, want %v", want.label, info.Checked, want.checked)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reading the tree changed the source to %q", got)
	}
}

// The editor's own find and replace bar exposes the roles and names a screen
// reader needs: a named group, labelled fields and named buttons. The app adds
// no second bar.
func TestAccessibilityFindBar(t *testing.T) {
	const src = "alpha beta alpha\n"
	a, tr := outlineApp(t, src)
	a.State().Select(0, 0)
	a.Apply()
	tr.Frame()

	tr.Key(ui.Cmd, ui.KeyF)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleGroup, "Find"); !ok {
		t.Fatal("the find bar is not a named group")
	}
	field, ok := tr.AccessByRole(ui.RoleTextField, "Find")
	if !ok {
		t.Fatal("the find query field has no accessible name")
	}
	if field.Value != "alpha" {
		t.Fatalf("the query field reads %q, want alpha", field.Value)
	}
	for _, name := range []string{"Previous match", "Next match", "Match case", "Close"} {
		if _, ok := tr.AccessByRole(ui.RoleButton, name); !ok {
			t.Fatalf("the find bar has no named button %q", name)
		}
	}

	tr.Key(0, ui.KeyEscape)
	tr.Frame()
	tr.Key(ui.Cmd|ui.Alt, ui.KeyF)
	tr.Frame()
	if _, ok := tr.AccessByRole(ui.RoleTextField, "Replace"); !ok {
		t.Fatal("the replace field has no accessible name")
	}
	if _, ok := tr.AccessByRole(ui.RoleButton, "Replace All"); !ok {
		t.Fatal("the replace bar has no named Replace All button")
	}
}
