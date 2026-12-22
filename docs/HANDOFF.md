# Latest Session Handoff

## Session

- Date/time: 2026-12-22 (Asia/Shanghai; includes late follow-up fix for prompt-before-save behavior)
- Agent role: root implementation session (owner request: implement all production-readiness gaps identified in the audit, test, and push)
- Workspace / repository path: /home/nikki/Documents/go/paper
- Branch: main (batch merged and pushed to origin/main/main; no pending merges)
- Related ADRs: 0018/0030/0032 amendments, 0033, 0034, 0035, 0036, 0037, 0038

## Task

Owner asked to implement every production-readiness gap from the audit (file lifecycle/management,
workspace/file tree, settings/zoom/fullscreen, images/assets, HTML/CSS extensions, table keyboard
selection, HTML export, packaging/release docs, hardening) using parallel workers, verify with
tests, and push directly.

## Outcome (all merged on main)

- **Desktop document lifecycle (ADR 0035):** MyGo `NewDocuments` with immutable `editor.Snapshot`
  content; CLI `paper [-h|--help] [-v|--version] [--] [file.md ...]`; one window per document;
  native File/Edit roles (New/Open/Open Recent/Save/Save As/Revert/Close/Quit, macOS
  Duplicate/Rename/Move To/Revert); explicit save only (`AutosaveOff`) + `AskOnQuit: true`
  Save/Discard/Cancel prompts on close/quit for every edited document; MyGo recovery copies,
  conflict/deleted/read-only handling; relative paths follow Save As/Rename/Move; exact
  line-ending/UTF-8 snapshot preservation.
- **Workspace file tree + preferences + View menu/zoom (ADR 0036):** Files/Outline mutually
  exclusive sidebar; Open Folder, New File/New Folder/Rename prompt, confirmed Delete, Refresh;
  current-file highlight/ancestor expand; guarded path containment; `settings.json` (workspace,
  sidebar visibility, zoom) persisted/shared across windows; native `ui.Context.SetZoom` 0.5-3
  with shortcuts; View menu + fullscreen role.
- **Images/assets (ADR 0037):** native image picker; clipboard PNG paste (PNG preferred over
  text, table/cell routing preserved); OS file drop (images inserted, .md documents opened);
  in-folder relative references or copies to `<docDir>/assets/` with unique names via
  `internal/assets`; one undo step per insertion; untitled documents report save-first status.
- **Table keyboard grid selection (ADR 0030 amendment):** arrows move/collapse, Shift+arrows
  extend, Tab/Home/End, table-scoped Cmd/Ctrl+A, Enter edits, Escape clears, scroll-into-view,
  stale-selection fallthrough; starts from Shift+click/drag or Escape in an active cell.
- **HTML/CSS extensions (ADR 0032 amendment):** attribute/structural/:not()/sibling selectors,
  `!important` cascade ordering, `font-family` native mapping, inline root border/radius, inline
  relative font sizes resolved against heading context; pure parser/tests.
- **Standalone HTML export (ADR 0038 + ADR 0018 amendment):** pure-Go `internal/export` with safe
  escaping/URL policy and embedded CSS; `File > Export to HTML...` (label uses the ellipsis
  character) native Save dialog, default `<doc>.html` / `Untitled.html`, atomic write,
  `Exported to <basename>` / `Export failed: ...` status; no PDF/print; Mermaid fence ending at EOF
  without newline verified as an upstream MyGo editor line-hiding limitation with regression
  coverage.
- **Packaging/docs:** README (Chinese + English summary), docs/INSTALL.md, Makefile,
  scripts/build.sh, cross-platform release workflow, CI package coverage, verified `mygo.json`
  metadata including `fileAssociations`, third-party notices (including Pele/Mermaid/Lucide
  embedded bundle), updated user manual, feature checklist, testing matrix, roadmap and state.
