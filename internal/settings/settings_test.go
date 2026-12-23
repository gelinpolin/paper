package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoadMissingReturnsDefaults(t *testing.T) {
	v, err := Load(filepath.Join(t.TempDir(), "missing.json"))
	if err != nil {
		t.Fatalf("Load missing: %v", err)
	}
	if v != Default() {
		t.Fatalf("got %+v, want %+v", v, Default())
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	in := Values{FontSize: 20.5, SidebarVisible: true, SidebarTab: SidebarTabFiles, Workspace: "/tmp/notes", Zoom: 1.25}
	if err := Save(path, in); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got != in {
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
	if v != Default() {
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
