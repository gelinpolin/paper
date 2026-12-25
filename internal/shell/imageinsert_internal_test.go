package shell

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/gelinpolin/paper/internal/document"
)

// A failed multi-image batch reports the rollback error after (never instead
// of) the import failure and leaves the source unchanged.
func TestInsertImageFilesSurfacesCleanupFailure(t *testing.T) {
	dir := t.TempDir()
	docPath := filepath.Join(dir, "note.md")
	good := filepath.Join(t.TempDir(), "ok.png")
	if err := os.WriteFile(good, testPNG(t, 2, 2), 0o644); err != nil {
		t.Fatal(err)
	}
	bad := filepath.Join(t.TempDir(), "bad.png")
	if err := os.WriteFile(bad, []byte("not an image"), 0o644); err != nil {
		t.Fatal(err)
	}
	a := New(document.New(docPath, "hello"))
	tr := ui.NewTester(a.Mount, 900, 700)
	t.Cleanup(tr.Close)
	tr.Frame()
	hookCalls := 0
	a.removeCreated = func(gotDoc string, created []string) []error {
		hookCalls++
		if gotDoc != docPath || len(created) != 1 || filepath.Base(created[0]) != "ok.png" {
			t.Fatalf("cleanup hook = doc %q created %v", gotDoc, created)
		}
		return []error{errors.New("disk busy")}
	}
	a.InsertImageFiles([]string{good, bad})
	tr.Frame()
	if hookCalls != 1 {
		t.Fatalf("cleanup hook calls = %d, want 1", hookCalls)
	}
	if got := a.Document().Buffer().String(); got != "hello" {
		t.Fatalf("failed batch changed source to %q", got)
	}
	status := a.Status()
	if !strings.HasPrefix(status, "Insert image failed: ") || !strings.Contains(status, "not a supported") {
		t.Fatalf("status = %q, want the original import failure first", status)
	}
	if !strings.Contains(status, "cleanup failed: disk busy") {
		t.Fatalf("status = %q, missing cleanup failure", status)
	}
	// The injected cleanup failure left the copied asset in place, as a real
	// failed RemoveCreated would; the status tells the user.
	created := filepath.Join(dir, "assets", "ok.png")
	if _, err := os.Stat(created); err != nil {
		t.Fatalf("expected hook to leave %s for inspection: %v", created, err)
	}
}
