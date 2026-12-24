# ADR 0043: Local File Links, Link Label Colour, Default-Expanded Tables and Right-Floated Images

- Status: Accepted (2026-12-24)
- Date: 2026-12-24
- Amends: ADR 0008 (link affordance and destinations), ADR 0013 (block images),
  ADR 0030 (table viewport/expand state), ADR 0032 (HTML/CSS alignment and images),
  ADR 0042 (document tab strip)

## Context

The owner reviewed the README in the single-window, tabbed Paper editor and asked
for five usability fixes visible in that session:

1. Local Markdown links (for example README links to translated documents or other
   local files) did nothing; only web/mail links and same-document `#anchors` worked.
2. The document tab strip's close `×` and new-tab `+` icons were not visually
   aligned with the tab titles or with each other.
3. Tables always started in a 280 DIP inner-scrolling viewport, so a short or medium
   table hid rows even though there was room to show them.
4. An image with `align="right"` (the README icon) was centered as a normal block,
   not placed to the right of the following paragraph like GitHub's rendering.
5. Link labels were the same colour as body text, making them hard to identify.

All changes must preserve the source-first invariant: Markdown source in each tab's
buffer remains the only authoritative document; layout, colours, table state and
floated text are derived and disposable, and rendering never rewrites source bytes.

## Decision

### 1. Local file links open through a host callback

- `internal/shell/locallinks.go` defines `LocalLinkOpener func(path, fragment string) error`
  and `App.SetLocalLinkOpener`. `localLinkTarget(docPath, dest)` resolves only local
  destinations:
  - `#fragment`, empty destinations, `//host` and non-`file` URL schemes (including
    `http`, `https` and `mailto`) stay on their existing paths (same-document anchor or
    system `OpenURL` / no-op).
  - Leading/trailing whitespace is trimmed; `#fragment` is split before `?query`;
    queries are discarded. Paths are percent-decoded with `url.PathUnescape`, slashes
    normalized, relative paths resolved against `filepath.Dir(docPath)`, and absolute
    paths, Windows drive paths and local `file://` URLs accepted. `file://` URLs with a
    non-local host are rejected on platforms where that is meaningful.
  - An unsaved document (no path) reports `document has no path` for relative paths.
- `shell.App.openURL` keeps web/mail opening and current-document anchors unchanged.
  For a recognized local destination it calls the installed host opener; a resolution
  error, missing opener or opener failure writes `Open failed: <reason>` to the status
  bar without changing source, selection or undo history. Successful opens stay quiet.
- The root workbench installs `wb.openLocalLink`:
  - an existing `.md` or `.markdown` file (extension matched case-insensitively) is
    opened with `OpenFile`, which focuses an already-open tab or creates a new tab, and
    then calls `App.JumpToAnchor(fragment)` for a non-empty fragment;
  - an existing directory or other file is delegated to `mygo.Shell.OpenPath` through
    `openPathExternally` (injectable in tests); the opener reports an error when the
    desktop app is not ready or the host has no system opener;
  - a missing path returns the `os.Stat` error to the status bar.
- `JumpToAnchor` resolves the fragment through the shared `Doc.AnchorLine` rules and
  stores a pending heading line; after mount/layout it posts `Apply` + `scrollToLine`,
  so a newly opened tab scrolls to the linked heading. A missing anchor leaves the tab
  open at its normal position.
- Relative paths in Untitled documents, unsupported schemes and non-local `file:`
  hosts remain no-ops/errors as above. Link opening never edits source.

### 2. Link labels are coloured as links

- `projection.Style` gains a `Link` bit (`String()` reports `link`). `Build` emits a
  `Run{Style: Link}` for each Markdown link's visible label bytes using
  `linkLabelRange`, which excludes the node's hidden delimiters/definition target;
  bare URLs and autolinks cover their visible text. It also emits runs for paired raw
  HTML anchor inner text from `markdown.Doc.HTMLAnchorLabels()`.
