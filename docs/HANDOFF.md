# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-14 02:10 (Asia/Shanghai)
- Agent role: Lead orchestration; Developer and Reviewer subagents for Markdown kernel K2a; the
  reviewer's docs-only findings were applied by the lead
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: no new GitHub issue; #2 is closed and #9 remains open only for its manual
  crash-recovery check.

## Outcome

- Marked the two deferred MyGo visual gaps as requested: soft-wrap quote indent and quote text
  color, in `docs/ROADMAP.md`, `docs/PROJECT_STATE.md` and this handoff (`390b5b9`).
- Completed **K2a block images**:
  - A one-line paragraph whose only content is one image, or one link wrapping only that image, is
    a block image; the source line hides and a centered `ui.Image` block takes its place. A caret
    on the line reveals the exact source; source bytes never change.
  - Relative destinations resolve against the document directory; absolute paths, `data:` base64
    and local PNG/JPEG/GIF work; missing/unreadable/remote/no-document-path images show an alt
    placeholder; no network.
  - One worker decodes off the UI thread; the cache is keyed by resolved identity and failures are
    cached; a frame never reads or decodes; one coalesced `Context.Post` refresh updates the block.
  - The block preserves aspect ratio, caps at 640 DIPs, has a stable height (96 DIP placeholder)
    and is non-interactive, so a click falls through to the source line.
  - Tests cover the candidate limits, reveal, resolution, data/JPEG/missing/CJK, off-UI decode,
    decode-once cache, aspect/symmetry pixels, click-through, CRLF/last line, and the screenshot.
- Review verdict: code approvable; the only items were the ADR addendum (title not shown, narrow
  clipping, reference-style/percent-encoded/cache limits) and a reproducible screenshot path. Both
  are fixed in `afc7067`.

## Evidence

- Commits merged into `main`:
  - `a103d80` feat: draw block images from the document's own directory
  - `afc7067` docs: record the K2a image limits and make the screenshot reproducible
  - `777d208` Merge branch `feat/k2-images`
  - `390b5b9` docs: mark the deferred MyGo visual gaps and start K2
- Files:
  - `internal/markdown/image.go`, `image_test.go`, `markdown.go`
  - `internal/projection/projection.go`, `images_test.go`
  - `internal/shell/images.go`, `images_test.go`, `images_internal_test.go`, `shell.go`
  - `docs/decisions/0013-block-images.md`
  - `docs/images/k2-image.png`
- Commands (in the K2 worktree; main after the merge):
  - `gofmt -l .` → clean
  - `go build ./...` → clean
  - `go vet ./...` → clean
  - `go test -count=1 ./...` → all 8 packages ok
  - `go test -race -count=1 ./...` → all 8 packages ok
  - `go test -count=5 ./internal/markdown ./internal/projection ./internal/shell` → ok
  - `PAPER_SCREENSHOT=1 go test -run TestBlockImageScreenshot ./internal/shell` → wrote the
    900×900 `docs/images/k2-image.png`; the document path is now stable, so the status row is
    reproducible.
- Visual evidence: `docs/images/k2-image.png` — centered landscape, centered portrait with its
  aspect kept, and a CJK-alt placeholder for a missing picture.

## Working Tree

- `git status --short --branch`: `## main` plus the owner's pre-existing `M all-features.md`.
- Pushed: yes (`777d208`).
- Untracked files: none; `paper` is ignored.
- Preserved: the owner's `all-features.md` edit (the stray `asdasdas` line) was not touched.

## Decisions and Risks

- ADR 0013: block-image candidacy, line-granular reveal, the loader/threading, and the K2a limits.
- **Deferred MyGo visual gaps** (owner-marked 2026-12-14, not blocking K2): soft-wrap quote indent
  and quote text color; both need a MyGo change/fork, recorded in ROADMAP and ADR 0011.
- K2a limits: no title tooltip; narrow windows clip a wide picture instead of re-fitting; inline
  images mixed with text and images in quotes/lists/headings/tables stay source; reference-style
  images are promoted; percent-encoded local paths are not decoded; the cache is process-lifetime
  and destination-keyed; a linked picture does not open its link; very large images decode at full
  size.
- Risks: the cache assumes one document per `App`; the target cache is keyed by destination, so a
  future Open/Save-As must key by the document path too. The screenshot shows the user-visible
  status bar, not a live GUI run; the loader/block pixel tests are the evidence.

## Exact Next Action

Kernel K2b: HTML block/inline and hard breaks (two trailing spaces or `\`), then the remaining
inline gaps; extend the `all-features.md` corpus. After K2b, finish M2's find/replace and outline.

## Work Lock

- Owner: none
- Issue: #9 (manual check only)
- Branch/worktree: `main`
- Lock released? Yes (free)
