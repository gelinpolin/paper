package shell

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// imageViewerState is the modal image viewer's derived view state. It holds
// only a snapshot of the image media and zoom/pan offsets: opening, zooming,
// fitting, panning and closing never read or write the Markdown source, the
// editor selection or its undo history.
type imageViewerState struct {
	docPath string
	src     string
	alt     string
	title   string
	media   imageMedia
	motion  diagramMotion
	// stage is measured after layout so Fit uses the real dialog canvas.
	stage ui.Element
	// epoch invalidates the zoom percentage and image transform bindings
	// without rebuilding the dialog or touching the editor.
	epoch *ui.Signal[uint64]
}

// imageViewerLabel is the accessible name for the image and dialog title.
func (a *App) imageViewerLabel(alt string) string {
	alt = strings.TrimSpace(alt)
	if alt == "" {
		return a.t("Image")
	}
	return alt
}

// tinyImageViewerHideSide is the display-size threshold below which the
// overlay viewer button is hidden: a button at the corner of a picture under
// 20 DIP on either side would cover the picture center and break click-to-
// reveal / linked-image clicks. Such icons keep their original center-click
// behavior and have no viewer button.
const tinyImageViewerHideSide float32 = 20

// imageViewerControl overlays a small, explicit button at a ready block or
// floated picture's top-right corner. The picture itself remains
// non-interactive so clicking it still falls through to reveal source or open
// a link; only the button opens the viewer. Activation is by pointer click or
// assistive-technology press action: the editor owns Tab/Enter/Space while
// editing, so there is no usable keyboard focus/Enter path or global shortcut.
func (a *App) imageViewerControl(docPath, src, alt, title string, media imageMedia, displayW, displayH float32) {
	if !media.ready() || displayW < tinyImageViewerHideSide || displayH < tinyImageViewerHideSide {
		return
	}
	name := a.tf("Open image viewer: %s", a.imageViewerLabel(alt))
	ui.Box().Style(s.Of(imageViewerBlockButtonStyle, s.Position(s.Absolute), s.Right(0), s.Top(0))).
		Role(ui.RoleButton).Label(name).Tooltip(name).KeepFocus().
		OnClick(func() {
			a.openImageViewer(docPath, src, alt, title, media)
		}).Children(func() {
		ui.Text("⤢").Style(imageViewerBlockControlText)
	})
}

// openImageViewer opens the modal viewer for a ready image. The media is
// captured from the loader's cache; the viewer never touches the document.
func (a *App) openImageViewer(docPath, src, alt, title string, media imageMedia) {
	if !media.ready() {
		return
	}
	st := &a.imageViewer
	*st = imageViewerState{
		docPath: docPath,
		src:     src,
		alt:     alt, // raw source alt; the default label is localized at render
		title:   title,
		media:   media,
		epoch:   ui.NewSignal[uint64](0),
	}
	maxW, maxH := a.imageViewerBudget()
	m := newDiagramMotion()
	m.vw, m.vh = maxW, maxH
	if w, h := media.size(); w > 0 && h > 0 {
		if fw, fh := diagramFitFull(w, h, maxW, maxH); fw > 0 && fh > 0 {
			m.iw, m.ih = fw, fh
		}
	}
	st.motion = m
	a.bumpImageViewer()
	a.imageViewerOpen.Set(true)
}

func (a *App) bumpImageViewer() {
	if st := &a.imageViewer; st.epoch != nil {
		st.epoch.Set(st.epoch.Peek() + 1)
	}
}

// imageViewerBudget is the canvas Fit may use: the measured stage while the
// dialog is laid out, else a conservative window budget for the dialog panel.
func (a *App) imageViewerBudget() (float32, float32) {
	if b := a.imageViewer.stage.Bounds(); b.W >= 120 && b.H >= 80 {
		return b.W, b.H
	}
	maxW, maxH := float32(0), float32(0)
	if a.ctx != nil {
		size := a.ctx.Size().Peek()
		maxW = size.Width*0.96 - 24
		maxH = size.Height*0.94 - 80
	}
	if maxW < 120 || maxH < 80 {
		size := a.editor.Size().Peek()
		maxW, maxH = size.Width-48, size.Height-96
	}
	if maxW < 120 {
		maxW = 120
	}
	if maxH < 80 {
		maxH = 80
	}
	return maxW, maxH
}

