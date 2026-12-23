package shell

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/document"
	"github.com/gelinpolin/paper/internal/htmlcss"
)

// Inline images are sized to fit the line's row height, keeping natural size
// when smaller and preserving aspect ratio; raw HTML width/height/max-width
// are maximums and never enlarge the picture.
func TestInlineImageDisplaySizeAndRowHeight(t *testing.T) {
	px := func(v float32) htmlcss.Length {
		return htmlcss.Length{Value: v, Unit: htmlcss.UnitPx}
	}
	for _, tc := range []struct {
		name                    string
		nw, nh                  float32
		width, height, maxWidth htmlcss.Length
		rowH, wantW, wantH      float32
	}{
		{"wide capped", 80, 40, htmlcss.Length{}, htmlcss.Length{}, htmlcss.Length{}, 24, 48, 24},
		{"small natural", 20, 10, htmlcss.Length{}, htmlcss.Length{}, htmlcss.Length{}, 24, 20, 10},
		{"tall capped", 40, 80, htmlcss.Length{}, htmlcss.Length{}, htmlcss.Length{}, 24, 12, 24},
		{"heading row", 40, 80, htmlcss.Length{}, htmlcss.Length{}, htmlcss.Length{}, 48, 24, 48},
		{"width bound", 30, 20, px(20), htmlcss.Length{}, htmlcss.Length{}, 24, 20, 40.0 / 3.0},
		{"height bound", 30, 20, htmlcss.Length{}, px(8), htmlcss.Length{}, 24, 12, 8},
		{"both bounds", 30, 20, px(10), px(8), htmlcss.Length{}, 24, 10, 20.0 / 3.0},
		{"max width bound", 30, 20, htmlcss.Length{}, htmlcss.Length{}, px(12), 24, 12, 8},
		{"no enlargement", 30, 20, px(100), px(100), px(200), 24, 30, 20},
		{"row beats bounds", 30, 20, px(100), px(100), htmlcss.Length{}, 10, 15, 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, h := inlineImageDisplaySize(tc.nw, tc.nh, tc.width, tc.height, tc.maxWidth, 600, tc.rowH)
			if math.Abs(float64(w-tc.wantW)) > 1e-3 || math.Abs(float64(h-tc.wantH)) > 1e-3 {
				t.Fatalf("size = %vx%v, want %vx%v", w, h, tc.wantW, tc.wantH)
			}
		})
	}
	for level, want := range map[int]float32{0: 24, 1: 48, 2: 42, 3: 36, 4: 32, 5: 27, 6: 24} {
		if got := inlineRowHeight(level); got != want {
			t.Fatalf("heading level %d row height %v, want %v", level, got, want)
		}
	}
}

// A short wide natural image is clamped to the editor column instead of only
// to the row height, so it never overflows the line.
func TestInlineImageDisplaySizeClampsToColumn(t *testing.T) {
	w, h := inlineImageDisplaySize(1200, 20, htmlcss.Length{}, htmlcss.Length{}, htmlcss.Length{}, 858, 24)
	wantW := float32(858)
	wantH := wantW * 20 / 1200
	if math.Abs(float64(w-wantW)) > 1e-3 || math.Abs(float64(h-wantH)) > 1e-3 {
		t.Fatalf("wide clamped size = %vx%v, want %vx%v", w, h, wantW, wantH)
	}
}

func inlineReplacementFor(st *editor.State, src, bytes string) editor.Replacement {
	start := strings.Index(src, bytes)
	end := start + len(bytes)
	for _, r := range st.Replacements() {
		if r.Start == start && r.End == end {
			return r
		}
	}
	return editor.Replacement{}
}

