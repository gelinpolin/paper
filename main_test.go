package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/shell"
)

func snapshotBytes(t *testing.T, snap editor.Snapshot) string {
	t.Helper()
	var b bytes.Buffer
	if err := writeSnapshot(&b, snap); err != nil {
		t.Fatalf("writeSnapshot: %v", err)
	}
	return b.String()
}

// The snapshot codec preserves exact bytes: per-line endings, no final
// newline, empty content, CR and CJK.
func TestSnapshotRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
	}{
		{"lf", "a\nb\n"},
		{"crlf", "a\r\nb\r\n"},
		{"cr", "a\rb\r"},
		{"mixed", "a\r\nb\nc\rd"},
		{"no final newline", "abc"},
		{"empty", ""},
		{"cjk", "中文\r\n粗体\n"},
		{"combining", "e\u0301\r\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			snap, err := readSnapshot(bytes.NewBufferString(tc.src))
			if err != nil {
				t.Fatalf("readSnapshot: %v", err)
			}
			if got := snapshotBytes(t, snap); got != tc.src {
				t.Fatalf("wrote %q, want %q", got, tc.src)
			}
			if got := editor.NewBuffer(tc.src).Snapshot(); !snapshotsEqual(snap, got) {
				t.Fatal("a snapshot read from the bytes is not equal to the buffer's snapshot")
			}
		})
	}
}

// Equality is exact content and per-line ending equality: any byte or ending
// difference is unequal, including LF/CRLF/CR and a missing final newline.
func TestSnapshotsEqual(t *testing.T) {
	snap := func(src string) editor.Snapshot { return editor.NewBuffer(src).Snapshot() }
	for _, tc := range []struct {
		name string
		a, b string
		want bool
	}{
		{"same lf", "a\nb\n", "a\nb\n", true},
		{"same crlf", "a\r\nb\r\n", "a\r\nb\r\n", true},
		{"same mixed", "a\r\nb\nc\rd", "a\r\nb\nc\rd", true},
		{"same cjk", "中文\r\n粗体", "中文\r\n粗体", true},
		{"same empty", "", "", true},
		{"content change", "a\nb\n", "a\nc\n", false},
		{"lf vs crlf", "a\nb\n", "a\r\nb\r\n", false},
		{"crlf vs cr", "a\r\nb\r\n", "a\rb\r", false},
		{"cr vs lf", "a\rb\r", "a\nb\n", false},
		{"mixed endings differ", "a\r\nb\nc\n", "a\nb\r\nc\n", false},
		{"final newline", "abc", "abc\n", false},
		{"cjk content", "中文", "中文\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := snapshotsEqual(snap(tc.a), snap(tc.b)); got != tc.want {
				t.Fatalf("snapshotsEqual(%q, %q) = %v, want %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

// CLI parsing accepts multiple Markdown files, help/version flags, and --
// before a leading-dash file name, and rejects unknown flags.
func TestParseArgs(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		action  cliAction
		files   []string
		wantErr bool
	}{
		{name: "no args", action: cliRun},
		{name: "one file", args: []string{"note.md"}, files: []string{"note.md"}},
		{name: "multiple files", args: []string{"a.md", "b.markdown"}, files: []string{"a.md", "b.markdown"}},
		{name: "help long", args: []string{"--help"}, action: cliHelp},
		{name: "help short", args: []string{"-h"}, action: cliHelp},
		{name: "version long", args: []string{"--version"}, action: cliVersion},
		{name: "version short", args: []string{"-v"}, action: cliVersion},
		{name: "version with file", args: []string{"note.md", "--version"}, action: cliVersion},
		{name: "unknown long flag", args: []string{"--bogus"}, wantErr: true},
		{name: "unknown short flag", args: []string{"-x"}, wantErr: true},
		{name: "unknown flag after file", args: []string{"note.md", "-x"}, wantErr: true},
		{name: "terminator", args: []string{"--", "-note.md"}, files: []string{"-note.md"}},
		{name: "flags stop at terminator", args: []string{"--", "--help"}, files: []string{"--help"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseArgs(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseArgs(%q) = %+v, want an error", tc.args, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseArgs(%q): %v", tc.args, err)
			}
			if got.action != tc.action {
				t.Fatalf("action %v, want %v", got.action, tc.action)
			}
			if !reflect.DeepEqual(got.files, tc.files) {
				t.Fatalf("files %q, want %q", got.files, tc.files)
			}
		})
	}
}

// MyGo's document state maps onto the shell's file state field by field.
func TestFileStateOf(t *testing.T) {
	in := mygo.DocumentState{
		Name: "note.md", Path: "/tmp/note.md", Edited: true,
		ReadOnly: true, Conflict: true, Deleted: true,
	}
	want := shell.FileState{
		Name: "note.md", Path: "/tmp/note.md", Edited: true,
		ReadOnly: true, Conflict: true, Deleted: true,
	}
	if got := fileStateOf(in); got != want {
		t.Fatalf("fileStateOf = %+v, want %+v", got, want)
	}
}

// checkFiles accepts an existing markdown file and rejects missing paths and
// directories before the UI starts.
func TestCheckFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkFiles([]string{path}); err != nil {
		t.Fatalf("checkFiles: %v", err)
	}
	if err := checkFiles([]string{filepath.Join(dir, "missing.md")}); err == nil {
		t.Fatal("checkFiles accepted a missing file")
	}
	if err := checkFiles([]string{dir}); err == nil {
		t.Fatal("checkFiles accepted a directory")
	}
	txt := filepath.Join(dir, "note.txt")
	if err := os.WriteFile(txt, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkFiles([]string{txt}); err == nil {
		t.Fatal("checkFiles accepted an unsupported file type")
	}
}

func TestReadSnapshotRejectsInvalidUTF8AndNUL(t *testing.T) {
	for _, bad := range []string{"bad\xff", "a\x00b"} {
		if _, err := readSnapshot(strings.NewReader(bad)); err == nil {
			t.Errorf("readSnapshot(%q) succeeded", bad)
		}
	}
	if _, err := readSnapshot(strings.NewReader("中文\r\n")); err != nil {
		t.Fatalf("valid UTF-8 rejected: %v", err)
	}
}

func TestCheckFilesRejectsDirectoriesAndMissing(t *testing.T) {
	dir := t.TempDir()
	if err := checkFiles([]string{dir}); err == nil {
		t.Fatal("directory accepted by checkFiles")
	}
	if err := checkFiles([]string{filepath.Join(dir, "missing.md")}); err == nil {
		t.Fatal("missing file accepted by checkFiles")
	}
	good := filepath.Join(dir, "ok.md")
	if err := os.WriteFile(good, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := checkFiles([]string{good}); err != nil {
		t.Fatalf("valid markdown rejected: %v", err)
	}
}

func TestDocumentOptionsPromptBeforeSaving(t *testing.T) {
	opts := documentOptions(nil)
	if opts.Autosave != mygo.AutosaveOff {
		t.Fatalf("Autosave = %v, want AutosaveOff so edits are not written silently", opts.Autosave)
	}
	if !opts.AskOnQuit {
		t.Fatal("AskOnQuit = false, want true so quitting edited documents prompts")
	}
	if opts.Write == nil || opts.Read == nil || opts.Equal == nil || opts.Window == nil {
		t.Fatal("document lifecycle callbacks must stay configured")
	}
}
