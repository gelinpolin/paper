# ADR 0004: Live Preview Reveals Syntax Span by Span

- Status: Accepted for M0
- Date: 2026-12-13
- Related: ADR 0001 (source is authoritative), `docs/issues/0001-m0-live-preview-spike.md`

## Context

The M0 spike had to choose how much Markdown syntax becomes visible when the caret
approaches it. Three policies are implementable on MyGo's `SetReplacements`:

- reveal the whole **line** the caret is on (what MyGo's own `examples/code-editor` does,
  and what Silkdown reports Obsidian doing);
- reveal the whole **block** the caret is in (what Silkdown reports Typora doing);
- reveal only the **construct** the caret touches.

All three are cheap: projection is recomputed in a `ui.Effect` over `st.Version()` and
`st.Selections()`, and the editor lays out only the lines whose replacements changed.

The spike implemented all three (`projection.RevealLine`, `RevealBlock`, `RevealSpan`) and
compared them on one fixture, `**a** *b*\n*y* z\n`, with the caret inside `**a**`:

| Mode | Hidden markers | What the user sees |
|---|---|---|
| span | `6:7 8:9 10:11 12:13` | `**a** b` — only the edited construct shows its syntax |
| line | `10:11 12:13` | `**a** *b*` — every construct on the line shows its syntax |
| block | (none) | `**a** *b* *y* z` — the whole paragraph shows its syntax |

(The comparison is asserted in `internal/projection/projection_test.go`,
`TestRevealModes`.)

## Decision

1. **Inline constructs reveal span by span** (`projection.RevealSpan`, the default).
   A construct's markers are shown when a selection touches its byte range, boundaries
   included, and hidden otherwise. Headings and list markers, which span a whole line,
   therefore reveal when the caret is anywhere on that line.
2. **The projection is derived and rebuilt, never patched**: `markdown.Parse` and
   `projection.Build` run on the current source and selections, and the result is thrown
   away after `SetReplacements`/`SetLineStyles`.
3. **Copy keeps the source bytes, markers included.** No copy filter in M0. The buffer is
   the document, and the editor's copy takes what the buffer holds (`TestCopyCarriesSourceMarkers`).
   Whether copied text should lose hidden markers is left to M1: it is a product decision
   (Typora copies rendered text) and it must be implemented without changing the source.

## Why not line or block

- Line reveal shows syntax the user is not editing: in a paragraph of links and emphasis,
  placing the caret in one word turns the whole line back into source. It also makes the
  layout jump more often.
- Block reveal is worse for the same reason: a paragraph is one block, so one caret reveals
  every mark in it.
- Span reveal keeps the maximum of the rendered document on screen and still shows exactly
  the syntax being edited, which is the Typora experience the product targets.

The cost is that a user who wants to delete a marker must put the caret in (or select) the
construct it belongs to. Because a caret at either boundary counts as touching the
construct, stepping into a word reveals its markers before the caret is inside them.

## Consequences

- A projection can be compared, tested and rebuilt without an editor: it is a pure function
  of source and selections.
- Selection across several constructs reveals all of them; that is intended.
- Copying a rendered document copies its Markdown. This is a known M0 limitation, recorded
  in `docs/PROJECT_STATE.md` and left to an M1 decision.
- M0 hides no whole lines (there are no block stand-ins), so vertical caret movement across
  a hidden line is not exercised; it becomes relevant with M2 tables and images.

## Visual check

The window was run against `# Smoke\n\nA **bold** word.\n\n- item\n` on 2026-12-13 with the
caret at the start of the heading: the heading showed `# Smoke` in large type, while the
bold and bullet markers on the other lines were hidden — the span policy as specified.
The screenshot is at `/tmp/paper-window2.png` (not committed).
