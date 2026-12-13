# ADR 0009: Every Link Form Is a Link

- Status: Accepted for M1
- Date: 2026-12-13
- Related: ADR 0008, issue #2

## Context

The owner tested the fixture's section 10, "链接", and reported that links did not work at all.
Section 10 shows six forms:

    [CommonMark 规范](https://spec.commonmark.org/)     inline
    [GitHub](https://github.com "一个代码托管站")        inline with a title
    [GPUI]                                             reference
    <https://gpui.rs>                                  angle autolink
    <someone@example.com>                              mail autolink
    https://example.com/a/b?c=d&e=f                    bare URL (GFM)

`internal/markdown` had `if in.Auto { return Node{} }` in its inline conversion, so the three
address forms — angle autolink, mail autolink and bare URL — never became nodes. They were not
hidden, not styled, not hovered and not clickable: three of section 10's six links were dead, and a
click on them did nothing at all.

The parser itself had them right: `parser.Inline` carries `Kind == parser.Link` with `Auto: true`
and a resolved `Dest` (`mailto:` added for a bare address, `http://` for `www.`), and its children
give the angle brackets their ranges.

## Decision

1. Autolinks become `Link` nodes like every other link, with their destination and the markers that
   hide `<` and `>`; a bare URL has no markers because there is nothing to hide.
2. A click is handled twice over: by the editor's definition click (`OnDefinition`) and, before it,
   by the app's own `InputPointerDown` in `OnInput`, which opens the link under the pointer and takes
   the press. The app's path does not depend on the editor's definition wiring or on
   `NoDefinitionLink`.
3. The status bar names the link under the pointer (`https://…`) and says `Opening <url>` when one is
   opened, so a failure is visible instead of silent.

## Consequences

- All six forms of section 10 are links: hidden markers, hover name, Ctrl+click.
- A `www.` URL is opened as `http://www.…`, the parser's own normalization; there is no attempt to
  guess `https`.
- Link text is drawn in the theme's link colour. MyGo's `TokenStyle` has no underline, so the
  fixture's "black with an underline" cannot be reproduced in this generation; the underline appears
  only as the editor's hover affordance, which this app turns off (ADR 0008).
- The pointer press is taken on a link, so a Ctrl+click on a link does not move the caret.

## Evidence

- `internal/markdown/link_forms_test.go`: `LinkAt` for inline, titled, reference, autolink, mail and
  bare URL; `TestAutolinkMarkers` for the angle brackets.
- `internal/shell/link_section_test.go`: `TestSection10LinksOpen` reads section 10 out of
  `all-features.md`, clicks every link with `ui.Tester` and asserts the six destinations in order.
- `docs/images/section10-links.png`: the real window with section 10, angle brackets of the two
  autolinks hidden.
