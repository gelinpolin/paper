package shell_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func TestRawHTMLAnchorLinkJumpsToHeading(t *testing.T) {
	var b strings.Builder
	b.WriteString("# Top\n\nSee <a href=\"#deep-heading\">jump here</a> now.\n\n")
	for i := 0; i < 60; i++ {
		fmt.Fprintf(&b, "paragraph %d\n\n", i)
	}
	b.WriteString("## Deep Heading\n\ntail\n")
	src := b.String()
	a := shell.New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	tr.Frame()
	st := a.State()
	beforeSel := st.Selection()
	beforeSrc := a.Document().Buffer().String()

	off := strings.Index(src, "jump here")
	rect, ok := st.Rect(off)
	if !ok {
		t.Fatalf("no rect for raw HTML anchor text at %d", off)
	}
	p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	tr.Press(p, ui.Ctrl)
	tr.Release(p)
	tr.Frame()
	settleMotion(tr)
	if len(tr.OpenedURLs()) != 0 {
		t.Fatalf("anchor opened as external URL: %q", tr.OpenedURLs())
	}
	if y := st.ScrollY(); y <= 0 {
		t.Fatalf("HTML anchor did not scroll: ScrollY=%v", y)
	}
	headingOff := strings.Index(src, "Deep Heading")
	r, ok := st.Rect(headingOff)
	if !ok {
		t.Fatal("no rect for target heading")
	}
	if math.Abs(float64(r.Y)) > 0.5 {
		t.Fatalf("heading sits at y=%.1f, want editor top", r.Y)
	}
	if sel := st.Selection(); sel != beforeSel {
		t.Fatalf("anchor click moved selection to %+v, want %+v", sel, beforeSel)
	}
	if got := a.Document().Buffer().String(); got != beforeSrc {
		t.Fatalf("anchor click changed source to %q", got)
	}
}

func TestRawHTMLAnchorLinkOpensExternalURL(t *testing.T) {
	const src = "A <a href=\"https://example.com/html?x=1&amp;y=2\">html link</a> here.\n"
	a := shell.New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	tr.Frame()
	off := strings.Index(src, "html link")
	rect, ok := a.State().Rect(off)
	if !ok {
		t.Fatalf("no rect for HTML link text at %d", off)
	}
	p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	tr.Press(p, ui.Ctrl)
	tr.Release(p)
	got := tr.OpenedURLs()
	if len(got) != 1 || got[0] != "https://example.com/html?x=1&y=2" {
		t.Fatalf("opened %q, want decoded HTML href", got)
	}
	if a.Document().Buffer().String() != src {
		t.Fatal("opening an HTML link changed the source")
	}
}
