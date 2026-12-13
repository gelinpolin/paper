package markdown_test

import (
	"reflect"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
	"github.com/gelinpolin/paper/internal/projection"
)

// CRLF is a line ending, not text: a setext underline, a task marker and a
// closing hash run must all be read exactly as they are in an LF document.
func TestCRLFBlocks(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want []string
		kind markdown.Kind
	}{
		{"setext underline", "Title\r\n===\r\n", []string{"0:[7:12]"}, markdown.Heading},
		{"atx closing hashes", "## H2 ##\r\n", []string{"0:[0:3,5:8]"}, markdown.Heading},
		{"task", "- [ ] task\r\n- [x] done\r\n", []string{"0:[0:6]", "12:[12:18]"}, markdown.Task},
		{"quote", "> quote\r\n> > nested\r\n", []string{"0:[0:2,9:11]", "11:[11:13]"}, markdown.Quote},
		{"thematic break", "***\r\n", []string{"0:[0:5]"}, markdown.ThematicBreak},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := summariesOf(markdown.Parse(tc.src), tc.kind); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("%s %v, want %v", tc.kind, got, tc.want)
			}
		})
	}

	// The underline really is hidden and comes back at the caret.
	d := markdown.Parse("Title\r\n===\r\n")
	if res := projection.Build(d, nil, projection.RevealSpan); hiddenRanges(res.Replacements) != "7:12" {
		t.Fatalf("underline hidden %q", hiddenRanges(res.Replacements))
	}
	if res := projection.Build(d, []projection.Selection{{Anchor: 2, Head: 2}}, projection.RevealSpan); len(res.Replacements) != 0 {
		t.Fatalf("caret on the title left %q", hiddenRanges(res.Replacements))
	}
	if !d.Nodes()[0].Setext || d.Nodes()[0].Level != 1 {
		t.Fatalf("CRLF setext heading %+v", d.Nodes()[0])
	}
}

// An incomplete task before a CRLF is still not a task, and not a bullet
// either: the source stays visible.
func TestCRLFIncompleteTask(t *testing.T) {
	d := markdown.Parse("- [ ]\r\n")
	for _, n := range d.Nodes() {
		if n.Kind == markdown.Task || n.Kind == markdown.Bullet {
			t.Fatalf("%q became %s", d.Src(), n.Kind)
		}
	}
	if res := projection.Build(d, nil, projection.RevealSpan); len(res.Replacements) != 0 {
		t.Fatalf("replacements %+v", res.Replacements)
	}
}

// Mixed endings in one document work the same way.
func TestMixedLineEndings(t *testing.T) {
	setext := markdown.Parse("Title\n===\r\n")
	if got := summariesOf(setext, markdown.Heading); !reflect.DeepEqual(got, []string{"0:[6:11]"}) {
		t.Fatalf("setext %v", got)
	}
	tasks := markdown.Parse("- [ ] a\r\n- [x] b\n")
	if got := summariesOf(tasks, markdown.Task); !reflect.DeepEqual(got, []string{"0:[0:6]", "9:[9:15]"}) {
		t.Fatalf("tasks %v", got)
	}
	quote := markdown.Parse("> a\r\n> b\n")
	if got := summariesOf(quote, markdown.Quote); !reflect.DeepEqual(got, []string{"0:[0:2,5:7]"}) {
		t.Fatalf("quote %v", got)
	}
}

// The projection reads CRLF constructs like LF ones: boxes, bars and the rule
// still replace the source markers, and none of them overlap.
func TestCRLFProjection(t *testing.T) {
	tasks := projection.Build(markdown.Parse("- [ ] task\r\n- [x] done\r\n"), nil, projection.RevealSpan)
	if got := hiddenRanges(tasks.Replacements); got != "0:2 12:14" {
		t.Fatalf("tasks hidden %q", got)
	}
	if len(tasks.TaskBoxes) != 2 || tasks.TaskBoxes[0].Start != 2 || tasks.TaskBoxes[0].End != 6 ||
		tasks.TaskBoxes[0].Checked || tasks.TaskBoxes[1].Start != 14 || !tasks.TaskBoxes[1].Checked {
		t.Fatalf("task boxes %+v", tasks.TaskBoxes)
	}
	for _, r := range tasks.Replacements {
		if r.Text != "" {
			t.Fatalf("replacement %+v is text, not an empty bullet prefix", r)
		}
	}
	quote := projection.Build(markdown.Parse("> a\r\n> > b\r\n"), nil, projection.RevealSpan)
	if len(quote.Replacements) != 0 {
		t.Fatalf("quote hid text %q", hiddenRanges(quote.Replacements))
	}
	if len(quote.QuoteBars) != 3 || quote.QuoteBars[0].Start != 0 ||
		quote.QuoteBars[1].Start != 5 || quote.QuoteBars[2].Start != 7 {
		t.Fatalf("quote bars %+v", quote.QuoteBars)
	}
	rule := projection.Build(markdown.Parse("***\r\n"), nil, projection.RevealSpan)
	if got := hiddenRanges(rule.Replacements); got != "0:5" {
		t.Fatalf("rule hidden %q", got)
	}
	if len(rule.Rules) != 1 || rule.Rules[0].Line != 0 {
		t.Fatalf("rules %+v", rule.Rules)
	}
}

// A definition line's CRLF ending is hidden with the line, not left as an
// empty line or read as part of the definition's shape.
func TestCRLFDefinition(t *testing.T) {
	const src = "[r]: /x\r\n"
	d := markdown.Parse(src)
	var def *markdown.Node
	for i := range d.Nodes() {
		if d.Nodes()[i].Kind == markdown.Definition {
			def = &d.Nodes()[i]
		}
	}
	if def == nil {
		t.Fatal("no definition")
	}
	if def.Markers[0] != (markdown.Range{Start: 0, End: 9}) {
		t.Fatalf("marker %+v", def.Markers[0])
	}
}
