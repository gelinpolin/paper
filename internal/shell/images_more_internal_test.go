package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestImageFitToNarrowWidth(t *testing.T) {
	for _, tc := range []struct {
		w, h   int
		maxW   float32
		dw, dh float32
	}{
		{1000, 200, 400, 400, 80},
		{100, 50, 400, 100, 50},
		{2000, 1000, 300, 300, 150},
		{2000, 1000, 0, imageMaxWidth, 320},
		{2000, 1000, 2000, imageMaxWidth, 320},
	} {
		w, h := imageFitTo(tc.w, tc.h, tc.maxW)
		if w != tc.dw || h != tc.dh {
			t.Errorf("imageFitTo(%d,%d,%v) = %vx%v, want %vx%v", tc.w, tc.h, tc.maxW, w, h, tc.dw, tc.dh)
		}
	}
}

func TestImageTargetPercentDecodesPath(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a b.png")
	if err := os.WriteFile(path, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	key, read, ok := imageTarget(filepath.Join(dir, "note.md"), "a%20b.png")
	if !ok {
		t.Fatal("percent-encoded relative path rejected")
	}
	if !strings.HasSuffix(key, "a b.png") {
		t.Fatalf("cache key %q does not use decoded path", key)
	}
	data, err := read()
	if err != nil || string(data) != "secret" {
		t.Fatalf("read(%q) = %q, %v", key, data, err)
	}
	// An invalid escape stays literal rather than being rejected.
	if _, _, ok := imageTarget(filepath.Join(dir, "note.md"), "bad%zz.png"); !ok {
		t.Fatal("invalid percent escape rejected instead of kept literal")
	}
}
