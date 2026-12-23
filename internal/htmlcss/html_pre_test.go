package htmlcss

import (
	"strings"
	"testing"
)

func TestParseFragmentPreLeadingNewline(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{"pre LF", "<pre>\n  a   b\n    c\n</pre>", "  a   b\n    c\n"},
		{"pre CRLF", "<pre>\r\n x</pre>", " x"},
		{"pre double LF keeps one", "<pre>\n\nx</pre>", "\nx"},
		{"pre no leading LF", "<pre>  a</pre>", "  a"},
		{"textarea LF", "<textarea>\nhello</textarea>", "hello"},
		{"listing LF", "<listing>\nitem</listing>", "item"},
		{"nested pre", "<div><pre>\n x</pre></div>", " x"},
	}
	for _, tc := range cases {
		root := ParseFragment(tc.src)
		if got := root.TextContent(); got != tc.want {
			t.Errorf("%s: TextContent = %q, want %q", tc.name, got, tc.want)
		}
	}
	// The newline after <pre> is only ignored immediately after the start tag;
	// a nested element's leading newline is preserved.
	root := ParseFragment("<pre><span>\n x</span></pre>")
	if got := root.TextContent(); got != "\n x" {
		t.Errorf("nested span newline = %q, want preserved", got)
	}
	if got := ParseFragment("<pre>\n</pre>").TextContent(); got != "" {
		t.Errorf("empty pre TextContent = %q, want empty", got)
	}
	if root := ParseFragment("<pre>a</pre>"); !strings.Contains(root.TextContent(), "a") {
		t.Error("plain pre content missing")
	}
}
