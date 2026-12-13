# Project State — Canonical Snapshot

> This file is the durable handoff point between sessions. Keep it concise, factual and current.
> Update it at the end of every meaningful work session.

## Identity

- Project: Native Source-First Markdown editor (working title TBD; binary `paper`)
- Product model: Typora-style Live Preview; Markdown source is the only authoritative document.
- UI platform: **MyGo Native UI, pinned `github.com/egoist/mygo v1.0.0-beta.12`** (1.0 engine).
- Parser: **MyGo `ui/markdown/parser`, wrapped by `internal/markdown`** (ADR 0003).
- Module path: `github.com/gelinpolin/paper` (confirmed 2026-12-13).
- Last verified: 2026-12-13, M0 implementation session.

## Current Status

- Overall phase: **M2 in progress** — code blocks (M2a) and tables (M2b) render; images next (M2c).
- Active milestone: M1 — Core Markdown editing.
- Active GitHub Issue: **[#2](https://github.com/gelinpolin/paper/issues/2)** (open only for its
  manual Cmd+click check); #5, #4, #3 and #1 are closed. Next: the copy-filter decision.
- Active branch: `main`.
- Working tree: clean; `main` is pushed to GitHub.
- Current work owner: none. `docs/WORK_LOCK.md` is free.

## What exists

```text
main.go                      the window, one file from os.Args
internal/markdown/           MyGo parser → byte ranges, delimiters included; no MyGo type escapes
internal/projection/         pure Build(doc, selections, mode) → hidden ranges + heading lines
internal/document/           open/save/edit with per-line line endings; atomic save
internal/editing/            ToggleEmphasis as one undo step
internal/shell/              the only package importing ui/style/editor.View
internal/boundary/           a test that fails if that boundary is crossed
```

Verified by tests: span precision (fresh parse of every construct, CJK included), byte-exact
round-trip (LF, CRLF, CR, mixed, no final newline, CJK, emoji/ZWJ, combining marks), atomic save,
one-step undo with selection restoration, invisible-marker caret stepping, and span-by-span
reveal. `go build ./...`, `go vet ./...`, `go test ./...`, `gofmt -l .` are clean.

## Confirmed Decisions

1. Markdown source is the single source of truth (ADR 0001).
2. Typora-style Live Preview, not a canonical rich-text model (ADR 0001, `docs/PRODUCT.md`).
3. MyGo Native UI is the platform; M0 pins `v1.0.0-beta.12`, the product baseline waits for
   `v1.0.0` (ADR 0002 verification section).
4. Only the app shell may import `ui`, `style` or `editor.View`; `markdown`, `projection`,
   `document` and `editing` stay independent of the UI generation (ARCHITECTURE §3, enforced by
   `internal/boundary`).
5. Markdown parsing uses MyGo's source-preserving parser behind a local boundary; Goldmark is not
   a runtime dependency (ADR 0003).
6. Inline syntax reveals span by span; line and block reveal were implemented and rejected
   (ADR 0004). Inline faces come from a Markdown language's tokens fed by the projection
   (ADR 0005).
7. Canonical coordinate is the UTF-8 byte offset; the only other coordinate the app owns is the
   line index (ARCHITECTURE §4).

## Acceptance status for issue #1

| AC | Status |
|---|---|
| AC-1 build, pin, vet, gofmt | done |
| AC-2 parse → project, boundary kept | done (`internal/boundary` enforces it) |
| AC-3 span precision, CJK, incomplete input | done |
| AC-4 no second document model | done (`TestApplyRebuildsFromSource`, `TestRebuildIsIdentical`) |
| AC-5 byte-exact persistence, endings kept | done |
| AC-6 reveal decision recorded | done (ADR 0004 + `TestRevealModes`) |
| AC-7 caret/selection around hidden markers | done; the hidden-line sub-case cannot arise in M0 (no blocks) |
| AC-8 one undo step, selection restored | done |
| AC-9 CJK IME, manual | done — human check 2026-12-13, no dropped characters |
| AC-10 copy semantics recorded | done (ADR 0004, `TestCopyCarriesSourceMarkers`) |
| AC-11 scope guard | kept: no tables, images, blocks, settings or custom text editing |

## Acceptance status for issue #2 (M1a)

| AC | Status |
|---|---|
| AC-1 runs in source bytes | done (`TestRuns`, `TestRunsDoNotDependOnReveal`) |
| AC-2 language + pure tokenizer | done (`TestTokenRuns`, `TestLineRuns`) |
| AC-3 bold/italic/code faces | done, screenshot `docs/images/m1a-faces.png` |
| AC-4 faces steady across reveal | done (`TestRunsDoNotDependOnReveal`) |
| AC-5 links | done — inline, titled, reference, autolink, mail and bare-URL links all open; definitions are hidden (ADR 0010) (`TestSection10LinksOpen` clicks section 10 of `all-features.md` through `ui.Tester`); the word-level definition highlight is off; holding Ctrl over a link fills the link's bytes and the status bar names it (ADR 0008, ADR 0009) |
| AC-6 external change guard | done (table tests in `internal/document`) |
| AC-7 status + reload | done (`TestSaveRefusesWhenFileChanged`, `TestReload`) |
| AC-8 regression | done: build, vet, gofmt, all tests clean; no new direct dependency |

