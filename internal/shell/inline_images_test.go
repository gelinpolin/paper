package shell_test

import (
	"image"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/shell"
)

func yellowMatch(c color.RGBA) bool { return c.R > 180 && c.G > 160 && c.B < 80 && c.A == 255 }
func purpleMatch(c color.RGBA) bool { return c.R > 140 && c.G < 90 && c.B > 140 && c.A == 255 }

func within(got, want, tol float64) bool { return math.Abs(got-want) <= tol }

// inlineReplacement returns the replacement covering exactly the source image
// bytes, failing when there is none.
func inlineReplacement(t *testing.T, st *editor.State, src, bytes string) editor.Replacement {
	t.Helper()
	start := strings.Index(src, bytes)
	if start < 0 {
		t.Fatalf("test source does not contain %q", bytes)
	}
	end := start + len(bytes)
	for _, r := range st.Replacements() {
		if r.Start == start && r.End == end {
			return r
		}
	}
	t.Fatalf("no replacement for %q (%d:%d): %+v", bytes, start, end, st.Replacements())
	return editor.Replacement{}
}

func accessNamed(t *testing.T, tr *ui.Tester, name string) ui.AccessInfo {
	t.Helper()
	for _, info := range tr.AccessAll() {
		if info.Name == name && (info.Role == ui.RoleImage || info.Role == ui.RoleGroup) {
			return info
		}
	}
	t.Fatalf("no accessible image named %q among %+v", name, tr.AccessAll())
	return ui.AccessInfo{}
}

func assertPicture(t *testing.T, img *image.RGBA, match func(color.RGBA) bool, w, h float32, name string) {
	t.Helper()
	box, ok := pictureBox(img, match)
	if !ok {
		t.Fatalf("%s picture was not painted", name)
	}
	if !within(float64(box.Dx()), float64(w), 2) || !within(float64(box.Dy()), float64(h), 2) {
		t.Fatalf("%s picture painted %dx%d, want %.1fx%.1f", name, box.Dx(), box.Dy(), w, h)
	}
}

// Inline images mixed with text, a heading, a list item, a quote and a raw
// HTML <img> in a quote all draw as native one-row objects capped to their
// row height (natural size kept when smaller), with accessible alt names and
// the source bytes untouched.
func TestInlineImagesInAllInlineContexts(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "plain.png", 80, 40, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "head.png", 20, 10, color.RGBA{40, 200, 80, 255})
	writePNG(t, dir, "list.png", 40, 80, color.RGBA{40, 70, 220, 255})
	writePNG(t, dir, "quote.png", 60, 30, color.RGBA{210, 190, 20, 255})
	writePNG(t, dir, "raw.png", 50, 25, color.RGBA{170, 40, 190, 255})
	const src = "Text before ![wide](plain.png) after\n\n" +
		"# Heading ![head](head.png) end\n\n" +
		"- item ![list](list.png) tail\n\n" +
		"> quote ![quote](quote.png) end\n\n" +
		"> html <img src=\"raw.png\" alt=\"raw\" width=\"10\"> end\n\n" +
		"end\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	if len(st.Blocks()) != 0 {
		t.Fatalf("inline images created blocks: %+v", st.Blocks())
	}
	frame := tr.Image()
	for _, tc := range []struct {
		bytes string
		label string
		width float32
	}{
		{"![wide](plain.png)", "wide", 48},
		{"![head](head.png)", "head", 20},
		{"![list](list.png)", "list", 12},
		{"![quote](quote.png)", "quote", 48},
		{"<img src=\"raw.png\" alt=\"raw\" width=\"10\">", "raw", 10},
	} {
		rep := inlineReplacement(t, st, src, tc.bytes)
		if rep.Content == nil || rep.Text != "" || rep.Label != tc.label || rep.Interactive {
			t.Fatalf("%s replacement = %+v", tc.label, rep)
		}
		if !within(float64(rep.Width), float64(tc.width), 1) {
			t.Fatalf("%s width %v, want %.1f", tc.label, rep.Width, tc.width)
		}
		info := accessNamed(t, tr, tc.label)
		if info.Bounds.W == 0 || info.Bounds.H == 0 {
			t.Fatalf("%s accessible image has no bounds: %+v", tc.label, info.Bounds)
		}
		var match func(color.RGBA) bool
		var pw, ph float32
		switch tc.label {
		case "wide":
			match, pw, ph = redMatch, 48, 24
		case "head":
			match, pw, ph = greenMatch, 20, 10
		case "list":
			match, pw, ph = blueMatch, 12, 24
		case "quote":
			match, pw, ph = yellowMatch, 48, 24
		case "raw":
			match, pw, ph = purpleMatch, 10, 5
		}
		assertPicture(t, frame, match, pw, ph, tc.label)
		// The bitmap is centered vertically in the row-height replacement.
		box, _ := pictureBox(frame, match)
		cy := float64(box.Min.Y) + float64(box.Dy())/2
		ey := float64(info.Bounds.Y) + float64(info.Bounds.H)/2
		if math.Abs(cy-ey) > 2 {
			t.Fatalf("%s picture center y=%.1f, row center y=%.1f (row %+v)", tc.label, cy, ey, info.Bounds)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("rendering changed source to %q", got)
	}
}

