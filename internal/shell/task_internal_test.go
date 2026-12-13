package shell

import "testing"

// A task with no text keeps the bare action as its name: there is nothing to
// distinguish, and the checked state is still read separately.
func TestTaskLabelWithoutText(t *testing.T) {
	for _, tc := range []struct {
		checked bool
		want    string
	}{{false, "Not done"}, {true, "Done"}} {
		if got := taskLabel(tc.checked, ""); got != tc.want {
			t.Fatalf("taskLabel(%v, empty) = %q, want %q", tc.checked, got, tc.want)
		}
	}
}
