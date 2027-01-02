package theme

import "testing"

func TestAllThemeIDsAreUniqueAndKnown(t *testing.T) {
	ids := All()
	seen := map[string]bool{}
	for _, id := range ids {
		if id == "" {
			t.Fatal("empty theme id")
		}
		if seen[id] {
			t.Fatalf("duplicate theme id %q", id)
		}
		seen[id] = true
		if !Known(id) {
			t.Fatalf("All contains unknown id %q", id)
		}
	}
	if len(ids) != 13 {
		t.Fatalf("theme count = %d, want 13", len(ids))
	}
	if !IsNamed(OneDark) || IsNamed(Light) || IsNamed(System) {
		t.Fatal("IsNamed classification is wrong")
	}
	if !IsDarkNamed(Dracula) || !IsDarkNamed(Nord) || IsDarkNamed(SolarizedLight) || IsDarkNamed(GitHubLight) || IsDarkNamed(SolarizedDark) == false {
		t.Fatal("IsDarkNamed classification is wrong")
	}
}

func TestNormalizeTheme(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", System},
		{"unknown", System},
		{"  DARK ", Dark},
		{"Light", Light},
		{" One-Dark ", OneDark},
		{"GitHub-Dark", GitHubDark},
		{SolarizedLight, SolarizedLight},
		{CatppuccinMocha, CatppuccinMocha},
	} {
		if got := Normalize(tc.in); got != tc.want {
			t.Errorf("Normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	if Known("Dark") {
		t.Fatal("Known accepted a non-canonical case")
	}
}
