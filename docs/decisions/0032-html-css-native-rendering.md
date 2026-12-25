# ADR 0032: Native HTML Block and Inline Rendering with Basic CSS

- Status: Accepted
- Date: 2026-12-22
- Related: ADR 0001 (source is authoritative), ADR 0003 (parser boundary), ADR 0004
  (live preview reveal), ADR 0014 (inline HTML comments/breaks), ADR 0027 (inline HTML script
  safety), owner request: extend existing HTML inline/block support with basic CSS.
- Amended by: ADR 0044 (HTML `<img>` accepts local WebP/SVG through the shared loader)

## Context

Raw HTML blocks were previously kept as visible source (K2b), while inline HTML tags were
hidden around their text. The owner asked for basic CSS support on HTML content: inline style
attributes, <style> rules, simple selectors, common text/box/flex properties, cascade and
inheritance, native rendering, and unchanged source/edit/undo semantics.

MyGo's editor token pipeline has a fixed set of token kinds and cannot carry arbitrary CSS
colors, sizes or box properties. MyGo does provide native `ui.Spans`/`ui.RichText` runs with
font/color/background/padding/radius, `ui.Column`/`ui.Row` flex containers, and style attrs
for width, height, margins, padding, borders, radius, alignment and gaps.

## Decision

1. **Pure style layer.** Add `internal/htmlcss`, independent of MyGo UI. It parses HTML
   fragments and the supported CSS subset, parses selectors (tag, class, id, compound,
   descendant, child, comma lists), computes specificity/order cascade with inline style
   priority, inherits common text properties, applies small browser-like defaults, resolves
   em/rem font-relative lengths to px and keeps percentages for the shell. Unsupported
   properties, values, selectors, at-rules, malformed declarations and unsafe values
   (`expression()`, `javascript:`, `url()`, `@import`, behavior) are ignored without
   invalidating other declarations.
2. **Projection descriptors, source untouched.** `projection.Build` parses every raw HTML
   block once, collects `<style>` text in document order into the rule set, computes styles,
   and emits `HTMLBlock` descriptors. Renderable blocks hide their source lines through the
   existing replacement mechanism and reveal on a selection touching the block, like a Mermaid
   block. Style-only blocks (only `<style>`/metadata) never become preview content; they hide
   when not revealed and show source for editing when touched. Declarations/script-only blocks
   stay source. Existing inline HTML tags without CSS keep their previous behavior.
3. **Inline HTML CSS.** Paired inline HTML elements in a Markdown paragraph with an inline
   `style` attribute or at least one matched CSS rule emit `HTMLInline` descriptors and render
   as a measured native inline object while the caret is away; touching the span reveals the
   ordinary inline tags/text for editing. Existing `<sup>/<sub>`, `<u>/<ins>`, `<mark>`,
   source-only tags and multi-line spans are left to their existing paths.
4. **Native rendering in the shell only.** The shell maps computed styles to MyGo: text runs
   through `ui.Spans` in `ui.RichText` (color, font size/weight/style, underline/strikethrough,
   inline background/padding/margin/radius), and block boxes through `ui.Column`/`ui.Row` with
   background, width/height, padding/margin, border, radius, flex-direction/reverse,
   justify-content, align-items and gap. `<style>`, `<script>`, metadata and `display:none`
   elements are never drawn. No WebView, HTML renderer, JavaScript execution, event handlers,
   external CSS loading or new dependency is introduced.
5. **Scope and limits.** Supported properties: `color`, `font-size`, `font-weight`,
   `font-style`, `text-decoration`, `text-align`, `background-color`, `width`, `height`,
   `margin`, `padding`, `border`, `border-radius`, `display`, `flex-direction`,
   `justify-content`, `align-items`, `gap`. Supported colors: named common colors,
   `#rgb/#rgba/#rrggbb/#rrggbbaa`, `rgb()/rgba()`, `hsl()/hsla()`. Pseudo-classes,
   pseudo-elements, attribute/universal/sibling selectors, media queries, external CSS, full CSS
   grid/flex engine, `font-family`, inline border/width/height/flex, wrapping inline styled
   objects, and `!important` precedence are not implemented. Percentage box spacing and radius
   use the editor content width; percentage width/height use MyGo's native percent lengths.

## Consequences

- HTML blocks now render natively and are hidden from source while outside the caret; source
  bytes, line endings, parser ranges and undo history are unchanged. `<style>` rules affect
  only rendering.
- Markdown and existing inline HTML/tag reveal, table, math, Mermaid, image, selection and
  Undo/Redo behavior remain intact; the old "raw HTML blocks stay source" tests were updated to
  the new projection contract (with doctype still staying source).
