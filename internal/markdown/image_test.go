package markdown_test

import (
	"os"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// imagesOf returns the image nodes of a document, in order.
func imagesOf(d *markdown.Doc) []markdown.Node {
	var out []markdown.Node
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Image {
			out = append(out, n)
		}
	}
	return out
}

// An image is recorded with its exact source bytes, the decoded alt text, its
// destination and its title; only an image alone in its paragraph is marked as
// a block the preview may draw.
func TestImageNode(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		bytes string // the image's source bytes, sliced back by its range
		alt   string
		dest  string
		title string
		block bool
		link  string
	}{
		{"plain", "![alt](a.png)\n", "![alt](a.png)", "alt", "a.png", "", true, ""},
		{"titled", "![alt](a.png \"ti\")\n", "![alt](a.png \"ti\")", "alt", "a.png", "ti", true, ""},
		{"empty alt", "![](a.png)\n", "![](a.png)", "", "a.png", "", true, ""},
		{"cjk alt", "![图片 alt](图片.png)\n", "![图片 alt](图片.png)", "图片 alt", "图片.png", "", true, ""},
		{"inline emphasis in alt", "![**b**](a.png)\n", "![**b**](a.png)", "b", "a.png", "", true, ""},
		{"indented", "  ![alt](a.png)  \n", "![alt](a.png)", "alt", "a.png", "", true, ""},
		{"angle destination", "![a](<sp ace.png>)\n", "![a](<sp ace.png>)", "a", "sp ace.png", "", true, ""},
		{"data url", "![d](data:image/png;base64,AA==)\n", "![d](data:image/png;base64,AA==)", "d", "data:image/png;base64,AA==", "", true, ""},
		{"linked", "[![alt](a.png)](https://x)\n", "![alt](a.png)", "alt", "a.png", "", true, "https://x"},
		{"linked with title", "[![alt](a.png)](/u \"t\")\n", "![alt](a.png)", "alt", "a.png", "", true, "/u"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			imgs := imagesOf(d)
			if len(imgs) != 1 {
				t.Fatalf("%d images, want 1", len(imgs))
			}
			n := imgs[0]
			if got := tc.src[n.Start:n.End]; got != tc.bytes {
				t.Fatalf("image bytes %q, want %q", got, tc.bytes)
			}
			if n.Alt != tc.alt {
				t.Fatalf("alt %q, want %q", n.Alt, tc.alt)
			}
			if n.Dest != tc.dest {
				t.Fatalf("dest %q, want %q", n.Dest, tc.dest)
			}
			if n.Title != tc.title {
				t.Fatalf("title %q, want %q", n.Title, tc.title)
			}
			if n.ImageBlock != tc.block {
				t.Fatalf("block %v, want %v", n.ImageBlock, tc.block)
			}
			if n.LinkDest != tc.link {
				t.Fatalf("link %q, want %q", n.LinkDest, tc.link)
			}
			if tc.link != "" {
				if got := tc.src[n.LinkStart:n.LinkEnd]; got != strings.TrimSuffix(tc.src, "\n") {
					t.Fatalf("link range %q, want the whole line", got)
				}
			}
			if d.Src() != tc.src {
				t.Fatal("parsing changed the source")
			}
		})
	}
}

// The exact source bytes of an image are its marker: the range includes "![",
// the description, the destination and the closing ")".
func TestImageExactRange(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want string
	}{
		{"![alt](a.png)", "![alt](a.png)"},
		{"x ![a b](<c d>)", "![a b](<c d>)"},
		{"[![图](图.png)](https://例子.test)", "![图](图.png)"},
		{"![a](<b c> \"t\")", "![a](<b c> \"t\")"},
	} {
		d := markdown.Parse(tc.src)
		imgs := imagesOf(d)
		if len(imgs) != 1 {
			t.Fatalf("%q: %d images", tc.src, len(imgs))
		}
		if got := tc.src[imgs[0].Start:imgs[0].End]; got != tc.want {
			t.Fatalf("%q: image bytes %q, want %q", tc.src, got, tc.want)
		}
	}
}