- `internal/shell` maps Link runs to `editor.SemanticTokens` using the existing
  `editor.TokenHeading` slot, whose theme colour is set to the link colour
  (`#0969da` in light mode, `#58a6ff` in dark mode). `tokenRunsBase` strips the Link
  bit before `tokenKind`, so the existing 25 token kinds and 15 prose-face combinations
  are unchanged: bold/italic/strikethrough/code faces still compose under the link
  colour. Source Code Mode clears semantic tokens, and active table cells edit source.
- Inactive table cells use `ui.RichText`; `cellRunStyle` adds
  `s.TextColor(linkColor())` for Link runs, so table links are blue without changing
  table projection or TSV semantics.
- Link label colouring is display-only: hover/click/hover highlight behaviour is unchanged,
  and HTML/PDF export link styling is not changed by this ADR. The Ctrl/Cmd hover hand
  cursor is documented in the ADR 0008 cursor amendment.
- MyGo's definition-link cursor and word underline paint through `TokenLink`; its theme
  colour is set to `linkColor()`, and `linkSemanticTokens` overlays `TokenCode` on the
  italic+strikethrough+code combination outside link ranges so that combination keeps its
  code colour. The hand cursor is enabled only when `linkAtPoint` finds a real link, and
  the shell paints a whole-label underline through editor `DrawOver` (`Apply` stores the
  link-label runs, `input.go` merges their underline segments across spaces and formatted
  runs; Source Code Mode uses the full link range).

### 3. Tables default to fully expanded

- `tableExpandedAt(line)` returns true when no entry exists. `tableExpanded` now stores
  only tables the user explicitly collapsed (`false`); `toggleTableExpanded` writes
  `false` when expanding -> collapsed and deletes the entry when restoring expanded.
- Default tables render all rows at measured height; the toolbar/context menu shows
  `Collapse table`, which switches to the existing 280 DIP inner-scroll viewport and
  reset inner scroll. `Expand table` restores full height. The state is session-only,
  keyed by the table's first source line, and never edits Markdown. `Reload` clears the
  table presentation maps (including collapse state), returning tables to the default
  expanded view; custom column widths and drag state remain derived UI state.

### 4. Right-aligned raw HTML images float beside the next paragraph

- In `projection.Build`, a standalone raw HTML block image gets its style from
  `htmlImageStyle` (attributes and inline style, including `align="right"` or computed
  `text-align: right`). When `img.Align == htmlcss.TextAlignRight`, a top-level paragraph
  exists after the image with only blank lines between, and that paragraph is not
  itself a block image, the image is marked `Float` with `TextStart`/`TextEnd` covering
  the paragraph's source bytes. The replacement hides from the image line through the
  paragraph's last line; a selection touching any line in that region reveals the
  whole source unchanged. Otherwise existing block-image behavior applies.
- `internal/shell/float_image.go` renders the derived block: a horizontal row with the
  paragraph's spans as a left `ui.RichText` column and the picture (or an alt
  placeholder box) fixed on the right, top-aligned, with a 16 DIP gap and at least
  160 DIP reserved for text. Soft line breaks become spaces; hard breaks (two trailing
  spaces or backslash) become newlines; surrounding whitespace is trimmed. The image
  uses the same ready bitmap, `imageDisplaySize`/`imageFitTo` sizing, max-width/height
  rules and alt label/title tooltip as block images; before load it uses width/height
  style hints or a 96×96 placeholder, and loader refresh re-runs `Apply` to settle the
  natural ratio and height.
- The block is non-interactive: clicking/touching the floated paragraph falls through
  to the hidden source position, and the next frame reveals the image line plus the
  paragraph's exact source for editing. Links inside the derived paragraph keep link
  colouring but are not clickable until revealed. Only the right-float case is
  implemented; left/center alignment, headings/lists/quotes/tables/fences/HTML blocks
  as the next block, multiple paragraphs, or a following block image do not float.

### 5. Document tab strip icons share a center line

- `docTabClose` and `docTabNew` are fixed square horizontal/centered flex buttons
  (22×22 and 24×24 DIP, zero padding, 4 DIP radius); the close icon is 11×11 and the
  new-tab icon 13×13 DIP. Roles (`Close <title>`, `New Tab`), `KeepFocus`, click
  callbacks and tab structure are unchanged. This corrects the visual alignment of
  the buttons with the 34 DIP tab strip/title text.

