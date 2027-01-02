package settings

import (
	"encoding/json"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/i18n"
)

func TestLoadMissingReturnsDefaults(t *testing.T) {
	v, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if !reflect.DeepEqual(v, Default()) {
		t.Fatalf("got %+v, want %+v", v, Default())
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	in := Values{FontSize: 20.5, Theme: ThemeDark, Language: i18n.System, SidebarVisible: true, SidebarTab: SidebarTabFiles, SidebarWidth: 300, Workspace: "/tmp/notes", Zoom: 1.25}
	if err := Save(path, in); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(got, in) {
		t.Fatalf("got %+v, want %+v", got, in)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o077 != 0 {
			t.Fatalf("permissions too open: %v", info.Mode().Perm())
		}
	}
}

func TestLoadCorruptReturnsDefaultsAndError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("{bad"), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := Load(path)
	if err == nil {
		t.Fatal("expected parse error")
	}
	if !reflect.DeepEqual(v, Default()) {
		t.Fatalf("got %+v, want defaults", v)
	}
}

func TestNormalizeClampsAndFills(t *testing.T) {
	cases := []struct {
		in   Values
		want float32
	}{
		{Values{}, DefaultFontSize},
		{Values{FontSize: 1}, minFontSize},
		{Values{FontSize: -4}, minFontSize},
		{Values{FontSize: 999}, maxFontSize},
		{Values{FontSize: 17}, 17},
	}
	for _, tc := range cases {
		if got := Normalize(tc.in).FontSize; got != tc.want {
			t.Errorf("Normalize(%v).FontSize = %v, want %v", tc.in, got, tc.want)
		}
	}
	data, _ := json.Marshal(Values{FontSize: 0})
	if string(data) != "{}" {
		t.Fatalf("zero omitted? %s", data)
	}
}

func TestValidFontSize(t *testing.T) {
	for _, tc := range []struct {
		size float32
		ok   bool
	}{{minFontSize - 0.1, false}, {minFontSize, true}, {DefaultFontSize, true}, {maxFontSize, true}, {maxFontSize + 0.1, false}} {
		if got := ValidFontSize(tc.size); got != tc.ok {
			t.Errorf("ValidFontSize(%v) = %v, want %v", tc.size, got, tc.ok)
		}
	}
}

func TestLoadOldFileWithoutZoomUsesDefault(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"fontSize":18,"outlineVisible":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if v.Zoom != DefaultZoom {
		t.Fatalf("Zoom = %v, want %v", v.Zoom, DefaultZoom)
	}
	if v.FontSize != 18 || !v.SidebarVisible || v.SidebarTab != SidebarTabOutline {
		t.Fatalf("old sidebar flag not migrated: %+v", v)
	}
	if v.OutlineVisible || v.FileTreeVisible {
		t.Fatalf("legacy flags kept after migration: %+v", v)
	}
}

func TestLegacySidebarFlagsMigrateAndClear(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		visible bool
		tab     string
	}{
		{"outline only", `{"outlineVisible":true}`, true, SidebarTabOutline},
		{"file tree only", `{"fileTreeVisible":true}`, true, SidebarTabFiles},
		{"both prefer files", `{"outlineVisible":true,"fileTreeVisible":true}`, true, SidebarTabFiles},
		{"neither hidden outline", `{}`, false, SidebarTabOutline},
		{"hidden remembers tab", `{"sidebarVisible":false,"sidebarTab":"files"}`, false, SidebarTabFiles},
		{"unknown tab falls back", `{"sidebarTab":"other"}`, false, SidebarTabOutline},
	}
	for _, tc := range cases {
		path := filepath.Join(t.TempDir(), "settings.json")
		if err := os.WriteFile(path, []byte(tc.raw), 0o600); err != nil {
			t.Fatal(err)
		}
		v, err := Load(path)
		if err != nil {
			t.Fatalf("%s: Load: %v", tc.name, err)
		}
		if v.SidebarVisible != tc.visible || v.SidebarTab != tc.tab {
			t.Errorf("%s: sidebar visible=%v tab=%q, want %v %q", tc.name, v.SidebarVisible, v.SidebarTab, tc.visible, tc.tab)
		}
		if v.OutlineVisible || v.FileTreeVisible {
			t.Errorf("%s: legacy flags survived normalize: %+v", tc.name, v)
		}
	}
}

