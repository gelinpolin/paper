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

func anchorDoc(link, heading string, paragraphs int) (string, int, int) {
	var b strings.Builder
	b.WriteString("# Top\n\n")
	fmt.Fprintf(&b, "[jump](%s)\n\n", link)
	for i := 0; i < paragraphs; i++ {
		fmt.Fprintf(&b, "paragraph %d\n\n", i)
	}
	fmt.Fprintf(&b, "## %s\n\ntail\n", heading)
	src := b.String()
	return src, strings.Index(src, "jump") + 1, strings.LastIndex(src, heading)
}

func TestAnchorLinksScrollToHeadings(t *testing.T) {
	for _, tc := range []struct {
		name    string
		link    string
		heading string
	}{
		{"english slug", "#deep-heading", "Deep Heading"},
		{"chinese literal", "#技术说明", "技术说明"},
		{"percent encoded", "#%E6%8A%80%E6%9C%AF%E8%AF%B4%E6%98%8E", "技术说明"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, linkOff, headingOff := anchorDoc(tc.link, tc.heading, 60)
			a := shell.New(document.New("t.md", src))
			tr := ui.NewTester(a.Mount, 900, 700)
			defer tr.Close()
			a.Apply()
			tr.Frame()
			tr.Frame()
			st := a.State()
			if y := st.ScrollY(); y != 0 {
				t.Fatalf("starts scrolled to %v", y)
			}
			beforeSel := st.Selection()
			beforeSrc := a.Document().Buffer().String()
			rect, ok := st.Rect(linkOff)
			if !ok {
				t.Fatalf("no rect for link at %d", linkOff)
			}
			p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
			tr.Press(p, ui.Ctrl)
			tr.Release(p)
			tr.Frame()
			settleMotion(tr)
			if len(tr.OpenedURLs()) != 0 {
				t.Fatalf("anchor opened as an external URL: %q", tr.OpenedURLs())
			}
			if y := st.ScrollY(); y <= 0 {
				t.Fatalf("anchor did not scroll: ScrollY=%v", y)
			}
			r, ok := st.Rect(headingOff)
			if !ok {
				t.Fatal("no rect for the target heading")
			}
			if math.Abs(float64(r.Y)) > 0.5 {
				t.Fatalf("target heading sits at y=%.1f, want the editor top", r.Y)
			}
			if sel := st.Selection(); sel != beforeSel {
				t.Fatalf("anchor click moved selection to %+v, want %+v", sel, beforeSel)
			}
			if got := a.Document().Buffer().String(); got != beforeSrc {
				t.Fatalf("anchor click changed source to %q", got)
			}
		})
	}
}

func TestMissingAnchorDoesNothing(t *testing.T) {
	src, linkOff, _ := anchorDoc("#missing", "Somewhere", 5)
	a := shell.New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	defer tr.Close()
	a.Apply()
	tr.Frame()
	st := a.State()
	rect, ok := st.Rect(linkOff)
	if !ok {
		t.Fatalf("no rect for link at %d", linkOff)
	}
	p := ui.Point{X: rect.X + rect.W/2, Y: rect.Y + rect.H/2}
	tr.Press(p, ui.Ctrl)
	tr.Release(p)
	tr.Frame()
	if len(tr.OpenedURLs()) != 0 || st.ScrollY() != 0 {
		t.Fatalf("missing anchor opened %q or scrolled to %v", tr.OpenedURLs(), st.ScrollY())
	}
}
