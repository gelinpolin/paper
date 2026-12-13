# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-13 (Asia/Shanghai), continued after an interrupted visual check
- Agent role: Developer, implementing issues #2 (M1a), #3 (M1b) and #4 (M1c)
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: [#2](https://github.com/gelinpolin/paper/issues/2) (open for its manual
  click check); #4, #3 and #1 are closed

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
  - M1c: Enter on an item starts the next item (bullet, `1.`/`2)` with increment, nesting and
    indentation kept); Enter on an empty item ends the list; Tab/Shift+Tab indent and outdent by
    two spaces; each is one undo step. Enter elsewhere, a selection, and non-item lines pass to the
    editor untouched.
- Partially completed: AC-5's actual Cmd+click (needs a browser and a human).
- Not started: the rest of M1 — ordered lists, drawn bullets, recovery, copy filter.

## Evidence

- Files changed:
  - `internal/markdown/markdown.go` (+ test): link destination on the node, `LinkAt`
  - `internal/markdown/item.go` (+ test): `ItemAt` — marker, indentation, content start, emptiness
  - `internal/editing/list.go` (+ test): `ContinueItem`, `EndItem`, `IndentItem`
  - `internal/shell/input.go` (+ test): `OnInput` for Enter and Tab on a list item
  - `internal/projection/projection.go` (+ test): runs, nested-run resolution
  - `internal/document/document.go` (+ test): file state, `CanSave`, `Reload`
  - `internal/shell/shell.go` (+ `token_test.go`, `shell_test.go`): language, highlighter,
    link opening, reload, status
  - `docs/decisions/0005-inline-faces.md` (new), `docs/images/m1a-faces.png` (new),
    `docs/images/m1b-lists.png` (new)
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
- Manual checks required: Cmd+click a link and watch a browser open (AC-5).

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

Start M1d, the crash-recovery baseline. The research (this session) recommends an app-owned sidecar
under `App.Path(PathUserData)` — directory 0700, files 0600, a stamp of the original's size and
mtime — written 1 s after the last change and at most every 5 s, restored only when the original's
stamp still matches, and deleted after a successful save. MyGo's own `Documents[T]` autosave is
*not* adopted: it writes the user's .md itself and would displace paper's atomic save. The manual
Cmd+click for #2 is still outstanding.

## Work Lock

- Owner: none
- Issue: #2
- Branch/worktree: `main`
- Lock released? Yes (free)
