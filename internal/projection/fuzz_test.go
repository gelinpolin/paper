package projection_test

import (
	"hash/fnv"
	"math/rand/v2"
	"os"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/markdowntest"
	"github.com/gelinpolin/paper/internal/projection"
)

// maxFuzzProjection bounds one fuzz input. Every selection is projected
// separately, so build cost is linear in the input and the input has to stay
// small enough for the fuzzer to get through many cases. The 1 MB document is
// covered once by TestLargeDocumentInvariants.
const maxFuzzProjection = 64 << 10

// projectionModes are every reveal mode Build supports; each one changes which
// markers hide, so each has its own invariants to check.
var projectionModes = []projection.Mode{
	projection.RevealLine,
	projection.RevealBlock,
	projection.RevealSpan,
}

// FuzzProjection checks the projection's contract: it never panics, every
// range it returns is a valid range of the source it was given, the ranges do
// not overlap one another, and the source is unchanged.
func FuzzProjection(f *testing.F) {
	for _, seed := range markdowntest.Seeds() {
		f.Add([]byte(seed.Src))
	}
	f.Add([]byte(corpusSource(f)))
	f.Add([]byte(markdowntest.Source(16 << 10)))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > maxFuzzProjection {
			t.Skipf("input is %d bytes; larger sources are covered by TestLargeDocumentInvariants", len(raw))
		}
		src := string(raw)
		d := markdown.Parse(src)
		checkParsedBounds(t, src, d)
		sels := selectionsFor(src, d)
		for _, mode := range projectionModes {
			for _, set := range [][]projection.Selection{nil, sels} {
				checkProjection(t, src, d, projection.Build(d, set, mode))
			}
			// One selection at a time: a construct must stay correct when
			// its neighbours are hidden and it is revealed, whatever the
			// mode.
			for _, sel := range sels {
				checkProjection(t, src, d, projection.Build(d, []projection.Selection{sel}, mode))
			}
		}
	})
}

// TestProjectionSeeds runs the same seed table and corpus as ordinary tests.
// It also checks that Build is pure: the same document and selections give
// the same result twice.
func TestProjectionSeeds(t *testing.T) {
	seeds := append(markdowntest.Seeds(), markdowntest.Seed{Name: "all-features", Src: corpusSource(t)})
	for _, seed := range seeds {
		t.Run(seed.Name, func(t *testing.T) {
			src := seed.Src
			d := markdown.Parse(src)
			checkParsedBounds(t, src, d)
			for _, mode := range projectionModes {
				checkProjection(t, src, d, projection.Build(d, nil, mode))
			}
			sels := selectionsFor(src, d)
			for _, sel := range sels {
				for _, mode := range projectionModes {
					first := projection.Build(d, []projection.Selection{sel}, mode)
					checkProjection(t, src, d, first)
					second := projection.Build(d, []projection.Selection{sel}, mode)
					if !equalResults(first, second) {
						t.Fatalf("projecting twice differs at selection %+v mode %s", sel, mode)
					}
				}
			}
		})
	}
}

// corpusSource reads the repository's all-features.md, the kernel's regression
// corpus.
func corpusSource(t testing.TB) string {
	t.Helper()
	raw, err := os.ReadFile("../../all-features.md")
	if err != nil {
		t.Fatalf("the all-features corpus is missing: %v", err)
	}
	return string(raw)
}

func caretAt(at int) projection.Selection {
	return projection.Selection{Anchor: at, Head: at}
}

