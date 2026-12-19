# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-19 (Asia/Shanghai)
- Agent role: lead following the repository's team workflow — local issue draft, Architect ADR,
  Developer implementation/tests, verification and local merge
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `feat/inline-html-script` (from `main` `8eee42c`, merged into local `main`)
- Related Issue / PR: `docs/issues/0013-inline-html-script.md` (local; GitHub Issue not
  created), ADR 0027; no PR, no push

## Outcome

Simple inline `<sup>/<sub>` pairs now render smaller and baseline-shifted natively, merged
into local `main` as merge commit `7f03c2b` (feature commit `235a075`). Markdown source remains
authoritative and byte-identical.

- **Parser:** each block's inline nodes are paired on a `<sup>`/`<sub>` stack; a simple pair
  (non-empty plain inner text with no `<>`/line break, no inner nodes/entities, no line-broken
  tag) adds a `Script` node covering the span with `Text`, `Super`, line/block metadata while
  keeping the existing `InlineHTML` tag nodes for reveal/copy/outline. Table cells participate
  too. Nodes are inserted in source order; fuzz node-kind bound updated.
- **Projection:** `projection.Script` descriptor + empty whole-span replacement outside the
  selection; touching the span (caret/selection over inner text or tags) emits no Script and
  falls back to ordinary inline HTML markers/plain editable source. Unsupported rich pairs fall
  back without a Script.
- **Shell:** each Script becomes one `editor.Replacement` with `Content` and label
  (`superscript …`/`subscript …`), drawing `ui.Text` in the theme font at 0.72× size with
  baseline shift +0.30× (super) / −0.18× (sub); width measured by `ui.Shape` at the reduced size.
  Source untouched. Inactive table cells get shifted 10 DIP RichText spans; active cell
  projection maps a Script to inner-text replacement so nothing blanks.
- **Tests/evidence:** markdown pair/fallback tests, projection descriptor/reveal tests, shell
  object width/label/reveal/source tests, table-cell projection/style test; refreshed
  `docs/images/k2b-html.png` shows raised/lowered text. Headless only; real-window manual matrix
  remains unverified.
- **Docs:** ADR 0027, issue 0013 done, PROJECT_STATE / ROADMAP / TESTING / HANDOFF / WORK_LOCK.

## Evidence

Commands executed after all code changes on `feat/inline-html-script`:

- `gofmt -l .` -> no output
- `go build ./...` -> ok
- `go vet ./...` -> ok
- `go mod tidy -diff` -> no output
- `go test -count=1 ./...` -> all 10 packages ok
- `go test -race -count=1 ./internal/shell ./internal/markdown ./internal/projection ./internal/editing ./internal/document` -> all ok
- `PAPER_SCREENSHOT=1 go test -count=1 ./internal/shell -run TestK2bHTMLScreenshot` -> pass

## Working Tree

- Branch `feat/inline-html-script`: commit `235a075`, merged into local `main` with
  `--no-ff` as merge commit `7f03c2b`, followed by this docs commit. Working tree clean; built
  `paper` ignored. Nothing pushed; no remote mutation.
- `docs/WORK_LOCK.md` released (FREE).

## Decisions and Risks

- ADR 0027: additive Script parser node; whole-span projection outside selection; measured
  baseline-shifted replacement object; inline HTML source/reveal unchanged; table-cell fallback.
- Risks/limits: nested/entity/multiline/mismatched pairs stay plain inline text; active
  table-cell editor does not shift baseline; raw HTML blocks (`details`, `div`) stay source.
- Remaining deferred items: Math, raw HTML `details/div` centering/folding, Mermaid clickable
  nodes and EOF closing fence, MyGo soft-wrap quote border, full-UI CI runner, real-window
  manual matrix.

## Exact Next Action

Inline HTML script baseline is merged into local `main` and automated gates are clean. Continue
deferred cleanup batch 2 on a fresh branch (raw HTML details/div centering/folding, Mermaid
clickable nodes/EOF fence, Math depending priority), then run and record the owner-approved
real-window manual matrix. GitHub #10–#13 remain open in the tracker; no GitHub mutation without
owner approval.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (FREE)
