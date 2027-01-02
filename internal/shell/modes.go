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

// wakeTypewriter tells the mount effect that a guard may have been released
// (active table cell ended, grid selection cleared, modal/overlay closed). The
// effect re-checks the guard and recenters on the next frame if Typewriter Mode
// is on and no guard remains, even when no source or selection changed.
func (a *App) wakeTypewriter() {
	if a.typewriterWake != nil {
		a.typewriterWake.Set(a.typewriterWake.Peek() + 1)
	}
}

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
	a.st.Theme = a.modeEditorTheme()
	a.st.Refresh()
}

// modeEditorTheme is the active theme's editor template, with Focus Mode's dim
// token muted while Focus Mode is on.
func (a *App) modeEditorTheme() *editor.Theme {
	if a.focusMode {
		return a.focusEditorTheme()
	}
	return a.editorTheme()
}

// focusEditorTheme is the active editor theme with Focus Mode's dim token
// painted at focusDimAlpha of the theme's text colour. Alpha resolves against
// the active palette, so dimmed text blends with the matching background.
func (a *App) focusEditorTheme() *editor.Theme {
	th := a.editorTheme()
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
	if a.imageViewerOpen != nil && a.imageViewerOpen.Peek() {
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
// an active block; every byte of editor text outside the active block gets a
// dim overlay. SemanticTokens only colour editor glyphs: block widgets (tables,
// raw HTML, images, math, Mermaid, task boxes) are not dimmed and keep full
// contrast. Without Focus Mode the base tokens pass through unchanged.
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

// focusActiveRanges returns the sorted, merged whole-line source ranges Focus
// Mode keeps at full contrast. Candidates are the true leaf blocks plus lines
// the parser records on container nodes instead of leaf blocks: raw Definition
// nodes (link reference definitions are consumed by the parser and have no leaf
// block, so editing one must still keep its line(s) active), alert marker lines
// (`Quote.Alert`'s AlertStart..AlertEnd) and footnote definition marker lines
// (`FootnoteDefinition`'s MarkerStart..MarkerEnd, including marker-only
// definitions whose body starts on a later line). Candidates are sorted by
// source line before selection so an empty-line caret's nearest-candidate tie
// prefers the earlier source candidate. Every selection marks the candidates
// its range touches; a caret on an empty line (or a selection that touches
// none) marks the nearest candidate to its head, preferring the earlier one on
// a tie. Ranges cover whole source lines, so a block's container markers
// (bullets, quote prefixes, alert/footnote markers) stay at full contrast.
func focusActiveRanges(doc *markdown.Doc, sels []editor.Selection) []markdown.Range {
	if doc == nil {
		return nil
	}
	srcLen := len(doc.Src())
	type lineSpan struct{ first, last int }
	spanOf := func(start, end int) lineSpan {
		start = max(0, min(start, srcLen))
		end = max(0, min(end, srcLen))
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
		return lineSpan{first: first, last: last}
	}
	blocks := doc.LeafBlocks()
	spans := make([]lineSpan, 0, len(blocks)+4)
	for _, b := range blocks {
		spans = append(spans, spanOf(b.Start, b.End))
	}
	for _, n := range doc.Nodes() {
		switch n.Kind {
		case markdown.Definition:
			// A link reference definition is consumed by the parser and has no
			// leaf block; its Node covers every line of the definition
			// (title/destination continuations included).
			spans = append(spans, spanOf(n.Start, n.End))
		case markdown.Quote:
			// An alert's "> [!KIND]" marker line is outside the quote's body
			// leaf blocks; keep the marker line active while it is edited.
			if n.Alert != "" && n.AlertEnd > n.AlertStart {
				spans = append(spans, spanOf(n.AlertStart, n.AlertEnd))
			}
		case markdown.FootnoteDefinition:
			// A definition's marker line can stand alone before its indented
			// body leaf block; keep the marker line active while it is edited.
			if n.MarkerEnd > n.MarkerStart {
				spans = append(spans, spanOf(n.MarkerStart, n.MarkerEnd))
			}
		}
	}
	if len(spans) == 0 {
		return nil
	}
	sort.Slice(spans, func(i, j int) bool {
		if spans[i].first != spans[j].first {
			return spans[i].first < spans[j].first
		}
		return spans[i].last < spans[j].last
	})
	if len(sels) == 0 {
		sels = []editor.Selection{{}}
	}
	chosen := make([]bool, len(spans))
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
	lines := make([]lineSpan, 0, len(spans))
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