- **Prompt-before-save correction (late follow-up):** owner observed an edit saved immediately
  on exit without a prompt because `AutosaveInPlace` + 2 s/blur autosave made MyGo's close/quit
  path write silently. Switched `documentOptions` to `AutosaveOff` + `AskOnQuit: true`: pause/blur
  never writes the `.md`; Ctrl/Cmd+S or choosing Save in the close/quit prompt is the only disk
  write; Close/Quit prompt Save/Discard/Cancel for edited docs; recovery copies still protect
  crashes. Added regression test `TestDocumentOptionsPromptBeforeSaving` and updated all docs.
- **Review hardening:** workspace delete rejects `..`/roots and UniquePath cannot spin; case-only
  rename; HTML raw-text Unicode byte-length panic fixed; Windows settings permission test guard;
  asset imports reject non-regular files, cap reads, refuse escaping assets symlinks and escape
  alt text; CLI rejects non-regular/unreadable files; snapshot read rejects invalid UTF-8/NUL;
  File > Save is a custom synchronous menu item that flushes active table cells and pushes the
  latest snapshot before MyGo saves; close/quit flush hooks; startup migration of legacy
  `<userData>/recovery/` sidecars into MyGo recovery layout with `recovery.legacy` backup.

Parallel worktrees under `/home/nikki/Documents/go/paper-wt/` were used for all workstreams; all
branches are merged. They can be pruned later.

## Verification (actually executed after final code/docs merges)

From `/home/nikki/Documents/go/paper` on final main (2026-12-22):

- `gofmt -l .` -> no output, exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` -> exit 0
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` -> all 16 packages ok (shell 2.766s), exit 0 (includes `TestDocumentOptionsPromptBeforeSaving`)
- `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` -> all 16 packages ok (shell 15.690s), exit 0
- `go mod tidy -diff` -> no diff, exit 0
- `git diff --check` -> clean, exit 0
- CLI smoke: `go run . --help`, `go run . --version` -> usage / `paper dev`, exit 0
- Earlier baselines also ran packaging `make build/test/race/dist` and shell checksum verification;
  no new Go dependency was added.

## Not verified / remaining manual work

- **Real-window native matrix NOT YET RUN** for this batch on Linux/macOS/Windows: native
  File/Edit/View menus, accelerators and document roles, close/quit Save/Discard/Cancel prompts
  and no-background-autosave checks, conflict/deleted/read-only/recovery prompts and legacy
  recovery restore flow, OS open-with/file
  associations, native Open/Save/folder/image/confirm dialogs, OS clipboard PNG paste, drag/drop,
  zoom/fullscreen persistence, file-tree operations/delete confirmation, HTML/CSS rendering,
  table keyboard selection, and export save dialog/output. Headless/fake tests only; see
  `docs/TESTING.md` matrix rows marked NOT YET MANUALLY RUN.
- No release archives were built/published in this session; releases are unsigned plain Go
  binaries (no macOS .app/.dmg, Windows installer, Linux packages/desktop entry). MyGo CLI
  packaging was not executed offline; `mygo.json` file associations require that packaging path.
- Physical OS CJK IME, screen-reader/AT-SPI audible output and crash-kill recovery remain
  per-platform manual checks.
- Upstream MyGo limits remain: Mermaid EOF-without-newline fence stays source-only; soft-wrap
  quote border; 25 token kinds limit underline composition; nested inline boxes; etc.
- Incremental parsing remains deferred; full parse still runs on each edit; unchanged-source
  parse/derived caches reuse.

## Known risks / notes

- File tree delete is permanent with a native confirmation (no trash/watcher/multi-select).
- Imported image assets are not cleaned up on undo or partial failure.
- `internal/recovery` keeper is no longer run in production; the package remains for its tests
  and the startup migration helper.
- Legacy recovery migration unit tests check the generated MyGo index/session layout, but a
  real crash-upgrade restore was not exercised in a window.

## Exact next action

Run the `docs/TESTING.md` production-readiness manual matrix on a real Linux desktop first, then
macOS/Windows, recording dates/evidence and fixing any native menu/dialog/drop/clipboard issues;
when the owner wants a release, tag `v*` to run the release workflow and optionally set up MyGo
CLI packaging/signing.
