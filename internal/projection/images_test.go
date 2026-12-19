package projection_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// imagesOf renders the block image descriptors for a source, one per line.
func imagesOf(src string, sels ...projection.Selection) projection.Result {
	return projection.Build(markdown.Parse(src), sels, projection.RevealSpan)
}

// An image alone in its paragraph is a block: its whole line hides, newline
// included, and the descriptor carries the line, the hidden range, the alt
// text, the source, the title and the link.
func TestBlockImageDescriptor(t *testing.T) {
	const src = "# T\n\n![图 alt](pic.png \"ti\")\n\nx\n"
	const line = 2
	start := strings.Index(src, "![")
	res := imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
	if len(res.Images) != 1 {
		t.Fatalf("%d images, want 1: %+v", len(res.Images), res.Images)
	}
	img := res.Images[0]
	if img.Line != line || img.Start != start || img.End != start+len(src[start:strings.Index(src[start:], "\n")+start])+1 {
		t.Fatalf("descriptor %+v, want line %d from %d", img, line, start)
	}
	if got := src[img.Start:img.End]; got != "![图 alt](pic.png \"ti\")\n" {
		t.Fatalf("hidden %q", got)
	}
	if img.Alt != "图 alt" || img.Src != "pic.png" || img.Title != "ti" || img.Link != "" {
		t.Fatalf("descriptor %+v", img)
	}
	if got := ranges(res.Replacements); got != fmt.Sprintf("0:2 %d:%d", img.Start, img.End) {
		t.Fatalf("hidden %q", got)
	}
	if markdown.Parse(src).Src() != src {
		t.Fatal("projection changed the source")
	}
}

// A caret anywhere on the image's line reveals the source, leading spaces and
// line end included; a caret on another line hides it again.
func TestBlockImageReveal(t *testing.T) {
	const src = "  ![a](b)\n\nx\n"
	imageEnd := 9 // the byte at the line end, before its newline
	for _, tc := range []struct {
		name string
		sel  projection.Selection
		want int // descriptors
	}{
		{"caret before the image", projection.Selection{Anchor: 0, Head: 0}, 0},
		{"caret at the image", projection.Selection{Anchor: 2, Head: 2}, 0},
		{"caret inside the image", projection.Selection{Anchor: 5, Head: 5}, 0},
		{"caret at the line end", projection.Selection{Anchor: imageEnd, Head: imageEnd}, 0},
		{"caret on the blank line", projection.Selection{Anchor: 11, Head: 11}, 1},
		{"caret on the next line", projection.Selection{Anchor: 12, Head: 12}, 1},
		{"selection across the image line", projection.Selection{Anchor: 0, Head: 12}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := imagesOf(src, tc.sel)
			if len(res.Images) != tc.want {
				t.Fatalf("%d descriptors, want %d", len(res.Images), tc.want)
			}
			if tc.want == 0 && len(res.Replacements) != 0 {
				t.Fatalf("revealed image still hides %q", ranges(res.Replacements))
			}
			if tc.want == 1 && len(res.Replacements) != 1 {
				t.Fatalf("hidden image hides %q, want one line", ranges(res.Replacements))
			}
		})
	}
}

// A linked image keeps its link in the descriptor; the link's own bytes hide
// with the line, as the whole line stands in for the picture.
func TestLinkedBlockImage(t *testing.T) {
	const src = "[![alt](a.png)](https://e.test)\n"
	res := imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
	if len(res.Images) != 1 {
		t.Fatalf("%d images", len(res.Images))
	}
	img := res.Images[0]
	if img.Alt != "alt" || img.Src != "a.png" || img.Link != "https://e.test" {
		t.Fatalf("descriptor %+v", img)
	}
	if img.Start != 0 || img.End != len(src) {
		t.Fatalf("hidden %d:%d, want the whole line", img.Start, img.End)
	}
	if got := ranges(res.Replacements); got != fmt.Sprintf("0:%d", len(src)) {
		t.Fatalf("hidden %q", got)
	}
}

