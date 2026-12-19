# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-19 (Asia/Shanghai)
- Agent role: lead following the repository's team workflow — local issue draft, Architect ADR,
  Developer implementation/tests, independent verifier review and fix pass
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `feat/kernel-completion` (from `4c3f983`, merged into local `main`)
- Related Issue / PR: `docs/issues/0008-kernel-completion.md` (local; GitHub Issue not created),
  ADR 0022; no PR, no push

## Outcome

The documented Markdown kernel limitations and polish items are implemented, verified and
merged into local `main`. Markdown source remains the sole authoritative document; all new
caches, anchors, marks, backgrounds, projections and image UI are derived and disposable.

- **Code token cache:** per-App bounded `codeTokenCache` (64 entries / 32 MiB LRU; SHA-256 key
  over language + each content line's prefix length + source bytes, offsets excluded; single
  block over budget not cached). `faces.Tokens` still clamps cached slices and never mutates
  them. Benchmark reuse ~2.8 ms vs ~24 ms for 1 MB Go code.
- **Safe Cmd/Ctrl+Enter block splitting:** `internal/editing/split.go` rewritten around line
  context: preserves paragraphs, quotes, list/task/ordered markers, ATX heading markers,
  combined quote/list/heading prefixes, and setext headings; refuses carets inside structural
  markers/closing hashes/underline/hidden blocks; closes unclosed fences (container continuation
  indent) before opening a paragraph; code-block paragraphs keep quote/list container prefixes.
  `internal/shell/input.go` consumes refused Cmd/Ctrl+Enter so the default newline cannot mutate
  the source.
- **Emoji shortcodes:** typed closing colon converts known shortcodes in prose and stays literal
  in code spans/fences; `inCodeRange` uses strict containment so boundaries before/after code
  convert; dead exported helpers removed.
- **Heading anchors & outline:** `AnchorLine` GitHub-style slug with used-slug collision map
  (including explicit suffix collisions), CJK/percent labels; shell `openURL` scrolls on
  `#fragment`; outline repeat-click posts direct `ScrollTo`.
- **Block images:** percent-decoded local paths; `DecodeBitmapScaled(4096)` + source header
  limits (16384 px/side, 64 Mi pixels); narrow-window width fit with width effect deferred while
  a table cell is active; linked images interactive/open URL and pointer only for links; title
  `Tooltip`; file-stamp (exists/size/mtime UnixNano) reload with generation guard; sole images
  in quote/list/task are blocks; stale comment fixed.
- **Definitions/tables:** complete multi-line definitions with quote prefixes; list-nested
  definitions detected via source-scanned item content start; `DefinitionsText` emits list
  definitions; shell caches `defsText` once per parse for table cells.
- **Marks/quote/code styling:** `MarkRanges` pairs only within the same block; mark
  `TextBackgrounds` combine with hover; quote plain text uses `TokenComment` base tokens while
  excluding fenced/indented/open-fence code; code lines get `Palette.Surface` background
  (Mermaid excluded); nested empty quotes extend to descendants; prefixed block-comment copy
  keeps its newline.
- **Review fixes:** all verifier Request-changes findings were addressed with regression tests
  (setext/markers, open fence close, emoji boundaries, quote code lines, cross-block marks,
  list definitions, slug collision, container prefixes, image cache/cursor/comment, cached
  definitions, dead emoji helpers, code cache byte/LRU/over-budget, active-cell resize,
  same-size same-mtime image cache boundary). UI-thread `statFile` per local image per Apply and
  same-size+same-mtime cache behavior are documented limits.
- **Docs:** ADR 0022 created; ADR 0011/0013/0014/0015/0016/0021 amended; local issue 0008;
  PROJECT_STATE / ROADMAP / TESTING / HANDOFF / WORK_LOCK updated.

## Evidence

Commands executed in this session on `feat/kernel-completion` (after final code changes):

- `gofmt -l .` -> no output
- `go build ./...` -> ok
- `go vet ./...` -> ok
- `go mod tidy -diff` -> no output
- `go test -count=1 ./...` -> all 10 packages ok (root, boundary, document, editing, markdown,
  markdowntest, mermaid, projection, recovery, shell)
- `go test -race -count=1 ./internal/markdown ./internal/projection ./internal/shell ./internal/editing ./internal/document` -> all ok
- `go test ./internal/shell -run '^$' -bench 'BenchmarkCodeLineTokens1MB|BenchmarkCodeTokenCacheReuse1MB' -benchmem -benchtime=3x`
  -> AMD Ryzen 5 5600: `BenchmarkCodeLineTokens1MB` 23,974,624 ns/op, 13,871,029 B/op, 68,396 allocs/op;
  `BenchmarkCodeTokenCacheReuse1MB` 2,776,800 ns/op, 1,646,602 B/op, 2 allocs/op
- `PAPER_SCREENSHOT=1 go test ./internal/shell -run TestCodeSyntaxHighlightScreenshot -count=1 -v` -> PASS
  (screenshot regenerated if changed)
- Targeted tests run repeatedly for new split/emoji/quote/mark/definition/cache/table/image cases.
- `git diff --check` -> clean

## Working Tree

- Branch `feat/kernel-completion`: commits `ce943b5` (cache), `3081032` (anchors), `1eaef48`
  (emoji), `a50a3d3` (image polish), `487b4d4` (outline repeat), `f9cacc8` (split),
  `89c727c` (image reload/title), `4397607` (table refs), `075ad74` (definitions/quote/copy),
  `a0af742` (polish rendering), `113ce6c` (multi-line definitions text), plus the review-fix
  docs commit. Merged into local `main` with `--no-ff` as merge commit `b4b2a47`;
  `main` working tree clean; the built `paper` binary is ignored. Nothing pushed; no remote
  mutation.
- `docs/WORK_LOCK.md` released (FREE).

## Decisions and Risks

- ADR 0022 records the cache, split safety, emoji, anchors, image and derived-rendering decisions
  and the rejected alternatives (no UI-thread file hashing, no line-keyed cache, no marker
  splits, no MyGo fork).
- Remaining limits: image same-size+same-mtime rewrite stays cached; `statFile` runs per local
  image per Apply; MyGo soft-wrap quote border only paints first row; raw HTML blocks/details/
  HTML images and `<sup>/<sub>` baseline stay source; Math deferred; M3 incremental parse
  deferred; table drag/reorder/resize/multi-cell deletion/inner scroll absent; real-window
  manual matrix includes M5d Mermaid and kernel/code visual checks not run headlessly.

## Exact Next Action

Kernel completion and code highlighting are merged into local `main`; automated gates are clean.
The next actionable step is the owner-approved real-window manual matrix (M5d Mermaid CJK/IME,
light/dark visuals, clamp/letterbox, pointer/click shield, copy/paste, screen-reader names, plus
light/dark visual check of code highlighting, quote muting, mark backgrounds and image polish),
recording results in `docs/TESTING.md`. GitHub #10–#13 remain open in the tracker; updating or
closing them requires owner approval and no GitHub mutation was made.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (FREE)
