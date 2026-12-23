package shell

import (
	"math"
	"testing"

	"github.com/gelinpolin/paper/internal/htmlcss"
)

// imageDisplaySize resolves HTML/CSS image sizing: width/height attributes
// and styles, percentages against the column, max-width, aspect-ratio
// preservation, clamping to the column and the natural-size block cap.
func TestImageDisplaySizeHTMLSizing(t *testing.T) {
	unset := htmlcss.Length{}
	for _, tc := range []struct {
		name                    string
		nw, nh                  float32
		width, height, maxWidth htmlcss.Length
		column, naturalCap      float32
		wantW, wantH            float32
	}{
		{"natural under cap", 400, 200, unset, unset, unset, 800, 640, 400, 200},
		{"natural capped at 640", 1600, 800, unset, unset, unset, 800, 640, 640, 320},
		{"natural capped by column", 1000, 200, unset, unset, unset, 300, 640, 300, 60},
		{"width attr", 400, 200, htmlcss.Px(300), unset, unset, 800, 640, 300, 150},
		{"height attr", 400, 200, unset, htmlcss.Px(50), unset, 800, 640, 100, 50},
		{"width and height", 400, 200, htmlcss.Px(300), htmlcss.Px(80), unset, 800, 640, 300, 80},
		{"percent width", 400, 200, htmlcss.Percent(50), unset, unset, 800, 640, 400, 200},
		{"percent height", 400, 200, unset, htmlcss.Percent(25), unset, 800, 640, 400, 200},
		{"max-width clamps", 400, 200, htmlcss.Px(500), unset, htmlcss.Px(200), 800, 640, 200, 100},
		{"percent max-width", 400, 200, htmlcss.Percent(100), unset, htmlcss.Percent(25), 800, 640, 200, 100},
		{"clamped to column", 400, 200, htmlcss.Percent(150), unset, unset, 800, 640, 800, 400},
		{"clamp preserves desired ratio", 400, 200, htmlcss.Px(500), htmlcss.Px(100), htmlcss.Px(250), 800, 640, 250, 50},
		{"auto width is unset", 400, 200, htmlcss.Auto(), unset, unset, 800, 640, 400, 200},
		{"zero column falls back", 400, 200, htmlcss.Px(700), unset, unset, 0, 640, 640, 320},
		{"invalid natural size", 0, 0, htmlcss.Px(100), unset, unset, 800, 640, 0, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w, h := imageDisplaySize(tc.nw, tc.nh, tc.width, tc.height, tc.maxWidth, tc.column, tc.naturalCap)
			if math.Abs(float64(w-tc.wantW)) > 0.01 || math.Abs(float64(h-tc.wantH)) > 0.01 {
				t.Fatalf("imageDisplaySize = %vx%v, want %vx%v", w, h, tc.wantW, tc.wantH)
			}
		})
	}
}
