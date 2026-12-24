package shell_test

import (
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func clickTextAt(t *testing.T, tr *ui.Tester, a *shell.App, offset int) {
	t.Helper()
	rect, ok := a.State().Rect(offset)
	if !ok {
		t.Fatalf("no rect for offset %d", offset)
	}
	p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	tr.Press(p, ui.Ctrl)
	tr.Release(p)
}

// Ctrl+click on a local file link resolves it against the document directory
// and hands path + fragment to the host without touching the source.
func TestCtrlClickLocalFileLinkUsesHost(t *testing.T) {
	dir := t.TempDir()
	const src = "Read [English](README.en.md#english) now.\n"
	a := shell.New(document.New(filepath.Join(dir, "README.md"), src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	var gotPath, gotFrag string
	calls := 0
	a.SetLocalLinkOpener(func(path, frag string) error {
		calls++
		gotPath, gotFrag = path, frag
		return nil
	})
	a.Apply()
	tr.Frame()
	clickTextAt(t, tr, a, strings.Index(src, "English"))
	if calls != 1 || gotPath != filepath.Join(dir, "README.en.md") || gotFrag != "english" {
		t.Fatalf("local opener calls=%d path=%q frag=%q", calls, gotPath, gotFrag)
	}
	if len(tr.OpenedURLs()) != 0 {
		t.Fatalf("local link used the external opener: %v", tr.OpenedURLs())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("opening local link changed source to %q", got)
	}
	if got := a.Status(); got != "" {
		t.Fatalf("successful local open set status %q", got)
	}
}

func TestLocalFileLinkFailuresReportStatus(t *testing.T) {
	dir := t.TempDir()
	const src = "[doc](missing.md)\n"
	a := shell.New(document.New(filepath.Join(dir, "README.md"), src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	clickTextAt(t, tr, a, 1)
	if got := a.Status(); !strings.HasPrefix(got, "Open failed: ") {
		t.Fatalf("no-opener local link status = %q", got)
	}
	a.SetLocalLinkOpener(func(path, frag string) error { return errors.New("no such file") })
	a.SetStatus("")
	a.Apply()
	tr.Frame()
	clickTextAt(t, tr, a, 1)
	if got := a.Status(); got != "Open failed: no such file" {
		t.Fatalf("failed local open status = %q", got)
	}

	// A relative link in a document with no path reports the missing base.
	un := shell.New(document.New("", "x [doc](other.md)\n"))
	tr2 := ui.NewTester(un.Mount, 900, 700)
	defer tr2.Close()
	un.Apply()
	tr2.Frame()
	clickTextAt(t, tr2, un, 3)
	if got := un.Status(); !strings.Contains(got, "document has no path") {
		t.Fatalf("untitled relative link status = %q", got)
	}
}
