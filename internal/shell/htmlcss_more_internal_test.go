package shell

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/projection"
)

func TestHTMLCSSFontFamilyMapsToNativeSpanAttrs(t *testing.T) {
	root := htmlcss.ParseFragment(`<span style="font-family: 'Noto Sans', sans-serif"><strong>x</strong></span>`)
	htmlcss.ComputeInline(root, nil, htmlcss.DefaultFontSize)
	var spans []ui.Span
	for _, c := range root.Children {
		collectSpans(c, 600, nil, nil, false, &spans)
	}
	if len(spans) != 1 {
		t.Fatalf("spans = %+v, want 1", spans)
	}
	got := s.Resolve(spans[0].Style)
	if got.Font() != "Noto Sans" {
		t.Fatalf("font family = %q, want inherited Noto Sans", got.Font())
	}
	// Explicit inline font-family overrides inherited family.
	root2 := htmlcss.ParseFragment(`<span style="font-family: Georgia"><strong style="font-family: Menlo">y</strong></span>`)
	htmlcss.ComputeInline(root2, nil, htmlcss.DefaultFontSize)
	spans = nil
	for _, c := range root2.Children {
		collectSpans(c, 600, nil, nil, false, &spans)
	}
	if len(spans) != 1 || s.Resolve(spans[0].Style).Font() != "Menlo" {
		t.Fatalf("override span = %+v, want Menlo", spans)
	}
}

func TestHTMLCSSInlineRootBorderWidthAndReplacement(t *testing.T) {
	makeInline := func(raw string) projection.HTMLInline {
		root := htmlcss.ParseFragment(raw)
		htmlcss.ComputeInline(root, nil, htmlcss.DefaultFontSize)
		return projection.HTMLInline{Start: 0, End: len(raw), Tag: "span", Root: root}
	}
	a := &App{}
	plain := a.htmlInlineReplacement(makeInline(`<span style="color: red">hi</span>`))
	bordered := a.htmlInlineReplacement(makeInline(`<span style="color: red; border: 2px solid red; border-radius: 4px">hi</span>`))
	if plain.Content == nil || bordered.Content == nil {
		t.Fatal("inline replacement missing Content")
	}
	if diff := bordered.Width - plain.Width; diff < 3.9 || diff > 4.1 {
		t.Fatalf("bordered width = %v, plain = %v, diff = %v, want 4", bordered.Width, plain.Width, diff)
	}
	none := a.htmlInlineReplacement(makeInline(`<span style="color: red; border: none">hi</span>`))
	if none.Width != plain.Width {
		t.Fatalf("border none width = %v, want %v", none.Width, plain.Width)
	}
	if plain.Label != "HTML inline span" || bordered.Label != "HTML inline span" {
		t.Fatalf("labels = %q / %q", plain.Label, bordered.Label)
	}
}