// selectionsFor returns the selections the fuzz target tries: a caret at
// every line's start and text end, plus deterministic pseudo-random ranges
// (carets, forward selections and backward selections). A long document is
// sampled evenly so build count stays bounded; a source of a few lines, which
// is what the fuzzer usually makes, gets every line.
func selectionsFor(src string, d *markdown.Doc) []projection.Selection {
	last := d.LineOf(len(src))
	lines := last + 1
	maxLines, maxRandom := 64, 16
	if len(src) > 32<<10 {
		maxLines, maxRandom = 8, 4
	}
	step := 1
	if lines > maxLines {
		step = (lines + maxLines - 1) / maxLines
	}
	sels := make([]projection.Selection, 0, 2*maxLines+maxRandom)
	for line := 0; line <= last; line += step {
		sels = append(sels, caretAt(d.LineStart(line)), caretAt(d.LineTextEnd(line)))
	}
	rng := rand.New(rand.NewPCG(hashSource(src), 0x9e3779b97f4a7c15))
	for k := 0; k < maxRandom; k++ {
		a, b := rng.IntN(len(src)+1), rng.IntN(len(src)+1)
		sels = append(sels, projection.Selection{Anchor: a, Head: b})
	}
	return sels
}

// hashSource seeds the selection sampler, so the same fuzz input always gets
// the same ranges: a failure reproduces without replaying the fuzzer.
func hashSource(src string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(src))
	return h.Sum64()
}

// checkParsedBounds is the subset of the parse contract the projection
// depends on. The full contract lives in internal/markdown's fuzz test; this
// keeps the projection test from trusting a malformed document.
func checkParsedBounds(t testing.TB, src string, d *markdown.Doc) {
	t.Helper()
	if d.Src() != src {
		t.Fatalf("Doc.Src() differs from the parsed source")
	}
	last := d.LineOf(len(src))
	for i, n := range d.Nodes() {
		if n.Start < 0 || n.End > len(src) || n.Start > n.End {
			t.Fatalf("node %d (%s) is %d..%d, outside a %d-byte source", i, n.Kind, n.Start, n.End, len(src))
		}
		if n.Line < 0 || n.Line > last {
			t.Fatalf("node %d (%s) is on line %d, want 0..%d", i, n.Kind, n.Line, last)
		}
		if n.BlockStart < 0 || n.BlockEnd > len(src) || n.BlockStart > n.BlockEnd {
			t.Fatalf("node %d (%s) block is %d..%d, outside a %d-byte source",
				i, n.Kind, n.BlockStart, n.BlockEnd, len(src))
		}
		for _, m := range n.Markers {
			if m.Start < 0 || m.End > len(src) || m.Start > m.End {
				t.Fatalf("node %d (%s) marker is %d..%d, outside a %d-byte source",
					i, n.Kind, m.Start, m.End, len(src))
			}
		}
	}
}

