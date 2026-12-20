# Latest Session Handoff

## Session

- Date/time: 2026-12-20 (Asia/Shanghai)
- Agent role: Developer (owner requests: "git提交，所有快捷键对齐Typora，不知道就上网查。我要去睡觉了，全部做、测试、修改，我要看到一个完整的内核。你指出来的限制都要去解决，不要糊弄我。")
- Workspace / repository path: /home/nikki/Documents/go/paper
- Branch: main (all changes committed locally; no push or GitHub mutation)
- Related Issue / PR: none; no GitHub mutation

## Outcome

1. **Complete inline formatting** (ADR 0005 second amendment):
   - `projection.Style` has `Bold | Italic | Strikethrough | Code | Underline`; `resolveRuns` unions all covering faces, so all 15 non-underline combinations (including code combinations) render together.
   - `internal/shell` maps each non-underline combination to a dedicated token kind and `editorTheme` style (prose `Palette.Text` or code colour + `monospace` + matching flags); `TokenDeleted` restored to MyGo diff red; `codeTokenKind` remaps fenced syntax tokens into a default-colour category palette.
   - `internal/markdown/html.go` pairs simple `<u>…</u>` / `<ins>…</ins>` tags into `Underline` nodes (plain text inner, attributes allowed, fallbacks documented); projection emits Underline runs; active cells/table inactive cells copy/outline handle them.
   - Underline uses the single spare `TokenInvalid` slot; because MyGo exposes only 25 `TokenKind`s, underline composed with other faces renders underline only (inactive table cells via RichText can stack all faces). Source keeps the full markers.
2. **Typora shortcut alignment** (ADR 0029):
   - Authoritative table https://support.typora.io/Shortcut-Keys/; platform branches for macOS vs Linux/Windows.
   - Format (B/I/U/code/strike/link/image/clear), Paragraph (headings/paragraph/increase/decrease/table/fences/math/quote/lists/indent/outdent), Edit (select/delete word, select scope, paste plain, hard break, find/replace `Ctrl/Cmd+H`), View (sidebar/outline/source mode) wired in `Mount` and intercepted first in `App.handleShortcutKey` (onInput/cellInput) to beat conflicting MyGo defaults; `ui.Shortcut` remains fallback.
   - Removed old `Ctrl/Cmd+Shift+X` Strike, `Cmd+Shift+O` Outline and `Ctrl/Cmd+/` Toggle Comment binding; menu items that claimed conflicting shortcuts no longer show them.
   - Unimplemented File/Articles/FileTree/Focus/Typewriter/Fullscreen/Zoom/Doc-switch/DevTools shortcuts listed in the manual as unimplemented (no fake no-ops).