// An image mixed with text, or in a heading or another inline construct, is
// not a block: it stays source, and the projection hides nothing for it.
func TestInlineImageStaysSource(t *testing.T) {
	for _, src := range []string{
		"see ![a](b) here\n",
		"a\n![b](c)\n",
		"# ![a](b)\n",
		"[x ![a](b)](u)\n",
	} {
		res := imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
		if len(res.Images) != 0 {
			t.Fatalf("%q: %d descriptors", src, len(res.Images))
		}
	}
}

// A sole image inside a quote or list item is a block too: the line's prefix
// hides with it and no quote bar or bullet overlaps the picture's replacement.
func TestContainerBlockImages(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"quote", "> ![a](b)\n"},
		{"list", "- ![a](b)\n"},
		{"quote list", "> - ![a](b)\n"},
		{"task item", "- [ ] ![a](b)\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := imagesOf(tc.src, projection.Selection{Anchor: len(tc.src), Head: len(tc.src)})
			if len(res.Images) != 1 {
				t.Fatalf("%d descriptors, want 1", len(res.Images))
			}
			if got := res.Images[0]; got.Start != 0 || got.End != len(tc.src) || got.Src != "b" {
				t.Fatalf("descriptor %+v", got)
			}
			if len(res.QuoteBars) != 0 || len(res.TaskBoxes) != 0 {
				t.Fatalf("container marks survive the picture: bars %+v boxes %+v", res.QuoteBars, res.TaskBoxes)
			}
			assertApart(t, res)
			if markdown.Parse(tc.src).Src() != tc.src {
				t.Fatal("source changed")
			}
		})
	}
}

// Each image is its own block, and no hidden line overlaps another construct.
func TestBlockImagesApart(t *testing.T) {
	const src = "![a](1.png)\n\n![b](2.png)\n\n![c](3.png)\n"
	res := imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
	if len(res.Images) != 3 {
		t.Fatalf("%d images", len(res.Images))
	}
	wantLine, wantStart := []int{0, 2, 4}, []int{0, 13, 26}
	for i, img := range res.Images {
		if img.Line != wantLine[i] || img.Start != wantStart[i] {
			t.Fatalf("image %d is %+v", i, img)
		}
	}
	assertApart(t, res)
}

// An image on the last line, with no final newline, hides to the end of the
// source and still reveals.
func TestBlockImageLastLine(t *testing.T) {
	const src = "x\n\n![a](b)"
	res := imagesOf(src, projection.Selection{Anchor: 0, Head: 0})
	if len(res.Images) != 1 {
		t.Fatalf("%d images", len(res.Images))
	}
	if img := res.Images[0]; img.Start != 3 || img.End != len(src) {
		t.Fatalf("hidden %d:%d, want 3:%d", img.Start, img.End, len(src))
	}
	res = imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
	if len(res.Images) != 0 {
		t.Fatal("a caret on the image's line did not reveal it")
	}
}

// The image's line is not a text replacement with content: the shell draws a
// block there, so the descriptor is the only handle the projection gives it.
func TestBlockImageIsNotAReplacementText(t *testing.T) {
	const src = "![alt](a.png)\n"
	res := imagesOf(src, projection.Selection{Anchor: len(src), Head: len(src)})
	if len(res.Replacements) != 1 {
		t.Fatalf("%d replacements", len(res.Replacements))
	}
	r := res.Replacements[0]
	if r.Text != "" || r.Invisible || r.Start != 0 || r.End != len(src) {
		t.Fatalf("replacement %+v, want an empty whole-line hide", r)
	}
}

// CRLF sources hide the line ending too, and a caret on the line still
// reveals the source bytes exactly as written.
func TestBlockImageCRLF(t *testing.T) {
	const src = "x\r\n\r\n![a](b)\r\n\r\ny\r\n"
	res := imagesOf(src, projection.Selection{Anchor: 0, Head: 0})
	if len(res.Images) != 1 {
		t.Fatalf("%d images", len(res.Images))
	}
	img := res.Images[0]
	if got := src[img.Start:img.End]; got != "![a](b)\r\n" {
		t.Fatalf("hidden %q", got)
	}
	res = imagesOf(src, projection.Selection{Anchor: 8, Head: 8})
	if len(res.Images) != 0 || len(res.Replacements) != 0 {
		t.Fatalf("a caret on the CRLF image line did not reveal it: %+v %q", res.Images, ranges(res.Replacements))
	}
}
