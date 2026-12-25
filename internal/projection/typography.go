package projection

import "github.com/gelinpolin/paper/internal/htmlcss"

// HeadingFontSizeFor is the body-line font size in DIPs for a heading level,
// scaled above the document body size body. Inline CSS relative units inside
// a heading resolve against the same base, and the shell uses it for heading
// line styles.
func HeadingFontSizeFor(body float32, level int) float32 {
	if body <= 0 {
		body = htmlcss.DefaultFontSize
	}
	switch level {
	case 1:
		return body * 2
	case 2:
		return body * 1.75
	case 3:
		return body * 1.5
	case 4:
		return body * 1.3125
	case 5:
		return body * 1.125
	default:
		return body
	}
}

// HeadingFontSize is the body-line font size in DIPs for a heading level at
// the default document body size, matching the shell's document typography.
// It lets relative CSS units (em, percentage) inside inline HTML resolve
// against the heading context.
func HeadingFontSize(level int) float32 {
	return HeadingFontSizeFor(htmlcss.DefaultFontSize, level)
}
