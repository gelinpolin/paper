# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-19 (Asia/Shanghai)
- Agent role: lead following the repository's team workflow — local issue draft, Architect ADR,
  Developer implementation/tests, verification and merge
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `feat/deferred-items` (from `cf5bbdf`, merged into local `main`)
- Related Issue / PR: `docs/issues/0009-deferred-items.md` (local; GitHub Issue not created),
  ADR 0023; no PR, no push

## Outcome

Deferred cleanup batch 1 is implemented, tested and merged into local `main`. Markdown source
remains the sole authoritative document; all caches/derived state are disposable.

- **Source/parse reuse (M3 conservative step):** `document.Document` caches the normalized
  source by editor buffer version (`SrcVersion`), and `App.ensureParsed` caches the parsed
  `markdown.Doc` plus outline, definitions text, quote lines, mark ranges and code tokens for
  that version. Selection/caret `Apply` no longer reparses or rebuilds code tokens; any edit
  falls back to a full parse. `BenchmarkEnsureParsedUnchanged1MB` ~360 ns/op, 0 allocs.
- **Table deferred interactions:** row/column moves (`editing.MoveTableRow/MoveTableColumn`)
  exposed under the cell context menu's "Move" submenu, preserving source spelling/outer pipes/
  prefix and active-cell follow with one undo. Tall tables (>10 rows) render in a 280-DIP inner
  ScrollView with a fixed 318-DIP block; shell `InputScroll` drives a persistent ScrollState
  over a hovered table and yields at ends. Shift+click / pointer drag multi-cell selection
  highlights with `Palette.SurfacePressed`; Delete/Backspace clears selected cells as one undo
  step via `editing.ClearTableCells`; Escape/outside press clears.
- **Raw HTML standalone images:** `markdown/html_image.go` parses a single-line HTML block
  that is exactly one `<img src=... alt=... title=...>` tag (quoted/unquoted values, self-closing,
  surrounding spaces, HTML unescape) into a block `Image` node; projection/shell reuse the
  existing image pipeline (percent paths, title tooltip, source limits, reload, line reveal).
  Inline/mixed/empty-src/trailing/multi-line HTML images stay source.
- **Docs:** ADR 0023 added; ADR 0013/0014/0016/0019 amended; local issue 0009 marked done;
  PROJECT_STATE / ROADMAP / TESTING / HANDOFF / WORK_LOCK updated.

## Evidence

Commands executed on `feat/deferred-items` after all code changes:

- `gofmt -l .` -> no output
- `go build ./...` -> ok
- `go vet ./...` -> ok
- `go mod tidy -diff` -> no output
- `go test -count=1 ./...` -> all 10 packages ok
- `go test -race -count=1 ./internal/markdown ./internal/projection ./internal/shell ./internal/editing ./internal/document` -> all ok
- `go test ./internal/shell -run '^$' -bench BenchmarkEnsureParsedUnchanged1MB -benchmem -benchtime=3x` -> ~360 ns/op, 0 B/op, 0 allocs/op
- Targeted tests run for parse reuse, source version cache, table moves/undo, tall table inner
  scroll, Shift+click/drag multi-cell clearing, HTML img parsing/projection/render/tooltip.

## Working Tree

- Branch `feat/deferred-items`: commits `ac06f0e` (parse/source reuse), `b3b2457` (table
  moves/scroll/multi-cell selection), `15f4d08` (standalone raw HTML img), plus this docs
  commit. Merged into local `main` with `--no-ff`; merge commit hash is recorded by the merge
  itself and the post-merge handoff note. Working tree clean; built `paper` ignored. Nothing
  pushed; no remote mutation.
- `docs/WORK_LOCK.md` released (FREE).

## Decisions and Risks

- ADR 0023: version-keyed source/parse reuse with conservative full-parse fallback; table menu
  moves + clamped inner scroll + rectangle clearing; HTML img block parsing through existing
  image pipeline.
- Remaining deferred items: stateful incremental parser diffing (only unchanged-source reuse
  landed), Math, raw `<details>/<summary>` folding and `<div align=center>`, `<sup>/<sub>`
  baseline, table drag handles reorder/resize and horizontal inner scroll, Mermaid zoom/pan/
  full-screen/clickable nodes and EOF closing fence, image same-size+mtime/content revalidation
  and UI-thread stat, MyGo soft-wrap quote border, full-UI CI runner, real-window manual matrix.

## Exact Next Action

Kernel completion and deferred cleanup batch 1 are merged into local `main`; automated gates are
clean. Continue deferred cleanup batch 2 on a fresh branch (stateful incremental parse or table
drag handles/Mermaid zoom depending priority), then run/record the owner-approved real-window
manual matrix. GitHub #10–#13 remain open in the tracker; no GitHub mutation without owner
approval.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (FREE)
