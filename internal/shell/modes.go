package shell

import (
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui/editor"

	"github.com/gelinpolin/paper/internal/markdown"
)

// focusDimToken is the theme token slot Focus Mode uses to paint out-of-focus
// glyphs. MyGo's SemanticTokens override only a token kind's colour, so Focus
// Mode reuses TokenDeleted (otherwise only a fenced diff deletion line) with a
// focus-specific theme that mutes it. The active block keeps its normal tokens.
const focusDimToken = editor.TokenDeleted

// focusDimAlpha is the opacity of out-of-focus text in Focus Mode.
const focusDimAlpha float32 = 0.38

// Typewriter reports whether Typewriter Mode is on.
func (a *App) Typewriter() bool { return a.typewriterMode }

// FocusMode reports whether Focus Mode is on.
func (a *App) FocusMode() bool { return a.focusMode }

// SetTypewriter turns Typewriter Mode on or off and reports the change as a
// preference update. It never edits the source or selection.
func (a *App) SetTypewriter(on bool) {
	if a.setTypewriterMode(on) {
		a.notifyPreferences()
	}
}

// ToggleTypewriter flips Typewriter Mode and reports the change.
func (a *App) ToggleTypewriter() { a.SetTypewriter(!a.typewriterMode) }

// SetFocusMode turns Focus Mode on or off and reports the change as a
// preference update. It never edits the source or selection.
func (a *App) SetFocusMode(on bool) {
	if a.setFocusMode(on) {
		a.notifyPreferences()
	}
}

// ToggleFocusMode flips Focus Mode and reports the change.
func (a *App) ToggleFocusMode() { a.SetFocusMode(!a.focusMode) }

// setTypewriterMode applies Typewriter Mode without reporting preferences, so
// SetPreferences does not echo changes back to the host. Turning it off stops
// any centering glide; turning it on centers the current caret once the view is
// mounted (the effect handles the first laid-out frame after a restart).
func (a *App) setTypewriterMode(on bool) bool {
	if a.typewriterMode == on {
		return false
	}
	a.typewriterMode = on
	if !on {
		a.cancelScrollMotion()
		return true
	}
	if a.mounted && a.typewriterAllowed() {
		a.scrollCursorCenter()
	}
	return true
}

// setFocusMode applies Focus Mode without reporting preferences. The editor
// theme switches between the normal tokens and the muted Focus theme, then the
// projection rebuilds SemanticTokens around the active block.
func (a *App) setFocusMode(on bool) bool {
	if a.focusMode == on {
		return false
	}
	a.focusMode = on
	a.syncModeTheme()
	if a.parsedValid || a.mounted {
		a.Apply()
		if a.mounted {
			a.editor.Relayout()
			a.editor.Repaint()
		}
	}
	return true
}

// syncModeTheme points the editor state at the theme matching Focus Mode.
// The focus theme keeps every normal colour except the muted dim slot.
func (a *App) syncModeTheme() {
	if a.st == nil {
		return
	}
	if a.focusMode {
		a.st.Theme = focusEditorTheme()
	} else {
		a.st.Theme = editorTheme()
	}
	a.st.Refresh()
}

// focusEditorTheme is editorTheme with Focus Mode's dim token painted at
// focusDimAlpha of the theme's text colour. Alpha resolves against the light
// or dark palette, so dimmed text blends with the matching background.
func focusEditorTheme() *editor.Theme {
	th := editorTheme()
	th.Tokens[focusDimToken].Color = s.Palette.Text.Alpha(focusDimAlpha)
	return th
}

// typewriterAllowed reports whether Typewriter Mode may move the viewport at
// this moment: not over an active table cell or grid selection, an IME
// composition (which owns caret/candidate placement), the Mermaid full-screen
// viewer or another in-app modal, or the window's Quick Open palette.
func (a *App) typewriterAllowed() bool {
	if a.st == nil {
		return false
	}
	if a.cell != nil || a.tableSel != nil || a.st.Composing() {
		return false
	}
	if a.diagramFullOpen != nil && a.diagramFullOpen.Peek() {
		return false
	}
	if a.promptOpen != nil && a.promptOpen.Peek() {
		return false
	}
	if a.docCommands.OverlayOpen != nil && a.docCommands.OverlayOpen() {
		return false
	}
	return true
}

// typewriterTick runs from the mount effect on source/selection changes. It
// uses the shared scroll motion, which reduced-motion users see as an
// immediate jump. Before the first laid-out size, the resize effect centers.
func (a *App) typewriterTick() {
	if !a.typewriterMode || !a.mounted || !a.typewriterAllowed() {
		return
	}
	if a.typewriterW == 0 && a.typewriterH == 0 {
		return
	}
	a.scrollCursorCenter()
}

// typewriterResize runs from the mount effect on viewport size changes. A real
// resize centers immediately and cancels a stale glide; a duplicate size report
// (layout around a glide) does nothing.
func (a *App) typewriterResize(w, h float32) {
	if w == a.typewriterW && h == a.typewriterH {
		return
	}
	a.typewriterW, a.typewriterH = w, h
	if !a.typewriterMode || !a.mounted || !a.typewriterAllowed() {
		return
	}
	a.cancelScrollMotion()
	a.st.Run(editor.ScrollCursorCenter)
}

