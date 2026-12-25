package shell

import (
	stdmath "math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/projection"
)

const (
	// editorLineHeight is MyGo ui/editor's default line-height multiple
	// (State.LineHeight left at zero): a normal row is
	// documentFontSize*1.5 = 24 DIPs high.
	editorLineHeight = 1.5
	// inlineImageRowHeight is a normal row's height in DIPs. MyGo places an
	// inline replacement element one row high, so an inline image is capped
	// to the row height (headings have taller rows).
	inlineImageRowHeight float32 = documentFontSize * editorLineHeight
	// Inline alt-text chip geometry, all DIPs. The chip stays inside one row.
	inlineImageChipPadX             = 6
	inlineImageChipHeight   float32 = 20
	inlineImageChipFontSize float32 = documentFontSize - 2
	inlineImageChipMaxWidth float32 = 240
)

// inlineRowHeight is the row height of an editor line: a heading's own
// font-scaled row, or the editor default. It mirrors MyGo view.setStyle's
// round(font.Size*LineHeight) so an inline image never exceeds its row.
func inlineRowHeight(headingLevel int) float32 {
	return inlineRowHeightFor(documentFontSize, headingLevel)
}

// inlineRowHeightFor is inlineRowHeight for a document body size body.
func inlineRowHeightFor(body float32, headingLevel int) float32 {
	size := body
	if size <= 0 {
		size = documentFontSize
	}
	if headingLevel > 0 {
		size = headingSizeFor(size, headingLevel)
	}
	return float32(stdmath.Round(float64(size * editorLineHeight)))
}

func (a *App) inlineRowHeight(headingLevel int) float32 {
	return inlineRowHeightFor(a.bodyFontSize(), headingLevel)
}

// inlineImageChipFontSizeFor scales the alt chip's text with the body size.
func inlineImageChipFontSizeFor(body float32) float32 {
	if body <= 0 {
		body = documentFontSize
	}
	return max(body-2, 8)
}

// inlineImageChipHeightFor keeps the alt chip at least a comfortable target
// row high and tall enough for its text as the body size grows.
func inlineImageChipHeightFor(body float32) float32 {
	return max(inlineImageChipHeight, inlineImageChipFontSizeFor(body)+6)
}

// inlineImageDisplaySize fits a natural picture inside rowH and base (the
// editor column), preserving its aspect ratio and keeping the natural size
// when it already fits. Explicit width, height and max-width from a raw HTML
// <img> are maximums, never enlargement; percentages resolve against base.
func inlineImageDisplaySize(naturalW, naturalH float32, width, height, maxWidth htmlcss.Length, base, rowH float32) (float32, float32) {
	if naturalW <= 0 || naturalH <= 0 || rowH <= 0 {
		return 0, 0
	}
	if base <= 0 {
		base = imageMaxWidth
	}
	scale := float32(1)
	if v, ok := htmlcss.ResolvePx(width, base); ok && v > 0 {
		scale = min(scale, v/naturalW)
	}
	if v, ok := htmlcss.ResolvePx(maxWidth, base); ok && v > 0 {
		scale = min(scale, v/naturalW)
	}
	if v, ok := htmlcss.ResolvePx(height, base); ok && v > 0 {
		scale = min(scale, v/naturalH)
	}
	scale = min(scale, base/naturalW)
	scale = min(scale, rowH/naturalH)
	if scale <= 0 {
		return 0, 0
	}
	return naturalW * scale, naturalH * scale
}

// inlineImagePlaceholderWidth measures a one-line alt chip wide enough for
// its text, bounded so an unusually long alt does not span the document.
func (a *App) inlineImagePlaceholderWidth(alt string) float32 {
	family := ""
	if a.ctx != nil {
		family = ui.Untrack(func() string { return a.ctx.Theme().Font })
	}
	body := a.bodyFontSize()
	width := scriptTextWidth(alt, family, inlineImageChipFontSizeFor(body)) + 2*inlineImageChipPadX + 4
	if rowH := a.inlineRowHeight(0); width < rowH {
		width = rowH
	}
	limit := a.imageMaxColumn()
	if limit <= 0 || limit > inlineImageChipMaxWidth {
		limit = inlineImageChipMaxWidth
	}
	if width > limit {
		width = limit
	}
	return width
}

