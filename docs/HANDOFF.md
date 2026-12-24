# Latest Session Handoff

## Session

- Date/time: 2026-12-25 (Asia/Shanghai)
- Agent role: root architect/developer session
- Workspace / repository path: /home/nikki/Documents/go/paper
- Branch: main (merged `feat/mermaid-fullscreen-split` fast-forward at `72e9dee`)
- Related ADRs: 0024 (amended), 0034 (amended); related issue #23; gap audit (no issue created)

## Task

Owner asked to assess remaining gaps from the current project toward a mature product, resolve the open GitHub issue #23
(Mermaid full-screen viewer: left editable source + right live preview), and use multiple subagents with full repository
permissions; then asked to run the process again and continue improving while the owner sleeps.

## Outcome

- **Issue #23 implemented and merged:**
  - `c76c6a1` feat: split full-screen Mermaid viewer with live source editing (#23)
  - `705889a` fix: harden Mermaid full-screen split editing boundaries and routing (#23)
  - `72e9dee` fix: guard empty Mermaid full-screen source windows (#23)
  - Fast-forward merged into local `main`; docs/screenshot commit follows and is pushed to `main/main` on 2026-12-25; issue #23 is closed with verification evidence.
  - Left pane: second MyGo `editor.State` over the document's single `editor.Buffer` showing the complete fenced source
    (including fences and quote/list prefixes) with labelled empty whole-line replacements hiding outside lines; shared
    undo/redo/IME; selections clamped to editable bounds; guarded edge/empty-window default line/copy/cut commands; guarded
    source context menu (Cut/Copy/Paste/Select All). Right pane: live async preview via `diagramLoader` slot -1 with stale
    result rejection; loading retains last ready preview + `Rendering…`; errors replace it with stable diagnostics;
    broken/renamed/open/empty fences show a stable unavailable card without rewriting source. Focus model: opening focuses
    source; viewer `+`/`Shift+=`/`-`/`0`/arrows act only on the focused preview viewport; Escape/Close/backdrop close and
    restore focus; right preview pane is the Fit/measure canvas; view operations never edit source, main selection or undo.
  - Accessibility: reflection bridge overrides pinned MyGo beta.14 editor `Access` to report visible-window
    `Value`/`SelStart`/`SelEnd` (LineBoxes omitted; `TextForRange` upstream limit documented).
  - Tests: new `internal/shell/mermaid_fullscreen_test.go` (source fidelity CRLF/mixed/missing final newline/CJK IME,
    shared undo/redo, close/reopen, stale preview, fence/error recovery, 4+ space/nested/quote containers, view-op
    immutability, keyboard/focus routing, hidden-tail/empty-window/context-menu guards, accessible value/selection) and
    adapted existing fullscreen tests. Docs/ADR 0024/0034 amendments, README, USER_MANUAL, TESTING, all-features and
    regenerated `docs/images/m5-mermaid-*.png` included.
- **Verification performed on `main` at `72e9dee` (2026-12-25):**
  - `gofmt -l .` — no output; `env -u DISPLAY -u WAYLAND_DISPLAY go build ./...` — exit 0;
    `env -u DISPLAY -u WAYLAND_DISPLAY go vet ./...` — exit 0; `go mod tidy -diff` — no diff; `git diff --check` — clean.
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...` — all 16 packages ok (root 0.706s, export 1.784s, shell 3.619s).
  - `env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./...` — all 16 packages ok (root 7.183s, export 14.602s, shell 25.124s).
  - Targeted `go test -count=1 ./internal/shell -run 'Mermaid|Diagram' -v` passed; `PAPER_SCREENSHOT=1 ... TestMermaidScreenshot`
    passed and regenerated the six Mermaid screenshots; headless fullscreen split image was visually inspected.
- **Independent review:** first verifier REJECT found 2 blockers + 2 majors (hidden tail bytes via line commands; `+ - 0 =`
  swallowed on macOS/Windows; 4+ space list fences false error; accessible value leaked whole document); second REJECT found
  an empty-visible-window hidden-byte bypass; all fixed with regression tests and final verifier verdict APPROVE.
- **Follow-up polish (`4309dc4`):** corrected stale README/all-features/USER_MANUAL descriptions of File/Edit menus, single-window document tabs, closing tabs, external-change/Revert, and recovery (Untitled drafts have no crash recovery); strengthened CI with `go mod tidy -diff` and cross-OS `go build ./...`, and release checks with tidy + `go vet ./...`. Re-ran gofmt/build/vet/full tests after the change (all 16 packages ok); workflow YAML parsed with PyYAML.
- **Maturity gap assessment (two read-only subagent audits, `main@d132b61`):** recording in `docs/PROJECT_STATE.md`
  "Maturity Gap Assessment (2026-12-25)". Key gaps: real-window manual matrix not run (P0); release/system integration
  unsigned tar.gz only + file associations only via unpinned MyGo CLI packaging (P0); untitled draft crash recovery missing
  (P0); session/tab restore + Quick Open + tab overflow, settings/theme/font UI (`fontSize` unused), file-tree
  watcher/trash/context menu, image remote/WebP/SVG/viewer/asset cleanup, HTML export parity, incremental parsing/CI
  performance gates (P1); local log/diagnostics, CI tidy/cross-OS checks, missing governance docs, stale worktrees (P1).

## Not verified / remaining

- Real-window manual checks for issue #23 remain pending on Linux/macOS/Windows: actual split layout/pixels, physical
  `+ - 0 =` keyboard entry, physical IME, focus/AT-SPI/VoiceOver/Narrator, guarded context menu UX, and error/loading
  visuals; headless screenshots are not a substitute.
- Existing manual matrix in `docs/TESTING.md` (native menus/dialogs/roles, prompts/recovery, OS open/drag-drop/clipboard,
  file tree, HTML/CSS, exports, PDF viewing, etc.) remains NOT YET MANUALLY RUN.
- Known #23 limits: source context menu limited to Cut/Copy/Paste/Select All; reflection accessibility bridge pinned to
  MyGo beta.14 and `TextForRange` still reads full shared buffer; direct `State.Run`/custom bindings bypass edge guards;
  empty final line without newline may leave one blank row; arbitrary external programmatic edits while modal open are
  not tracked.
- Local worktree `/home/nikki/Documents/go/paper-wt/issue-23` remains (branch `feat/mermaid-fullscreen-split` merged);
  cleanup/removal requires owner approval. Many older worktrees/branches remain.

## Next Action

1. Run real-window LM checks for #23 on Linux first, then macOS/Windows (split source editing/IME/`+ - 0 =`, preview
   focus shortcuts/gestures/Fit, guarded boundaries/context menu, error/fence recovery, Escape/Close focus restore, AT
   accessible value/selection); record dates/evidence in `docs/TESTING.md` / `docs/PROJECT_STATE.md`.
2. Execute the existing production-readiness manual matrix (menus/dialogs/lifecycle/recovery/OS integration/IME/AT/
   HTML+PDF exports) on real windows; fix defects with regression tests.
3. Pick next P0/P1 improvements from the gap assessment: untitled draft crash recovery; release packaging/signing/file
   associations; session/tab restore + Quick Open; settings/theme/font UI; local log/diagnostics; CI tidy/cross-OS
   build/vet/release race; docs drift fixes; then performance/incremental parsing and HTML export parity.
4. When a release is wanted, tag `v*` to trigger the release workflow; optionally add MyGo CLI packaging, platform
   signing/notarization and installers as a separate task.
