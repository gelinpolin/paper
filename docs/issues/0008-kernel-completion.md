# Kernel completion — resolve documented Markdown kernel limits

- Status: **Done — implemented on `feat/kernel-completion`, independent verifier review
  (Request changes) addressed, merged into local `main` (2026-12-19). GitHub Issue not created
  (no owner approval for GitHub mutation).**
- Milestone: post-M5 kernel completion / polish (M2–M5 follow-ups)
- Type: Feature + fixes
- Decision: ADR 0022
- Related: ADRs 0011, 0013, 0014, 0015, 0016, 0021; `docs/issues/0007-code-syntax-highlighting.md`

## Context

The merged kernel had documented limitations that prevented it from being a complete usable
Source-first Live Preview editor: code tokenization repeated on every Apply; heading anchors did
not navigate; typed emoji shortcodes stayed literal; Cmd/Ctrl+Enter did not split blocks; block
images did not reload overwritten files, fit narrow windows, decode percent paths, show titles or
open linked images; multi-line/list definitions, quote muting, mark highlights, code backgrounds
and table document references were missing or incomplete. This issue bounds the cleanup.

## Scope

In scope: derived code-token LRU cache; heading anchor navigation and outline repeat click;
emoji shortcode conversion; Cmd/Ctrl+Enter block splitting; block image reload/fit/percent/link/
title/container cases; multi-line/list definitions, cached DefinitionsText and table refs;
`<mark>` background; muted quote text excluding code; code block background; nested empty quotes;
refused Ctrl/Ctrl+Enter consumption; regression tests and docs.

Out of scope (documented limits): raw HTML rendering/WebView/Math, table drag/resize, M5d manual
real-window checks, MyGo fork/upgrade, same-size+same-mtime image content detection.

## Acceptance Criteria

- [x] AC-1 Derived code token cache is bounded (64 entries / 32 MiB), LRU, keyed by language,
      line prefixes and content, reuses unchanged/moved blocks, excludes over-budget single
      blocks, and never mutates source or cached slices.
- [x] AC-2 `SplitBlock` splits paragraphs, quotes, list/task/ordered items, ATX/setext headings
      and fenced/open fences safely; refuses structural markers; preserves container prefixes and
      heading markers; open fences are closed before opening a paragraph; shell consumes refused
      Cmd/Ctrl+Enter.
- [x] AC-3 Typed emoji shortcodes convert in prose and stay literal in code spans/fences,
      including caret boundaries immediately before/after code and before a fence; undo behaves
      as documented.
- [x] AC-4 Heading anchors resolve labels/slugs with CJK/percent/duplicate collisions and scroll
      the editor; repeat outline click scrolls again.
- [x] AC-5 Block images decode percent paths, fit narrow windows, open linked images, show title
      tooltips, reload changed/deleted/recreated files with stale-result guard, render sole images
      in quotes/lists/tasks, and keep source unchanged; cursor pointer only for links.
- [x] AC-6 Multi-line and list/quote-nested definitions are hidden and extracted; table cells
      resolve document references via cached DefinitionsText; quote text is muted with code lines
      excluded; `<mark>` spans render background; code blocks paint a surface background excluding
      Mermaid; nested empty quotes reveal all prefixes; marks never pair across blocks.
- [x] AC-7 Tests and fixtures cover all review findings and test gaps; `gofmt -l .`,
      `go build ./...`, `go vet ./...`, `go mod tidy -diff`, full `go test -count=1 ./...`
      and race run pass; docs ADR/state/roadmap/testing/handoff updated.
- [x] AC-8 No new module dependency, no MyGo fork, parser boundary holds, no compatibility
      regression; branch merged locally into `main` with work tree clean and work lock released.

## Known remaining limits

Real-window manual visual checks remain unperformed; image same-size same-mtime rewrites rely on
stamp changes; `statFile` runs per local image per Apply; MyGo soft-wrap quote border stays
first-row; Math/raw HTML/table drag still deferred as documented in PROJECT_STATE/TESTING.
