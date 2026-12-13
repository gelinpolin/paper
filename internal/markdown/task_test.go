package markdown_test

import (
	"reflect"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// A task item's marker runs from its bullet through the box and its space,
// for both box states and every bullet character.
func TestTaskMarkers(t *testing.T) {
	for _, tc := range []struct {
		name    string
		src     string
		checked bool
		marker  string
	}{
		{"unchecked", "- [ ] task\n", false, "- [ ] "},
		{"checked lower", "- [x] task\n", true, "- [x] "},
		{"checked upper", "- [X] task\n", true, "- [X] "},
		{"star bullet", "* [ ] task\n", false, "* [ ] "},
		{"plus bullet", "+ [x] task\n", true, "+ [x] "},
		{"nested", "- a\n  - [ ] b\n", false, "- [ ] "},
		{"cjk", "- [ ] 任务\n", false, "- [ ] "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			var tasks []markdown.Node
			for _, n := range d.Nodes() {
				if n.Kind == markdown.Task {
					tasks = append(tasks, n)
				}
			}
			if len(tasks) != 1 {
				t.Fatalf("%d task nodes", len(tasks))
			}
			n := tasks[0]
			if n.Checked != tc.checked || len(n.Markers) != 1 {
				t.Fatalf("task %+v", n)
			}
			if got := tc.src[n.Markers[0].Start:n.Markers[0].End]; got != tc.marker {
				t.Fatalf("marker %q, want %q", got, tc.marker)
			}
			if n.Start != n.Markers[0].Start || n.End <= n.Markers[0].End {
				t.Fatalf("task range %d..%d, marker %+v", n.Start, n.End, n.Markers[0])
			}
		})
	}
}

// An incomplete task, which the parser does not call a task, keeps its source
// instead of becoming a bullet: "- [ ]" at the end of the file.
func TestIncompleteTaskStaysSource(t *testing.T) {
	for _, src := range []string{"- [ ]", "- [x]"} {
		d := markdown.Parse(src)
		for _, n := range d.Nodes() {
			if n.Kind == markdown.Task {
				t.Fatalf("%q became a task", src)
			}
			if n.Kind == markdown.Bullet {
				t.Fatalf("%q became a bullet", src)
			}
		}
	}
}

// Task and bullet nodes never overlap, so both a box and a dot draw exactly
// once per item.
func TestTaskAndBulletAreExclusive(t *testing.T) {
	const src = "- plain\n- [ ] open\n- [x] done\n"
	d := markdown.Parse(src)
	var got []string
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Bullet || n.Kind == markdown.Task {
			got = append(got, nodeSummary(n))
		}
	}
	want := []string{"bullet@0:[0:2]", "task@8:[8:14]", "task@19:[19:25]"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("items %v, want %v", got, want)
	}
}
