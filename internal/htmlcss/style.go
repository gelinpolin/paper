// Package htmlcss parses the small HTML fragment and CSS subset used by the
// Markdown preview and computes the resulting styles. It is deliberately
// independent of MyGo UI: it produces data only, so the shell remains the one
// package that maps computed styles onto native widgets.
package htmlcss

import (
	"strings"
)

// DefaultFontSize is the root font size in DIPs when no document size is
// supplied, matching the editor's body size.
const DefaultFontSize = 16

// Color is an sRGB color with straight alpha. Set reports whether the color
// was written: the zero Color is "not set", transparent is an explicit value.
type Color struct {
	R, G, B, A uint8
	Set        bool
}

// Unit is the unit of a CSS length. Em and Rem are resolved to Px during style
// computation; Percent stays relative until the shell knows the box width.
type Unit uint8

const (
	UnitUnset Unit = iota
	UnitAuto
	UnitPx
	UnitPercent
	UnitEm
	UnitRem
)

// Length is a CSS length. UnitUnset means the property was not set.
type Length struct {
	Value float32
	Unit  Unit
}

// Px returns a length in DIPs.
func Px(v float32) Length { return Length{Value: v, Unit: UnitPx} }

// Percent returns a percentage length, v is 0..100.
func Percent(v float32) Length { return Length{Value: v, Unit: UnitPercent} }

// Em returns a length relative to the element's own font size.
func Em(v float32) Length { return Length{Value: v, Unit: UnitEm} }

// Rem returns a length relative to the root font size.
func Rem(v float32) Length { return Length{Value: v, Unit: UnitRem} }

// Auto returns an auto length.
func Auto() Length { return Length{Unit: UnitAuto} }

// IsSet reports whether the length was set.
func (l Length) IsSet() bool { return l.Unit != UnitUnset }

// IsAuto reports whether the length is auto.
func (l Length) IsAuto() bool { return l.Unit == UnitAuto }

// FontStyle is a computed font-style value.
type FontStyle uint8

const (
	FontStyleNormal FontStyle = iota + 1
	FontStyleItalic
	FontStyleOblique
)

// TextDecoration is a bit set of decorations. None is a set value that clears
// decorations inherited from an ancestor.
type TextDecoration uint8

const (
	DecorationNone TextDecoration = 1 << iota
	DecorationUnderline
	DecorationLineThrough
)

// TextAlign is a computed text-align value.
type TextAlign uint8

const (
	TextAlignLeft TextAlign = iota + 1
	TextAlignCenter
	TextAlignRight
	TextAlignJustify
)

// Display is a computed display value.
type Display uint8

const (
	DisplayBlock Display = iota + 1
	DisplayInline
	DisplayInlineBlock
	DisplayFlex
	DisplayNone
)

// FlexDirection is a computed flex-direction value.
type FlexDirection uint8

const (
	FlexRow FlexDirection = iota + 1
	FlexColumn
	FlexRowReverse
	FlexColumnReverse
)

// Justify is a computed justify-content value.
type Justify uint8

const (
	JustifyStart Justify = iota + 1
	JustifyCenter
	JustifyEnd
	JustifySpaceBetween
	JustifySpaceAround
	JustifySpaceEvenly
)

// AlignItems is a computed align-items value.
type AlignItems uint8

const (
	AlignStart AlignItems = iota + 1
	AlignCenter
	AlignEnd
	AlignStretch
	AlignBaseline
)

// BorderStyle is the subset of border styles the native renderer can draw.
type BorderStyle uint8

const (
	BorderUnset BorderStyle = iota
	BorderNone
	BorderSolid
	BorderDashed
)

// Border is a uniform border on all four sides.
type Border struct {
	Width Length
	Color Color
	Style BorderStyle
}

// Edges holds the four sides of a box in CSS order: top, right, bottom, left.
type Edges [4]Length

// Style is a computed style. Its exported fields are read by the shell; the
// set bit mask records which properties were explicitly computed so that
// explicit zero/none values override inherited ones correctly.
type Style struct {
	Color           Color
	FontSize        Length
	FontWeight      int
	FontStyle       FontStyle
	TextDecoration  TextDecoration
	TextAlign       TextAlign
	BackgroundColor Color
	Width           Length
	Height          Length
	MaxWidth        Length
	Margin          Edges
	Padding         Edges
	Border          Border
	BorderRadius    Length
	Display         Display
	FlexDirection   FlexDirection
	JustifyContent  Justify
	AlignItems      AlignItems
	Gap             Length
	FontFamily      string

	set uint64
}

