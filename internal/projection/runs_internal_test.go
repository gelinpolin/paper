package projection

import (
	"math/rand/v2"
	"reflect"
	"sort"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// resolveRunsReference is the original per-interval scan, kept as an oracle:
// the sweep must return exactly the same segments, including tie-breaking.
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
		best := -1
		for k, r := range runs {
			if r.Start > a || r.End < b {
				continue
			}
			if best < 0 || r.End-r.Start < runs[best].End-runs[best].Start {
				best = k
			}
		}
		if best < 0 {
			continue
		}
		kind := runs[best].Kind
		if n := len(out); n > 0 && out[n-1].End == a && out[n-1].Kind == kind {
			out[n-1].End = b
			continue
		}
		out = append(out, Run{Start: a, End: b, Kind: kind})
	}
	return out
}

// TestResolveRunsMatchesReference compares the sweep against the original
// scan on overlapping, nested, disjoint and empty runs.
func TestResolveRunsMatchesReference(t *testing.T) {
	kinds := []markdown.Kind{markdown.Strong, markdown.Emphasis, markdown.Code}
	rng := rand.New(rand.NewPCG(42, 99))
	for n := 0; n < 5000; n++ {
		runs := make([]Run, rng.IntN(20))
		for i := range runs {
			start := rng.IntN(30)
			runs[i] = Run{
				Start: start,
				End:   start + rng.IntN(10),
				Kind:  kinds[rng.IntN(len(kinds))],
			}
		}
		got, want := resolveRuns(runs), resolveRunsReference(runs)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("runs %+v:\n got %+v\nwant %+v", runs, got, want)
		}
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
