package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/gelinpolin/paper/internal/i18n"
)

func TestEditorModesLegacyDefaultsAndRoundTrip(t *testing.T) {
	if v := Default(); v.Typewriter || v.FocusMode {
		t.Fatalf("default editor modes = %+v, want both off", v)
	}
	// A pre-modes settings file loads with both modes off and keeps its values.
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"fontSize":18,"workspace":"/old"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	legacy, err := Load(path)
	if err != nil {
		t.Fatalf("Load legacy: %v", err)
	}
	if legacy.Typewriter || legacy.FocusMode || legacy.FontSize != 18 || legacy.Workspace != "/old" {
		t.Fatalf("legacy settings = %+v", legacy)
	}

	// Each new boolean is independent and optional.
	raw := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(raw, []byte(`{"typewriter":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	partial, err := Load(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !partial.Typewriter || partial.FocusMode {
		t.Fatalf("partial modes = typewriter:%v focus:%v", partial.Typewriter, partial.FocusMode)
	}

	// Saved modes round-trip and Normalize preserves them.
	values := Values{FontSize: 20, Theme: ThemeSystem, Language: i18n.System, Typewriter: true, FocusMode: true, SidebarTab: SidebarTabFiles, SidebarWidth: DefaultSidebarWidth, Zoom: 1.25}
	norm := Normalize(values)
	if !norm.Typewriter || !norm.FocusMode {
		t.Fatalf("Normalize dropped modes: %+v", norm)
	}
	if err := Save(path, values); err != nil {
		t.Fatalf("Save: %v", err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !reflect.DeepEqual(got, values) {
		t.Fatalf("round trip = %+v, want %+v", got, values)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, want := range []string{`"typewriter": true`, `"focusMode": true`} {
		if !strings.Contains(text, want) {
			t.Errorf("saved settings lack %s: %s", want, text)
		}
	}

	// Off values stay omitted so old/new files stay compact and compatible.
	off, _ := json.Marshal(Values{})
	if strings.Contains(string(off), "typewriter") || strings.Contains(string(off), "focusMode") {
		t.Fatalf("default modes serialized: %s", off)
	}

	// A wrong JSON type is a corrupt settings file: defaults and an error.
	bad := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(bad, []byte(`{"typewriter":"yes"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	v, err := Load(bad)
	if err == nil {
		t.Fatal("wrong-typed mode did not report a parse error")
	}
	if v.Typewriter || v.FocusMode || !reflect.DeepEqual(v, Default()) {
		t.Fatalf("corrupt settings = %+v, want defaults", v)
	}
}