type prop uint8

const (
	propColor prop = iota
	propFontSize
	propFontWeight
	propFontStyle
	propTextDecoration
	propTextAlign
	propBackgroundColor
	propWidth
	propHeight
	propMaxWidth
	propMarginTop
	propMarginRight
	propMarginBottom
	propMarginLeft
	propPaddingTop
	propPaddingRight
	propPaddingBottom
	propPaddingLeft
	propBorderWidth
	propBorderStyle
	propBorderColor
	propBorderRadius
	propDisplay
	propFlexDirection
	propJustifyContent
	propAlignItems
	propGap
	propFontFamily
	propCount
)

func bit(p prop) uint64 { return 1 << p }

func (s *Style) has(p prop) bool { return s.set&bit(p) != 0 }

func (s *Style) mark(p prop) { s.set |= bit(p) }

// Has reports whether a property was computed on this style.
func (s Style) HasColor() bool           { return s.has(propColor) }
func (s Style) HasBackgroundColor() bool { return s.has(propBackgroundColor) }
func (s Style) HasFontSize() bool        { return s.has(propFontSize) }
func (s Style) HasFontWeight() bool      { return s.has(propFontWeight) }
func (s Style) HasFontStyle() bool       { return s.has(propFontStyle) }
func (s Style) HasTextDecoration() bool  { return s.has(propTextDecoration) }
func (s Style) HasTextAlign() bool       { return s.has(propTextAlign) }
func (s Style) HasWidth() bool           { return s.has(propWidth) }
func (s Style) HasHeight() bool          { return s.has(propHeight) }
func (s Style) HasMaxWidth() bool        { return s.has(propMaxWidth) }
func (s Style) HasBorder() bool {
	return s.has(propBorderWidth) || s.has(propBorderStyle) || s.has(propBorderColor)
}
func (s Style) HasBorderRadius() bool { return s.has(propBorderRadius) }
func (s Style) HasGap() bool          { return s.has(propGap) }
func (s Style) HasFontFamily() bool   { return s.has(propFontFamily) }
func (s Style) HasPadding() bool {
	return s.has(propPaddingTop) || s.has(propPaddingRight) ||
		s.has(propPaddingBottom) || s.has(propPaddingLeft)
}
func (s Style) HasMargin() bool {
	return s.has(propMarginTop) || s.has(propMarginRight) ||
		s.has(propMarginBottom) || s.has(propMarginLeft)
}

// inherit copies the properties CSS inherits by default from parent.
func (s *Style) inherit(parent Style) {
	if parent.has(propColor) && parent.Color.Set {
		s.Color = parent.Color
		s.mark(propColor)
	}
	if parent.has(propFontSize) && parent.FontSize.IsSet() {
		s.FontSize = parent.FontSize
		s.mark(propFontSize)
	}
	if parent.has(propFontWeight) {
		s.FontWeight = parent.FontWeight
		s.mark(propFontWeight)
	}
	if parent.has(propFontStyle) {
		s.FontStyle = parent.FontStyle
		s.mark(propFontStyle)
	}
	if parent.has(propTextDecoration) {
		s.TextDecoration = parent.TextDecoration
		s.mark(propTextDecoration)
	}
	if parent.has(propTextAlign) {
		s.TextAlign = parent.TextAlign
		s.mark(propTextAlign)
	}
	if parent.has(propFontFamily) && parent.FontFamily != "" {
		s.FontFamily = parent.FontFamily
		s.mark(propFontFamily)
	}
}

// resolveFontSize converts a raw font-size declaration to an absolute px size.
func resolveFontSize(l Length, parent, root float32) float32 {
	switch l.Unit {
	case UnitPx:
		if l.Value < 0 {
			return parent
		}
		return l.Value
	case UnitPercent:
		return parent * l.Value / 100
	case UnitEm:
		return parent * l.Value
	case UnitRem:
		return root * l.Value
	default:
		return parent
	}
}