- Tests: `internal/htmlcss/htmlcss_test.go` (parsing, cascade, inheritance, unsafe values,
  units, defaults, border/flex), `internal/projection/htmlcss_test.go` (acceptance A-E),
  `internal/projection/html_inline_test.go`, `internal/shell/htmlcss_test.go` (native blocks,
  reveal, style element, Markdown mix, source integrity/Undo/Redo, flex/script safety) and
  `internal/shell/html_inline_test.go`.

## Amendment (2026-12-22): selectors, !important, font-family, inline root border

Status: accepted on `feat/htmlcss-more`; no change to the source-first invariant.

- **Selectors.** `internal/htmlcss` now matches attribute selectors
  `[attr]`, `[attr=value]` (quoted or unquoted) and `~=`, `|=`, `^=`, `$=`, `*=`
  with an optional `i` case-insensitive flag; adjacent (`+`) and general
  sibling (`~`) combinators; structural pseudo-classes `:first-child`,
  `:last-child`, `:only-child`, `:nth-child(an+b)` (odd/even/integers/basic
  `an+b`) and `:not(simple-selector)`. Attribute selectors and pseudo-classes
  count as class specificity; `:not()` contributes its argument's specificity.
  Unsupported pseudo-classes/pseudo-elements, malformed selectors and at-rules
  still parse to nothing without invalidating other rules.
- **`!important`.** Stylesheet and inline-style declarations keep the flag and
  cascade in author order: normal stylesheet rules (specificity/order), normal
  inline declarations, important stylesheet rules (specificity/order), then
  important inline declarations. This matches CSS precedence, including a
  stylesheet `!important` overriding a normal inline style and inline
  `!important` overriding a stylesheet `!important`.
- **Inline and block mapping.** `font-family` is parsed (first family, bounded
  quoting/name validation; CSS-wide keywords and unsafe values rejected),
  inherited, and mapped through the verified MyGo `style.Font` attribute on
  native RichText spans. A styled inline HTML root element's `border` (solid or
  dashed) and `border-radius` are drawn natively on the replacement wrapper,
  with its horizontal border width reserved in the measured replacement width;
  existing inline background/padding/margin/radius span mapping and block
  background/width/height/spacing/border/radius/flex mapping are unchanged.
- **Remaining limits.** Still out of scope: pseudo-elements/state pseudo-classes
  such as `:hover`, media queries, external CSS, a full CSS grid/flex engine,
  wrapping inline styled objects, and inline width/height/flex or nested inline
  borders (MyGo `ui.Span` has no box/border/width/height/flex properties and a
  replacement occupies one editor row, so those remain deferred rather than
  altering inline object geometry). `font-family` maps only the first family
  and relies on MyGo's native family resolution; unknown families fall back to
  the theme font. Tests: `internal/htmlcss/selectors_more_test.go`,
  `internal/projection/htmlcss_more_test.go`,
  `internal/shell/htmlcss_more_internal_test.go`,
  `internal/shell/htmlcss_more_test.go`.

## Amendment (#18, 2026-12-24): HTML block images, align attributes and max-width

Status: accepted on `feat/html-image-rendering`; source-first invariant unchanged.

- **Presentation attributes and max-width.** `internal/htmlcss` parses CSS `max-width`
  (with em/rem resolved during style computation) and maps HTML presentation attributes:
  `align="left|center|right|justify"` on block containers and images becomes `text-align`
  (the shell maps it to box alignment for non-flex blocks), and `width`/`height` on
  `<img>` become px or percentage lengths. Presentational hints sit before stylesheet/inline
  rules in the cascade. Unstyled blocks now leave `text-align` unset (visible default left)
  so a standalone raw HTML image can still default to centered.
- **Images inside rendered HTML blocks.** `<img>` nodes inside a renderable HTML block draw
  through the shared async image loader (`htmlImages`, `htmlImageDims`, `emitHTMLImage`),
  honoring `src`/`alt`/`title`, `width`/`height` attributes, inline/CSS
  `width`/`height`/`max-width`, container/img alignment and aspect ratio, clamped to the
  available column. Loading/missing/unsupported/remote images draw an alt-text fallback.
  `htmlNodeHeight`, `htmlTextHeight` and `htmlInlineContentHeight` account for image
  dimensions, so block height updates through the existing loader post-refresh + `Relayout`
  path. Revealed HTML blocks show only source (no source + image stack).