// A heading's taller row permits a taller inline image; the image still fits
// within that line's row height rather than being clipped at body height.
func TestInlineImageInHeadingRowHeight(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "tall.png", 40, 80, color.RGBA{220, 40, 40, 255})
	const src = "# Big ![tall](tall.png) title\n\nend\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	rep := inlineReplacement(t, a.State(), src, "![tall](tall.png)")
	// H1 row is 32*1.5 = 48 DIPs; a 40x80 picture fits at 24x48.
	if !within(float64(rep.Width), 24, 1) {
		t.Fatalf("heading inline image width %v, want 24 (80-tall fitted to 48 row)", rep.Width)
	}
	box, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("heading inline picture was not painted")
	}
	if !within(float64(box.Dx()), 24, 2) || !within(float64(box.Dy()), 48, 2) {
		t.Fatalf("heading picture painted %dx%d, want 24x48", box.Dx(), box.Dy())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// A linked inline image opens its link on click without revealing or moving
// the caret; a plain inline image is not interactive so a click falls through
// to the text/caret and reveals the source.
func TestLinkedInlineImageClickAndPlainFallthrough(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "linked.png", 30, 10, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "plain.png", 30, 20, color.RGBA{40, 200, 60, 255})
	const src = "before [![badge](linked.png)](https://example.com) mid ![plain](plain.png) after\n\nend\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	linkedRep := inlineReplacement(t, st, src, "![badge](linked.png)")
	if !linkedRep.Interactive || !within(float64(linkedRep.Width), 30, 1) {
		t.Fatalf("linked replacement %+v", linkedRep)
	}
	plainRep := inlineReplacement(t, st, src, "![plain](plain.png)")
	if plainRep.Interactive {
		t.Fatalf("plain inline image is interactive: %+v", plainRep)
	}
	beforeSel := st.Selection()
	frame := tr.Image()
	red, ok := pictureBox(frame, redMatch)
	if !ok {
		t.Fatal("linked picture not painted")
	}
	tr.ClickAt(ui.Point{X: float32(red.Min.X + red.Dx()/2), Y: float32(red.Min.Y + red.Dy()/2)})
	tr.Frame()
	if got := tr.OpenedURLs(); len(got) != 1 || got[0] != "https://example.com" {
		t.Fatalf("linked inline image opened %q", got)
	}
	if sel := st.Selection(); sel != beforeSel {
		t.Fatalf("linked click moved selection to %+v, want %+v", sel, beforeSel)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("linked click changed source to %q", got)
	}
	if rep := inlineReplacement(t, st, src, "![badge](linked.png)"); rep.Content == nil {
		t.Fatal("linked click revealed the source")
	}

	green, ok := pictureBox(tr.Image(), greenMatch)
	if !ok {
		t.Fatal("plain picture not painted")
	}
	tr.ClickAt(ui.Point{X: float32(green.Min.X + green.Dx()/2), Y: float32(green.Min.Y) + float32(green.Dy())/2})
	pumpFrames(tr, 3)
	a.Apply()
	tr.Frame()
	if got := tr.OpenedURLs(); len(got) != 1 {
		t.Fatalf("plain image click opened a URL: %q", got)
	}
	start := strings.Index(src, "![plain]")
	end := start + len("![plain](plain.png)")
	sel := st.Selection()
	if sel.Head < start-1 || sel.Head > end+1 {
		t.Fatalf("plain image click put caret at %d, want near image %d:%d", sel.Head, start, end)
	}
	for _, r := range st.Replacements() {
		if r.Start == start && r.End == end {
			t.Fatalf("plain image click left the image hidden: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("plain click changed source to %q", got)
	}
}

// Wide natural inline images (Markdown and raw HTML) clamp to the editor
// column width rather than only the row height, staying inside the column.
func TestInlineWideImageClampsToColumn(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "wide-red.png", 1200, 20, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "wide-blue.png", 1200, 20, color.RGBA{30, 40, 220, 255})
	_, ref := imageApp(t, filepath.Join(dir, "ref.md"), `<img src="wide-red.png" width="100%" alt="ref">`+"\n")
	column, _ := redBox(t, ref)
	columnW := float32(column.Dx())
	if columnW <= 200 {
		t.Fatalf("editor column width %v is too narrow", columnW)
	}
	for _, tc := range []struct {
		name  string
		src   string
		bytes string
		alt   string
		match func(color.RGBA) bool
	}{
		{"markdown", "before ![wide](wide-red.png) after\n\nend\n", "![wide](wide-red.png)", "wide", redMatch},
		{"raw html", "before <img src=\"wide-blue.png\" alt=\"raw\"> after\n\nend\n", `<img src="wide-blue.png" alt="raw">`, "raw", blueMatch},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, tr := imageApp(t, filepath.Join(dir, "note.md"), tc.src)
			rep := inlineReplacement(t, a.State(), tc.src, tc.bytes)
			if rep.Content == nil || rep.Label != tc.alt {
				t.Fatalf("%s replacement = %+v", tc.name, rep)
			}
			if rep.Width > columnW+1 || rep.Width < columnW-2 {
				t.Fatalf("%s inline width %v, want clamped to column %v (not 1200)", tc.name, rep.Width, columnW)
			}
			box, ok := pictureBox(tr.Image(), tc.match)
			if !ok {
				t.Fatalf("%s wide inline picture was not painted", tc.name)
			}
			if !within(float64(box.Dx()), float64(rep.Width), 2) {
				t.Fatalf("%s painted width %d, replacement width %v", tc.name, box.Dx(), rep.Width)
			}
			if box.Min.X < column.Min.X-2 || box.Max.X > column.Min.X+int(columnW)+2 {
				t.Fatalf("%s wide inline picture %v overflows column [%d,%d]", tc.name, box, column.Min.X, column.Min.X+int(columnW))
			}
			if got := a.Document().Buffer().String(); got != tc.src {
				t.Fatalf("%s rendering changed source to %q", tc.name, got)
			}
		})
	}
}