// resolveLengths converts em/rem lengths to px now that the element's font size
// is known. Percent and auto are left for the shell.
func resolveLengths(s *Style, fontSize, root float32) {
	resolve := func(l *Length) {
		switch l.Unit {
		case UnitEm:
			l.Value *= fontSize
			l.Unit = UnitPx
		case UnitRem:
			l.Value *= root
			l.Unit = UnitPx
		}
	}
	if s.has(propWidth) {
		resolve(&s.Width)
	}
	if s.has(propHeight) {
		resolve(&s.Height)
	}
	if s.has(propMaxWidth) {
		resolve(&s.MaxWidth)
	}
	if s.has(propBorderRadius) {
		resolve(&s.BorderRadius)
	}
	if s.has(propGap) {
		resolve(&s.Gap)
	}
	if s.has(propBorderWidth) {
		resolve(&s.Border.Width)
	}
	for i := 0; i < 4; i++ {
		resolve(&s.Margin[i])
		resolve(&s.Padding[i])
	}
}

// ResolvePx returns a computed length in DIPs. Percent lengths use base when
// base > 0. Auto and unset report false.
func ResolvePx(l Length, base float32) (float32, bool) {
	switch l.Unit {
	case UnitPx:
		return l.Value, true
	case UnitPercent:
		if base <= 0 {
			return 0, false
		}
		return base * l.Value / 100, true
	default:
		return 0, false
	}
}

// parseLength parses a CSS length token.
func parseLength(s string, allowAuto, allowPercent, allowNegative bool) (Length, bool) {
	t := strings.ToLower(strings.TrimSpace(s))
	if t == "" {
		return Length{}, false
	}
	if t == "auto" {
		if allowAuto {
			return Auto(), true
		}
		return Length{}, false
	}
	unit := UnitPx
	number := t
	switch {
	case strings.HasSuffix(t, "rem"):
		unit, number = UnitRem, strings.TrimSuffix(t, "rem")
	case strings.HasSuffix(t, "em"):
		unit, number = UnitEm, strings.TrimSuffix(t, "em")
	case strings.HasSuffix(t, "px"):
		unit, number = UnitPx, strings.TrimSuffix(t, "px")
	case strings.HasSuffix(t, "%"):
		if !allowPercent {
			return Length{}, false
		}
		unit, number = UnitPercent, strings.TrimSuffix(t, "%")
	default:
		// CSS allows a bare zero, but no other unitless length.
		if t == "0" || t == "+0" || t == "-0" {
			return Px(0), true
		}
		return Length{}, false
	}
	v, ok := parseFloat(number)
	if !ok {
		return Length{}, false
	}
	if v < 0 && !allowNegative {
		return Length{}, false
	}
	return Length{Value: v, Unit: unit}, true
}

func parseFloat(s string) (float32, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, false
	}
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	digits := 0
	dot := false
	for ; i < len(s); i++ {
		c := s[i]
		if c >= '0' && c <= '9' {
			digits++
			continue
		}
		if c == '.' && !dot {
			dot = true
			continue
		}
		return 0, false
	}
	if digits == 0 {
		return 0, false
	}
	var v float64
	var frac, div float64 = 0, 1
	neg := false
	j := 0
	if s[j] == '+' || s[j] == '-' {
		neg = s[j] == '-'
		j++
	}
	seenDot := false
	for ; j < len(s); j++ {
		c := s[j]
		if c == '.' {
			seenDot = true
			continue
		}
		if !seenDot {
			v = v*10 + float64(c-'0')
		} else {
			div *= 10
			frac += float64(c-'0') / div
		}
	}
	v += frac
	if neg {
		v = -v
	}
	return float32(v), true
}

// parseLengths parses a CSS 1-4 value shorthand.
func parseLengths(s string, allowAuto, allowPercent, allowNegative bool) (Edges, bool) {
	fields := strings.Fields(s)
	if len(fields) < 1 || len(fields) > 4 {
		return Edges{}, false
	}
	var v [4]Length
	for i, f := range fields {
		l, ok := parseLength(f, allowAuto, allowPercent, allowNegative)
		if !ok {
			return Edges{}, false
		}
		v[i] = l
	}
	switch len(fields) {
	case 1:
		return Edges{v[0], v[0], v[0], v[0]}, true
	case 2:
		return Edges{v[0], v[1], v[0], v[1]}, true
	case 3:
		return Edges{v[0], v[1], v[2], v[1]}, true
	default:
		return Edges{v[0], v[1], v[2], v[3]}, true
	}
}