func (a *App) refitImageViewer(m *diagramMotion) {
	st := &a.imageViewer
	if !st.media.ready() {
		return
	}
	maxW, maxH := m.vw, m.vh
	if maxW < 120 || maxH < 80 {
		maxW, maxH = a.imageViewerBudget()
	}
	if w, h := st.media.size(); w > 0 && h > 0 {
		if fw, fh := diagramFitFull(w, h, maxW, maxH); fw > 0 && fh > 0 {
			m.iw, m.ih = fw, fh
		}
	}
}

// imageViewerStageResized follows the laid-out stage while the viewer is
// open. At Fit zoom (1) it recomputes the fitted base and centers the
// picture; while zoomed it keeps the zoom and clamps the pan to the new
// viewport. A changed base or clamped pan bumps the epoch so the picture and
// percentage redraw. View state only: source, selection and undo never change.
func (a *App) imageViewerStageResized(st *imageViewerState, w, h float32) {
	if w <= 0 || h <= 0 || st == nil {
		return
	}
	m := &st.motion
	if m.vw == w && m.vh == h {
		return
	}
	oldIW, oldIH := m.iw, m.ih
	oldPanX, oldPanY := m.panX, m.panY
	m.vw, m.vh = w, h
	if m.zoom <= 1.001 {
		a.refitImageViewer(m)
	}
	m.clamp()
	if m.iw != oldIW || m.ih != oldIH || m.panX != oldPanX || m.panY != oldPanY {
		a.bumpImageViewer()
	}
}

// watchImageViewerStage observes the stage's laid-out size signal so a window
// resize re-measures and (at Fit) re-fits the picture without a gesture.
func (a *App) watchImageViewerStage(st *imageViewerState, stage ui.Element) {
	size := stage.Size()
	ui.Effect(func() {
		s := size.Get()
		if &a.imageViewer != st || a.imageViewerOpen == nil || !a.imageViewerOpen.Peek() {
			return
		}
		a.imageViewerStageResized(st, s.Width, s.Height)
	})
}

// measureImageViewer updates the motion's viewport from the laid-out stage
// and re-fits the base size when the dialog resized.
func (a *App) measureImageViewer(m *diagramMotion) {
	st := &a.imageViewer
	if b := st.stage.Bounds(); b.W > 0 && b.H > 0 {
		if m.vw != b.W || m.vh != b.H {
			m.vw, m.vh = b.W, b.H
			a.refitImageViewer(m)
		}
		m.clamp()
	}
}

func (a *App) imageViewerZoom(m *diagramMotion, factor float32) {
	a.measureImageViewer(m)
	m.zoomBy(factor)
	a.bumpImageViewer()
}

func (a *App) imageViewerZoomAt(m *diagramMotion, factor, x, y float32) {
	a.measureImageViewer(m)
	m.zoomAt(factor, x, y)
	a.bumpImageViewer()
}

func (a *App) imageViewerPan(m *diagramMotion, dx, dy float32) {
	a.measureImageViewer(m)
	if m.panBy(dx, dy) {
		a.bumpImageViewer()
	}
}

// imageViewerReset restores the fit view: zoom 1, centered, based on the
// current stage size. It is the viewer's Fit/Reset control.
func (a *App) imageViewerReset(m *diagramMotion) {
	a.measureImageViewer(m)
	a.refitImageViewer(m)
	m.zoom = 1
	m.panX, m.panY = 0, 0
	m.clamp()
	a.bumpImageViewer()
}

// imageViewerToggleZoom switches a double-click between the fit view and 2x at
// the double-clicked point.
func (a *App) imageViewerToggleZoom(m *diagramMotion, x, y float32) {
	a.measureImageViewer(m)
	if m.zoom > 1.001 {
		a.imageViewerReset(m)
		return
	}
	m.zoomAt(2, x, y)
	a.bumpImageViewer()
}

// imageViewerKey runs the viewer's keyboard gestures while its viewport has
// focus. It never edits the document.
func (a *App) imageViewerKey(m *diagramMotion, k ui.KeyEvent) bool {
	switch {
	case k.Key == ui.KeyEqual && (k.Mods == 0 || k.Mods == ui.Shift):
		a.imageViewerZoom(m, diagramZoomStep)
	case k.Key == ui.KeyMinus && k.Mods == 0:
		a.imageViewerZoom(m, 1/diagramZoomStep)
	case k.Key == ui.Key0 && k.Mods == 0:
		a.imageViewerReset(m)
	case k.Key == ui.KeyLeft && k.Mods == 0:
		a.imageViewerPan(m, diagramPanStep, 0)
	case k.Key == ui.KeyRight && k.Mods == 0:
		a.imageViewerPan(m, -diagramPanStep, 0)
	case k.Key == ui.KeyUp && k.Mods == 0:
		a.imageViewerPan(m, 0, diagramPanStep)
	case k.Key == ui.KeyDown && k.Mods == 0:
		a.imageViewerPan(m, 0, -diagramPanStep)
	default:
		return false
	}
	return true
}

