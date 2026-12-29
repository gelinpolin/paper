package export_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/gelinpolin/paper/internal/export"
)

func TestTargetPath(t *testing.T) {
	cases := []struct{ dest, want string }{
		{"notes", "notes.html"},
		{"notes.html", "notes.html"},
		{"notes.htm", "notes.htm"},
		{"notes.HTML", "notes.HTML"},
		{filepath.Join("dir.v1", "notes"), filepath.Join("dir.v1", "notes.html")},
		{filepath.Join("dir", "notes.txt"), filepath.Join("dir", "notes.txt")},
		{"", ""},
	}
	for _, c := range cases {
		if got := export.TargetPath(c.dest); got != c.want {
			t.Errorf("TargetPath(%q) = %q, want %q", c.dest, got, c.want)
		}
	}
}

func TestWriteFileSuccessUTF8CJKCRLF(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "笔记.html")
	src := "# 中文标题\r\n\r\n**粗体** 与 `代码`\r\n\r\n| 列 | 值 |\r\n| --- | --- |\r\n| 中文 | 😀 |\r\n"
	written, err := export.WriteFile(dest, src, "中文 <标题>")
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if written != dest {
		t.Fatalf("written = %q, want %q", written, dest)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !utf8.Valid(data) {
		t.Fatal("exported file is not valid UTF-8")
	}
	got := string(data)
	for _, want := range []string{
		"<!DOCTYPE html>",
		"<title>中文 &lt;标题&gt;</title>",
		"<h1 id=\"中文标题\">中文标题</h1>",
		"<strong>粗体</strong>",
		"<code>代码</code>",
		"<td>中文</td>",
		"<td>😀</td>",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("exported HTML missing %q:\n%s", want, got)
		}
	}
	if strings.Contains(got, "\r") {
		t.Errorf("exported HTML kept CR bytes")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "笔记.html" {
		t.Errorf("destination directory entries = %v, want only the export", entries)
	}
}

func TestWriteFileAppendsExtension(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "导出")
	written, err := export.WriteFile(base, "# Hi\n", "Hi")
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if written != base+".html" {
		t.Fatalf("written = %q, want %q", written, base+".html")
	}
	if _, err := os.Stat(base + ".html"); err != nil {
		t.Fatalf("export missing: %v", err)
	}
	if _, err := os.Stat(base); !os.IsNotExist(err) {
		t.Fatalf("unexpected extensionless file: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("destination directory entries = %v, want one", entries)
	}
	// An extension the user chose is kept, even if it is not .html.
	chosen := filepath.Join(dir, "page.xhtml")
	got, err := export.WriteFile(chosen, "# Hi\n", "Hi")
	if err != nil {
		t.Fatalf("WriteFile chosen extension: %v", err)
	}
	if got != chosen {
		t.Fatalf("chosen extension written to %q, want %q", got, chosen)
	}
}

func TestWriteFileOverwritesAtomicallyAndKeepsMode(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "out.html")
	if err := os.WriteFile(dest, []byte("old content"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dest, 0o600); err != nil {
		t.Fatal(err)
	}
	written, err := export.WriteFile(dest, "# New\n", "New")
	if err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if written != dest {
		t.Fatalf("written = %q, want %q", written, dest)
	}
	data, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	got := string(data)
	if !strings.Contains(got, "<h1 id=\"new\">New</h1>") || strings.Contains(got, "old content") {
		t.Errorf("export was not replaced atomically:\n%s", got)
	}
	info, err := os.Stat(dest)
	if err != nil {
		t.Fatal(err)
	}
	// Windows does not represent POSIX permission bits; Go reports synthetic
	// modes there, so only assert mode preservation on POSIX platforms.
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("mode = %o, want existing 600 preserved", info.Mode().Perm())
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "out.html" {
		t.Errorf("temp files left behind: %v", entries)
	}
}

func TestWriteFileErrorsKeepExistingContent(t *testing.T) {
	dir := t.TempDir()
	if _, err := export.WriteFile("", "# Hi\n", "Hi"); err == nil {
		t.Fatal("empty destination should fail")
	}
	missing := filepath.Join(dir, "missing", "out.html")
	if _, err := export.WriteFile(missing, "# Hi\n", "Hi"); err == nil {
		t.Fatal("missing parent directory should fail")
	}
	if _, err := os.Stat(missing); !os.IsNotExist(err) {
		t.Fatalf("missing-directory export created a file: %v", err)
	}

	// Replacing a directory fails after the temporary file is written; the
	// temporary file is removed and the target is untouched.
	blocked := filepath.Join(dir, "blocked.html")
	if err := os.Mkdir(blocked, 0o755); err != nil {
		t.Fatal(err)
	}
	keep := filepath.Join(blocked, "keep.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := export.WriteFile(blocked, "# Hi\n", "Hi"); err == nil {
		t.Fatal("overwriting a directory should fail")
	}
	if info, err := os.Stat(blocked); err != nil || !info.IsDir() {
		t.Fatalf("target directory changed: %v", err)
	}
	if data, err := os.ReadFile(keep); err != nil || string(data) != "keep" {
		t.Fatalf("target directory contents changed: %v %q", err, data)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "blocked.html" {
		t.Errorf("temp files left behind after failed rename: %v", entries)
	}

	// An unwritable directory fails before touching an existing file. Root
	// ignores mode bits, and Windows does not enforce read-only directory mode
	// bits, so this part only runs as an ordinary POSIX user.
	if runtime.GOOS != "windows" && os.Geteuid() != 0 {
		ro := filepath.Join(dir, "ro")
		if err := os.Mkdir(ro, 0o755); err != nil {
			t.Fatal(err)
		}
		target := filepath.Join(ro, "out.html")
		if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(ro, 0o555); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(ro, 0o755)
		if _, err := export.WriteFile(target, "# Hi\n", "Hi"); err == nil {
			t.Fatal("unwritable directory should fail")
		}
		if data, err := os.ReadFile(target); err != nil || string(data) != "old" {
			t.Fatalf("failed export changed existing file: %v %q", err, data)
		}
	}
}

func TestTargetPathExtAndWriteFileBytes(t *testing.T) {
	cases := []struct{ dest, ext, want string }{
		{"notes", ".pdf", "notes.pdf"},
		{"notes.pdf", ".pdf", "notes.pdf"},
		{"notes.md", ".pdf", "notes.md"},
		{filepath.Join("dir.v1", "导出"), ".pdf", filepath.Join("dir.v1", "导出.pdf")},
		{"", ".pdf", ""},
	}
	for _, c := range cases {
		if got := export.TargetPathExt(c.dest, c.ext); got != c.want {
			t.Errorf("TargetPathExt(%q, %q) = %q, want %q", c.dest, c.ext, got, c.want)
		}
	}
	dir := t.TempDir()
	data := []byte("%PDF-1.7\n中文\n")
	written, err := export.WriteFileBytes(filepath.Join(dir, "导出"), ".pdf", data)
	if err != nil {
		t.Fatalf("WriteFileBytes: %v", err)
	}
	if want := filepath.Join(dir, "导出.pdf"); written != want {
		t.Fatalf("written = %q, want %q", written, want)
	}
	got, err := os.ReadFile(written)
	if err != nil || string(got) != string(data) {
		t.Fatalf("content = %q err=%v", got, err)
	}
	if _, err := export.WriteFileBytes("", ".pdf", data); err == nil {
		t.Fatal("empty destination should fail")
	}
}