// modeSemanticTokens combines the normal semantic overlays with Focus Mode.
// In Focus Mode, base overlays (links and the code combo) survive only inside
// an active block; every byte outside the active block gets a dim overlay.
// Without Focus Mode the base tokens pass through unchanged.
func (a *App) modeSemanticTokens(doc *markdown.Doc, sels []editor.Selection, base []editor.SemanticToken) []editor.SemanticToken {
	if !a.focusMode {
		return base
	}
	return focusSemanticTokens(doc, sels, base)
}

// focusSemanticTokens builds the SemanticTokens for Focus Mode: dim tokens for
// the complement of the active whole-line block ranges, plus any base tokens
// wholly inside an active block.
func focusSemanticTokens(doc *markdown.Doc, sels []editor.Selection, base []editor.SemanticToken) []editor.SemanticToken {
	if doc == nil {
		return nil
	}
	active := focusActiveRanges(doc, sels)
	if len(active) == 0 {
		return base
	}
	out := make([]editor.SemanticToken, 0, len(base)+len(active)+1)
	for _, t := range base {
		if t.End <= t.Start {
			continue
		}
		for _, r := range active {
			if t.Start >= r.Start && t.End <= r.End {
				out = append(out, t)
				break
			}
		}
	}
	n := len(doc.Src())
	addDim := func(start, end int) {
		start = max(0, min(start, n))
		end = max(0, min(end, n))
		if end > start {
			out = append(out, editor.SemanticToken{Start: start, End: end, Kind: focusDimToken})
		}
	}
	at := 0
	for _, r := range active {
		if r.Start > at {
			addDim(at, r.Start)
		}
		if r.End > at {
			at = r.End
		}
	}
	if at < n {
		addDim(at, n)
	}
	return out
}

// focusActiveRanges returns the sorted, merged whole-line source ranges of the
// leaf blocks Focus Mode keeps at full contrast. Every selection marks the leaf
// blocks its range touches; a caret on an empty line (or a selection that
// touches no block) marks the nearest leaf block to its head, preferring the
// earlier block on a tie. The returned ranges include a block's container
// markers because they cover whole source lines.
func focusActiveRanges(doc *markdown.Doc, sels []editor.Selection) []markdown.Range {
	if doc == nil {
		return nil
	}
	blocks := doc.LeafBlocks()
	if len(blocks) == 0 {
		return nil
	}
	type lineSpan struct{ first, last int }
	spans := make([]lineSpan, len(blocks))
	srcLen := len(doc.Src())
	for i, b := range blocks {
		start := max(0, min(b.Start, srcLen))
		end := max(0, min(b.End, srcLen))
		if end <= start {
			end = min(start+1, srcLen)
		}
		first := doc.LineOf(start)
		last := first
		if end > start {
			last = doc.LineOf(end - 1)
		}
		if last < first {
			last = first
		}
		spans[i] = lineSpan{first: first, last: last}
	}
	if len(sels) == 0 {
		sels = []editor.Selection{{}}
	}
	chosen := make([]bool, len(blocks))
	for _, sel := range sels {
		start, end := sel.Start(), sel.End()
		firstLine := doc.LineOf(max(0, start))
		lastLine := firstLine
		if end > start {
			lastLine = doc.LineOf(max(0, end-1))
		}
		hit := false
		for i, sp := range spans {
			if sp.last >= firstLine && sp.first <= lastLine {
				chosen[i] = true
				hit = true
			}
		}
		if hit {
			continue
		}
		headLine := doc.LineOf(max(0, sel.Head))
		best, bestDist := -1, int(^uint(0)>>1)
		for i, sp := range spans {
			dist := 0
			if headLine < sp.first {
				dist = sp.first - headLine
			} else if headLine > sp.last {
				dist = headLine - sp.last
			}
			if dist < bestDist {
				best, bestDist = i, dist
			}
		}
		if best >= 0 {
			chosen[best] = true
		}
	}
	lines := make([]lineSpan, 0, len(blocks))
	for i, sp := range spans {
		if chosen[i] {
			lines = append(lines, sp)
		}
	}
	if len(lines) == 0 {
		return nil
	}
	sort.Slice(lines, func(i, j int) bool {
		if lines[i].first != lines[j].first {
			return lines[i].first < lines[j].first
		}
		return lines[i].last < lines[j].last
	})
	merged := lines[:1]
	for _, sp := range lines[1:] {
		last := &merged[len(merged)-1]
		if sp.first <= last.last+1 {
			if sp.last > last.last {
				last.last = sp.last
			}
			continue
		}
		merged = append(merged, sp)
	}
	out := make([]markdown.Range, 0, len(merged))
	for _, sp := range merged {
		start := max(0, min(doc.LineStart(sp.first), srcLen))
		end := max(0, min(doc.LineEnd(sp.last), srcLen))
		if end > start {
			out = append(out, markdown.Range{Start: start, End: end})
		}
	}
	return out
}