// imageViewerRaster returns the layout size and residual pose scale for the
// viewer picture at the current zoom. SVGs re-rasterize with their layout
// size until MyGo's raster cap; bitmaps simply lay out at the zoomed size.
func (a *App) imageViewerRaster(m *diagramMotion, svg bool) (w, h, poseScale float32) {
	if svg {
		return diagramImageRaster(m.zoom, m.iw, m.ih, a.diagramRasterScale())
	}
	return m.iw * m.zoom, m.ih * m.zoom, 1
}

// drawImageViewer builds the modal viewer each time it opens: a header with
// zoom/Fit/Close and a clipped, pannable stage. Keyboard +/-/0 and arrows work
// while the picture viewport has focus; Escape and a backdrop click close the
// dialog through MyGo's modal behavior.
func (a *App) drawImageViewer(backdrop, panel ui.Element) {
	st := &a.imageViewer
	if !st.media.ready() || st.epoch == nil {
		return
	}
	m := &st.motion
	m.clamp()
	backdrop.Style(imageViewerBackdrop)
	panel.Label(a.t("Image viewer")).Style(imageViewerPanel)
	panel.Children(func() {
		ui.Row().Style(imageViewerHeader).Children(func() {
			ui.Text(a.imageViewerLabel(st.alt)).Style(imageViewerTitle)
			if title := strings.TrimSpace(st.title); title != "" {
				ui.Text(title).Style(imageViewerSubtitle)
			}
			ui.Box().Style(s.Of(s.Grow(1)))
			ui.Text(func() string {
				st.epoch.Get()
				return zoomPercent(m.zoom)
			}).Style(imageViewerStatus)
			a.imageViewerControlButton(a.t("Zoom out image"), "−", func() {
				a.imageViewerZoom(m, 1/diagramZoomStep)
			})
			a.imageViewerControlButton(a.t("Zoom in image"), "+", func() {
				a.imageViewerZoom(m, diagramZoomStep)
			})
			a.imageViewerControlButton(a.t("Reset image zoom to fit"), a.t("Fit"), func() {
				a.imageViewerReset(m)
			})
			a.imageViewerControlButton(a.t("Close image viewer"), a.t("Close"), func() {
				a.imageViewerOpen.Set(false)
			})
		})
		stage := ui.Box().Style(imageViewerStage)
		st.stage = stage
		a.watchImageViewerStage(st, stage)
		stage.Children(func() {
			a.imageViewerStageContent(st)
		})
	})
}

func (a *App) imageViewerControlButton(name, text string, fn func()) {
	ui.Box().Style(imageViewerButtonStyle).Role(ui.RoleButton).Label(name).
		Tooltip(name).Focusable().KeepFocus().OnClick(fn).Children(func() {
		ui.Text(text).Style(imageViewerControlText)
	})
}