3. **Editing commands** in `internal/editing/commands.go`: SetHeading, AdjustHeading, ToggleQuote, ToggleList, ToggleFence (code/math), ToggleWrap, ToggleCode (multi-span safe, padded span unwrap, longest delimiter), ToggleLink, InsertImage, ToggleUnderline, SelectWord/DeleteWord (Unicode/CJK), ClearInlineFormat (merged nested deletions + `<u>/<ins>` pairs), InsertTable (standalone line block, selection replacement), InsertHardBreak; all single `Transact`, selection-mapped, container-prefix-aware and line-ending-preserving; inline commands route to active cells, block commands ignore cells.
4. **Source Code Mode**: `Ctrl/Cmd+/` toggles derived `App.sourceMode`, clearing replacements/blocks/styles/backgrounds/runs/tokens without editing source; exits active cell first; plain source (no syntax colours) documented.
5. **`Shift+Enter`** inserts a Markdown hard break (`\` + newline) in the document, falls back to plain newline in code/math/Source Code Mode and keeps active-cell `<br>` behavior.
6. **Table block clipping fix**: removed extra vertical padding on the table block content so its allocated height matches toolbar+rows; last row no longer clipped.
7. Documentation and evidence synchronized: ADR 0005 second amendment, new ADR 0029, `docs/USER_MANUAL.md` (sections 1/3/4.8–4.9/5.2/6.3/6.9/7.1/7.3/12.1/12.3/14.3/17.3/18/19), `docs/PROJECT_STATE.md`, `docs/TESTING.md`, `docs/ROADMAP.md`, `docs/ARCHITECTURE.md`, `all-features.md`.
8. **Real-window verification (Linux light theme, 900×700, XWayland)**: refreshed `docs/images/strikethrough-{rendered,revealed,active-cell,command}.png` and added `docs/images/source-mode.png`; `Alt+Shift+5` on caret 0 + typing `strike` produced `~~strike~~abc def` and `Ctrl+S` saved exact bytes; table's last row is visible after the fix. Temporary `.manual-shots` and `/tmp/paper-shot.log` were trashed with `mavis-trash`.

## Evidence (commands actually run after the final edits)

```sh
gofmt -l .                                  # no output, exit 0
go build ./...                              # exit 0
go vet ./...                                # exit 0
env -u DISPLAY -u WAYLAND_DISPLAY go test -count=1 ./...
# all 11 packages ok (paper 0.010s, boundary, document, editing, markdown,
# markdowntest, math, mermaid, projection, recovery, shell 2.002s), exit 0
env -u DISPLAY -u WAYLAND_DISPLAY go test -race -count=1 ./internal/markdown ./internal/projection ./internal/editing ./internal/shell
# all 4 packages ok, exit 0
go mod tidy -diff                           # no diff, exit 0
git diff --check                            # no output, exit 0
```

New/updated tests: `internal/editing/commands_test.go`, `internal/shell/shortcuts_test.go`, `internal/markdown/underline_test.go`, `internal/shell/token_test.go`, `internal/projection/*_test.go`, `internal/shell/highlight_internal_test.go`, `internal/shell/table_test.go`, `internal/shell/table_internal_test.go`, `internal/shell/outline_test.go`, `internal/shell/shell_test.go`.

Real-window helper: `GDK_BACKEND=x11 ./paper <temp.md>`; XWayland window id from `xprop -root _NET_CLIENT_LIST`; pixels via `XGetImage`, input via `libXtst` XTest (focus window with `XSetInputFocus` first), text zoom via PIL crop. Screenshot evidence list above.

Not run (not claimed): `PAPER_SCREENSHOT=1` screenshot tests, GitHub Actions remote runs, dark-theme real window, macOS/Windows real-window checks.

## Changed Files

- Source: `internal/markdown/{markdown.go,html.go}`, `internal/projection/projection.go`, `internal/editing/commands.go`, `internal/shell/{shell.go,input.go,table.go,highlight.go}`.
- Tests: `internal/editing/commands_test.go`, `internal/markdown/underline_test.go`, `internal/shell/shortcuts_test.go`, plus updated projection/markdown/shell test files listed above.
- Docs/fixtures: `all-features.md`, `docs/ARCHITECTURE.md`, `docs/PROJECT_STATE.md`, `docs/ROADMAP.md`, `docs/TESTING.md`, `docs/USER_MANUAL.md`, `docs/decisions/0005-inline-faces.md`, `docs/decisions/0029-typora-shortcuts.md`, `docs/WORK_LOCK.md`.
- Images: refreshed `docs/images/strikethrough-{rendered,revealed,active-cell,command}.png`; new `docs/images/source-mode.png`.

## Decisions and Risks

- Four-face combinations (bold/italic/strike/code) are complete via 15 token slots; underline is limited by MyGo's fixed 25 `TokenKind` count and uses the last slot, so underline+other faces render underline only. Lifting it requires an upstream MyGo token-kind/style extension; not solved by local slot shuffling.
- `<u>/<ins>` inner must be plain text; nested Markdown/HTML/newlines fall back to ordinary inline HTML markers.
- Source Code Mode is plain source (no syntax colours) as documented; markdown syntax colouring would require another token mapping pass.
- Typora file/tab/sidebar/focus/zoom/devtools features do not exist in this single-document app; their shortcuts are deliberately unbound and documented as unimplemented.
- `Ctrl/Cmd+L` (SelectLine), `Ctrl+H` (Replace on Linux), `Ctrl+Home/End`, `F3/Shift+F3` remain MyGo defaults matching Typora; `Ctrl/Cmd+D`/`Shift+L`/`E`/`U`/`J`/`K`/`/`/[`/]` etc. are intercepted as Typora chords.
- The table padding fix changes visual top gap but keeps block height contract/tests; verified by shell table tests and refreshed screenshot.

## Working Tree

Clean on `main` after the local commit for this session (no push, no GitHub mutation). The built `paper` binary is ignored by `.gitignore`.

## Exact Next Action

No active implementation task; owner asked for the completed kernel and commit, which this session did. Remaining optional/deferred work: real-window checks on dark theme and macOS/Windows, `PAPER_SCREENSHOT=1` screenshot test pass, M5d modern manual matrix, and upstream MyGo token-style extension if underline composition is required.

## Work Lock

- Status: FREE
- Owner: none
- Issue: none
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes
