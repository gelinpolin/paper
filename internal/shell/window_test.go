package shell

import (
	"testing"

	s "github.com/egoist/mygo/style"
)

func TestDocumentTabButtonsCenterIcons(t *testing.T) {
	for _, tc := range []struct {
		name  string
		style s.Attr
		size  float32
	}{
		{"close", docTabClose, 22},
		{"new", docTabNew, 24},
	} {
		r := s.Resolve(tc.style)
		if r.Align() != s.Center || r.Justify() != s.Center || r.Direction() != s.Horizontal {
			t.Errorf("%s tab button is not centered: align=%v justify=%v direction=%v",
				tc.name, r.Align(), r.Justify(), r.Direction())
		}
		if r.Width() != s.Px(tc.size) || r.Height() != s.Px(tc.size) {
			t.Errorf("%s tab button size = %v x %v, want %v x %v",
				tc.name, r.Width(), r.Height(), tc.size, tc.size)
		}
		pad := r.Padding()
		if pad.Top != 0 || pad.Right != 0 || pad.Bottom != 0 || pad.Left != 0 {
			t.Errorf("%s tab button has padding %+v; icons must center in a square hit target", tc.name, pad)
		}
	}
}