// A decode is held by a gate: Apply and a frame return with the inline alt
// chip while loading, and when the bitmap lands the loader's post refresh
// updates the replacement width/layout without touching the source.
func TestInlineImageLoadsAsynchronouslyAndUpdatesLayout(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "pic.png"), testPNG(t, 80, 40), 0o644); err != nil {
		t.Fatal(err)
	}
	const src = "before ![wide picture](pic.png) after\n\nend\n"
	a := New(document.New(filepath.Join(dir, "note.md"), src))
	gate := newDecodeGate()
	a.images.decode = gate.decode
	t.Cleanup(gate.open)
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	posted := signalledPost(t, a)
	a.State().Select(len(src), len(src))
	a.Apply()

	select {
	case <-gate.started:
	case <-time.After(5 * time.Second):
		t.Fatal("the inline image decode never started")
	}

	// The UI path does not wait for the held decode.
	uiDone := make(chan struct{})
	go func() {
		a.Apply()
		tr.Frame()
		close(uiDone)
	}()
	select {
	case <-uiDone:
	case <-time.After(5 * time.Second):
		t.Fatal("Apply/Frame waited for the inline image decode")
	}

	placeholder := inlineReplacementFor(a.State(), src, "![wide picture](pic.png)")
	if placeholder.Content == nil || placeholder.Text != "" || placeholder.Width <= 0 || placeholder.Label != "wide picture" {
		t.Fatalf("loading placeholder replacement = %+v", placeholder)
	}
	if math.Abs(float64(placeholder.Width-48)) < 1 {
		t.Fatalf("loading placeholder width %v already equals the ready width", placeholder.Width)
	}

	gate.open()
	a.WaitImages()
	select {
	case <-posted.first:
	case <-time.After(5 * time.Second):
		t.Fatal("the finished inline decode did not post a refresh")
	}
	tr.Frame()
	tr.Frame()
	ready := inlineReplacementFor(a.State(), src, "![wide picture](pic.png)")
	if ready.Content == nil || ready.Text != "" || ready.Label != "wide picture" {
		t.Fatalf("ready inline replacement = %+v", ready)
	}
	if math.Abs(float64(ready.Width-48)) > 0.5 {
		t.Fatalf("ready inline width %v, want 48 (80x40 fitted to a 24 row)", ready.Width)
	}
	if got := a.Document().Buffer().String(); got != src {
		t.Fatalf("loading inline image changed source to %q", got)
	}
}

// Active table cell projection keeps image syntax visible as raw source for
// both Markdown images and inline raw HTML <img> tags; inactive cells cut the
// same ranges out of their pieces via cellImageRefs.
func TestCellProjectionKeepsImageSource(t *testing.T) {
	for _, tc := range []struct{ name, text, bytes string }{
		{"markdown", "前 ![图](pic.png) 后", "![图](pic.png)"},
		{"raw html", `前 <img src="pic.png" width="40"> 后`, `<img src="pic.png" width="40">`},
		{"linked", "[![徽章](pic.png)](https://e.test)", "![徽章](pic.png)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rs, _, _ := cellProjectionWithDefs(tc.text, "", nil)
			start := strings.Index(tc.text, tc.bytes)
			end := start + len(tc.bytes)
			for _, r := range rs {
				if r.Start == start && r.End == end {
					t.Fatalf("cell projection hid image source %q: %+v", tc.bytes, r)
				}
			}
			// Inactive cell refs still find the image (and its HTML hints).
			refs := cellImageRefs(tc.text, "")
			if len(refs) != 1 {
				t.Fatalf("cellImageRefs = %+v, want 1", refs)
			}
			if refs[0].Start != start || refs[0].End != end {
				t.Fatalf("cell ref range %d:%d, want %d:%d", refs[0].Start, refs[0].End, start, end)
			}
		})
	}
	// Raw HTML width hints survive the parser's Image node change.
	refs := cellImageRefs(`a <img src="pic.png" width="40"> b`, "")
	if len(refs) != 1 || !refs[0].Width.set || refs[0].Width.value != 40 {
		t.Fatalf("raw HTML cell image hints = %+v", refs)
	}
	// An img inside picture/svg stays source and is not an image ref.
	for _, text := range []string{
		`a <picture><img src="pic.png"></picture> b`,
		`a <svg><img src="pic.png"></svg> b`,
	} {
		if refs := cellImageRefs(text, ""); len(refs) != 0 {
			t.Fatalf("source-only cell image became refs %+v", refs)
		}
	}
}
