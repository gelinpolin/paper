package projection_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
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

// An image mixed with text, in a heading, list item, quote, emphasis or a
// link is a non-block inline image: the projection emits one inline descriptor
// with its exact range, decoded fields and enclosing link, hides only that
// range, and never changes the source.
func TestInlineImageDescriptors(t *testing.T) {
	rawHTML := `<img src="r.png" alt="R &amp; T" title="Tip" width="80" height="30" style="max-width: 60px">`
	for _, tc := range []struct {
		name  string
		src   string
		want  string // exact source bytes of the image
		alt   string
		srcTo string
		title string
		link  string
		html  bool
	}{
		{"mixed text", "see ![图 alt](pic.png \"ti\") here\n", `![图 alt](pic.png "ti")`, "图 alt", "pic.png", "ti", "", false},
		{"emoji mixed", "a 🚀 ![😀 alt](pic.png) 🎉 b\n", "![😀 alt](pic.png)", "😀 alt", "pic.png", "", "", false},
		{"heading", "# Title ![x](h.png)\n", "![x](h.png)", "x", "h.png", "", "", false},
		{"list", "- item ![x](l.png) tail\n", "![x](l.png)", "x", "l.png", "", "", false},
		{"quote", "> quote ![q](q.png) tail\n", "![q](q.png)", "q", "q.png", "", "", false},
		{"emphasis", "**![e](e.png)**\n", "![e](e.png)", "e", "e.png", "", "", false},
		{"linked badge", "see [![badge](b.png)](https://e.test) here\n", "![badge](b.png)", "badge", "b.png", "", "https://e.test", false},
		{"link with text", "[x ![b](b.png)](https://e.test)\n", "![b](b.png)", "b", "b.png", "", "https://e.test", false},
		{"html prose", "Text " + rawHTML + " tail\n", rawHTML, "R & T", "r.png", "Tip", "", true},
		{"html heading", "# Text " + rawHTML + "\n", rawHTML, "R & T", "r.png", "Tip", "", true},
		{"html list", "- item " + rawHTML + "\n", rawHTML, "R & T", "r.png", "Tip", "", true},
		{"html quote", "> quote " + rawHTML + "\n", rawHTML, "R & T", "r.png", "Tip", "", true},
		{"html linked", "[" + rawHTML + "](https://e.test)\n", rawHTML, "R & T", "r.png", "Tip", "https://e.test", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := imagesOf(tc.src, projection.Selection{Anchor: len(tc.src), Head: len(tc.src)})
			if len(res.Images) != 0 {
				t.Fatalf("inline image became a block: %+v", res.Images)
			}
			if len(res.ImageInlines) != 1 {
				t.Fatalf("%d inline images, want 1: %+v", len(res.ImageInlines), res.ImageInlines)
			}
			img := res.ImageInlines[0]
			start := strings.Index(tc.src, tc.want)
			if start < 0 || img.Start != start || img.End != start+len(tc.want) {
				t.Fatalf("inline image %+v, want range %d:%d", img, start, start+len(tc.want))
			}
			if got := tc.src[img.Start:img.End]; got != tc.want {
				t.Fatalf("image bytes %q, want %q", got, tc.want)
			}
			if img.Alt != tc.alt || img.Src != tc.srcTo || img.Title != tc.title || img.Link != tc.link {
				t.Fatalf("descriptor %+v", img)
			}
			if tc.html {
				if img.Width.Unit != htmlcss.UnitPx || img.Width.Value != 80 ||
					img.Height.Unit != htmlcss.UnitPx || img.Height.Value != 30 ||
					img.MaxWidth.Unit != htmlcss.UnitPx || img.MaxWidth.Value != 60 {
					t.Fatalf("HTML inline image sizing = %+v %+v %+v", img.Width, img.Height, img.MaxWidth)
				}
			} else if img.Width.IsSet() || img.Height.IsSet() || img.MaxWidth.IsSet() {
				t.Fatalf("Markdown inline image got HTML sizing: %+v", img)
			}
			found := false
			for _, r := range res.Replacements {
				if r.Start == img.Start && r.End == img.End {
					found = true
					if r.Text != "" || r.Invisible {
						t.Fatalf("inline image replacement shows text: %+v", r)
					}
				}
			}
			if !found {
				t.Fatalf("inline image range not hidden: %+v", res.Replacements)
			}
			assertApart(t, res)
			if markdown.Parse(tc.src).Src() != tc.src {
				t.Fatalf("projection changed the source to %q", tc.src)
			}
		})
	}
}

