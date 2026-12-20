package markdown_test

import (
	"testing"

	"github.com/gelinpolin/paper/internal/markdown"
)

func TestInlineUnderlinePairs(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{"u", "<u>under</u>", "under"},
		{"ins", "<ins>under</ins>", "under"},
		{"cjk", "<u>下划线</u>", "下划线"},
		{"attrs", "<u class=\"x\">under</u>", "under"},
		{"upper", "<U>under</U>", "under"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := markdown.Parse(tc.src)
			var found bool
			for _, n := range d.Nodes() {
				if n.Kind == markdown.Underline {
					found = true
					if n.Text != tc.want {
						t.Fatalf("Underline.Text = %q, want %q", n.Text, tc.want)
					}
					if got := d.Src()[n.Start:n.End]; got != tc.want {
						t.Fatalf("Underline range %q, want %q", got, tc.want)
					}
				}
			}
			if !found {
				t.Fatalf("no Underline node in %q", tc.src)
			}
		})
	}
	// Nested Markdown or a different tag stays ordinary inline HTML.
	for _, src := range []string{"<u>**bold**</u>", "<u></u>", "<u>a\nb</u>", "<u>a</ins>"} {
		d := markdown.Parse(src)
		for _, n := range d.Nodes() {
			if n.Kind == markdown.Underline {
				t.Errorf("%q unexpectedly produced Underline node %+v", src, n)
			}
		}
	}
}
