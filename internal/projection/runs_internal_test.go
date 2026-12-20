package projection

import (
	"math/rand/v2"
	"reflect"
	"sort"
	"testing"
)

// resolveRunsReference is the original per-interval scan, kept as an oracle:
// the sweep must return exactly the same segments. It unions the faces of every
// covering run.
func resolveRunsReference(runs []Run) []Run {
	if len(runs) == 0 {
		return nil
	}
	bounds := make([]int, 0, len(runs)*2)
	for _, r := range runs {
		bounds = append(bounds, r.Start, r.End)
	}
	sort.Ints(bounds)
	var out []Run
	for i := 0; i+1 < len(bounds); i++ {
		a, b := bounds[i], bounds[i+1]
		if a == b {
			continue
		}
		var style Style
		for _, r := range runs {
			if r.Start <= a && r.End >= b {
				style |= r.Style
			}
		}
		if style == 0 {
			continue
		}
		if n := len(out); n > 0 && out[n-1].End == a && out[n-1].Style == style {
			out[n-1].End = b
			continue
		}
		out = append(out, Run{Start: a, End: b, Style: style})
	}
	return out
}

// TestResolveRunsMatchesReference compares the sweep against the original
// scan on overlapping, nested, disjoint and empty runs.
func TestResolveRunsMatchesReference(t *testing.T) {
	styles := []Style{
		Bold, Italic, Strikethrough, Code, Underline,
		Bold | Italic, Bold | Strikethrough, Italic | Strikethrough,
		Bold | Italic | Strikethrough, Code | Bold, Code | Strikethrough,
		Code | Bold | Italic | Strikethrough, Underline | Strikethrough,
	}
	rng := rand.New(rand.NewPCG(42, 99))
	for n := 0; n < 5000; n++ {
		runs := make([]Run, rng.IntN(20))
		for i := range runs {
			start := rng.IntN(30)
			runs[i] = Run{
				Start: start,
				End:   start + rng.IntN(10),
				Style: styles[rng.IntN(len(styles))],
			}
		}
		got, want := resolveRuns(runs), resolveRunsReference(runs)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("runs %+v:\n got %+v\nwant %+v", runs, got, want)
		}
	}
}

// Compose faces of nested marks and keep a code span atomic.
func TestResolveRunsComposesFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		runs []Run
		want []Run
	}{
		{
			name: "bold italic strike",
			runs: []Run{{0, 9, Bold}, {0, 9, Strikethrough}, {2, 7, Italic}},
			want: []Run{{0, 2, Bold | Strikethrough}, {2, 7, Bold | Italic | Strikethrough}, {7, 9, Bold | Strikethrough}},
		},
		{
			name: "code composes",
			runs: []Run{{0, 7, Bold}, {2, 5, Code}, {3, 4, Strikethrough}},
			want: []Run{
				{0, 2, Bold},
				{2, 3, Bold | Code},
				{3, 4, Bold | Code | Strikethrough},
				{4, 5, Bold | Code},
				{5, 7, Bold},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := resolveRuns(tc.runs); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("resolveRuns = %+v, want %+v", got, tc.want)
			}
		})
	}
}

// An empty run set has no projection, and the sweep must not add one.
func TestResolveRunsEmpty(t *testing.T) {
	if got := resolveRuns(nil); got != nil {
		t.Fatalf("nil runs resolved to %+v", got)
	}
	if got := resolveRuns([]Run{}); got != nil {
		t.Fatalf("no runs resolved to %+v", got)
	}
}