## Consequences and limits

- Local link handling uses the filesystem and host opener; it does not search files,
  interpret Markdown content, fetch remote URLs or add an in-app viewer for other file
  types. Queries are ignored, non-local `file:` hosts fail, and a missing `#anchor` in
  a newly opened Markdown file only leaves the tab at its default scroll position.
- Link colour applies to editor and inactive-table previews only; active-cell/source
  views show raw Markdown. It is not a configurable theme setting and does not alter
  exported HTML/PDF link colours.
- Default-expanded tables can make a long document taller on first render; collapsing
  restores the 280 DIP viewport. Collapse state is session-only and resets on reload.
- Right-floated images are a deliberately narrow GitHub-style layout: standalone raw
  HTML right-aligned images followed by one top-level paragraph, derived read-only
  paragraph until a click/selection reveals source, no click-through links in the
  floated preview, no left-float, and no wrap around headings/lists/quotes/other block
  content. The image and paragraph reveal together so edits cannot silently change
  layout without updating the derived block.
- Tab icon alignment changes styling only; one window and its document tabs remain as
  decided by ADR 0042.

## Verification

- `internal/shell/locallinks_internal_test.go`: `TestLocalLinkTarget` (relative,
  percent-decoded CJK, absolute, directory, `file://`, query, anchors, web/mail,
  unsupported scheme, missing document path and file URL host).
- `internal/shell/locallinks_test.go`: `TestCtrlClickLocalFileLinkUsesHost`,
  `TestLocalFileLinkFailuresReportStatus`.
- Root `locallink_test.go`: `TestWorkbenchLocalMarkdownLinkOpensTabAndAnchor`,
  `TestWorkbenchLocalNonMarkdownAndMissingLinks` (tab open/focus, anchor scroll,
  external delegation, failures, source unchanged).
- `internal/projection/link_style_test.go`: `TestLinkLabelRuns`,
  `TestLinkLabelStaysColouredWhenRevealed`; `internal/shell/link_style_internal_test.go`:
  `TestLinkSemanticTokensAndThemeColor`; `internal/shell/link_style_test.go`:
  `TestLinkLabelsRenderBlue` (prose, table inactive cells, raw HTML anchors).
- Table tests updated for default expansion: `TestTableExpandCollapseOption`,
  `TestTallTableScrollsInsideBlock`, `TestTableExpandKeepsHorizontalScroll`,
  `TestTableTallMultiLineRowsScroll`, `TestTableKeyboardScrollsFocusIntoView`,
  `TestTableImageTallTableScrollsAndKeepsSource`,
  `TestTableImageExpandedTableLayout`.
- `internal/projection/float_test.go`: `TestFloatRightImageWrapsFollowingParagraph`,
  `TestFloatRightImageNeedsImmediateParagraph`,
  `TestFloatRightImageMultiLineParagraphTextRange`;
  `internal/shell/float_image_test.go`: `TestHTMLImageFloatRightTextLeft`,
  `TestHTMLImageFloatRightMissingPlaceholderAndReveal`.
- `internal/shell/window_test.go`: `TestDocumentTabButtonsCenterIcons`.
- Cursor/underline follow-ups (`internal/shell/hover_test.go`):
  `TestCtrlHoverShowsLinkPointerCursor` (hand over Markdown/raw HTML/CJK links, I-beam over
  prose and after release), `TestCtrlHoverUnderlinesWholeLink` (whole-label underline reaches
  the second word, segment geometry and source fidelity), `TestLinkUnderlineRectsWholeLabelForms`
  (formatted runs, raw HTML anchor, CJK label); `TestSemanticTokensPreserveCodeComboColour`
  and updated token-theme tests preserve the code combination colour via `TokenCode` overlay.
- Full repository verification is recorded in `docs/PROJECT_STATE.md` and
  `docs/HANDOFF.md` (gofmt/build/vet/tidy/diff-check, all package tests and race).