// A caret or selection touching the inline image's exact range reveals the
// source; one byte before the range or after it hides the image again. Both
// Markdown and raw HTML inline images reveal by those byte boundaries.
func TestInlineImageReveal(t *testing.T) {
	for _, tc := range []struct{ name, src, bytes string }{
		{"markdown", "before ![图](pic.png \"t\") after\n", `![图](pic.png "t")`},
		{"linked", "x [![badge](b.png)](https://e.test) y\n", "![badge](b.png)"},
		{"html", "before <img src=\"p.png\" alt=\"A\"> after\n", `<img src="p.png" alt="A">`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			start := strings.Index(tc.src, tc.bytes)
			end := start + len(tc.bytes)
			for at := 0; at <= len(tc.src); at++ {
				res := projection.Build(markdown.Parse(tc.src),
					[]projection.Selection{{Anchor: at, Head: at}}, projection.RevealSpan)
				revealed := at >= start && at <= end
				if revealed && (len(res.ImageInlines) != 0 || hasRange(res.Replacements, start, end)) {
					t.Fatalf("caret %d did not reveal the inline image: %+v %q", at, res.ImageInlines, ranges(res.Replacements))
				}
				if !revealed && (len(res.ImageInlines) != 1 || !hasRange(res.Replacements, start, end)) {
					t.Fatalf("caret %d did not render the inline image: %+v %q", at, res.ImageInlines, ranges(res.Replacements))
				}
			}
			// A selection crossing the range reveals it too.
			res := projection.Build(markdown.Parse(tc.src),
				[]projection.Selection{{Anchor: start + 1, Head: end + 2}}, projection.RevealSpan)
			if len(res.ImageInlines) != 0 || hasRange(res.Replacements, start, end) {
				t.Fatalf("selection over the inline image still rendered it: %+v %q", res.ImageInlines, ranges(res.Replacements))
			}
			if markdown.Parse(tc.src).Src() != tc.src {
				t.Fatal("source changed")
			}
		})
	}
}

func hasRange(rs []projection.Replacement, start, end int) bool {
	for _, r := range rs {
		if r.Start == start && r.End == end {
			return true
		}
	}
	return false
}

// Images inside table cells are left to the table's own cell rendering and
// active-cell source editor: the main projection emits no inline descriptor
// for Markdown or raw HTML images there.
func TestInlineImagesInTableCellsStayWithTheTable(t *testing.T) {
	for _, TC := range []struct{ name, src string }{
		{"markdown", "| h |\n| - |\n| a ![x](y.png) |\n"},
		{"linked", "| h |\n| - |\n| a [![x](y.png)](https://e.test) |\n"},
		{"html", "| h |\n| - |\n| a <img src=\"y.png\" width=\"40\"> |\n"},
	} {
		t.Run(TC.name, func(t *testing.T) {
			res := imagesOf(TC.src, projection.Selection{Anchor: len(TC.src), Head: len(TC.src)})
			if len(res.ImageInlines) != 0 {
				t.Fatalf("cell image projected inline: %+v", res.ImageInlines)
			}
			if len(res.Images) != 0 {
				t.Fatalf("cell image became a block: %+v", res.Images)
			}
		})
	}
}

// A raw HTML <img> inside a Markdown image description belongs to the outer
// image, and a styled inline HTML span that contains image syntax keeps its
// own descriptor instead of two overlapping ones.
func TestInlineImageNestedAndStyledHTML(t *testing.T) {
	const nested = "see ![<img src=\"inner.png\">](outer.png) here\n"
	res := imagesOf(nested, projection.Selection{Anchor: len(nested), Head: len(nested)})
	if len(res.ImageInlines) != 1 || res.ImageInlines[0].Src != "outer.png" {
		t.Fatalf("nested inline images = %+v, want only the outer image", res.ImageInlines)
	}
	assertApart(t, res)
	const styled = "a <span style=\"color: red\">![x](y.png)</span> b\n"
	res = imagesOf(styled, projection.Selection{Anchor: len(styled), Head: len(styled)})
	if len(res.HTMLInlines) != 1 || len(res.ImageInlines) != 0 {
		t.Fatalf("styled span with image syntax = html %+v images %+v, want one HTML inline", res.HTMLInlines, res.ImageInlines)
	}
	assertApart(t, res)
	if markdown.Parse(styled).Src() != styled {
		t.Fatal("source changed")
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
