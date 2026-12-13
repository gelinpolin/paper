package markdown_test

import (
	"reflect"
	"strings"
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
		{"ordered keeps its number", "1. [ ] x\n", false, "[ ] "},
		{"ordered parenthesis", "2) [x] x\n", true, "[x] "},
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
			// The box is the marker without an unordered item's bullet.
			boxRel := strings.IndexByte(tc.marker, '[')
			if n.BoxStart != n.Markers[0].Start+boxRel || n.BoxEnd != n.Markers[0].End {
				t.Fatalf("box %d..%d, marker %+v", n.BoxStart, n.BoxEnd, n.Markers[0])
			}
			if box := tc.src[n.BoxStart:n.BoxEnd]; box[0] != '[' || box[2] != ']' {
				t.Fatalf("box bytes %q", box)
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
	for _, src := range []string{"- [ ]", "- [x]", "- [ ]\r\n"} {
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

// A task's marker is only its first line; the rest of the item is content,
// and the caret anywhere in the item reveals the marker.
func TestTaskWithContinuation(t *testing.T) {
	const src = "- [ ] task\n  continued\n"
	d := markdown.Parse(src)
	var task *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.Task {
			task = &d.Nodes()[i]
		}
	}
	if task == nil {
		t.Fatal("no task")
	}
	if task.Markers[0] != (markdown.Range{Start: 0, End: 6}) {
		t.Fatalf("marker %+v", task.Markers[0])
	}
	if task.End != len(src)-1 {
		t.Fatalf("task end %d, want %d", task.End, len(src)-1)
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
