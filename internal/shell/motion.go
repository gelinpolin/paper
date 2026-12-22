package shell

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Motion tokens. These are presentation-only derived state: animation never
// edits Markdown, selections, undo or layout geometry of the text. Keep the
// whole vocabulary here so review and MyGo bump repairs stay localized.
var (
	// motionQuick eases hover/press/checked paint feedback.
	motionQuick = ui.Animation{Duration: 90 * time.Millisecond, Ease: ui.EaseOut}
	// motionControl eases sidebar and menu enter/exit.
	motionControl = ui.Animation{Duration: 140 * time.Millisecond, Ease: ui.EaseOut}
	// motionOverlay eases the full-screen Mermaid dialog.
	motionOverlay = ui.Animation{Duration: 160 * time.Millisecond, Ease: ui.EaseOut}
	// motionScroll eases cancellable programmatic viewport jumps.
	motionScroll = ui.Animation{Duration: 180 * time.Millisecond, Ease: ui.EaseOut}

	// quickTransition animates only paint-only feedback properties.
	quickTransition = &ui.Transition{
		Animation: motionQuick,
		Colors:    true, Opacity: true, Radius: true, Shadow: true,
	}
	// controlTransition animates paint and small poses for chrome surfaces.
	controlTransition = &ui.Transition{
		Animation: motionControl,
		Colors:    true, Opacity: true, Radius: true, Shadow: true, Pose: true,
		ExitDuration: 110 * time.Millisecond,
	}
	// overlayTransition fades/scales the modal in and fades it out quicker.
	overlayTransition = &ui.Transition{
		Animation: motionOverlay,
		Colors:    true, Opacity: true, Radius: true, Shadow: true, Pose: true,
		ExitDuration: 120 * time.Millisecond,
		ExitEase:     ui.EaseIn,
	}
)

// menuMotion gives every in-window menu the same subtle enter/exit. Native
// system menus ignore it.
func menuMotion(m *ui.Menu) *ui.Menu {
	if m == nil {
		return m
	}
	return m.Style(
		ui.Animate(controlTransition),
		s.Enter(s.Opacity(0), s.Y(-4)),
		s.Exit(s.Opacity(0), s.Y(-2)),
	)
}

// scrollToLine scrolls a source line to the editor viewport top, animating
// only the viewport; source, selection and projection are untouched.
func (a *App) scrollToLine(line int) {
	start := a.st.ScrollY()
	a.st.ScrollTo(line)
	a.animateScroll(start, a.st.ScrollY())
}

// scrollCursorCenter scrolls the caret line to the viewport center through
// the same cancellable programmatic motion.
func (a *App) scrollCursorCenter() {
	start := a.st.ScrollY()
	a.st.Run(editor.ScrollCursorCenter)
	a.animateScroll(start, a.st.ScrollY())
}

// animateScroll moves the viewport from start to target. ScrollTo or
// ScrollCursorCenter has already put the editor at target; when animated,
// the editor is restored to start and a single derived Animated follows the
// target on the window frame clock. Reduced motion makes Animated settle at
// once, so the target lands synchronously.
func (a *App) animateScroll(start, target float64) {
	if d := target - start; d > -0.5 && d < 0.5 {
		a.cancelScrollMotion()
		return
	}
	if a.scrollAnim == nil || !a.mounted {
		return
	}
	a.st.SetScrollY(start)
	a.scrollActive = false
	a.scrollAnim.Jump(float32(start))
	a.scrollActive = true
	a.scrollAnim.Animate(float32(target), motionScroll)
}

// cancelScrollMotion stops any programmatic scroll motion where it is. It is
// called before any user input, so the user's keyboard, pointer or wheel
// always wins.
func (a *App) cancelScrollMotion() {
	a.scrollActive = false
	if a.scrollAnim != nil {
		a.scrollAnim.Stop()
	}
}