- **Limits.** `max-width` applies to image sizing only (non-image boxes ignore it); HTML
  block images do not float/wrap text or open links; fallback height is 96 DIP when no
  explicit height is known. Evidence: `internal/htmlcss` `TestAlignAndImagePresentationAttributes`,
  `internal/projection` `TestHTMLBlockContainerAlignProjected`, `internal/shell`
  `TestHTMLBlockImageRendersNative`, `TestHTMLBlockImageStyleAndContainerAlign`,
  `TestHTMLBlockImageFallbacksCJK`, `TestHTMLBlockImageTitleTooltip`,
  `TestHTMLBlockImageHeightUpdatesAfterLoad`, `TestImageDisplaySizeHTMLSizing`, and
  `internal/export` `TestPDFHTMLAlignAttributeAndImageAttrs`.

## Amendment (#20, 2026-12-24): inline HTML <img> tags

A complete single-line inline `<img ...>` tag outside a source-only container is now parsed
as a non-block Markdown `Image` node and rendered through the inline image path (ADR 0013
#20 amendment): `src`/`alt`/`title`, `width`/`height`/`max-width` as maximum bounds capped to
the line's MyGo row height, alt chip while loading/falling back, and reveal of the exact tag
source when touched. Empty-`src`, multi-line and source-only-container `<img>` tags still stay
source; styled inline HTML spans and block HTML images are unchanged.

## Amendment (#21, 2026-12-24): constrained HTML image widths and accessibility

Status: accepted on `fix/image-render-review`; source-first invariant unchanged.

- **Container content widths.** Percentage-sized `<img>` elements inside an HTML block now
  resolve against their container's effective content width: an explicit CSS width (which
  MyGo treats as border-box) or auto width (containing width minus horizontal margins) less
  padding and border. Flex-row children also share the row and shrink proportionally when
  their bases overflow. `htmlNodeContentWidth` and `htmlFlexRowWidths` feed the same width
  into `emitHTMLChildren`, `emitHTMLBox`, `htmlNodeHeight` and `htmlImageDims`, so images
  painted inside fixed-width, padded and flex containers fit the container and the measured
  block height matches the painted size.
- **Accessibility.** Loaded HTML-block images carry the same non-empty alt (falling back to
  `Image`) accessible label as placeholders while keeping title tooltips. The HTML block
  wrapper is exposed as a named group so assistive technology can reach rendered children
  instead of treating the whole block as an unnamed-content leaf.
- **Evidence.** `internal/shell` `TestHTMLBlockImageFitsConstrainedContainers` and
  `TestAccessibilityLoadedHTMLBlockImageAlt`.

## Amendment (#22, 2026-12-24): flex shares/gap, wide inline images and PDF inline HTML sizing

Status: accepted on `fix/image-layout-review`; source-first invariant unchanged.

- **Flex child shares and gap.** Flex-row width distribution subtracts `gap*(visible-1)`
  before computing child shares, splits leftover space among auto-width children, and
  returns border-box shares. `boxAttrs` emits each flex child's allocated share width
  (overriding its original CSS width/percentage), `htmlNodeContentWidth` treats an
  allocated share as the child's border-box width, and `htmlNodeHeightAllocated` propagates
  the same shares through height measurement so nested images/text stay inside the row.
- **Wide inline images.** `inlineImageDisplaySize` clamps its scale to the available editor
  column (`base/naturalW`) in addition to the line row height and explicit bounds, so a
  short-wide Markdown or raw HTML inline image never overflows or clips at the frame edge.
- **PDF inline raw HTML `<img>` percentages.** Inline raw HTML image atoms with percentage
  `width` or `max-width` re-resolve against the real laid-out paragraph width during line
  wrapping/refit, matching block HTML image sizing.
- **Evidence.** `internal/shell` `TestHTMLFlexRowSharesAndAllocatedContentWidth`,
  `TestHTMLFlexChildAllocatedWidths`, `TestHTMLFlexRowGapDistribution`,
  `TestInlineImageDisplaySizeClampsToColumn`, `TestInlineWideImageClampsToColumn`; and
  `internal/export` `TestPDFInlineRawHTMLImagePercentSizing`.

## 2026-12-24 amendment (ADR 0043)

- **Right-floated raw HTML images.** A standalone raw HTML block `<img>` with computed
  text-align right (`align="right"` or inline style) followed directly by one top-level
  paragraph flows that paragraph to its left in a derived block (`projection.Image.Float`,
  `shell.floatImageBlock`). The picture keeps HTML width/height/max-width sizing, shrinks
  to reserve at least 160 DIP for text plus a 16 DIP gap, uses a 96×96 or requested-size
  alt placeholder until loaded, and reveals the image line and paragraph source together
  when touched/clicked. Only this right-float case is supported; left/center images and
  HTML-block images keep their existing block layouts.
- **Link labels in HTML anchors.** Paired raw HTML `<a href>` inner text receives a
  projection `Link` run and is coloured link blue in the editor, matching Markdown link
  labels.
