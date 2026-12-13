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

// section returns the text of the fixture's section 10, links included, as a
// document of its own so every link is on screen.
func section(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile("../../all-features.md")
	if err != nil {
		t.Skipf("fixture: %v", err)
	}
	lines := strings.Split(string(data), "\n")
	start := -1
	for i, l := range lines {
		if strings.HasPrefix(l, "## 10.") {
			start = i
			break
		}
	}
	if start < 0 {
		t.Skip("section 10 not found")
	}
	end := len(lines)
	for i := start + 1; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "## ") || strings.HasPrefix(lines[i], "---") && i > start+3 {
			end = i
			break
		}
	}
	return strings.Join(lines[start:end], "\n")
}

// Ctrl+click opens every link form section 10 shows: inline, titled,
// reference, angle autolink, mail address and bare URL.
func TestSection10LinksOpen(t *testing.T) {
	src := section(t)
	a := shell.New(document.New("section10.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()

	doc := markdown.Parse(src)
	var want []string
	for _, n := range doc.Nodes() {
		if n.Kind != markdown.Link {
			continue
		}
		rect, ok := a.State().Rect(n.Start + 1)
		if !ok {
			t.Fatalf("link at %d has no rect", n.Start)
		}
		want = append(want, n.Dest)
		p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
		tr.Press(p, ui.Ctrl)
		tr.Release(p)
	}
	got := tr.OpenedURLs()
	if len(want) < 6 {
		t.Fatalf("section 10 should show at least 6 links, found %d: %q", len(want), want)
	}
	if len(got) != len(want) {
		t.Fatalf("opened %d of %d: %q, want %q", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("link %d opened %q, want %q", i, got[i], want[i])
		}
	}
}
