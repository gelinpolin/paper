# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-19–2026-12-20 (Asia/Shanghai)
- Agent role: lead following the repository's team workflow — local issues, ADRs,
  implementation/tests, verification and local merges
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branches merged into local `main` this session: `feat/table-drag-scroll`,
  `feat/image-revalidation`, `feat/inline-html-script`, `ci/headless-ui-tests`
- Related Issues / PRs: local `docs/issues/0011-table-drag-scroll.md`,
  `0012-image-revalidation.md`, `0013-inline-html-script.md`, `0014-headless-ui-ci.md`;
  ADRs 0025–0027; no PR, no push. GitHub #10–#13 untouched.

## Outcome

Four deferred-cleanup batches are implemented, verified and merged into local `main`.
Markdown source remains the sole authoritative document throughout.

1. **Table drag/scroll (ADR 0025, issue 0011)** — merge `3737770` (feature `dc37e44`):
   row/column drag reorder handles (one source transaction/undo, works while a cell is active),
   derived column resize handles (88–1200 DIPs, reactive width epoch, no source/height/undo
   changes), horizontal inner scrolling with wheel/Shift+wheel and end clamping in the shared
   two-axis table scroll state, custom widths rotating with moved columns and resetting on
   column-count changes, and a shared `editorContentWidth` matching MyGo's block width for
   table/image/Mermaid fit.
2. **Image revalidation (ADR 0026, issue 0012)** — merge `453c8fa` (feature `97ef979`):
   no UI-thread file I/O (stat/read/hash/decode all on the image worker), one coalesced recheck
   per entry, stamp changes reload immediately, same-size/same-mtime content re-read/hash after
   the 2s cooldown (different digest reloads, identical digest only updates metadata), refresh
   posted only when state/bitmap changed, injectable clock/stat hooks and deterministic tests.
3. **Inline HTML sup/sub baseline (ADR 0027, issue 0013)** — merge `7f03c2b` (feature
   `235a075`): paired simple `<sup>/<sub>` spans gain an additive `Script` parser node;
   projection hides the whole span outside selection and reveals ordinary inline HTML/source
   on caret entry; shell draws measured `ui.Shape` objects with 0.72× size and baseline shift
   (+0.30×/−0.18×, labels); table cells use inner-text projection and shifted inactive spans;
   unsupported rich pairs fall back to plain inline text; refreshed `k2b-html.png`.
4. **Headless UI CI (issue 0014)** — merge `461041b` (feature `e411cb0`): added an
   `ubuntu-latest` `ui` job running whole-tree gofmt, full build/vet, headless
   shell/mermaid/boundary suites and focused race; verified locally with `DISPLAY` unset and
   YAML parsed. The workflow itself has not run on GitHub from this session.

Docs updated across batches: ADRs 0025–0027, issues 0011–0014, PROJECT_STATE, ROADMAP, TESTING,
HANDOFF, WORK_LOCK. Real-window rendering/IME/clipboard/AT checks remain unverified manual work.

## Evidence

Commands run after the final code changes (all on the relevant branch, repeated on `main`):

- `gofmt -l .` -> no output
- `go build ./...` -> ok
- `go vet ./...` -> ok
- `go mod tidy -diff` -> no output
- `go test -count=1 ./...` -> all 10 packages ok
- `go test -race -count=1 ./internal/shell ./internal/markdown ./internal/projection ./internal/editing ./internal/document` -> all ok
- `env -u DISPLAY go test ./internal/shell ./internal/mermaid ./internal/boundary` -> ok
- `env -u DISPLAY go test -race ./internal/shell` -> ok
- Screenshots regenerated: `table-interaction.png`, `table-horizontal-scroll.png`,
  `k2b-html.png`.

## Working Tree

- `main` contains merge commits `3737770`, `453c8fa`, `7f03c2b`, `461041b` and their docs
  commits, followed by this docs commit. Working tree clean; built `paper` ignored. Nothing
  pushed; no remote mutation.
- `docs/WORK_LOCK.md` released (FREE).

## Decisions and Risks

- ADR 0025: derived per-line table widths; shared editor content width (pinned MyGo 10 DIP
  scrollbar track); ScrollBoth table box; source edits only on reorder release; shrink overlay
  scrollbar caveat for wide tall tables.
- ADR 0026: worker-only image I/O; stamp-first validation + content digest on request-driven 2s
  cooldown; state/bitmap-change-only refresh; no watcher/timer.
- ADR 0027: additive Script node; measured baseline-shifted replacement objects; reveal at span
  boundaries; active table cell plain inner-text; rich pairs fall back; raw HTML blocks stay
  source by ADR 0014.
- Issue 0014: Linux headless UI CI verified locally; macOS/Windows UI suites and real-window
  matrix remain unverified; the workflow itself has not run remotely.

## Exact Next Action

Local `main` is clean with all automated gates passing. Remaining deferred items are Math
(no native MyGo renderer), raw HTML block `details/div` centering/folding (currently source by
ADR 0014 design), Mermaid clickable nodes and EOF closing fence without a trailing newline
(MyGo upstream block), and the MyGo soft-wrap quote border (upstream gap). Next: either take one
of those only with an explicit decision change, or run and record the owner-approved real-window
manual matrix. GitHub #10–#13 remain open; no GitHub mutation without owner approval.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (FREE)
