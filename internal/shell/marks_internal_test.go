package shell

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/markdown"
)

func TestMarkBackgroundsCoexistWithLinkHover(t *testing.T) {
	const src = "a <mark>hi</mark> b [ln](https://example.com)\n"
	a := New(document.New("t.md", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.Apply()
	tr.Frame()
	bgs := a.st.TextBackgrounds
	if len(bgs) != 1 || bgs[0].Start != 8 || bgs[0].End != 10 {
		t.Fatalf("mark backgrounds %+v, want [8,10)", bgs)
	}
	linkStart := len("a <mark>hi</mark> b ")
	linkEnd := linkStart + len("[ln](https://example.com)")
	a.highlight(markdown.Range{Start: linkStart, End: linkEnd})
	bgs = a.st.TextBackgrounds
	if len(bgs) != 2 {
		t.Fatalf("hover backgrounds %+v, want mark + link", bgs)
	}
	if bgs[0].Start != 8 || bgs[0].End != 10 || bgs[1].Start != linkStart || bgs[1].End != linkEnd {
		t.Fatalf("hover backgrounds %+v", bgs)
	}
	a.highlight(markdown.Range{})
	bgs = a.st.TextBackgrounds
	if len(bgs) != 1 || bgs[0].Start != 8 || bgs[0].End != 10 {
		t.Fatalf("marks lost after hover left: %+v", bgs)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}
