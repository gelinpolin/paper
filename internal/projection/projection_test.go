package projection_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

func ranges(rs []projection.Replacement) string {
	parts := make([]string, 0, len(rs))
	for _, r := range rs {
		parts = append(parts, fmt.Sprintf("%d:%d", r.Start, r.End))
	}
	return strings.Join(parts, " ")
}

// The fixture, with every construct on the second line, so a caret on it can
// reveal all of them at once.
const fixture = "# Title\n\nA **bold** and *it* and `code` and [link](u).\n"

func TestHidesEveryMarkerWhenNoCaret(t *testing.T) {
	d := markdown.Parse(fixture)
	end := len(fixture)
	res := projection.Build(d, []projection.Selection{{Anchor: end, Head: end}}, projection.RevealSpan)
	want := "0:2 11:13 17:19 24:25 27:28 33:34 38:39 44:45 49:53"
	if got := ranges(res.Replacements); got != want {
		t.Fatalf("hidden %q, want %q", got, want)
	}
}

// The three reveal modes, compared on one fixture. A caret inside "**a**"
// leaves the other constructs alone in span mode, reveals the rest of its line
// in line mode, and reveals the rest of its paragraph in block mode.
func TestRevealModes(t *testing.T) {
	const src = "**a** *b*\n*y* z\n"
	d := markdown.Parse(src)
	sels := []projection.Selection{{Anchor: 1, Head: 1}}
	for _, tc := range []struct {
		mode projection.Mode
		want string
	}{
		{projection.RevealSpan, "6:7 8:9 10:11 12:13"},
		{projection.RevealLine, "10:11 12:13"},
		{projection.RevealBlock, ""},
	} {
		t.Run(tc.mode.String(), func(t *testing.T) {
			if got := ranges(projection.Build(d, sels, tc.mode).Replacements); got != tc.want {
				t.Fatalf("hidden %q, want %q", got, tc.want)
			}
		})
	}
}

// A caret at either end of a construct counts as being on it, so stepping off
// a word shows its markers instead of leaving a stale hiding.
func TestRevealIsInclusiveAtEdges(t *testing.T) {
	d := markdown.Parse("**a**")
	for _, caret := range []int{0, 5} {
		res := projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
		if len(res.Replacements) != 0 {
			t.Fatalf("caret %d hid %q", caret, ranges(res.Replacements))
		}
	}
	// Past the construct, and its markers hide again.
	res := projection.Build(d, []projection.Selection{{Anchor: 6, Head: 6}}, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:2 3:5" {
		t.Fatalf("caret past the construct hid %q", got)
	}
}

func TestEmptyHeadingRevealsOnItsLine(t *testing.T) {
	const src = "## "
	const away = "## \n\nbody\n"
	for _, mode := range []projection.Mode{projection.RevealSpan, projection.RevealLine, projection.RevealBlock} {
		res := projection.Build(markdown.Parse(src), []projection.Selection{{Anchor: 3, Head: 3}}, mode)
		if len(res.Replacements) != 0 {
			t.Fatalf("%s: caret at empty heading content hid %q", mode, ranges(res.Replacements))
		}
		res = projection.Build(markdown.Parse(away), []projection.Selection{{Anchor: len(away), Head: len(away)}}, mode)
		if got := ranges(res.Replacements); got != "0:3" {
			t.Fatalf("%s: caret away from empty heading hid %q, want 0:3", mode, got)
		}
	}
}

func TestTabHeadingRevealsOnItsLine(t *testing.T) {
	const src = "##\tTitle\n"
	d := markdown.Parse(src)
	res := projection.Build(d, []projection.Selection{{Anchor: 3, Head: 3}}, projection.RevealSpan)
	if len(res.Replacements) != 0 {
		t.Fatalf("caret on tab heading hid %q", ranges(res.Replacements))
	}
	res = projection.Build(d, []projection.Selection{{Anchor: len(src), Head: len(src)}}, projection.RevealSpan)
	if got := ranges(res.Replacements); got != "0:3" {
		t.Fatalf("caret away from tab heading hid %q, want 0:3", got)
	}
}

