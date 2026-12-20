package shell_test

import (
	"os"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/shell"
)

// Ctrl+click on a link asks the system to open its destination.
func TestCtrlClickOpensLink(t *testing.T) {
	const src = "A [link](https://example.com) here."
	a := shell.New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	off := strings.Index(src, "link")
	rect, ok := a.State().Rect(off)
	if !ok {
		t.Fatalf("no rect for offset %d", off)
	}
	p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	tr.Press(p, ui.Ctrl)
	tr.Release(p)

	got := tr.OpenedURLs()
	if len(got) != 1 || got[0] != "https://example.com" {
		t.Fatalf("opened %q", got)
	}
}

// Every link of the fixture the owner tests with opens when clicked, so a
// failure points at the click path rather than at one fixture's syntax.
func TestCtrlClickOpensEveryLinkInFixture(t *testing.T) {
	data, err := os.ReadFile("../../all-features.md")
	if err != nil {
		t.Skipf("fixture: %v", err)
	}
	src := string(data)
	a := shell.New(document.New("all-features.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	// The fixture's Mermaid blocks render asynchronously: wait for them so a
	// posted height change cannot move a link between measuring and clicking.
	a.WaitImages()
	a.WaitDiagrams()
	a.WaitMath()
	tr.Frame()
	tr.Frame()
	tr.Frame()

	doc := markdown.Parse(src)
	want := 0
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Link || n.Dest == "" {
			continue
		}
		a.State().ScrollTo(doc.LineOf(n.Start))
		tr.Frame()
		rect, ok := a.State().Rect(n.Start + 1)
		if !ok || rect.Y+rect.H < 0 || rect.Y > 700 {
			continue // not laid out in the visible frame
		}
		want++
		p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		tr.Press(p, ui.Ctrl)
		tr.Release(p)
	}
	got := tr.OpenedURLs()
	if len(got) != want {
		t.Fatalf("opened %d links, want %d: %q", len(got), want, got)
	}
	for _, u := range got {
		if !strings.HasPrefix(u, "http") && !strings.HasPrefix(u, "mailto:") {
			t.Fatalf("opened %q", u)
		}
	}
}
