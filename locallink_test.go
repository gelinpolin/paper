package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/shell"
)

func ctrlClickOffset(t *testing.T, tr *ui.Tester, app *shell.App, offset int) {
	t.Helper()
	rect, ok := app.State().Rect(offset)
	if !ok {
		t.Fatalf("no rect for offset %d", offset)
	}
	editor, ok := tr.AccessByRole(ui.RoleTextField, "Code editor")
	if !ok {
		t.Fatalf("editor field not found: %v", tr.Texts())
	}
	p := ui.Point{X: rect.X + rect.W/2 + editor.Bounds.X, Y: rect.Y + rect.H/2 + editor.Bounds.Y}
	tr.Press(p, ui.Ctrl)
	tr.Release(p)
}

func writeFileForTest(path, content string) error { return os.WriteFile(path, []byte(content), 0o644) }
func mkdirForTest(path string) error              { return os.MkdirAll(path, 0o755) }
func pumpWorkbench(tr *ui.Tester, n int) {
	for i := 0; i < n; i++ {
		tr.Frame()
	}
}

// A local Markdown link opens the target file in a new tab, focuses it when
// already open, and scrolls to its #fragment heading.
func TestWorkbenchLocalMarkdownLinkOpensTabAndAnchor(t *testing.T) {
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "README.md")
	targetPath := filepath.Join(dir, "README.en.md")
	var target strings.Builder
	target.WriteString("# English README\n\n")
	for i := 0; i < 40; i++ {
		target.WriteString("Filler paragraph line.\n\n")
	}
	target.WriteString("## English summary\n\nHello from English.\n")
	targetSrc := target.String()
	const mainSrc = "Read the [English summary](README.en.md#english-summary) version.\n"
	writeTestDoc(t, mainPath, mainSrc)
	writeTestDoc(t, targetPath, targetSrc)

	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	if err := wb.OpenFile(mainPath); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	pumpWorkbench(tr, 2)

	app := wb.ActiveApp()
	ctrlClickOffset(t, tr, app, strings.Index(mainSrc, "English summary"))
	pumpWorkbench(tr, 2)
	tr.Advance(300 * time.Millisecond)
	pumpWorkbench(tr, 3)

	if len(wb.tabs) != 2 {
		t.Fatalf("tabs after local link = %d, want 2", len(wb.tabs))
	}
	tab := wb.activeTab()
	if tab == nil || tab.path != targetPath {
		t.Fatalf("active tab = %+v, want %s", tab, targetPath)
	}
	if got := tab.app.Document().Buffer().String(); got != targetSrc {
		t.Fatalf("opened target buffer differs")
	}
	if got := wb.tabs[0].app.Document().Buffer().String(); got != mainSrc {
		t.Fatalf("source tab changed to %q", got)
	}
	if y := tab.app.State().ScrollY(); y <= 0 {
		t.Fatalf("anchor target did not scroll: ScrollY=%v", y)
	}
	if wb.findTab(wb.tabs[0].id) == nil {
		t.Fatal("source tab disappeared")
	}

	// Following the link again focuses the already-open target tab instead of
	// opening a duplicate.
	if err := wb.OpenFile(mainPath); err != nil {
		t.Fatal(err)
	}
	pumpWorkbench(tr, 3)
	app = wb.ActiveApp()
	ctrlClickOffset(t, tr, app, strings.Index(mainSrc, "English summary"))
	pumpWorkbench(tr, 2)
	if len(wb.tabs) != 2 {
		t.Fatalf("re-following local link opened a duplicate tab: %d", len(wb.tabs))
	}
	if wb.activeTab().path != targetPath {
		t.Fatalf("re-following did not focus the target tab: %q", wb.activeTab().path)
	}
}

// Non-Markdown local links and directories go to the system opener; failures
// are reported without changing tabs or source.
func TestWorkbenchLocalNonMarkdownAndMissingLinks(t *testing.T) {
	dir := t.TempDir()
	mainPath := filepath.Join(dir, "README.md")
	licensePath := filepath.Join(dir, "LICENSE")
	docsDir := filepath.Join(dir, "docs")
	if err := writeFileForTest(licensePath, "MIT\n"); err != nil {
		t.Fatal(err)
	}
	if err := mkdirForTest(docsDir); err != nil {
		t.Fatal(err)
	}
	const src = "See [license](LICENSE), [images](docs/), and [missing](gone.md).\n"
	writeTestDoc(t, mainPath, src)
	wb := newWorkbench(testWorkbenchPrefs(t, dir), nil)
	var opened []string
	wb.openPathExternally = func(path string) error {
		opened = append(opened, path)
		if strings.HasSuffix(path, "docs") {
			return errors.New("no file manager")
		}
		return nil
	}
	if err := wb.OpenFile(mainPath); err != nil {
		t.Fatal(err)
	}
	tr := ui.NewTester(wb.Mount, 900, 700)
	defer tr.Close()
	pumpWorkbench(tr, 2)

	app := wb.ActiveApp()
	ctrlClickOffset(t, tr, app, strings.Index(src, "license"))
	pumpWorkbench(tr, 2)
	if len(opened) != 1 || opened[0] != licensePath {
		t.Fatalf("LICENSE link opened %v, want %s", opened, licensePath)
	}
	ctrlClickOffset(t, tr, app, strings.Index(src, "images"))
	pumpWorkbench(tr, 2)
	if len(opened) != 2 || opened[1] != docsDir {
		t.Fatalf("docs directory link opened %v", opened)
	}
	if got := app.Status(); got != "Open failed: no file manager" {
		t.Fatalf("directory open failure status = %q", got)
	}
	app.SetStatus("")
	ctrlClickOffset(t, tr, app, strings.Index(src, "missing"))
	pumpWorkbench(tr, 2)
	if len(opened) != 2 {
		t.Fatalf("missing link reached the external opener: %v", opened)
	}
	if got := app.Status(); !strings.HasPrefix(got, "Open failed: ") {
		t.Fatalf("missing link status = %q", got)
	}
	if len(wb.tabs) != 1 || wb.activeTab().path != mainPath {
		t.Fatalf("missing/non-markdown links changed tabs: %d", len(wb.tabs))
	}
	if got := app.Document().Buffer().String(); got != src {
		t.Fatalf("link clicks changed source to %q", got)
	}
}
