package markdowntest

import "testing"

// TestSourceIsDeterministic pins the generator the benchmarks and the
// 1 MB test depend on: the same size gives the same bytes, at least that
// many, and the recorded size is the real one.
func TestSourceIsDeterministic(t *testing.T) {
	for _, size := range Sizes {
		src := Source(size.Bytes)
		if len(src) < size.Bytes {
			t.Fatalf("%s: generated %d bytes, want at least %d", size.Name, len(src), size.Bytes)
		}
		if again := Source(size.Bytes); again != src {
			t.Fatalf("%s: two generations differ", size.Name)
		}
		t.Logf("%s: %d bytes", size.Name, len(src))
	}
}

// TestSeedsAreNamed makes the seed table usable as subtest names in both
// fuzz packages: duplicate names would make `go test -run` ambiguous.
func TestSeedsAreNamed(t *testing.T) {
	seen := make(map[string]bool)
	for _, seed := range Seeds() {
		if seed.Name == "" {
			t.Fatal("a seed has no name")
		}
		if seen[seed.Name] {
			t.Fatalf("seed name %q repeats", seed.Name)
		}
		seen[seed.Name] = true
	}
	if len(seen) < 40 {
		t.Fatalf("%d seeds, want the awkward-construct table", len(seen))
	}
}