// imageViewerStageContent builds the clipped picture surface. It consumes a
// drag to pan, a double-click to toggle 2x/Fit, Ctrl/Cmd+wheel or pinch to
// zoom around the pointer and a plain wheel to pan. View operations only
// update the viewer's derived motion.
func (a *App) imageViewerStageContent(st *imageViewerState) {
	m := &st.motion
	svg := st.media.svg != nil
	viewport := ui.Box().Style(imageViewerViewport).Role(ui.RoleImage).Label(a.imageViewerLabel(st.alt)).
		Focusable().AutoFocus().
		OnKey(func(k ui.KeyEvent) bool { return a.imageViewerKey(m, k) })
	var dragging, moved bool
	var start ui.Point
	var startPanX, startPanY float32
	var clicks int
	viewport.OnPointer(func(ev ui.PointerEvent) {
		a.measureImageViewer(m)
		if ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.PointerPress:
			dragging, moved = true, false
			clicks = ev.Clicks
			start = ev.Window
			startPanX, startPanY = m.panX, m.panY
		case ui.PointerMove:
			if !dragging {
				return
			}
			dx, dy := ev.Window.X-start.X, ev.Window.Y-start.Y
			if !moved && dx*dx+dy*dy > 9 {
				moved = true
			}
			if !moved {
				return
			}
			bx, by := m.panX, m.panY
			m.panX, m.panY = startPanX+dx, startPanY+dy
			m.clamp()
			if m.panX != bx || m.panY != by {
				a.bumpImageViewer()
			}
		case ui.PointerRelease:
			if !dragging {
				return
			}
			dragging = false
			if !moved && clicks >= 2 {
				a.imageViewerToggleZoom(m, ev.X, ev.Y)
			}
			moved = false
			clicks = 0
		case ui.PointerCancel:
			dragging, moved = false, false
			clicks = 0
		}
	})
	viewport.OnScroll(func(ev ui.ScrollEvent) bool {
		dx, dy := ev.Distance()
		a.measureImageViewer(m)
		if ev.Mods&(ui.Ctrl|ui.Cmd) != 0 {
			if dy == 0 {
				return true
			}
			if dy < 0 {
				a.imageViewerZoomAt(m, diagramZoomStep, ev.X, ev.Y)
			} else {
				a.imageViewerZoomAt(m, 1/diagramZoomStep, ev.X, ev.Y)
			}
			return true
		}
		if ev.Mods&ui.Shift != 0 && dx == 0 {
			dx, dy = dy, 0
		}
		if dx != 0 || dy != 0 {
			a.imageViewerPan(m, -dx, -dy)
			return true
		}
		return false
	})
	viewport.OnPinch(func(pn ui.Pinch) {
		if pn.Scale == 0 || pn.Scale == 1 {
			return
		}
		a.imageViewerZoomAt(m, pn.Scale, pn.X, pn.Y)
	})
	viewport.Children(func() {
		st.media.element().Fit(ui.FillBox).Style(s.Of(
			s.Width(func() float32 {
				st.epoch.Get()
				w, _, _ := a.imageViewerRaster(m, svg)
				return w
			}),
			s.Height(func() float32 {
				st.epoch.Get()
				_, h, _ := a.imageViewerRaster(m, svg)
				return h
			}),
			s.Pose(func() s.Transform {
				st.epoch.Get()
				_, _, residual := a.imageViewerRaster(m, svg)
				return s.Transform{X: m.panX, Y: m.panY, Scale: residual}
			}),
		))
	})
}

var (
	imageViewerBackdrop = s.Of(
		s.Background(s.RGBA(0, 0, 0, 0.55)),
		ui.Animate(overlayTransition),
		s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0)),
	)
	imageViewerPanel = s.Of(
		s.Width(s.Percent(96)), s.Height(s.Percent(94)), s.Padding(12),
		s.Direction(s.Vertical), s.Gap(8), s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(10),
		ui.Animate(overlayTransition),
		s.Enter(s.Opacity(0), s.Scale(0.98)), s.Exit(s.Opacity(0), s.Scale(0.98)),
	)
	imageViewerHeader   = s.Of(s.Width(s.Fill), s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6))
	imageViewerTitle    = s.Of(s.FontSize(13), s.FontWeight(s.Bold), s.SingleLine(true))
	imageViewerSubtitle = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	imageViewerStatus   = s.Of(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
	imageViewerStage    = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0), s.Grow(1),
		s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface), s.Radius(6))
	imageViewerViewport = s.Of(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative),
		s.Overflow(s.Clip), s.Direction(s.Horizontal), s.Align(s.Center), s.Justify(s.Center),
		s.Cursor(s.CursorGrab))
	imageViewerButtonStyle = s.Of(s.FontSize(11), s.Padding(1, 5), s.Radius(4),
		s.Cursor(s.CursorPointer), s.TextColor(s.Palette.Text), s.Background(s.Palette.Surface),
		s.Hover(s.Background(s.Palette.SurfaceHover)), ui.Animate(quickTransition))
	// The block-image overlay button stays compact and flush at the picture's
	// top-right so the picture center remains clickable for reveal/link clicks
	// even on small images.
	imageViewerBlockButtonStyle = s.Of(s.FontSize(9), s.Padding(0, 1), s.Radius(3),
		s.Cursor(s.CursorPointer), s.TextColor(s.Palette.Text), s.Background(s.Palette.Background),
		s.Hover(s.Background(s.Palette.SurfaceHover)), ui.Animate(quickTransition))
	imageViewerBlockControlText = s.Of(s.FontSize(9), s.TextColor(s.Palette.Text))
	imageViewerControlText      = s.Of(s.FontSize(11), s.TextColor(s.Palette.Text))
)
