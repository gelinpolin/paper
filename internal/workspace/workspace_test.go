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

func TestListDirDirectoryNamedLikeMarkdown(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "notes.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "real.md"), "x")
	entries, err := ListDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf("entries = %+v, want notes.md dir and real.md file", entries)
	}
	if entries[0].Name != "notes.md" || !entries[0].IsDir {
		t.Fatalf("first entry = %+v, want directory notes.md", entries[0])
	}
	if entries[1].Name != "real.md" || entries[1].IsDir {
		t.Fatalf("second entry = %+v, want file real.md", entries[1])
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

func TestMarkdownFilesSkipsDirectoryNamedLikeMarkdown(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "folder.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(dir, "real.md"), "x")
	files, truncated, err := MarkdownFiles(dir, 10)
	if err != nil {
		t.Fatal(err)
	}
	if truncated || len(files) != 1 || files[0] != filepath.Join(dir, "real.md") {
		t.Fatalf("MarkdownFiles = %q truncated=%v, want only real.md", files, truncated)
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

func TestMoveIntoFileFolderCollisionAndNoOp(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "note.md"), "hello")
	write(t, filepath.Join(root, "docs", "other.md"), "other")
	write(t, filepath.Join(root, "archive", "note.md"), "existing")
	if err := os.Mkdir(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Moving into the current folder is a no-op with the source path.
	same, err := MoveInto(root, filepath.Join(root, "note.md"), root)
	if err != nil {
		t.Fatal(err)
	}
	if same != filepath.Join(root, "note.md") {
		t.Fatalf("same-folder move = %q", same)
	}
	if got, err := os.ReadFile(filepath.Join(root, "note.md")); err != nil || string(got) != "hello" {
		t.Fatalf("no-op changed content: %q %v", got, err)
	}

	// Moving into a folder keeps bytes and leaves the old path gone.
	moved, err := MoveInto(root, filepath.Join(root, "note.md"), filepath.Join(root, "docs"))
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "docs", "note.md")
	if moved != want {
		t.Fatalf("moved = %q, want %q", moved, want)
	}
	if _, err := os.Stat(filepath.Join(root, "note.md")); !os.IsNotExist(err) {
		t.Fatalf("source still exists: %v", err)
	}
	if got, err := os.ReadFile(want); err != nil || string(got) != "hello" {
		t.Fatalf("moved content = %q %v", got, err)
	}

	// Moving back to the workspace root works too.
	back, err := MoveInto(root, want, root)
	if err != nil || back != filepath.Join(root, "note.md") {
		t.Fatalf("move to root = %q, %v", back, err)
	}

	// A target collision chooses a unique name and never overwrites.
	unique, err := MoveInto(root, filepath.Join(root, "note.md"), filepath.Join(root, "archive"))
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "archive", "note 2.md"); unique != want {
		t.Fatalf("collision move = %q, want %q", unique, want)
	}
	if got, err := os.ReadFile(filepath.Join(root, "archive", "note.md")); err != nil || string(got) != "existing" {
		t.Fatalf("existing target overwritten: %q %v", got, err)
	}
	if got, err := os.ReadFile(unique); err != nil || string(got) != "hello" {
		t.Fatalf("unique move content = %q %v", got, err)
	}

	// Folders move with their contents and also get a unique name.
	if err := os.Mkdir(filepath.Join(root, "archive", "docs"), 0o755); err != nil {
		t.Fatal(err)
	}
	folder, err := MoveInto(root, filepath.Join(root, "docs"), filepath.Join(root, "archive"))
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(root, "archive", "docs 2"); folder != want {
		t.Fatalf("folder collision move = %q, want %q", folder, want)
	}
	if got, err := os.ReadFile(filepath.Join(folder, "other.md")); err != nil || string(got) != "other" {
		t.Fatalf("moved folder content = %q %v", got, err)
	}
	if _, err := os.Stat(filepath.Join(root, "docs")); !os.IsNotExist(err) {
		t.Fatalf("old folder still exists: %v", err)
	}
}

