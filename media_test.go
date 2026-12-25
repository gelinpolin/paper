package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestImageOpenOptions(t *testing.T) {
	opts := imageOpenOptions(nil)
	if opts.Multiple {
		t.Fatal("image picker allows multiple selection")
	}
	if len(opts.Filters) != 1 {
		t.Fatalf("filters = %+v, want one image filter", opts.Filters)
	}
	want := []string{"png", "jpg", "jpeg", "gif", "webp", "svg"}
	if got := opts.Filters[0].Extensions; !reflect.DeepEqual(got, want) {
		t.Fatalf("filter extensions = %q, want %q", got, want)
	}
}

func TestClassifyDropPaths(t *testing.T) {
	dir := t.TempDir()
	write := func(name string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	note := write("note.md")
	moved := write("moved.markdown")
	upper := write("photo.PNG")
	jpeg := write("pic.jpeg")
	gif := write("anim.gif")
	webp := write("photo.webp")
	svg := write("icon.SVG")
	txt := write("notes.txt")
	folder := filepath.Join(dir, "folder")
	if err := os.Mkdir(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	folderNamedMD := filepath.Join(dir, "folder.md")
	if err := os.Mkdir(folderNamedMD, 0o755); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "missing.png")

	batch := classifyDropPaths([]string{note, folder, upper, txt, moved, jpeg, gif, webp, svg, missing, folderNamedMD}, os.Stat)
	if got, want := batch.documents, []string{note, moved}; !reflect.DeepEqual(got, want) {
		t.Fatalf("documents = %q, want %q", got, want)
	}
	if got, want := batch.images, []string{upper, jpeg, gif, webp, svg}; !reflect.DeepEqual(got, want) {
		t.Fatalf("images = %q, want %q", got, want)
	}
	wantRejected := []dropRejection{
		{path: folder, kind: dropDirectory},
		{path: txt, kind: dropUnsupported},
		{path: missing, kind: dropMissing},
		{path: folderNamedMD, kind: dropDirectory},
	}
	if !reflect.DeepEqual(batch.rejected, wantRejected) {
		t.Fatalf("rejected = %+v, want %+v", batch.rejected, wantRejected)
	}
}

func TestRunDropDispatchMixedOutcomes(t *testing.T) {
	batch := dropBatch{
		documents: []string{"a.md", "b.md"},
		images:    []string{"x.png", "y.png"},
		rejected: []dropRejection{
			{path: "missing.png", kind: dropMissing},
			{path: "folder", kind: dropDirectory},
			{path: "notes.txt", kind: dropUnsupported},
		},
	}
	var opened, images []string
	status := ""
	runDropDispatch(batch,
		func(path string) error {
			opened = append(opened, path)
			if path == "b.md" {
				return errors.New("denied")
			}
			return nil
		},
		func(paths []string) {
			images = append(images, paths...)
			status = "Image inserted"
		},
		func(msg string) { status = msg },
		func() string { return status },
	)
	if want := []string{"a.md", "b.md"}; !reflect.DeepEqual(opened, want) {
		t.Fatalf("opened = %q, want %q", opened, want)
	}
	if want := []string{"x.png", "y.png"}; !reflect.DeepEqual(images, want) {
		t.Fatalf("images = %q, want %q", images, want)
	}
	for _, want := range []string{
		"Open failed: denied",
		"File not found: missing.png",
		"Folders are not supported: folder",
		"Unsupported file type: notes.txt",
	} {
		if !strings.Contains(status, want) {
			t.Fatalf("status = %q, missing %q", status, want)
		}
	}
}

func TestRunDropDispatchKeepsImageFailureAndSuccessStatus(t *testing.T) {
	t.Run("image failure combines with rejections", func(t *testing.T) {
		batch := dropBatch{
			images:   []string{"bad.png"},
			rejected: []dropRejection{{path: "x.txt", kind: dropUnsupported}},
		}
		status := ""
		runDropDispatch(batch, nil,
			func([]string) { status = "Insert image failed: boom" },
			func(msg string) { status = msg },
			func() string { return status },
		)
		if !strings.Contains(status, "Unsupported file type: x.txt") ||
			!strings.Contains(status, "Insert image failed: boom") {
			t.Fatalf("status = %q", status)
		}
	})
	t.Run("successful image insert alone keeps its status", func(t *testing.T) {
		batch := dropBatch{images: []string{"ok.png"}}
		status := ""
		sets := 0
		runDropDispatch(batch, nil,
			func([]string) { status = "Image inserted" },
			func(msg string) { sets++; status = msg },
			func() string { return status },
		)
		if status != "Image inserted" || sets != 0 {
			t.Fatalf("status = %q, sets = %d", status, sets)
		}
	})
}