// checkProjection asserts every range Build may return is valid and disjoint.
func checkProjection(t testing.TB, src string, d *markdown.Doc, res projection.Result) {
	t.Helper()
	if d.Src() != src {
		t.Fatal("projecting changed the source")
	}
	last := d.LineOf(len(src))

	for i, r := range res.Replacements {
		if r.Start < 0 || r.End > len(src) || r.Start >= r.End {
			t.Fatalf("replacement %d is %d..%d, outside a %d-byte source", i, r.Start, r.End, len(src))
		}
		if i > 0 && r.Start < res.Replacements[i-1].End {
			t.Fatalf("replacements %d and %d overlap: %d..%d and %d..%d",
				i-1, i, res.Replacements[i-1].Start, res.Replacements[i-1].End, r.Start, r.End)
		}
		switch r.Text {
		case "│ ", "☐ ", "☑ ":
			t.Fatalf("replacement %d still draws the marker glyph %q", i, r.Text)
		}
		if r.Text == "• " && !r.Invisible && !strings.ContainsRune("-*+", rune(src[r.Start])) {
			t.Fatalf("bullet replacement %d starts with %q", i, src[r.Start:r.End])
		}
	}

	seenHeading := make(map[int]bool, len(res.Headings))
	for _, h := range res.Headings {
		if h.Line < 0 || h.Line > last || h.Level < 1 || h.Level > 6 {
			t.Fatalf("heading %+v, line range 0..%d", h, last)
		}
		if seenHeading[h.Line] {
			t.Fatalf("heading line %d is styled twice", h.Line)
		}
		seenHeading[h.Line] = true
	}
	for _, r := range res.Runs {
		if r.Start < 0 || r.End > len(src) || r.Start >= r.End {
			t.Fatalf("run %+v, outside a %d-byte source", r, len(src))
		}
		if r.Style == 0 || r.Style&^(projection.Bold|projection.Italic|projection.Strikethrough|projection.Code) != 0 {
			t.Fatalf("run %+v has invalid style %s", r, r.Style)
		}
		if r.Style&projection.Code != 0 && r.Style != projection.Code {
			t.Fatalf("run %+v mixes an atomic code face with %s", r, r.Style)
		}
	}
	for i := 1; i < len(res.Runs); i++ {
		if res.Runs[i].Start < res.Runs[i-1].End {
			t.Fatalf("runs %+v and %+v overlap", res.Runs[i-1], res.Runs[i])
		}
	}
	for _, c := range res.Code {
		if c.First < 0 || c.Last > last || c.First > c.Last {
			t.Fatalf("code span %+v, line range 0..%d", c, last)
		}
	}
	for _, r := range res.Rules {
		if r.Line < 0 || r.Line > last {
			t.Fatalf("rule on line %d, line range 0..%d", r.Line, last)
		}
	}
	for _, table := range res.Tables {
		if table.Start < 0 || table.End > len(src) || table.Start > table.End {
			t.Fatalf("table is %d..%d, outside a %d-byte source", table.Start, table.End, len(src))
		}
		if table.First < 0 || table.Last > last || table.First > table.Last {
			t.Fatalf("table lines are %d..%d, line range 0..%d", table.First, table.Last, last)
		}
	}
	for _, img := range res.Images {
		if img.Line < 0 || img.Line > last {
			t.Fatalf("image %+v on line %d, line range 0..%d", img, img.Line, last)
		}
		wantStart := d.LineStart(img.Line)
		wantEnd := min(d.LineEnd(img.Line)+1, len(src))
		if img.Start != wantStart || img.End != wantEnd || img.Start >= img.End {
			t.Fatalf("image %+v covers %d..%d, want line %d's %d..%d",
				img, img.Start, img.End, img.Line, wantStart, wantEnd)
		}
	}

	// Replacements, quote bars and task boxes all reach the editor as ranges,
	// so none may overlap another. Build drops the ones that would.
	type span struct {
		start, end int
		what       string
	}
	spans := make([]span, 0, len(res.Replacements)+len(res.QuoteBars)+len(res.TaskBoxes))
	for i, b := range res.QuoteBars {
		if b.Start < 0 || b.End > len(src) || b.Start >= b.End {
			t.Fatalf("quote bar %d is %d..%d, outside a %d-byte source", i, b.Start, b.End, len(src))
		}
		if !strings.Contains(src[b.Start:b.End], ">") {
			t.Fatalf("quote bar %d is %q, with no > in it", i, src[b.Start:b.End])
		}
		spans = append(spans, span{b.Start, b.End, "quote bar"})
	}
	for i, b := range res.TaskBoxes {
		if b.Start < 0 || b.End > len(src) || b.Start+3 > b.End {
			t.Fatalf("task box %d is %d..%d, outside a %d-byte source", i, b.Start, b.End, len(src))
		}
		if src[b.Start] != '[' || src[b.Start+2] != ']' {
			t.Fatalf("task box %d is %q, want [ ] or [x]", i, src[b.Start:b.End])
		}
		switch src[b.Start+1] {
		case ' ', 'x', 'X':
		default:
			t.Fatalf("task box %d is %q", i, src[b.Start:b.End])
		}
		spans = append(spans, span{b.Start, b.End, "task box"})
	}
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].start != spans[j].start {
			return spans[i].start < spans[j].start
		}
		return spans[i].end > spans[j].end
	})
	var kept []span
	for _, s := range spans {
		if n := len(kept); n > 0 && s.start < kept[n-1].end {
			t.Fatalf("%s %d..%d overlaps %s %d..%d",
				s.what, s.start, s.end, kept[n-1].what, kept[n-1].start, kept[n-1].end)
		}
		kept = append(kept, s)
	}
}

func equalResults(a, b projection.Result) bool {
	return reflect.DeepEqual(a, b)
}