func TestSaveWritesTabbedSidebarFieldsOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := Save(path, Values{OutlineVisible: true, FileTreeVisible: true}); err != nil {
		t.Fatalf("Save: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{`"sidebarVisible": true`, `"sidebarTab": "files"`} {
		if !strings.Contains(text, want) {
			t.Errorf("saved settings lack %s: %s", want, text)
		}
	}
	for _, gone := range []string{`"outlineVisible"`, `"fileTreeVisible"`} {
		if strings.Contains(text, gone) {
			t.Errorf("saved settings kept legacy key %s: %s", gone, text)
		}
	}
}

func TestSidebarWidthNormalizeAndLegacyDefault(t *testing.T) {
	cases := []struct {
		in   float32
		want float32
	}{
		{0, DefaultSidebarWidth},
		{-4, minSidebarWidth},
		{20, minSidebarWidth},
		{300, 300},
		{9999, maxSidebarWidth},
	}
	for _, tc := range cases {
		if got := Normalize(Values{SidebarWidth: tc.in}).SidebarWidth; got != tc.want {
			t.Errorf("Normalize(SidebarWidth=%v).SidebarWidth = %v, want %v", tc.in, got, tc.want)
		}
	}
	for _, bad := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		if got := Normalize(Values{SidebarWidth: bad}).SidebarWidth; got != DefaultSidebarWidth {
			t.Errorf("Normalize(SidebarWidth=%v).SidebarWidth = %v, want default %v", bad, got, DefaultSidebarWidth)
		}
	}
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"fontSize":18,"workspace":"/old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := Load(path)
	if err != nil {
		t.Fatalf("Load legacy: %v", err)
	}
	if v.SidebarWidth != DefaultSidebarWidth {
		t.Fatalf("legacy sidebar width = %v, want default %v", v.SidebarWidth, DefaultSidebarWidth)
	}
}