// An inline image's title becomes a native tooltip and its CJK alt text is
// the accessible name; the source bytes stay unchanged.
func TestInlineImageTitleTooltipAndCJKAlt(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 40, 20, color.RGBA{220, 40, 40, 255})
	const src = "前缀 ![中文标题](pic.png \"图片标题\") 后缀\n\nend\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	rep := inlineReplacement(t, a.State(), src, "![中文标题](pic.png \"图片标题\")")
	if rep.Label != "中文标题" {
		t.Fatalf("CJK inline label %q", rep.Label)
	}
	if info := accessNamed(t, tr, "中文标题"); info.Bounds.W == 0 || info.Bounds.H == 0 {
		t.Fatalf("CJK accessible image has no bounds: %+v", info.Bounds)
	}
	box, ok := pictureBox(tr.Image(), redMatch)
	if !ok {
		t.Fatal("titled inline picture was not painted")
	}
	tr.MoveTo(ui.Point{X: float32(box.Min.X + box.Dx()/2), Y: float32(box.Min.Y + box.Dy()/2)})
	tr.Advance(time.Second)
	if _, ok := tr.Find("图片标题"); !ok {
		t.Fatalf("inline image title tooltip missing: %q", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("tooltip hover changed source to %q", got)
	}
}

// A missing file, a remote URL and a broken file draw readable inline alt
// chips, not raw syntax or a crash, with the alt text as accessible name and
// the source unchanged.
func TestInlineImageMissingRemoteAndBrokenPlaceholders(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.png"), []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "a ![这张图不存在](missing.png) b\n\n" +
		"remote ![远程图片](https://example.com/x.png) c\n\n" +
		"bad ![坏图](bad.png) d\n\n" +
		"empty ![](no-such.png) e\n\n" +
		"end\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	var count int
	for _, r := range st.Replacements() {
		if r.Content != nil && strings.Contains(src[r.Start:r.End], "![") {
			count++
			if r.Width <= 0 || r.Label == "" || r.Text != "" {
				t.Fatalf("placeholder replacement %+v", r)
			}
		}
	}
	if count != 4 {
		t.Fatalf("%d inline image replacements, want 4", count)
	}
	for _, alt := range []string{"这张图不存在", "远程图片", "坏图", "Image"} {
		info := accessNamed(t, tr, alt)
		if info.Bounds.W == 0 || info.Bounds.H == 0 {
			t.Fatalf("placeholder %q has no bounds: %+v", alt, info.Bounds)
		}
		if _, ok := tr.Find(alt); !ok {
			t.Fatalf("alt text %q is not drawn in its chip: %q", alt, tr.Texts())
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("placeholders changed source to %q", got)
	}
}

// Raw HTML <img> tags in prose and headings use the inline image path: width
// and height attributes are maximums (not enlargement), capped to the row;
// touching the tag's bytes reveals the exact HTML source.
func TestInlineRawHTMLImageBoundsAndReveal(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "wide.png", 80, 40, color.RGBA{220, 40, 40, 255})
	writePNG(t, dir, "small.png", 30, 20, color.RGBA{40, 200, 60, 255})
	const tagWide = `<img src="wide.png" alt="HTML 图" title="HTML 标题" width="100" height="100">`
	const tagSmall = `<img src="small.png" alt="small" width="20">`
	const src = "Text " + tagWide + " mid " + tagSmall + " tail\n\n# Head " + tagWide + " end\n\nend\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	// width/height 100 are above the natural 80x40, so the row cap wins: 48x24.
	wide := inlineReplacement(t, st, src, tagWide)
	if !within(float64(wide.Width), 48, 1) || wide.Label != "HTML 图" {
		t.Fatalf("raw HTML prose image replacement %+v, want width 48", wide)
	}
	small := inlineReplacement(t, st, src, tagSmall)
	if !within(float64(small.Width), 20, 1) || small.Label != "small" {
		t.Fatalf("raw HTML small image replacement %+v, want width 20", small)
	}
	if info := accessNamed(t, tr, "HTML 图"); info.Bounds.W == 0 || info.Bounds.H == 0 {
		t.Fatalf("raw HTML accessible image has no bounds: %+v", info.Bounds)
	}
	frame := tr.Image()
	green, ok := pictureBox(frame, greenMatch)
	if !ok {
		t.Fatal("small raw HTML picture was not painted")
	}
	if !within(float64(green.Dx()), 20, 2) || !within(float64(green.Dy()), 13, 2) {
		t.Fatalf("small raw HTML picture painted %dx%d, want 20x13", green.Dx(), green.Dy())
	}
	// A caret touching the raw tag reveals the exact HTML bytes.
	start := strings.Index(src, tagSmall)
	st.Select(start+5, start+5)
	a.Apply()
	tr.Frame()
	for _, r := range st.Replacements() {
		if r.Start == start && r.End == start+len(tagSmall) {
			t.Fatalf("caret inside raw HTML tag kept a replacement: %+v", r)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("reveal changed source to %q", got)
	}
}

// Source fidelity across rendering, scrolling and caret moves: the buffer is
// byte-identical; each image is hidden while the caret is away and its exact
// Markdown/HTML bytes are revealed when a selection touches its range.
func TestInlineImageSourceFidelityScrollAndReveal(t *testing.T) {
	dir := t.TempDir()
	writePNG(t, dir, "pic.png", 60, 30, color.RGBA{220, 40, 40, 255})
	tag := `<img src="pic.png" alt="raw">`
	badge := "[![徽章](pic.png)](https://e.test)"
	md := "![图](pic.png)"
	src := strings.Repeat("filler line\n", 60) +
		"Text " + badge + " and " + md + " end\n\n" +
		"- item ![list](pic.png) tail\n\n" +
		"> quote " + tag + " end\n\nend\n"
	a, tr := imageApp(t, filepath.Join(dir, "note.md"), src)
	st := a.State()
	wantBytes := append([]byte(nil), a.Document().Bytes()...)

	checkRendered := func(t *testing.T, want bool) {
		t.Helper()
		for _, bytes := range []string{"![徽章](pic.png)", md, "![list](pic.png)", tag} {
			start := strings.Index(src, bytes)
			end := start + len(bytes)
			found := false
			for _, r := range st.Replacements() {
				if r.Start == start && r.End == end {
					found = true
				}
			}
			if found != want {
				t.Fatalf("image %q rendered=%v, want %v (replacements %+v)", bytes, found, want, st.Replacements())
			}
		}
	}
	// Park the caret on the first filler line so all images are hidden.
	st.Select(0, 0)
	a.Apply()
	tr.Frame()
	checkRendered(t, true)
	// Scroll the tall document down and back: replacements are derived and
	// the bytes never move.
	st.SetScrollY(400)
	a.Apply()
	tr.Frame()
	checkRendered(t, true)
	st.SetScrollY(0)
	a.Apply()
	tr.Frame()
	// Touching each image range reveals only that image's exact source and
	// the buffer stays byte-identical.
	for _, bytes := range []string{"![徽章](pic.png)", md, "![list](pic.png)", tag} {
		start := strings.Index(src, bytes)
		st.Select(start, start)
		a.Apply()
		tr.Frame()
		for _, r := range st.Replacements() {
			if r.Start == start && r.End == start+len(bytes) {
				t.Fatalf("caret at %q revealed it but it is still replaced: %+v", bytes, r)
			}
		}
		if got := string(a.Document().Bytes()); got != string(wantBytes) {
			t.Fatalf("reveal changed source bytes for %q", bytes)
		}
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}

// A document with no path has no base for relative destinations, so an inline
// relative image degrades to its alt chip instead of guessing a file.
func TestInlineImageNoDocumentPath(t *testing.T) {
	const src = "before ![rel](x.png) after\n\nend\n"
	a := shell.New(document.New("", src))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	a.State().Select(len(src), len(src))
	a.Apply()
	a.WaitImages()
	tr.Frame()
	rep := inlineReplacement(t, a.State(), src, "![rel](x.png)")
	if rep.Content == nil || rep.Text != "" || !within(float64(rep.Width), 24, 200) {
		t.Fatalf("no-path inline image replacement %+v", rep)
	}
	if _, ok := tr.Find("rel"); !ok {
		t.Fatalf("alt chip missing: %q", tr.Texts())
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("source changed to %q", got)
	}
}