var (
	// inlineImageRowStyle centers the picture or chip within the one-row
	// replacement element MyGo places.
	inlineImageRowStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center))
	// inlineImageChipStyle is the readable alt fallback while loading or
	// when the image cannot be shown: a small muted bordered chip.
	inlineImageChipStyle = s.Of(s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Padding(0, inlineImageChipPadX), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(4))
	inlineImageChipTextStyle = s.Of(s.FontSize(inlineImageChipFontSize), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
)

// imageInlineReplacement builds the measured one-row inline object for an
// image in running text, a heading, list item, quote, emphasis or link. It
// reads only the shared image loader's cache (no UI-thread I/O); a ready
// bitmap is sized to the row height preserving aspect ratio, and a loading,
// missing, remote or unsupported destination shows an alt chip. A linked
// image is interactive and opens its destination; a plain image lets presses
// fall through to the text and caret.
func (a *App) imageInlineReplacement(ii projection.ImageInline, rowH float32) editor.Replacement {
	bitmap, status := a.images.bitmap(a.doc.Path(), ii.Src)
	alt := strings.TrimSpace(ii.Alt)
	if alt == "" {
		alt = "Image"
	}
	title := strings.TrimSpace(ii.Title)
	link := strings.TrimSpace(ii.Link)
	interactive := link != ""
	if status == imageReady && bitmap != nil {
		if bw, bh := bitmap.Size(); bw > 0 && bh > 0 {
			w, h := inlineImageDisplaySize(float32(bw), float32(bh),
				ii.Width, ii.Height, ii.MaxWidth, a.imageMaxColumn(), rowH)
			if w > 0 && h > 0 {
				return editor.Replacement{
					Start: ii.Start, End: ii.End, Width: w, Label: alt, Interactive: interactive,
					Content: func(e ui.Element, _ editor.Replacement) {
						e.Style(inlineImageRowStyle).Children(func() {
							box := ui.Box().Style(s.Of(s.Width(w), s.Height(h)))
							if title != "" {
								box = box.Tooltip(title)
							}
							if link != "" {
								box = box.Style(s.Of(s.Width(w), s.Height(h), s.Cursor(s.CursorPointer)))
								box = box.OnClick(func() { a.openURL(link) })
							}
							box.Children(func() {
								ui.Image(bitmap).Fit(ui.FillBox).Style(s.Of(s.Width(w), s.Height(h)))
							})
						})
					},
				}
			}
		}
	}
	body := a.bodyFontSize()
	chipFont := inlineImageChipFontSizeFor(body)
	chipWidth := a.inlineImagePlaceholderWidth(alt)
	chipHeight := min(rowH-2, inlineImageChipHeightFor(body))
	if chipHeight <= 0 {
		chipHeight = inlineImageChipHeightFor(body)
	}
	return editor.Replacement{
		Start: ii.Start, End: ii.End, Width: chipWidth, Label: alt, Interactive: interactive,
		Content: func(e ui.Element, _ editor.Replacement) {
			e.Style(inlineImageRowStyle).Children(func() {
				style := s.Of(inlineImageChipStyle, s.Width(chipWidth), s.Height(chipHeight))
				chip := ui.Box().Style(style)
				if title != "" {
					chip = chip.Tooltip(title)
				}
				if link != "" {
					chip = chip.Style(s.Of(style, s.Cursor(s.CursorPointer)))
					chip = chip.OnClick(func() { a.openURL(link) })
				}
				chip.Children(func() {
					ui.Text(alt).Style(s.Of(inlineImageChipTextStyle, s.FontSize(chipFont)))
				})
			})
		},
	}
}
