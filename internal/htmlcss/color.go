package htmlcss

import (
	"math"
	"strconv"
	"strings"
)

// namedColors covers the common CSS color keywords. Unknown names are ignored
// by parseColor, as every unsupported value is.
var namedColors = map[string]Color{
	"transparent": {0, 0, 0, 0, true},
	"black":       {0, 0, 0, 255, true},
	"silver":      {192, 192, 192, 255, true},
	"gray":        {128, 128, 128, 255, true},
	"grey":        {128, 128, 128, 255, true},
	"white":       {255, 255, 255, 255, true},
	"maroon":      {128, 0, 0, 255, true},
	"red":         {255, 0, 0, 255, true},
	"purple":      {128, 0, 128, 255, true},
	"fuchsia":     {255, 0, 255, 255, true},
	"magenta":     {255, 0, 255, 255, true},
	"green":       {0, 128, 0, 255, true},
	"lime":        {0, 255, 0, 255, true},
	"olive":       {128, 128, 0, 255, true},
	"yellow":      {255, 255, 0, 255, true},
	"navy":        {0, 0, 128, 255, true},
	"blue":        {0, 0, 255, 255, true},
	"teal":        {0, 128, 128, 255, true},
	"aqua":        {0, 255, 255, 255, true},
	"cyan":        {0, 255, 255, 255, true},
	"orange":      {255, 165, 0, 255, true},
	"pink":        {255, 192, 203, 255, true},
	"brown":       {165, 42, 42, 255, true},
	"gold":        {255, 215, 0, 255, true},
	"indigo":      {75, 0, 130, 255, true},
	"violet":      {238, 130, 238, 255, true},
	"coral":       {255, 127, 80, 255, true},
	"crimson":     {220, 20, 60, 255, true},
	"darkgray":    {169, 169, 169, 255, true},
	"darkgrey":    {169, 169, 169, 255, true},
	"lightgray":   {211, 211, 211, 255, true},
	"lightgrey":   {211, 211, 211, 255, true},
	"lightblue":   {173, 216, 230, 255, true},
	"lightgreen":  {144, 238, 144, 255, true},
	"lightyellow": {255, 255, 224, 255, true},
	"darkred":     {139, 0, 0, 255, true},
	"darkgreen":   {0, 100, 0, 255, true},
	"darkblue":    {0, 0, 139, 255, true},
	"steelblue":   {70, 130, 180, 255, true},
	"tomato":      {255, 99, 71, 255, true},
	"salmon":      {250, 128, 114, 255, true},
	"beige":       {245, 245, 220, 255, true},
	"ivory":       {255, 255, 240, 255, true},
	"khaki":       {240, 230, 140, 255, true},
	"whitesmoke":  {245, 245, 245, 255, true},
}

func parseColor(s string) (Color, bool) {
	t := strings.ToLower(strings.TrimSpace(s))
	if t == "" {
		return Color{}, false
	}
	if unsafeValue(t) {
		return Color{}, false
	}
	if c, ok := namedColors[t]; ok {
		return c, true
	}
	if strings.HasPrefix(t, "#") {
		return parseHexColor(t[1:])
	}
	if strings.HasPrefix(t, "rgb(") && strings.HasSuffix(t, ")") {
		return parseRGBFunc(t[len("rgb("):len(t)-1], false)
	}
	if strings.HasPrefix(t, "rgba(") && strings.HasSuffix(t, ")") {
		return parseRGBFunc(t[len("rgba("):len(t)-1], true)
	}
	if strings.HasPrefix(t, "hsl(") && strings.HasSuffix(t, ")") {
		return parseHSLFunc(t[len("hsl("):len(t)-1], false)
	}
	if strings.HasPrefix(t, "hsla(") && strings.HasSuffix(t, ")") {
		return parseHSLFunc(t[len("hsla("):len(t)-1], true)
	}
	return Color{}, false
}

func parseHexColor(h string) (Color, bool) {
	for i := 0; i < len(h); i++ {
		if !isHex(h[i]) {
			return Color{}, false
		}
	}
	expand := func(c byte) uint8 {
		v := hexVal(c)
		return v<<4 | v
	}
	byteAt := func(a, b byte) uint8 { return hexVal(a)<<4 | hexVal(b) }
	switch len(h) {
	case 3:
		return Color{expand(h[0]), expand(h[1]), expand(h[2]), 255, true}, true
	case 4:
		return Color{expand(h[0]), expand(h[1]), expand(h[2]), expand(h[3]), true}, true
	case 6:
		return Color{byteAt(h[0], h[1]), byteAt(h[2], h[3]), byteAt(h[4], h[5]), 255, true}, true
	case 8:
		return Color{byteAt(h[0], h[1]), byteAt(h[2], h[3]), byteAt(h[4], h[5]), byteAt(h[6], h[7]), true}, true
	}
	return Color{}, false
}

func isHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func hexVal(c byte) uint8 {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

func splitColorArgs(s string) []string {
	if strings.Contains(s, ",") {
		parts := strings.Split(s, ",")
		for i := range parts {
			parts[i] = strings.TrimSpace(parts[i])
		}
		return parts
	}
	return strings.Fields(s)
}

func parseChannel(s string) (uint8, bool) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		v, ok := parseFloat(strings.TrimSuffix(s, "%"))
		if !ok {
			return 0, false
		}
		return clampByte(v * 255 / 100), true
	}
	v, ok := parseFloat(s)
	if !ok {
		return 0, false
	}
	return clampByte(v), true
}

func parseAlpha(s string) (uint8, bool) {
	s = strings.TrimSpace(s)
	if strings.HasSuffix(s, "%") {
		v, ok := parseFloat(strings.TrimSuffix(s, "%"))
		if !ok {
			return 0, false
		}
		return clampByte(v * 255 / 100), true
	}
	v, ok := parseFloat(s)
	if !ok {
		return 0, false
	}
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	return clampByte(v * 255), true
}

func clampByte(v float32) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func parseRGBFunc(body string, alpha bool) (Color, bool) {
	args := splitColorArgs(body)
	if len(args) != 3 && !(alpha && len(args) == 4) {
		return Color{}, false
	}
	r, ok1 := parseChannel(args[0])
	g, ok2 := parseChannel(args[1])
	b, ok3 := parseChannel(args[2])
	if !ok1 || !ok2 || !ok3 {
		return Color{}, false
	}
	a := uint8(255)
	if len(args) == 4 {
		av, ok := parseAlpha(args[3])
		if !ok {
			return Color{}, false
		}
		a = av
	}
	return Color{r, g, b, a, true}, true
}

func parseHSLFunc(body string, alpha bool) (Color, bool) {
	args := splitColorArgs(body)
	if len(args) != 3 && !(alpha && len(args) == 4) {
		return Color{}, false
	}
	h, ok := parseFloat(strings.TrimSuffix(strings.TrimSpace(args[0]), "deg"))
	if !ok {
		return Color{}, false
	}
	sat, ok := parsePercent(args[1])
	if !ok {
		return Color{}, false
	}
	light, ok := parsePercent(args[2])
	if !ok {
		return Color{}, false
	}
	a := uint8(255)
	if len(args) == 4 {
		av, ok := parseAlpha(args[3])
		if !ok {
			return Color{}, false
		}
		a = av
	}
	h = float32(math.Mod(float64(h), 360))
	if h < 0 {
		h += 360
	}
	r, g, b := hslToRGB(h, sat, light)
	return Color{clampByte(r * 255), clampByte(g * 255), clampByte(b * 255), a, true}, true
}

func parsePercent(s string) (float32, bool) {
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, "%") {
		return 0, false
	}
	v, ok := parseFloat(strings.TrimSuffix(s, "%"))
	if !ok {
		return 0, false
	}
	if v < 0 {
		v = 0
	}
	if v > 100 {
		v = 100
	}
	return v / 100, true
}

func hslToRGB(h, s, l float32) (float32, float32, float32) {
	c := (1 - float32(math.Abs(float64(2*l-1)))) * s
	x := c * (1 - float32(math.Abs(math.Mod(float64(h/60), 2)-1)))
	m := l - c/2
	var r, g, b float32
	switch {
	case h < 60:
		r, g, b = c, x, 0
	case h < 120:
		r, g, b = x, c, 0
	case h < 180:
		r, g, b = 0, c, x
	case h < 240:
		r, g, b = 0, x, c
	case h < 300:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}

// unsafeValue rejects values that could execute code or load external
// resources. None of the supported CSS properties needs them.
func unsafeValue(v string) bool {
	l := strings.ToLower(v)
	for _, bad := range []string{"expression(", "javascript:", "vbscript:", "url(", "@import", "-moz-binding", "behavior:"} {
		if strings.Contains(l, bad) {
			return true
		}
	}
	return false
}

func parseNumber(s string) (float32, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 32)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, false
	}
	return float32(v), true
}