func TestEmptyHeadingRevealsAcrossContainers(t *testing.T) {
	for _, src := range []string{
		"## \n\nbody\n",
		"##\t\n\nbody\n",
		"> ## \n\nbody\n",
		"- ## \n\nbody\n",
		"1. ## \n\nbody\n",
		"- [ ] ## \n\nbody\n",
		"[^a]: ## \n\nbody\n",
		"  ## \n\nbody\n",
		"## ##\n\nbody\n",
		"##  ##\n\nbody\n",
	} {
		d := markdown.Parse(src)
		var markers []markdown.Range
		for _, n := range d.Nodes() {
			if n.Kind == markdown.Heading {
				markers = append(markers, n.Markers...)
				break
			}
		}
		if len(markers) == 0 {
			t.Fatalf("%q: no heading markers", src)
		}
		for _, mode := range []projection.Mode{projection.RevealSpan, projection.RevealLine, projection.RevealBlock} {
			res := projection.Build(d, []projection.Selection{{Anchor: markers[0].End, Head: markers[0].End}}, mode)
			for _, r := range res.Replacements {
				for _, m := range markers {
					if r.Start < m.End && r.End > m.Start {
						t.Fatalf("%q %s: caret on line hid marker %d:%d in %q", src, mode, m.Start, m.End, ranges(res.Replacements))
					}
				}
			}
			away := len(src)
			res = projection.Build(d, []projection.Selection{{Anchor: away, Head: away}}, mode)
			for _, m := range markers {
				found := false
				for _, r := range res.Replacements {
					if r.Start <= m.Start && r.End >= m.End {
						found = true
						break
					}
				}
				if !found {
					t.Fatalf("%q %s: caret away did not hide marker %d:%d in %q", src, mode, m.Start, m.End, ranges(res.Replacements))
				}
			}
		}
	}
}

func TestHeadings(t *testing.T) {
	d := markdown.Parse("# One\n\ntext\n\n### Three\n")
	res := projection.Build(d, nil, projection.RevealSpan)
	if len(res.Headings) != 2 {
		t.Fatalf("headings %+v", res.Headings)
	}
	if res.Headings[0] != (projection.Heading{Line: 0, Level: 1}) ||
		res.Headings[1] != (projection.Heading{Line: 4, Level: 3}) {
		t.Fatalf("headings %+v", res.Headings)
	}
}

// Nothing is cached between builds: parsing and projecting the same source
// again gives the same result, whatever happened to the previous one.
func TestRebuildIsIdentical(t *testing.T) {
	sels := []projection.Selection{{Anchor: 20, Head: 24}}
	first := projection.Build(markdown.Parse(fixture), sels, projection.RevealSpan)
	second := projection.Build(markdown.Parse(fixture), sels, projection.RevealSpan)
	if !reflect.DeepEqual(first, second) {
		t.Fatalf("rebuild differs:\n%+v\n%+v", first, second)
	}
	// And a projection built twice from the same document is stable too.
	doc := markdown.Parse(fixture)
	if a, b := projection.Build(doc, sels, projection.RevealBlock), projection.Build(doc, sels, projection.RevealBlock); !reflect.DeepEqual(a, b) {
		t.Fatalf("second build differs: %+v %+v", a, b)
	}
}