func TestMoveIntoRejectsUnsafeTargets(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "ws")
	write(t, filepath.Join(root, "a.md"), "a")
	write(t, filepath.Join(root, "sub", "b.md"), "b")
	write(t, filepath.Join(root, "notes.txt"), "txt")
	write(t, filepath.Join(root, "filetarget"), "f")
	outside := filepath.Join(base, "outside")
	write(t, filepath.Join(outside, "secret.md"), "secret")
	file := filepath.Join(root, "a.md")
	sub := filepath.Join(root, "sub")
	sep := string(filepath.Separator)
	if err := os.MkdirAll(filepath.Join(sub, "deep"), 0o755); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name           string
		root, path, to string
	}{
		{"empty root", "", file, sub},
		{"empty path", root, "", sub},
		{"empty target", root, file, ""},
		{"parent component", root, file + sep + ".." + sep + "a.md", sub},
		{"root source", root, root, sub},
		{"outside source", root, filepath.Join(outside, "secret.md"), sub},
		{"outside target", root, file, outside},
		{"missing target", root, file, filepath.Join(root, "missing")},
		{"target is file", root, file, filepath.Join(root, "filetarget")},
		{"folder into itself", root, sub, sub},
		{"folder into descendant", root, sub, filepath.Join(sub, "deep")},
		{"non-markdown file", root, filepath.Join(root, "notes.txt"), sub},
		{"missing source", root, filepath.Join(root, "gone.md"), sub},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got, err := MoveInto(tc.root, tc.path, tc.to); err == nil {
				t.Fatalf("MoveInto(%q, %q, %q) = %q, want error", tc.root, tc.path, tc.to, got)
			}
		})
	}
	for path, text := range map[string]string{
		file:                                "a",
		filepath.Join(sub, "b.md"):          "b",
		filepath.Join(root, "notes.txt"):    "txt",
		filepath.Join(outside, "secret.md"): "secret",
		filepath.Join(root, "filetarget"):   "f",
	} {
		if got, err := os.ReadFile(path); err != nil || string(got) != text {
			t.Fatalf("rejected move damaged %q: %q %v", path, got, err)
		}
	}
}

func TestMoveIntoRefusesSymlinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlink creation needs privileges on Windows")
	}
	base := t.TempDir()
	root := filepath.Join(base, "ws")
	write(t, filepath.Join(root, "a.md"), "a")
	write(t, filepath.Join(root, "sub", "b.md"), "b")
	outside := filepath.Join(base, "outside")
	write(t, filepath.Join(outside, "secret.md"), "secret")
	if err := os.Symlink(filepath.Join(outside, "secret.md"), filepath.Join(root, "link.md")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "linkdir")); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}
	// A symlinked source entry is refused even though its target exists.
	if _, err := MoveInto(root, filepath.Join(root, "link.md"), filepath.Join(root, "sub")); err == nil {
		t.Fatal("moved a symlinked file")
	}
	// A symlinked target folder is refused.
	if _, err := MoveInto(root, filepath.Join(root, "a.md"), filepath.Join(root, "linkdir")); err == nil {
		t.Fatal("moved into a symlinked folder")
	}
	// A path through a symlinked folder cannot reach outside root.
	if _, err := MoveInto(root, filepath.Join(root, "a.md"), filepath.Join(root, "linkdir", "nested")); err == nil {
		t.Fatal("moved through a symlinked folder")
	}
	if err := os.Mkdir(filepath.Join(outside, "nested"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := MoveInto(root, filepath.Join(root, "a.md"), filepath.Join(root, "linkdir", "nested")); err == nil {
		t.Fatal("moved through a symlinked folder to an existing outside dir")
	}
	if _, err := MoveInto(root, filepath.Join(root, "linkdir", "secret.md"), filepath.Join(root, "sub")); err == nil {
		t.Fatal("moved a file reached through a symlinked folder")
	}
	if got, err := os.ReadFile(filepath.Join(root, "a.md")); err != nil || string(got) != "a" {
		t.Fatalf("source damaged: %q %v", got, err)
	}
	if got, err := os.ReadFile(filepath.Join(outside, "secret.md")); err != nil || string(got) != "secret" {
		t.Fatalf("outside file damaged: %q %v", got, err)
	}
}

func TestMoveIntoPermissionFailureKeepsSource(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("requires a non-root POSIX permission check")
	}
	root := t.TempDir()
	write(t, filepath.Join(root, "note.md"), "keep")
	locked := filepath.Join(root, "locked")
	if err := os.Mkdir(locked, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(locked, 0o555); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(locked, 0o755)
	if _, err := MoveInto(root, filepath.Join(root, "note.md"), locked); err == nil {
		t.Fatal("move into read-only folder succeeded")
	}
	if got, err := os.ReadFile(filepath.Join(root, "note.md")); err != nil || string(got) != "keep" {
		t.Fatalf("source lost after failed move: %q %v", got, err)
	}
}
