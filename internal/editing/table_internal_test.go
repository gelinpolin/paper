package editing

import "testing"

func TestTableLineStyle(t *testing.T) {
	for _, tc := range []struct {
		line   string
		prefix string
		outer  bool
	}{
		{"| a | b |", "", true},
		{"  | a | b |", "  ", true},
		{"a | b", "", false},
		{"  a | b", "  ", false},
		{"> a | b", "> ", false},
		{"> | a | b |", "> ", true},
		{"> > a | b", "> > ", false},
		{">>a | b", ">>", false},
	} {
		prefix, outer := tableLineStyle(tc.line)
		if prefix != tc.prefix || outer != tc.outer {
			t.Errorf("tableLineStyle(%q) = %q, %v; want %q, %v", tc.line, prefix, outer, tc.prefix, tc.outer)
		}
	}
}