func TestNormalizeZoomClamps(t *testing.T) {
	cases := []struct {
		in   float32
		want float32
	}{
		{0, DefaultZoom},
		{-2, DefaultZoom},
		{0.1, 0.5},
		{0.5, 0.5},
		{1.75, 1.75},
		{3, 3},
		{99, 3},
	}
	for _, tc := range cases {
		if got := Normalize(Values{Zoom: tc.in}).Zoom; got != tc.want {
			t.Errorf("Normalize(Zoom=%v).Zoom = %v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestSessionTabsRoundTripAndNormalize(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	in := Values{
		FontSize:      18,
		Workspace:     "/notes",
		SessionTabs:   []string{"/notes/b.md", "/notes/a.md", "/notes/c.markdown"},
		SessionActive: 1,
	}
	if err := Save(path, in); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.SessionActive != 1 || len(got.SessionTabs) != 3 ||
		got.SessionTabs[0] != "/notes/b.md" || got.SessionTabs[1] != "/notes/a.md" || got.SessionTabs[2] != "/notes/c.markdown" {
		t.Fatalf("session round trip = %+v", got)
	}
	if got.FontSize != 18 || got.Workspace != "/notes" {
		t.Fatalf("other fields lost: %+v", got)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"sessionTabs"`, `"sessionActive": 1`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("saved settings lack %s: %s", want, raw)
		}
	}

	cases := []struct {
		name   string
		in     Values
		tabs   []string
		active int
	}{
		{"empty", Values{SessionTabs: nil, SessionActive: 3}, nil, 0},
		{"clamp high", Values{SessionTabs: []string{"a", "b"}, SessionActive: 9}, []string{"a", "b"}, 1},
		{"clamp low", Values{SessionTabs: []string{"a", "b"}, SessionActive: -2}, []string{"a", "b"}, 0},
		{"drop empty and duplicates", Values{SessionTabs: []string{"", "a", "a", "", "b"}, SessionActive: 2}, []string{"a", "b"}, 1},
	}
	for _, tc := range cases {
		got := Normalize(tc.in)
		if !reflect.DeepEqual(got.SessionTabs, tc.tabs) || got.SessionActive != tc.active {
			t.Errorf("%s: tabs=%q active=%d, want %q %d", tc.name, got.SessionTabs, got.SessionActive, tc.tabs, tc.active)
		}
	}
	emptyData, _ := json.Marshal(Values{})
	if strings.Contains(string(emptyData), "session") {
		t.Fatalf("empty session serialized: %s", emptyData)
	}
}

func TestLoadOldFileWithoutSessionDefaultsEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"fontSize":18,"workspace":"/old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if v.SessionTabs != nil || v.SessionActive != 0 {
		t.Fatalf("old file got session %+v active %d", v.SessionTabs, v.SessionActive)
	}
}

func TestThemeNormalizeAndValid(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", ThemeSystem},
		{"unknown", ThemeSystem},
		{"  DARK ", ThemeDark},
		{"Light", ThemeLight},
		{ThemeSystem, ThemeSystem},
		{"  ONE-DARK ", ThemeOneDark},
		{"GitHub-Dark", ThemeGitHubDark},
		{ThemeSolarizedLight, ThemeSolarizedLight},
		{ThemeCatppuccinMocha, ThemeCatppuccinMocha},
	} {
		if got := Normalize(Values{Theme: tc.in}).Theme; got != tc.want {
			t.Errorf("Normalize(Theme=%q).Theme = %q, want %q", tc.in, got, tc.want)
		}
	}
	all := []string{
		ThemeSystem, ThemeLight, ThemeDark,
		ThemeGitHubLight, ThemeGitHubDark, ThemeOneDark, ThemeDracula, ThemeNord,
		ThemeSolarizedLight, ThemeSolarizedDark, ThemeMonokai, ThemeTokyoNight, ThemeCatppuccinMocha,
	}
	for _, theme := range all {
		if !ValidTheme(theme) {
			t.Errorf("ValidTheme(%q) = false, want true", theme)
		}
		if got := Normalize(Values{Theme: theme}).Theme; got != theme {
			t.Errorf("Normalize(%q) = %q, want round trip", theme, got)
		}
	}
	for _, theme := range []string{"", "auto", "sepia", "Dark", "onedark"} {
		if ValidTheme(theme) {
			t.Errorf("ValidTheme(%q) = true, want false", theme)
		}
	}
	if got := Default().Theme; got != ThemeSystem {
		t.Fatalf("Default theme = %q, want %q", got, ThemeSystem)
	}
}

func TestThemeRoundTripAndLegacyFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for _, theme := range []string{
		ThemeSystem, ThemeLight, ThemeDark,
		ThemeGitHubLight, ThemeGitHubDark, ThemeOneDark, ThemeDracula, ThemeNord,
		ThemeSolarizedLight, ThemeSolarizedDark, ThemeMonokai, ThemeTokyoNight, ThemeCatppuccinMocha,
	} {
		if err := Save(path, Values{FontSize: 19, Theme: theme, SessionTabs: []string{"/a.md"}}); err != nil {
			t.Fatalf("Save theme %q: %v", theme, err)
		}
		got, err := Load(path)
		if err != nil {
			t.Fatalf("Load theme %q: %v", theme, err)
		}
		if got.Theme != theme || got.FontSize != 19 || len(got.SessionTabs) != 1 {
			t.Fatalf("theme %q round trip = %+v", theme, got)
		}
	}
	// An old file without a theme follows the system and keeps its other
	// preferences.
	old := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(old, []byte(`{"fontSize":18,"workspace":"/old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(old)
	if err != nil {
		t.Fatalf("Load old file: %v", err)
	}
	if got.Theme != ThemeSystem || got.FontSize != 18 || got.Workspace != "/old" {
		t.Fatalf("old settings = %+v", got)
	}
	// An unknown theme in a hand-edited file falls back to system without
	// discarding valid fields.
	bad := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(bad, []byte(`{"theme":"sepia","fontSize":22,"zoom":1.5}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = Load(bad)
	if err != nil {
		t.Fatalf("Load unknown theme: %v", err)
	}
	if got.Theme != ThemeSystem || got.FontSize != 22 || got.Zoom != 1.5 {
		t.Fatalf("unknown theme settings = %+v", got)
	}
	data, err := os.ReadFile(bad)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "system") {
		t.Fatalf("Load rewrote the settings file: %s", data)
	}
}

func TestSaveFailureLeavesExistingFileAndTempClean(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX directory permissions")
	}
	dir := filepath.Join(t.TempDir(), "settings")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "settings.json")
	if err := Save(path, Values{FontSize: 17, Theme: ThemeLight}); err != nil {
		t.Fatalf("initial Save: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	if err := Save(path, Values{FontSize: 24, Theme: ThemeDark}); err == nil {
		t.Fatal("Save into read-only directory succeeded")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatalf("failed Save changed the file: got %s, want %s", after, before)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "settings.json" {
			t.Fatalf("failed Save left temp file %q", e.Name())
		}
	}
}

func TestConcurrentSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	done := make(chan error, 8)
	for i := 0; i < 8; i++ {
		i := i
		go func() {
			done <- Save(path, Values{FontSize: float32(12 + i), Zoom: float32(1 + float32(i)/10)})
		}()
	}
	for i := 0; i < 8; i++ {
		if err := <-done; err != nil {
			t.Errorf("Save: %v", err)
		}
	}
	v, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !ValidFontSize(v.FontSize) || v.Zoom < 0.5 || v.Zoom > 3 {
		t.Fatalf("bad saved values: %+v", v)
	}
}
