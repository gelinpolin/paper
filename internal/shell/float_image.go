package shell

import (
	"math"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/htmlcss"
	"github.com/gelinpolin/paper/internal/projection"
)

const (
	// floatImageGap separates the flowing paragraph from a right-floated
	// picture; floatImageMinText keeps at least this much text width when
	// the picture can be narrowed to fit.
	floatImageGap     float32 = 16
	floatImageMinText float32 = 160
)

var (
	// floatImageRow lays the paragraph on the left and the picture on the
	// right, top-aligned, with the picture's vertical padding matching a
	// normal block image.
	floatImageRow = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal),
		s.Align(s.Start), s.Justify(s.Start), s.Padding(imagePadY, 0))
	floatImagePlaceholder = s.Of(s.Direction(s.Horizontal), s.Align(s.Center),
		s.Justify(s.Center), s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6), s.Padding(0, 8))
)

// floatImagePlaceholderDims estimates the picture's box before its bitmap
// loads from the requested width/height attributes or style. With only one
// side given the box is square, which matches the common icon case and keeps
// the flowing paragraph stable until the natural ratio is known.
func floatImagePlaceholderDims(img projection.Image, column float32) (float32, float32) {
	var w, h float32
	if img.Width.IsSet() && !img.Width.IsAuto() {
		if px, ok := htmlcss.ResolvePx(img.Width, column); ok && px > 0 {
			w = px
		}
	}
	if img.Height.IsSet() && !img.Height.IsAuto() {
		if px, ok := htmlcss.ResolvePx(img.Height, column); ok && px > 0 {
			h = px
		}
	}
	if img.MaxWidth.IsSet() && !img.MaxWidth.IsAuto() {
		if px, ok := htmlcss.ResolvePx(img.MaxWidth, column); ok && px > 0 && (w <= 0 || px < w) {
			w = px
		}
	}
	switch {
	case w <= 0 && h <= 0:
		return 96, 96
	case w <= 0:
		w = h
	case h <= 0:
		h = w
	}
	return w, h
}

// floatParagraphText turns a paragraph's source lines into display text:
// soft line breaks become spaces, hard breaks (two trailing spaces or a
// backslash) become newlines, and surrounding whitespace is trimmed. The
// Markdown source itself is never changed.
func floatParagraphText(raw string) string {
	raw = strings.ReplaceAll(raw, "\r\n", "\n")
	raw = strings.ReplaceAll(raw, "\r", "\n")
	lines := strings.Split(raw, "\n")
	var b strings.Builder
	for i, line := range lines {
		hard := strings.HasSuffix(line, "  ") || strings.HasSuffix(line, "\\")
		if hard {
			line = strings.TrimSuffix(line, "  ")
			line = strings.TrimSuffix(line, "\\")
		}
		if i == 0 {
			line = strings.TrimLeft(line, " \t")
		}
		b.WriteString(line)
		if i < len(lines)-1 {
			if hard {
				b.WriteByte('\n')
			} else {
				b.WriteByte(' ')
			}
		}
	}
	return strings.TrimRight(b.String(), " \t")
}

// floatTextHeight estimates the wrapped paragraph height before the block's
// element is laid out; MyGo measures the real height afterwards.
func (a *App) floatTextHeight(text string, width float32) float32 {
	if width <= 0 {
		width = 600
	}
	family := ""
	if a.ctx != nil {
		family = ui.Untrack(func() string { return a.ctx.Theme().Font })
	}
	body := a.bodyFontSize()
	w := scriptTextWidth(strings.ReplaceAll(text, "\n", " "), family, body)
	lineH := body * editorLineHeight
	lines := int(math.Ceil(float64(w / width)))
	if lines < 1 {
		lines = 1
	}
	return float32(lines) * lineH
}

// floatImageBlock draws a right-aligned raw HTML picture with the following
// paragraph flowing to its left, GitHub-style. It stands in for the hidden
// image line and paragraph lines; clicking the block falls through to the
// hidden source and reveals both. Without a ready bitmap the picture's box
// shows an alt placeholder while the paragraph remains readable; the loader
// refresh re-runs Apply so the natural ratio and height settle.
func (a *App) floatImageBlock(img projection.Image) editor.Block {
	docPath := a.doc.Path()
	media, status := a.images.media(docPath, img.Src)
	rawAlt := strings.TrimSpace(img.Alt)
	alt := rawAlt
	if alt == "" {
		alt = a.t("Image")
	}
	title := strings.TrimSpace(img.Title)
	column := a.imageMaxColumn()
	if column <= 0 {
		column = imageMaxWidth
	}
	ready := status == imageReady && media.ready()
	var dw, dh float32
	if ready {
		if bw, bh := media.size(); bw > 0 && bh > 0 {
			dw, dh = imageDisplaySize(bw, bh,
				img.Width, img.Height, img.MaxWidth, column, imageMaxWidth)
			if dw <= 0 || dh <= 0 {
				dw, dh = imageFitTo(int(bw), int(bh), column)
			}
		}
	}
	if dw <= 0 || dh <= 0 {
		dw, dh = floatImagePlaceholderDims(img, column)
	}
	// Leave room for the paragraph. A narrow window shrinks the picture
	// proportionally; if there is no room at all, the column is too narrow
	// and the picture simply uses what it can.
	maxImgW := column - floatImageGap - floatImageMinText
	if maxImgW < 48 {
		maxImgW = column - floatImageGap
	}
	if maxImgW > 0 && dw > maxImgW {
		dh *= maxImgW / dw
		dw = maxImgW
	}
	if dw < 8 {
		dw = 8
	}
	if dh < 8 {
		dh = 8
	}
	textW := column - dw - floatImageGap
	if textW < 48 {
		textW = 48
	}
	raw := a.doc.Src()[max(0, min(img.TextStart, len(a.doc.Src()))):max(0, min(img.TextEnd, len(a.doc.Src())))]
	text := floatParagraphText(raw)
	spans := cellSpansWithDefsColor(text, a.defsText, documentFontSize, a.linkColor())
	blockH := max(dh, a.floatTextHeight(text, textW)) + 2*imagePadY
	return editor.Block{
		Line:   img.Line,
		Height: blockH,
		Label:  alt,
		Content: func(e ui.Element, _ editor.Block) {
			// A named group keeps the right-side picture's labeled image and
			// viewer button reachable to assistive technology.
			e.Role(ui.RoleGroup).Label(alt)
			e.Style(floatImageRow).Children(func() {
				if len(spans) > 0 {
					ui.RichText(func() { ui.Spans(spans) }).Style(s.Of(s.Width(textW), s.NoShrink(true)))
				} else {
					ui.Box().Style(s.Of(s.Width(textW), s.NoShrink(true)))
				}
				attrs := []s.Attr{s.Width(dw), s.Height(dh), s.MarginLeft(floatImageGap), s.NoShrink(true), s.Position(s.Relative)}
				box := ui.Box().Style(s.Of(attrs...))
				if title != "" {
					box = box.Tooltip(title)
				}
				box.Children(func() {
					if ready {
						media.element().Fit(ui.FillBox).Label(alt).Style(s.Of(s.Width(dw), s.Height(dh)))
						a.imageViewerControl(docPath, img.Src, rawAlt, title, media, dw, dh)
					} else {
						ui.Box().Style(s.Of(floatImagePlaceholder, s.Width(dw), s.Height(dh))).Children(func() {
							ui.Text(alt).Style(imagePlaceholderText)
						})
					}
				})
			})
		},
	}
}