## Acceptance status for issue #3 (M1b)

| AC | Status |
|---|---|
| AC-1 drawn bullet, task item untouched | done (`TestBullets`, `TestBulletTextReachesEditor`) |
| AC-2 ordered markers untouched | done (`TestMarkers` ordered case, `TestBullets`) |
| AC-3 reveal | done (`TestBulletReveals`) |
| AC-4 buffer unchanged by a shorter text | done (projection never edits; `TestApplyRebuildsFromSource`) |
| AC-5 regression | done: build, vet, gofmt, full suite |
| AC-6 screenshot | done, `docs/images/m1b-lists.png` |

## Acceptance status for issue #5 (M1d)

| AC | Status |
|---|---|
| AC-1 store | done — `TestStoreRoundTrip`: atomic write, file 0600, directory 0700, read back |
| AC-2 stamp | done — `TestMatches` (changed size and a removed file both stop matching) |
| AC-3 keeper | done — `TestKeeperWritesAndClears`: writes after the quiet period, clears when saved |
| AC-4 restore | done — `TestRestore`: matching copy loads as an unsaved edit, stale copy is refused |
| AC-5 save discards | done — `App.Save` calls the keeper's `Discard` |
| AC-6 file untouched | done — `TestKeeperWritesAndClears` asserts the .md bytes stay as they were |
| AC-7 regression | done: full suite, boundary test holds (`recovery` imports only `editor`) |

## M2b — tables (issue #8)

| Check | Status |
|---|---|
| table recorded with rows, header, aligns | done (`TestTableNode`) |
| whole block hidden, grid returned | done (`TestTableHidesAndReveals`) |
| one block per table, buffer unchanged | done (`TestTableRendersAsBlock`) |
| height matches the drawn rows | measured 89 DIP at a 92 estimate after dropping the cells' `Width(0)` |
| screenshot | `docs/images/m2b-table.png` |

## M2a — fenced code blocks (issue #7)

| Check | Status |
|---|---|
| fenced block node with language and inner range | done (`TestCodeBlockNode`) |
| both fences hidden, code lines named | done (`TestCodeBlockFences`) |
| code in a monospace face, buffer unchanged | done (`TestFencedCodeBlock`) |
| reveal when the caret is inside | done |
| indented code untouched, no Markdown inside a fence | done |
| screenshot | `docs/images/m2a-code-block.png` |

## M1e — copy filter (ADR 0007)

| Check | Status |
|---|---|
| Cmd+C copies rendered text | done (`TestCopyFiltered`): `**bold**` → `bold` |
| Partial selection keeps syntax | done (`TestCopyPartialConstruct`): `**bo` |
| Cmd+Shift+C copies source | done (`TestCopyFiltered`) |
| Menu Copy follows | done through the `InputCommand` path (same function) |
| Cut unchanged | source in M1, recorded in ADR 0007 |

Not verified by hand: the launch wiring (`startRecovery` in `main.go`) — it needs a real crash or a
manually planted copy; unit tests cover the store, the keeper and restore.

## Acceptance status for issue #4 (M1c)

| AC | Status |
|---|---|
| AC-1 item query | done (`markdown.ItemAt`, `TestItemAt`) |
| AC-2 Enter continues | done by the **editor** (ADR 0006): `TestEditorContinuesLists` runs `editor.Newline` through the app — bullets, `1.`/`2)` increment, CJK, nesting |
| AC-3 empty item ends the list | done by the editor; covered in `TestEditorContinuesLists` |
| AC-4 Enter untouched elsewhere | no interception at all: every Enter goes to the editor |
| AC-5 Tab/Shift+Tab | done (`TestIndentItem`, `TestTabIndentsAndOutdents`); never below the margin |
| AC-6 one undo step | done (`TestContinuationIsOneUndoStep`, `TestListCommandIsOneUndoStep`) |
| AC-7 regression / IME | suite, build, vet, gofmt clean; IME is safe by construction — nothing of ours sees a composition key |

## Next Action

Decide the copy filter (M1): whether Cmd+C copies rendered text or source bytes, recorded in ADR
0004's follow-up. Also have a human Cmd+click a link to close #2, and a manual crash-recovery pass
(kill the app with unsaved edits, reopen).

## Blockers / Unknowns

- **CJK IME is verified by a human only.** No automated test can drive a system IME; the
  editor's own composition behaviour is covered upstream (`TestCodeEditorComposition`).
- **Copy keeps Markdown markers**; M1 must decide whether to filter them (ADR 0004).
- **Beta pin**: `v1.0.0-beta.12` is a beta with near-daily releases; the shell boundary keeps a
  bump to `v1.0.0` cheap. Re-check for the final release before M1.
- Trailing ATX hashes are hidden (`## H2 ##`), but closing hashes inside a heading's own block
  are not styled differently — cosmetic, M1.
- Images are parsed but not projected; they stay source (M2).

## Last Session Handoff

See `docs/HANDOFF.md`.
