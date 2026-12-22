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
