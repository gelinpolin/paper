package projection

// HeadingFontSize is the body-line font size in DIPs for a heading level,
// matching the shell's document typography. It lets relative CSS units (em,
// percentage) inside inline HTML resolve against the heading context.
func HeadingFontSize(level int) float32 {
	switch level {
	case 1:
		return 32
	case 2:
		return 28
	case 3:
		return 24
	case 4:
		return 21
	case 5:
		return 18
	default:
		return 16
	}
}
