package markdown_test

import (
	"reflect"
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

// A thematic break hides its whole line, its newline included, so a rule can
// stand in its place; the three marker characters are all recognized.
func TestThematicBreakMarkers(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{"stars", "***\n", "0:[0:4]"},
		{"dashes", "---\n", "0:[0:4]"},
		{"underscores", "___\n", "0:[0:4]"},
		{"long", "-------\n", "0:[0:8]"},
		{"spaced", "* * *\n", "0:[0:6]"},
		{"no final newline", "***", "0:[0:3]"},
		{"after a paragraph", "text\n\n***\n", "6:[6:10]"},
		{"inside a quote", "> ***\n> text\n", "0:[0:6]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := summariesOf(markdown.Parse(tc.src), markdown.ThematicBreak)
			if !reflect.DeepEqual(got, []string{tc.want}) {
				t.Fatalf("rule %v, want %s", got, tc.want)
			}
		})
	}
}

// A two-character run of "-" or "*" is no thematic break.
func TestTwoMarksAreNoRule(t *testing.T) {
	for _, src := range []string{"**\n", "--\n", "__\n", "- -\n"} {
		if got := summariesOf(markdown.Parse(src), markdown.ThematicBreak); len(got) != 0 {
			t.Fatalf("%q became a rule: %v", src, got)
		}
	}
}
