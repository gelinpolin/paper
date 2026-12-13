# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-14 03:45 (Asia/Shanghai)
- Agent role: Lead orchestration; Developer and Reviewer subagents for Markdown kernel K2b; the
  lead applied the reviewer's one-line void-tag fix before merging
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: no new GitHub issue; #2 is closed and #9 remains open only for its manual
  crash-recovery check.

## Outcome

- Completed **K2b**:
  - Inline HTML tags hide while not edited and reveal at the caret; their text remains. Tags whose
    visible effect cannot be drawn (`img`, `br`, `hr`, inputs/media/script/style/textarea/title/svg)
    stay source.
  - A source-only element (`svg`, `picture`, `object`, `video`, …) keeps its whole embedded subtree
    source; formatting after the matching close hides again. A void `frame` no longer opens a
    context.
  - Inline and block HTML comments are invisible; a block comment after a list/task/quote prefix
    keeps that marker; comments inside raw HTML blocks stay source.
  - Raw HTML blocks (`div`, `details`/`summary`, block `img`) stay source: K2b has no native HTML
    renderer, so centering/folding/HTML images are explicit limits.
  - Hard breaks (two spaces or `\`) hide their marker, reveal at the caret and keep the source
    newline; soft breaks are untouched.
  - Entities decoded by the parser show their character; autolink labels stay raw (`&amp;` is not
    decoded into the URL); escaped and line-ending entities stay source.
  - Projection/copy and the corpus tests cover sections 11 and 2; screenshot `docs/images/k2b-html.png`.
- Reviewed: first round Request changes on autolink entity decoding and half-hidden source-only
  subtrees; both fixed with tests; re-review Approve. The lead added the `frame` void-tag fix and
  the optional-end ADR note.

## Evidence

- Commits merged into `main`:
  - `7d28c0c` feat: hide inline HTML, comments and hard-break markers
  - `c27cc14` fix: keep autolink entities and embedded HTML as source
  - `bb7d1e5` fix: keep void frame tags out of the source-only context
  - `af43737` Merge branch `feat/k2b-html`
- Files: `internal/markdown/{html,break,entity}.go` + tests, `markdown.go`, `projection/projection.go`,
  `editing/copy.go` + tests, `corpus_test.go`, `projection/html_test.go`, `shell/html_test.go`,
  `docs/decisions/0014-inline-html-comments-hard-breaks.md`, `docs/images/k2b-html.png`.
- Commands: `gofmt -l .` clean; `go build ./...`; `go vet ./...`; `go test -count=1 ./...` all 8
  packages ok; `go test -race -count=1 ./...` all ok; new suites `-count=5` ok; screenshot test
  regenerates the committed PNG; no `main.go`/`recovery`/`go.mod`/`all-features.md` changes.

## Working Tree

- `git status --short --branch`: `## main` plus the owner's pre-existing `M all-features.md` (the
  stray `asdasdas` line was restored after a merge clobbered it; it is preserved and not committed).
- Pushed: yes (`af43737`).
- Untracked files: none; `paper` is ignored.

## Decisions and Risks

- ADR 0014: inline tags, comments, source-only contexts, hard breaks, entities and the raw-HTML
  block limit.
- **Deferred MyGo visual gaps** (owner-marked 2026-12-14, not blocking K2): soft-wrap quote indent
  and quote text color; both need a MyGo change/fork, recorded in ROADMAP and ADR 0011.
- K2b limits: no `<mark>` background or sup/sub baseline; raw HTML blocks stay source (no
  centering/folding/HTML images); inline `br`/`hr`/`input`/media stay source; optional-end elements
  can extend the source-only context; table-cell entities stay source at rest; rendered copy of a
  prefixed comment can join lines.
- Risk: the owner's `all-features.md` edit is an uncommitted working-tree change; a merge must not
  clobber it again. Check it after every merge.

## Exact Next Action

M2 finish: add the outline sidebar (headings, click to scroll, toggle) and verify the editor's
built-in find/replace bar (Cmd+F, Cmd+Alt+F) in the app. Then M3: correctness corpus/fuzz,
incremental parsing evaluation, and large-document benchmarks.

## Work Lock

- Owner: none
- Issue: #9 (manual check only)
- Branch/worktree: `main`
- Lock released? Yes (free)
