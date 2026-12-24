package projection_test

import (
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func TestFloatRightImageWrapsFollowingParagraph(t *testing.T) {
	const src = "<img src=\"pic.png\" width=\"80\" alt=\"pic\" align=\"right\">\n\nLeft paragraph text.\n\nAfter.\n"
	res := imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
	if len(res.Images) != 1 {
		t.Fatalf("images = %+v", res.Images)
	}
	img := res.Images[0]
	if !img.Float || img.Align != htmlcss.TextAlignRight {
		t.Fatalf("float=%v align=%v, want right float", img.Float, img.Align)
	}
	wantStart := 0
	wantEnd := strings.Index(src, "\n\nAfter") + 1
	if img.Start != wantStart || img.End != wantEnd {
		t.Fatalf("hidden range %d..%d, want %d..%d", img.Start, img.End, wantStart, wantEnd)
	}
	if got := strings.TrimSpace(src[img.TextStart:img.TextEnd]); got != "Left paragraph text." {
		t.Fatalf("paragraph text %q", got)
	}
	// One replacement hides the image line and the wrapped paragraph together.
	if len(res.Replacements) != 1 || res.Replacements[0].Start != wantStart || res.Replacements[0].End != wantEnd {
		t.Fatalf("replacements = %+v", res.Replacements)
	}

	// Touching either the image line, the paragraph, or the blank line between
	// reveals the exact source and emits no float block.
	for _, at := range []int{0, strings.Index(src, "Left"), strings.Index(src, "Left") + 5, strings.Index(src, "\n\n") + 1} {
		res = imagesOf(src, projection.Selection{Anchor: at, Head: at})
		if len(res.Images) != 0 {
			t.Fatalf("caret %d kept float image %+v", at, res.Images)
		}
		if len(res.Replacements) != 0 {
			t.Fatalf("caret %d kept replacements %+v", at, res.Replacements)
		}
	}
}

func TestFloatRightImageNeedsImmediateParagraph(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{"no following paragraph", "<img src=\"pic.png\" align=\"right\">\n"},
		{"heading before paragraph", "<img src=\"pic.png\" align=\"right\">\n\n## Heading\n\nText.\n"},
		{"blockquote before paragraph", "<img src=\"pic.png\" align=\"right\">\n\n> quote\n\nText.\n"},
		{"next paragraph is image", "<img src=\"pic.png\" align=\"right\">\n\n![other](b.png)\n"},
		{"center alignment", "<img src=\"pic.png\" align=\"center\">\n\nText.\n"},
		{"left alignment", "<img src=\"pic.png\" align=\"left\">\n\nText.\n"},
		{"markdown image", "![pic](pic.png)\n\nText.\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			res := imagesOf(tc.src, projection.Selection{Anchor: len(tc.src), Head: len(tc.src)})
			if len(res.Images) == 0 {
				t.Fatalf("no image descriptor for %q", tc.src)
			}
			if res.Images[0].Float {
				t.Fatalf("unexpected float for %q: %+v", tc.src, res.Images[0])
			}
			if res.Images[0].TextEnd > res.Images[0].TextStart {
				t.Fatalf("unexpected paragraph range for %q", tc.src)
			}
		})
	}
}

func TestFloatRightImageMultiLineParagraphTextRange(t *testing.T) {
	const src = "<img src=\"pic.png\" align=\"right\">\n\nline one\nline two  \nline three\n\nAfter.\n"
	res := imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
	if len(res.Images) != 1 || !res.Images[0].Float {
		t.Fatalf("images = %+v", res.Images)
	}
	img := res.Images[0]
	if got := src[img.TextStart:img.TextEnd]; !strings.Contains(got, "line one\nline two") || !strings.Contains(got, "line three") {
		t.Fatalf("multi-line paragraph range %q", got)
	}
	if !strings.HasSuffix(src[:img.End], "line three\n") {
		t.Fatalf("hidden range does not end after the paragraph: %q", src[img.Start:img.End])
	}
	if doc := markdown.Parse(src); doc.Src() != src {
		t.Fatal("projection changed source")
	}
}