func TestRuns(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{"three faces", "**bold** *it* `code`", "bold@0:8 italic@9:13 code@14:20"},
		{"strikethrough", "~~gone~~", "strikethrough@0:8"},
		{"single-tilde strikethrough", "~gone~", "strikethrough@0:6"},
		{"strikethrough cjk", "~~删除~~", "strikethrough@0:10"},
		{"nested strikethrough strong", "~~**x**~~", "strikethrough@0:2 bold+strikethrough@2:7 strikethrough@7:9"},
		{"strong inside strikethrough", "**~~x~~**", "bold@0:2 bold+strikethrough@2:7 bold@7:9"},
		{"italic inside strikethrough", "~~*x*~~", "strikethrough@0:2 italic+strikethrough@2:5 strikethrough@5:7"},
		{"strikethrough bold italic cjk", "~~**粗体**~~", "strikethrough@0:2 bold+strikethrough@2:12 strikethrough@12:14"},
		{"nested", "***a***", "italic@0:1 bold+italic@1:6 italic@6:7"},
		{"bold code", "**`c`**", "bold@0:2 bold+code@2:5 bold@5:7"},
		{"strike code", "~~`c`~~", "strikethrough@0:2 strikethrough+code@2:5 strikethrough@5:7"},
		{"triple code", "***`c`***", "italic@0:1 bold+italic@1:3 bold+italic+code@3:6 bold+italic@6:8 italic@8:9"},
		{"underline", "<u>x</u>", "underline@3:4"},
		{"strike underline", "~~<u>x</u>~~", "strikethrough@0:5 strikethrough+underline@5:6 strikethrough@6:12"},
		{"cjk", "**粗体**", "bold@0:10"},
		{"none", "plain text", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			res := projection.Build(markdown.Parse(tc.src), nil, projection.RevealSpan)
			var parts []string
			for _, r := range res.Runs {
				parts = append(parts, fmt.Sprintf("%s@%d:%d", r.Style, r.Start, r.End))
			}
			if got := strings.Join(parts, " "); got != tc.want {
				t.Fatalf("runs %q, want %q", got, tc.want)
			}
		})
	}
}

// Runs do not depend on the caret: a face stays when its markers appear.
func TestRunsDoNotDependOnReveal(t *testing.T) {
	d := markdown.Parse("A **bold** word")
	hidden := projection.Build(d, []projection.Selection{{Anchor: 0, Head: 0}}, projection.RevealSpan)
	shown := projection.Build(d, []projection.Selection{{Anchor: 5, Head: 5}}, projection.RevealSpan)
	if !reflect.DeepEqual(hidden.Runs, shown.Runs) {
		t.Fatalf("runs changed with the caret: %+v %+v", hidden.Runs, shown.Runs)
	}
	if len(hidden.Replacements) == len(shown.Replacements) {
		t.Fatalf("the caret did not reveal anything: %+v", shown.Replacements)
	}
}

// A plain item's marker becomes a bullet; a task item hides its bullet with an
// empty replacement and draws its box at the item's start. An ordered item's
// number is already what the preview shows, so it keeps its source.
func TestBullets(t *testing.T) {
	const src = "- one\n- [ ] task\n1. ordered\n"
	res := projection.Build(markdown.Parse(src), nil, projection.RevealSpan)
	if len(res.Replacements) != 2 {
		t.Fatalf("replacements %+v", res.Replacements)
	}
	bullet, task := res.Replacements[0], res.Replacements[1]
	if bullet.Start != 0 || bullet.End != 2 || bullet.Text != "• " {
		t.Fatalf("bullet %+v", bullet)
	}
	if task.Start != 6 || task.End != 8 || task.Text != "" {
		t.Fatalf("task bullet prefix %+v", task)
	}
	if len(res.TaskBoxes) != 1 || res.TaskBoxes[0] != (projection.TaskBox{Start: 8, End: 12}) {
		t.Fatalf("task boxes %+v", res.TaskBoxes)
	}
}

// With the caret on one item's line that item's bullet goes, and the other
// item's stays hidden.
func TestBulletReveals(t *testing.T) {
	d := markdown.Parse("- one\n- two\n")
	on := func(caret, hidden int) {
		t.Helper()
		res := projection.Build(d, []projection.Selection{{Anchor: caret, Head: caret}}, projection.RevealSpan)
		if len(res.Replacements) != 1 || res.Replacements[0].Start != hidden {
			t.Fatalf("caret %d left %+v; want the bullet at %d hidden", caret, res.Replacements, hidden)
		}
	}
	on(0, 6) // line 0 revealed, line 1 hidden
	on(6, 0) // line 1 revealed, line 0 hidden
}