// A block image is a one-line paragraph holding nothing but an image,
// optionally wrapped in one link. Everything else stays source in K2a, while
// the image itself is still recorded.
func TestBlockImageLimits(t *testing.T) {
	for _, tc := range []struct {
		name  string
		src   string
		count int
		block bool
	}{
		{"alone", "![a](b)\n", 1, true},
		{"alone with spaces", "  ![a](b)  \n", 1, true},
		{"linked alone", "[![a](b)](u)\n", 1, true},
		{"mixed with text", "see ![a](b) here\n", 1, false},
		{"two images", "![a](b) ![c](d)\n", 2, false},
		{"second line of a paragraph", "text\n![a](b)\n", 1, false},
		{"list item", "- ![a](b)\n", 1, true},
		{"nested list item", "  - ![a](b)\n", 1, true},
		{"quote", "> ![a](b)\n", 1, true},
		{"quote in list", "> - ![a](b)\n", 1, true},
		{"task item", "- [ ] ![a](b)\n", 1, true},
		{"heading", "# ![a](b)\n", 1, false},
		{"link with text and image", "[x ![a](b)](u)\n", 1, false},
		{"emphasis around an image", "**![a](b)**\n", 1, false},
		{"table cell", "| a |\n| - |\n| ![x](y) |\n", 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			imgs := imagesOf(d)
			if len(imgs) != tc.count {
				t.Fatalf("%d images, want %d", len(imgs), tc.count)
			}
			for _, n := range imgs {
				if n.ImageBlock != tc.block {
					t.Fatalf("image %q block=%v, want %v", tc.src[n.Start:n.End], n.ImageBlock, tc.block)
				}
			}
			if got := d.Src(); got != tc.src {
				t.Fatalf("source changed to %q", got)
			}
		})
	}
}

// An unfinished image is not a node, so its source shows as written.
func TestIncompleteImage(t *testing.T) {
	for _, src := range []string{"![alt](", "![alt]", "![alt](a.png", "![]"} {
		if imgs := imagesOf(markdown.Parse(src)); len(imgs) != 0 {
			t.Fatalf("%q: %d images, want none", src, len(imgs))
		}
	}
}

// The corpus's section 9 holds every image form K2a must carry, and parsing it
// never changes a byte.
func TestImageCorpusSection9(t *testing.T) {
	raw, err := os.ReadFile("../../all-features.md")
	if err != nil {
		t.Fatalf("the fixture is missing: %v", err)
	}
	src := string(raw)
	start := strings.Index(src, "## 9. 图片")
	end := strings.Index(src, "## 10. 链接")
	if start < 0 || end <= start {
		t.Fatal("section 9 is missing from the fixture")
	}
	d := markdown.Parse(src)

	var plainPhoto, portrait, titled, linked, embedded, missing, htmlPhoto bool
	var count int
	for _, n := range imagesOf(d) {
		if n.Start < start || n.End > end {
			continue
		}
		count++
		if !n.ImageBlock {
			t.Fatalf("image %q is not a block", src[n.Start:n.End])
		}
		switch {
		case strings.Contains(n.Alt, "块级图片示例"):
			plainPhoto = n.Dest == "docs/images/k2-image.png"
		case strings.Contains(n.Alt, "带标题"):
			titled = n.Title != ""
		case strings.Contains(n.Alt, "带链接"):
			linked = n.LinkDest == "https://example.com"
		case strings.Contains(n.Alt, "居中"):
			portrait = n.Dest == "docs/images/markdown-kernel-k1.png"
		case strings.Contains(n.Alt, "内嵌"):
			embedded = strings.HasPrefix(n.Dest, "data:image/png;base64,")
		case strings.Contains(n.Alt, "不存在"):
			missing = n.Dest == "docs/images/no-such-file.png"
		case strings.Contains(n.Alt, "指定宽度"):
			htmlPhoto = n.Dest == "docs/images/code-syntax-highlighting.png"
		}
	}
	if count != 7 {
		t.Fatalf("%d images in section 9, want 7", count)
	}
	for name, ok := range map[string]bool{
		"plain image":    plainPhoto,
		"portrait image": portrait,
		"titled image":   titled,
		"linked image":   linked,
		"data url image": embedded,
		"missing image":  missing,
		"html image":     htmlPhoto,
	} {
		if !ok {
			t.Fatalf("%s is missing from section 9", name)
		}
	}
	if d.Src() != src {
		t.Fatal("parsing the corpus changed a byte")
	}
	// The projection hides exactly one whole line per image and returns one
	// descriptor for it.
	res := projection.Build(d, []projection.Selection{{Anchor: len(src), Head: len(src)}}, projection.RevealSpan)
	var projected int
	for _, img := range res.Images {
		if img.Start >= start && img.End <= end {
			projected++
		}
	}
	if projected != count {
		t.Fatalf("%d image descriptors for %d section 9 images", projected, count)
	}
	for _, img := range res.Images {
		if img.Start >= start && img.End <= end && !strings.HasSuffix(src[:img.End], "\n") {
			t.Fatalf("image %q does not hide a whole line", src[img.Start:img.End])
		}
	}
}
