# Mermaid block interaction spike (ADR 0018)

- Date: 2026-12-14
- Branch: `spike/mermaid-block` (worktree `/home/nikki/Documents/go/paper-mermaid-block`,
  based on local `main` 7d0ef57)
- MyGo: `github.com/egoist/mygo@v1.0.0-beta.12`
- Status: spike only. No production code changed; no merge, no push.

## Question

ADR 0018 prefers a **stacked live preview**: one `editor.Block` Above the opening fence
(`Block.Line` = the fence's line, `Block.Above = true`). While the caret is outside the fenced
range the whole source range is hidden by one empty replacement and the block stands in for it.
While the caret is inside, the source is revealed **below** the block and the block stays visible.

Is that stable in MyGo beta.12 — layout, scroll anchor, caret entry, click mapping, height
changes, no duplicate/misplaced block? If not, is alternation (block while outside, source while
inside) the right fallback?

## Method

`internal/shell/mermaid_stack_spike_test.go` (build tag `mermaidspike`) drives the real app
harness (`shell.New` + `ui.NewTester`, the same pattern as `internal/shell/blocks_test.go`) and
sets one hand-made preview block, as the Mermaid projection will:

```go
editor.Block{
    Line: 0, Above: true, Height: 240, Label: "Mermaid diagram",
    Content: ... a Box whose height is a ui.Signal ...
}
```

The document starts with the fence, so the block is Above line 0 (the hardest case):

```text
0  ```mermaid
1  graph TD
2    A --> B
3  ```
4
5  tail
```

The "outside" mode sets one empty `editor.Replacement` from the start of line 0 to the start of
line 4 and one block; the "inside" mode sets no replacement and the same block. This is exactly
the pair `internal/shell/shell.go`'s `Apply` hands to `State.SetBlocks` / `State.SetReplacements`;
*replacing the production projection by hand is necessary because the projection has no Mermaid
construct yet* (see Harness limits).

Run:

```sh
go test -tags mermaidspike ./internal/shell -run MermaidSpike -v
```

## What MyGo actually does

Symbols and files (module cache path abbreviated to `ui/editor/`):

- `ui/editor/blocks.go:15` `Block` — `Line`, `Above`, `Height` (guess until measured), `Content`,
  `Interactive`, `Label`.
- `ui/editor/blocks.go:83` `setBlocks` — matches an incoming block to the old one by `Line` then
  `Above`, and keeps its `id`, `at`, measured `height`. Blocks on non-existent lines are dropped.
- `ui/editor/blocks.go:168` `blockRows` and `ui/editor/blocks.go:220`
  `standInReplacement` — a block on a line hidden by an **empty replacement that starts at a line
  start and spans whole lines** is marked `sticky`; that is what keeps it in `heights` while its
  line is hidden.
- `ui/editor/display.go:335` `top` / `display.go:438` `geometry` — `top(line)` is *above* the
  line's blocks; `geometry(line).rows = top + Σ(above blocks)`; a hidden line contributes zero
  rows (`geometry.below = geometry.rows`).
- `ui/editor/display.go:345` `lineAt` — for a sticky app block it maps the block's own vertical
  interval back to the hidden line.
- `ui/editor/editor.go:762` `offsetAt` — a press point becomes an offset. On a hidden line it
  returns the stand-in replacement's `Start`; on a shown line it maps `x` to a column of that line.
- `ui/editor/input.go:197` `pointerDown` — a press on an app block has no special path: it falls
  through to `offsetAt`, unless the block is `Interactive` and its content takes the press.
- `ui/editor/input.go:350` `extendGesture` — a press sets the selection **without** a reveal; only
  keyboard commands and `State.GoTo`/`ScrollTo` ask to scroll.
- `ui/editor/state.go:742` `SetBlocks` — after `setBlocks` it calls `dropElems(true)`
  (`ui/editor/elements.go:138`), so **the block elements are dropped and `Content` runs again**
  on every `Apply`, even when the block is unchanged. The measured height is kept
  (`setBlocks`), the element and any state inside it are not.
- `ui/editor/state.go:719` `SetReplacements` — likewise drops replacement elements.
- `ui/editor/replace.go:202` `replacedLines` — an empty replacement hides whole lines from
  `LineOf(Start)` to `LineOf(End)-1`; the line break is what makes the final line hideable.
- `ui/editor/state.go:467` `Rect`, `state.go:448` `LineTop`, `state.go:401` `ScrollY` give
  editor-relative geometry; `ui.Tester.Find` gives window DIPs.

## Measurements

Window 900x700; the editor's viewport is **671 DIP** high (`State.ViewportHeight`); line height
**20 DIP**; block height **240 DIP**; document 7 lines.

### Both modes, block Above line 0 (test `TestMermaidSpikeStackedLayout`)

| quantity (editor-relative) | source hidden | source shown |
|---|---:|---:|
| block element y / h (window) | 0 / 240 | 0 / 240 |
| opening fence's rows start (`State.Rect(0).Y`) | — (stand-in cell y 0, h 240) | 240 |
| line after the fence (`LineTop(4)`) | 240 | 320 |
| next line (`LineTop(5)`) | 260 | 340 |
| total content height | 300 | 380 |
| preview elements visible (`Texts`, exact label) | 1 | 1 |

- **No leftover source height**: with the source hidden, the line after the fence starts exactly at
  the block's bottom (240); the four hidden fence lines contribute 0 rows.
- **No duplicate or misplaced block**: one element, same window y (0) and height (240) in both
  modes; entering and leaving changes the content by exactly `4 * 20 = 80` DIP and nothing else.
- The block's place is independent of whether the source is visible: entering/leaving is pure
  growth/shrink *below* it.

### Scrolled document (test `TestMermaidSpikeScrollAnchor`)

80 filler lines, block on line 80; block's content top is 1600; scroll 1480.

| quantity | hidden | shown |
|---|---:|---:|
| block window y | 120 | 120 |
| scroll y | 1480 | 1480 |
| opening fence/source window y | (block bottom 120) | 360 |

No scroll anchor change and no block movement when crossing the boundary; the source appears below
the block at `content 1600 + 240 - scroll 1480 = 360`. This is the behavior the stacked preview
needs.

### Above vs Below (test `TestMermaidSpikeAboveNotBelow`)

With the source shown, a block Above line 0 stays at y 0 and the source starts at 240. The same
block Below line 0 sits at **y 20** — right after the opening fence's row — with the body lines
starting at y 0 around it: the diagram would split the fence from its body. Hidden, both sides
collapse to y 0 because the hidden line has no rows. **Stacking only works Above.**

### Click mapping (tests `TestMermaidSpikeClick`, `TestMermaidSpikeClickShield`)

- **Outside (source hidden):** a press anywhere on the block reaches offset **0**, the start of the
  fenced source; the block does not move, and after the app's reveal the caret is at y 240, the
  first source row below the block. One click to the source, as ADR 0018 wants.
- **Inside (source shown):** a press on the block is routed to the text as if it were line 0:
  - press at the block's horizontal center → line 0, col **10** (end of ` ```mermaid `);
  - press 4 DIP from the block's left edge → line 0, col **1**.
  The column follows the press x, not the diagram. The caret therefore lands inside the opening
  fence's info string, where typing would corrupt it (` ```mermaidx `).
- **Shield while inside:** with `Interactive: true` and an `OnPointer` child in `Content`, a press
  on the shown block leaves the caret where it was (tested at line 2, col 2). This is the app-level
  fix; MyGo gives no block-specific press mapping.
- **Shield must be conditional:** with the shield still on while the source is hidden, the press no
  longer reaches the text and the click does **not** enter the source (tested: cursor stays at the
  end, offset 40). Set `Interactive` only in the revealed mode.

### Caret entry (test `TestMermaidSpikeCaretEntry`)

With the source hidden, `MoveUp` from the blank line after the fence goes line 5 → line 4 →
**line 0, col 0** (offset 0): the editor skips the hidden lines and lands on the stand-in's start.
The app's reveal then shows the source below the block (caret row y 240, block still y 0). So the
keyboard enters the block at its start in one step, the same offset a click reaches. No trap and no
duplicate.

### A closing fence at EOF without a trailing newline leaks (test `TestMermaidSpikeNoTrailingNewline`)

With the closing fence as the file's last byte (no final `\n`), the whole-range replacement
`[0, len)` cannot hide the closing fence line: `replacedLines` hides lines
`LineOf(Start) .. LineOf(End)-1`, and `LineOf(len)` is the closing fence's own line, so that line is
subtracted. Measured: the stand-in cell is y 0 h 240 and lines 1-2 are hidden, but the closing
fence line stays visible at **y 240** (content height 260) while outside; when inside it shows at
y 300. This is not a block-layout bug (one block, correct place) but a projection limitation for
files that do not end with a newline.

### Height changes (test `TestMermaidSpikeHeightChange`)

Growing the render signal 240 → 320:

- block stays at y 0, height becomes 320, exactly one preview element;
- the line after the fence moves 240 → 320; next line 340 → 420; no duplicate, no residual;
- a subsequent `SetBlocks` with a stale `Height: 100` keeps the measured **320** (the old
  `appBlock` was reused), which is the block identity the public API can observe;
- `Content` ran **one more time** for that no-op `SetBlocks` (because `State.SetBlocks` drops the
  block elements): cheap content and a cached SVG are required; element-local state will be lost
  on every Apply.

### Tall block is the real limitation (test `TestMermaidSpikeTallBlock`)

Block 900 DIP high, viewport 671 DIP:

- a press on the block reaches offset 0, as before;
- scroll stays **0** and the block top stays **0**, because `extendGesture` does not reveal on a
  press, and the app's reveal on the next Apply happens after the press;
- the revealed source/caret is at content y **900**, outside the 671-DIP viewport. The user clicked
  the diagram and cannot see the source or the caret; they must scroll manually.

So for a preview taller than the viewport, the stacked preview is *layout-stable* but not
*interaction-complete*: ADR 0018's "source expands below the diagram" and "click reaches the source
in one click" both hold geometrically, but not visibly. No MyGo bug — a product/height-policy
consequence.

### Alternation, for comparison (test `TestMermaidSpikeAlternation`)

Source alone inside (no block): content 140 (`7 * 20`), source at y 0. Block alone outside: block
at y 0 with height 240, content 300. The swap is 160 DIP (`240 - 4*20`), the block and the source
share the same top y 0, and there is no block inside (`previews == 0`). Layout-wise alternation is
also stable; it loses the live preview while editing and makes the block appear/disappear at every
boundary.

## Recommendation

**Adopt the stacked preview (Above the opening fence) as the primary interaction. It is stable in
MyGo beta.12** for a preview that fits the visible editor: deterministic geometry, one block, no
duplicates, stable scroll anchor, source growing below, measured height surviving repeated
`SetBlocks`, keyboard and click entry at the block start.

Four conditions make it robust:

1. **Keep `Above: true`.** Below places the block after the opening fence's row and splits the
   fence from its body when the source is shown (measured y 20 vs y 0). There is no reason to use
   Below for a whole-range stand-in.
2. **Add a click shield only while revealed.** Set `Interactive: true` and give `Content` an element
   with a press handler while the source is visible, so a press on the diagram does not move the
   caret to an arbitrary column of the fence line. Leave it off while hidden so the same press
   still enters the source at the block start. Because `Apply` already rebuilds blocks, toggling
   this per mode costs one `SetBlocks` that is happening anyway; keep `Content` cheap and cache the
   parsed `*ui.SVG` (ADR 0018 point 4).
3. **Bound the preview height.** A diagram taller than the viewport leaves the revealed source and
   caret below the fold after the click, because presses do not scroll. Clamp the rendered preview
   to a fraction of `State.ViewportHeight()` (scale the SVG, or allow an inner scroll) so the
   source appears on screen. If a future product decision rejects both the click shield and the
   height cap, use **alternation only for blocks taller than the viewport**; it is a measured,
   stable fallback, but it should not be the general interaction — it discards the live preview
   while editing and swaps a 240-DIP block for 80 DIP of source (160 DIP jump in this fixture).
4. **Do not try to preview a fence whose closing line is the file's last byte without a trailing
   newline.** The replacement cannot hide that line (measured leak above), so the closing fence
   would stay visible below the diagram. Either fall back to source-only (no block) for that EOF
   case, or ask upstream for `replacedLines` to hide the final line when an empty replacement
   covers it completely (see the ask below). Do not append a newline to the buffer to make it
   work: that rewrites the source.

In short: **stacked, not alternation**, with a height bound, a conditional click shield, and a
source-only fallback for a fence that ends at EOF without a trailing newline. Alternation is the
fallback only for the tall-block case (or if the click hazard is accepted). No WebView or
document-model change is involved.

## MyGo limitations and possible upstream asks

1. **No app-level press mapping for blocks.** `pointerDown` sends a press on an app block through
   `offsetAt`, which uses the underlying line's text. The internal `decor.blockInput` hook
   (`ui/editor/editor.go:151`, `input.go:225`) is diff-only. A `Block.OnPress` or `Block.Cursor`
   (offset to place on press) would make "press the diagram → caret at the block start" exact and
   remove the need for the conditional click shield.
2. **`State.SetBlocks` always drops block elements** (`elements.go:138`), so `Content` reruns on
   every `Apply`. The measured height is preserved; the element is not. Documented behavior is
   "cheap in every frame", so this is likely by design, but the Mermaid shell must keep `Content`
   allocation-light and must not render on it.
3. **A final line with no line break cannot be hidden by an empty replacement**
   (`replace.go:202` `replacedLines`). A fence ending at EOF without a trailing newline leaks its
   closing fence line. Hiding the final line when an empty whole-line replacement covers it
   completely would fix images, tables and fenced previews alike at EOF.
4. **No public block IDs or geometry helpers.** Tests can infer identity from one accessibility
   node plus the measured height surviving a stale `Height`; `Tester` has no public `FindAll`/
   count, and `FramePending` is not exported. Not blocking, but direct assertions would be simpler.
5. **A press never reveals.** This is deliberate (a press is where the user looks), but it is what
   makes the tall-block case incomplete; if MyGo ever adds "reveal on press for a stand-in", tall
   blocks could scroll their source into view on entry (though then the diagram would leave the
   viewport anyway).

## Harness limits (stated explicitly)

- The production projection (`internal/projection/projection.go`) has **no** whole-range Mermaid
  hide, so the app's `Apply` effect replaces hand-set replacements/blocks whenever the selection
  changes. The spike re-applies `hide()`/`show()` after each selection change, exactly as the future
  projection will. A test that reads block geometry *before* re-applying sees the production
  projection's state, not the spike's; this was observed (the block disappears after a click until
  `show()` is called again).
- Block identity (`appBlock.id`) is unexported. Identity is inferred from: one label in `Texts()`,
  the same window rect across modes, and the measured 320-DIP height surviving a `SetBlocks` whose
  `Height` guess is 100.
- `State.OffsetAt` is **not** the press mapping over a block: for a hidden stand-in it only hits the
  narrow caret cell, and for a shown block it maps to the fence row. Presses were measured with
  `Tester.ClickAt` + `State.Cursor`, which is the real path.
- No `FramePending`; six frames per settle were enough for the block to measure and the lines to
  reflow.
- Window coordinates (`Tester.Find`) and editor-relative coordinates (`State.Rect`, `LineTop`) were
  never mixed: window rects are compared across modes, content heights within the editor.

## Commands and results

```text
$ go test -tags mermaidspike ./internal/shell -run MermaidSpike -v
=== RUN   TestMermaidSpikeStackedLayout
    ... shown: block y=0.00 h=240.00, line 0 rows y=240.00, line after fence y=320.00, next line y=340.00, scroll=0.00
    ... hidden: block y=0.00 h=240.00, stand-in cell y=0.00 h=240.00, line after fence y=240.00, scroll=0.00
--- PASS: TestMermaidSpikeStackedLayout
=== RUN   TestMermaidSpikeScrollAnchor
    ... scrolled hidden: block y=120.00 h=240.00, block top 1600.00, scroll 1480.00
    ... scrolled shown: block y=120.00 h=240.00, block top 1600.00, scroll 1480.00, source y=360.00
--- PASS: TestMermaidSpikeScrollAnchor
=== RUN   TestMermaidSpikeAboveNotBelow
--- PASS: TestMermaidSpikeAboveNotBelow
=== RUN   TestMermaidSpikeAlternation
--- PASS: TestMermaidSpikeAlternation
=== RUN   TestMermaidSpikeClick
    ... click on the hidden block: cursor 0 ({Line:0 Col:0}), scroll 0.00
    ... click on the shown block: cursor 10 ({Line:0 Col:10})
    ... click near the block's left edge: cursor 1 ({Line:0 Col:1})
--- PASS: TestMermaidSpikeClick
=== RUN   TestMermaidSpikeClickShield
    ... shielded press: cursor 22 ({Line:2 Col:2}), want 22
    ... shielded press with the source hidden: cursor 40 ({Line:6 Col:0}), want 40
--- PASS: TestMermaidSpikeClickShield
=== RUN   TestMermaidSpikeCaretEntry
    ... MoveUp 2: cursor {Line:0 Col:0} (offset 0, line 0)
--- PASS: TestMermaidSpikeCaretEntry
=== RUN   TestMermaidSpikeNoTrailingNewline
    ... EOF leak: stand-in y=0 h=240.00, closing fence visible at y=240.00, content 260.00
--- PASS: TestMermaidSpikeNoTrailingNewline
=== RUN   TestMermaidSpikeHeightChange
    ... grown: block y=0.00 h=320.00, line after fence y=320.00, previews 1
    ... reused: block y=0.00 h=320.00, line after fence y=320.00, previews 1, Content ran 1 more time(s)
--- PASS: TestMermaidSpikeHeightChange
=== RUN   TestMermaidSpikeTallBlock
    ... tall block: viewport 671.00, h 900.00, scroll after click 0.00, block top 0.00
--- PASS: TestMermaidSpikeTallBlock
PASS
ok  	github.com/gelinpolin/paper/internal/shell
```

```text
$ go test ./...
ok  	github.com/gelinpolin/paper
ok  	github.com/gelinpolin/paper/internal/boundary
ok  	github.com/gelinpolin/paper/internal/document
ok  	github.com/gelinpolin/paper/internal/editing
ok  	github.com/gelinpolin/paper/internal/markdown
ok  	github.com/gelinpolin/paper/internal/markdowntest
ok  	github.com/gelinpolin/paper/internal/projection
ok  	github.com/gelinpolin/paper/internal/recovery
ok  	github.com/gelinpolin/paper/internal/shell
```

```text
$ gofmt -l .
(no output)
```

## Files

- `internal/shell/mermaid_stack_spike_test.go` — spike tests, build tag `mermaidspike`.
- `docs/research/MERMAID_BLOCK_SPIKE.md` — this report.

No production file was modified.
