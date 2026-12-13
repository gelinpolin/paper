# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-13 (Asia/Shanghai), continued after an interrupted visual check
- Agent role: Developer, implementing issues #2 (M1a), #3 (M1b), #4 (M1c), #5 (M1d) and #6 (M1e)
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: [#2](https://github.com/gelinpolin/paper/issues/2) (open for its retry with
  the status line); #6, #5, #4, #3 and #1 are closed

## Outcome

- Completed:
  - Inline faces: strong bold, emphasis italic, code tinted, through a Markdown `Language` token
    pipeline fed by the projection (ADR 0005). Markers stay hidden; faces are steady when the
    caret reveals them.
  - Links: `markdown.LinkAt` returns a link's destination for an offset; the shell opens only
    `http`, `https` and `mailto` through `Context.OpenURL`.
  - External-change guard: the document records size and mtime at open and after each save;
    `CanSave` refuses a file that changed or was removed, `Save` leaves it untouched, and
    `Cmd+Shift+R` reloads through `Buffer.Reset` when the buffer has no unsaved edits.
  - Screenshot evidence in `docs/images/m1a-faces.png`.
  - M1b: a plain item's marker draws `• ` (with its space), an ordered item keeps `1.`, and a task
    item keeps `- [ ]` until M2 draws a check box. Screenshot `docs/images/m1b-lists.png`.
  - M1c: Enter continuation turned out to be **the editor's** `markdownNewline`, which runs because
    the app's language is named "Markdown". The duplicate code (ContinueItem, EndItem) was removed
    and the behavior is pinned by tests that run `editor.Newline` through the app (ADR 0006).
    Tab/Shift+Tab indentation of an item stays ours: the editor's Tab inserts at the caret instead.
  - M1d: a recovery sidecar under `mygo.App.Path(mygo.PathUserData)/recovery`, written by a keeper
    goroutine 1 s after the last edit and at most every 5 s, restored at launch only when the file's
    size and mtime still match, and discarded after a successful save. The .md is never written by
    recovery.
  - Link click: an integration test drives Ctrl+click through `ui.Tester` over every link of
    `all-features.md` (the owner's fixture) and asserts `OpenedURLs`; the save/open is also
    confirmed in the status bar ("Opening <url>"). MyGo's Ctrl+hover underline is word-based by
    design (`input.go` `linkAt` uses `wordAt`); a click anywhere in the link's source range still
    opens the whole destination, because `markdown.LinkAt` tests the node's range.
  - Link affordance (ADR 0008, revised): the editor's word-level definition highlight is disabled; holding Ctrl over a link fills the whole link (pixel-tested), and the status bar names it. The hover popup was dropped: it does not follow the pointer. Link reference definitions are hidden as blocks (ADR 0010).
  - M2b: a GFM table hides its lines and shows a bordered grid in their place, built from the
    parser's rows; a caret inside brings the source back (issue #8). Cell `Width(0)` was the
    measurement trap: it made a three-row block measure 265 DIP instead of 89.
  - M2a: fenced code blocks keep their code in the buffer, hide both fence lines and draw the code
    in a monospace family (issue #7). The research for the rest of M2 is in this handoff's next
    action: tables need a stand-in block (`SetBlocks`), images attach to a block under their line.
  - M1e: Cmd+C copies the selection as the preview shows it (constructs wholly inside lose their
    markers, a bullet becomes `• `), Cmd+Shift+C copies source, the edit menu's Copy follows, and an
    empty selection still copies whole lines. ADR 0007; limits: cut stays source, multi-cursor copy
    takes only the primary selection.
- Completed: the link click path, proven by an integration test over the owner's fixture.
- Not started: the rest of M1 — ordered lists, drawn bullets, recovery, copy filter.

## Evidence

- Files changed:
  - `internal/markdown/markdown.go` (+ test): link destination on the node, `LinkAt`
  - `internal/markdown/item.go` (+ test): `ItemAt` — marker, indentation, content start, emptiness
  - `internal/editing/list.go` (+ test): `IndentItem` (Enter continuation was removed)
  - `internal/shell/input.go` (+ test): `OnInput`, Tab only, on an item's line
  - `internal/recovery/recovery.go` (+ test): store, stamp, restore, keeper
  - `main.go`: recovery startup, restore before the window, keeper stopped after `Run`
  - `internal/projection/projection.go` (+ test): runs, nested-run resolution
  - `internal/document/document.go` (+ test): file state, `CanSave`, `Reload`
  - `internal/shell/shell.go` (+ `token_test.go`, `shell_test.go`): language, highlighter,
    link opening, reload, status
  - `docs/decisions/0005-inline-faces.md`, `docs/decisions/0006-list-continuation.md` (new),
    `docs/images/m1a-faces.png`, `docs/images/m1b-lists.png` (new)
  - `docs/ARCHITECTURE.md`, `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/HANDOFF.md`
- Commands run (results):
  - `go build ./...` → clean
  - `go vet ./...` → clean
  - `gofmt -l .` → clean
  - `go test ./...` → `ok` for boundary, document, editing, markdown, projection, shell
  - `go build -o /tmp/paper-app . && /tmp/paper-app /tmp/paper-faces.md` → window ran; window
    screenshot at 928×729 shows `# Title`, `A **bold** and *italic* and `code` word.` and a link,
    markers hidden, faces applied
- Test results: all packages pass. No assertion depends on host fonts or pixels.
- Manual checks required: none for M1a's AC-5 (automated now); the owner's report that a click did
  nothing needs one retry with the new status line to tell app from desktop.

## Working Tree

- `git status --short --branch` after the session commit: `## main`, clean.
- Pushed: `main` → `https://github.com/gelinpolin/paper.git` (the remote's own `Initial
  commit`, which held only `LICENSE`, was merged first; the two histories were unrelated).
- Untracked files: none.
- Preserved: nothing outside the repository was touched; the fixture and binaries are in `/tmp`.

## Decisions and Risks

- New decision: ADR 0005 — inline faces come from a Markdown language's tokens.
- Known limitations:
  - Strikethrough cannot be expressed (`TokenStyle` has colour, bold and italic only), so `~~x~~`
    stays source.
  - Code spans get a colour, not a background or another family.
  - Reload refuses when the buffer has unsaved edits instead of asking; a dialog is M1 follow-up.
  - Copy still carries Markdown markers (ADR 0004).
- Risks:
  - The pin is a beta; the shell boundary still keeps a bump to `v1.0.0` to one package.
  - The tokenizer reads the app's run table on the UI thread; if highlighting ever moves off it,
    that table needs a guard.

## Exact Next Action

M2c, images: a `ui.Image` in an `editor.Block` under the line that names the picture, with the
`![alt](src)` bytes hidden while the caret is elsewhere. Resolve a relative path against the
document's directory, decode off the main thread, and cache by path so scrolling does not re-decode.
Keep the block height close to the picture's aspect ratio to avoid measure thrash.

## Work Lock

- Owner: none
- Issue: #2
- Branch/worktree: `main`
- Lock released? Yes (free)
