package shell

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/projection"
)

func firstElement(root *htmlcss.Node) *htmlcss.Node {
	for _, c := range root.Children {
		if !c.IsText() {
			return c
		}
	}
	return nil
}

func TestHTMLInlineAttrsRespectSurroundingTypography(t *testing.T) {
	root := htmlcss.ParseFragment(`<span style="color: red">world</span>`)
	htmlcss.ComputeInline(root, nil, htmlcss.DefaultFontSize)
	span := firstElement(root)
	if span == nil {
		t.Fatal("no span")
	}
	base, _ := htmlInlineBase(projection.HTMLInline{HeadingLevel: 1, Context: projection.Bold})
	got := s.Resolve(spanTextAttrs(span.Style, nil, base))
	if got.FontSize() != headingSize(1) {
		t.Fatalf("heading inline span size = %v, want %v", got.FontSize(), headingSize(1))
	}
	if got.FontWeight() != s.Bold {
		t.Fatalf("bold inline span weight = %v, want %v", got.FontWeight(), s.Bold)
	}
	// Without surrounding context or CSS declarations, no default font size
	// or weight is forced onto the span.
	plain := s.Resolve(spanTextAttrs(span.Style, nil, nil))
	if plain.FontSize() != 0 || plain.FontWeight() != 0 {
		t.Fatalf("undeclared typography was forced: size=%v weight=%v", plain.FontSize(), plain.FontWeight())
	}
	// Explicit inline CSS overrides the surrounding typography.
	root2 := htmlcss.ParseFragment(`<span style="font-size: 20px; font-weight: 300; font-style: normal; text-decoration: none">x</span>`)
	htmlcss.ComputeInline(root2, nil, htmlcss.DefaultFontSize)
	span2 := firstElement(root2)
	base2, _ := htmlInlineBase(projection.HTMLInline{
		HeadingLevel: 1,
		Context:      projection.Bold | projection.Italic | projection.Underline | projection.Strikethrough,
	})
	got2 := s.Resolve(spanTextAttrs(span2.Style, nil, base2))
	if got2.FontSize() != 20 || got2.FontWeight() != 300 || got2.Italic() ||
		got2.Underline() || got2.Strikethrough() {
		t.Fatalf("CSS override failed: size=%v weight=%v italic=%v underline=%v strike=%v",
			got2.FontSize(), got2.FontWeight(), got2.Italic(), got2.Underline(), got2.Strikethrough())
	}
}

func TestHTMLPrePreservesWhitespaceAndNewlines(t *testing.T) {
	root := htmlcss.ParseFragment("<pre>  a   b\n    c</pre>")
	htmlcss.Compute(root, nil, htmlcss.DefaultFontSize)
	pre := firstElement(root)
	if pre == nil {
		t.Fatal("no pre")
	}
	var spans []ui.Span
	for _, c := range pre.Children {
		collectSpans(c, 600, nil, nil, true, &spans)
	}
	if len(spans) != 1 || spans[0].Text != "  a   b\n    c" {
		t.Fatalf("pre spans = %+v, want exact whitespace and newline", spans)
	}
	// The normal (non-pre) path still collapses whitespace.
	var normal []ui.Span
	collectSpans(pre.Children[0], 600, nil, nil, false, &normal)
	if len(normal) != 1 || strings.TrimSpace(normal[0].Text) != "a b c" {
		t.Fatalf("normal spans = %+v, want collapsed text", normal)
	}
}

func TestHTMLFlexRowSharesAndAllocatedContentWidth(t *testing.T) {
	near := func(a, b float32) bool {
		d := a - b
		if d < 0 {
			d = -d
		}
		return d < 0.01
	}
	parse := func(raw string) *htmlcss.Node {
		t.Helper()
		root := htmlcss.ParseFragment(raw)
		htmlcss.Compute(root, nil, htmlcss.DefaultFontSize)
		el := firstElement(root)
		if el == nil {
			t.Fatalf("no element in %q", raw)
		}
		return el
	}
	check := func(name string, got []float32, want ...float32) {
		t.Helper()
		if len(got) != len(want) {
			t.Fatalf("%s widths = %v, want %v", name, got, want)
		}
		for i := range want {
			if !near(got[i], want[i]) {
				t.Fatalf("%s widths = %v, want %v", name, got, want)
			}
		}
	}

	container := parse(`<div style="display:flex;width:300px;gap:20px"><div style="width:200px">a</div><div style="width:200px">b</div></div>`)
	widths := htmlFlexRowWidths(container.Children, 300, container.Style, nil)
	check("gap 200px children", widths, 140, 140)

	child := container.Children[0]
	if got := htmlNodeContentWidth(child, 300, 0, false); !near(got, 200) {
		t.Fatalf("unallocated content width = %v, want original CSS width 200", got)
	}
	if got := htmlNodeContentWidth(child, 300, widths[0], true); !near(got, widths[0]) {
		t.Fatalf("allocated content width = %v, want share %v", got, widths[0])
	}
	resolved := s.Resolve(boxAttrs(child.Style, true, true, 300, widths[0], true))
	if w, ok := resolved.Width().Resolve(300); !ok || !near(w, widths[0]) {
		t.Fatalf("emitted box width = %v (ok=%v), want allocated %v", w, ok, widths[0])
	}

	auto := parse(`<div style="display:flex;gap:20px"><div>x</div><div>y</div></div>`)
	check("gap auto children", htmlFlexRowWidths(auto.Children, 300, auto.Style, nil), 140, 140)

	three := parse(`<div style="display:flex;width:300px"><div style="width:200px">a</div><div style="width:200px">b</div><div style="width:200px">c</div></div>`)
	check("three 200px text children", htmlFlexRowWidths(three.Children, 300, three.Style, nil), 100, 100, 100)
}
