package workspace

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
)

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestListDirFiltersSortsAndHides(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "b.md"), "b")
	write(t, filepath.Join(dir, "A.markdown"), "A")
	write(t, filepath.Join(dir, "note.txt"), "txt")
	write(t, filepath.Join(dir, ".hidden.md"), "hidden")
	if err := os.Mkdir(filepath.Join(dir, "zeta"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	entries, err := ListDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 4 {
		t.Fatalf("got %d entries: %+v", len(entries), entries)
	}
	want := []string{"alpha", "zeta", "A.markdown", "b.md"}
	for i, e := range entries {
		if e.Name != want[i] {
			t.Fatalf("entry %d = %q, want %q (%+v)", i, e.Name, want[i], entries)
		}
		if (i < 2) != e.IsDir {
			t.Fatalf("entry %d IsDir = %v", i, e.IsDir)
		}
	}
}

func TestTreeDepthAndChildren(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "notes", "sub", "deep.md"), "deep")
	write(t, filepath.Join(dir, "notes", "one.md"), "one")
	write(t, filepath.Join(dir, "root.md"), "root")
	entries, err := Tree(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	// root.md and notes; notes has one.md and sub (no children past depth).
	var notes *Entry
	for i := range entries {
		if entries[i].Name == "notes" {
			notes = &entries[i]
		}
	}
	if notes == nil || len(notes.Children) != 2 {
		t.Fatalf("notes children: %+v", entries)
	}
	if notes.Children[0].Name != "sub" || notes.Children[0].Children != nil {
		t.Fatalf("depth limit not respected: %+v", notes.Children[0])
	}
	deep, err := Tree(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	if deep[0].Name != "notes" || len(deep[0].Children) != 2 || len(deep[0].Children[0].Children) != 1 {
		t.Fatalf("deep tree: %+v", deep)
	}
}

func TestValidateName(t *testing.T) {
	for _, ok := range []string{"note.md", "我的笔记.md", "folder 1", "a-b_c.md"} {
		if err := ValidateName(ok); err != nil {
			t.Errorf("ValidateName(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"", ".", "..", "a/b", "a\\b", "a\x00b"} {
		if err := ValidateName(bad); err == nil {
			t.Errorf("ValidateName(%q) accepted", bad)
		}
	}
}

func TestCreateRenameRemove(t *testing.T) {
	dir := t.TempDir()
	path, err := CreateMarkdownFile(dir, "note", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "note.md" {
		t.Fatalf("path %q", path)
	}
	if _, err := CreateMarkdownFile(dir, "note", "again"); err == nil {
		t.Fatal("create overwrote existing file")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != "hello" {
		t.Fatalf("content %q %v", got, err)
	}
	folder, err := CreateFolder(dir, "sub")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateFolder(dir, "sub"); err == nil {
		t.Fatal("creating existing folder succeeded")
	}
	write(t, filepath.Join(folder, "child.md"), "child")
	newPath, err := Rename(path, "renamed.md")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(newPath) != "renamed.md" {
		t.Fatalf("renamed to %q", newPath)
	}
	if _, err := Rename(newPath, "sub"); err == nil {
		t.Fatal("rename overwrote existing destination")
	}
	if err := Remove(folder); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(folder); !os.IsNotExist(err) {
		t.Fatalf("folder still exists: %v", err)
	}
	if err := Remove(""); err == nil {
		t.Fatal("removed empty path")
	}
}

func TestUniquePath(t *testing.T) {
	dir := t.TempDir()
	base := filepath.Join(dir, "note.md")
	if got := UniquePath(base); got != base {
		t.Fatalf("missing base changed to %q", got)
	}
	write(t, base, "x")
	if got := UniquePath(base); got != filepath.Join(dir, "note 2.md") {
		t.Fatalf("got %q", got)
	}
	write(t, filepath.Join(dir, "note 2.md"), "y")
	if got := UniquePath(base); got != filepath.Join(dir, "note 3.md") {
		t.Fatalf("got %q", got)
	}
}

func TestRemoveRejectsTraversalAndRoots(t *testing.T) {
	parent := t.TempDir()
	marker := filepath.Join(parent, "keep.txt")
	if err := os.WriteFile(marker, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(parent, "child")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	sep := string(filepath.Separator)
	for _, bad := range []string{
		"",
		".",
		"..",
		"../..",
		child + sep + "..",
		parent + sep + "child" + sep + "..",
		child + sep + ".." + sep + "..",
	} {
		if err := Remove(bad); err == nil {
			t.Errorf("Remove(%q) succeeded", bad)
		}
	}
	if got, err := os.ReadFile(marker); err != nil || string(got) != "keep" {
		t.Fatalf("parent marker damaged by rejected remove: %q %v", got, err)
	}
}

func TestUniquePathStopsOnPermissionError(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires a non-root POSIX permission check")
	}
	dir := t.TempDir()
	locked := filepath.Join(dir, "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(locked, 0o755)
	base := filepath.Join(locked, "note.md")
	if got := UniquePath(base); got != base {
		t.Fatalf("UniquePath on unsearchable dir = %q, want base", got)
	}
}

func TestListDirSkipsSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "real.md")
	write(t, target, "real")
	if err := os.Symlink(target, filepath.Join(dir, "link.md")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	entries, err := ListDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name != "real.md" {
		t.Fatalf("entries = %+v", entries)
	}
}

func TestMarkdownFilesBoundedSortedAndFiltered(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "b.md"), "b")
	write(t, filepath.Join(dir, "a.markdown"), "a")
	write(t, filepath.Join(dir, "notes.txt"), "txt")
	write(t, filepath.Join(dir, ".hidden.md"), "hidden")
	write(t, filepath.Join(dir, ".hidden", "secret.md"), "secret")
	write(t, filepath.Join(dir, "sub", "c.md"), "c")
	write(t, filepath.Join(dir, "node_modules", "dep", "skip.md"), "skip")
	write(t, filepath.Join(dir, ".git", "skip.md"), "skip")
	files, truncated, err := MarkdownFiles(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	if truncated {
		t.Fatal("truncated with room for every file")
	}
	want := []string{
		filepath.Join(dir, "a.markdown"),
		filepath.Join(dir, "b.md"),
		filepath.Join(dir, "sub", "c.md"),
	}
	if len(files) != len(want) {
		t.Fatalf("files = %q, want %q", files, want)
	}
	for i := range want {
		if files[i] != want[i] {
			t.Fatalf("files = %q, want %q", files, want)
		}
	}

	limited, truncated, err := MarkdownFiles(dir, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !truncated || len(limited) != 2 || !reflect.DeepEqual(limited, want[:2]) {
		t.Fatalf("limited = %q truncated=%v, want %q truncated", limited, truncated, want[:2])
	}
	if _, _, err := MarkdownFiles(dir, 0); err == nil {
		t.Fatal("limit 0 accepted")
	}
	if _, _, err := MarkdownFiles(filepath.Join(dir, "missing"), 2); err == nil {
		t.Fatal("missing root accepted")
	}
}

func TestMarkdownFilesSkipsSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	dir := t.TempDir()
	target := filepath.Join(dir, "real.md")
	write(t, target, "real")
	if err := os.Symlink(target, filepath.Join(dir, "link.md")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	files, _, err := MarkdownFiles(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || files[0] != target {
		t.Fatalf("files = %q, want only %q", files, target)
	}
}

func TestMarkdownExt(t *testing.T) {
	for _, ok := range []string{"a.md", "A.MD", "b.markdown"} {
		if !MarkdownExt(ok) {
			t.Errorf("MarkdownExt(%q) false", ok)
		}
	}
	for _, no := range []string{"a.mdx", "a.txt", "md", ""} {
		if MarkdownExt(no) {
			t.Errorf("MarkdownExt(%q) true", no)
		}
	}
}
