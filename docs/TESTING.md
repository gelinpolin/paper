# Testing

The source buffer is authoritative; every test that renders must also prove the
bytes were not rewritten. The automated suite is the gate; the UI matrix below
covers what a headless Go test cannot (a real display, the OS clipboard, IME,
Ctrl+click and a process crash).

## Automated

```sh
gofmt -l .
go build ./...
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
```

Focused and exploratory runs:

```sh
go test -count=5 ./internal/markdown ./internal/projection ./internal/shell ./internal/editing
go test ./internal/markdown -run '^$' -bench 'BenchmarkParse|BenchmarkMyGoParseAndEdit' -benchmem
go test ./internal/projection -run '^$' -bench BenchmarkProjectionBuild -benchmem
go test ./internal/markdown -run '^$' -fuzz FuzzParse -fuzztime=30s
go test ./internal/projection -run '^$' -fuzz FuzzProjection -fuzztime=30s
```

The shell tests use MyGo's headless `ui.Tester`; they exercise the real editor,
projection and image loader without a window. A caught fuzz crasher is replayed
by the ordinary seed test and kept in `internal/*/testdata/fuzz/`.

## What CI covers

`.github/workflows/ci.yml` runs the pure packages
(`markdown`, `projection`, `editing`, `document`, `recovery`, `boundary`,
`markdowntest`) on Ubuntu, macOS and Windows, with gofmt/vet and a Linux race
run. The shell/UI package needs MyGo's platform windowing/GL stack, so its
headless and real-window checks stay in the manual matrix below rather than
pretending a headless runner is a desktop.

## Manual UI matrix

Use `all-features.md` as the document. Run the same checklist on Linux, macOS
and Windows when changing the shell, MyGo pin or platform code.

| Area | Check |
|---|---|
| open/save | Ctrl/Cmd+O opens the fixture; edit; Ctrl/Cmd+S writes; filename and modified dot update; no source normalization |
| rendering | headings, quotes (continuous bar), nested lists, tasks, setext, rules, code, tables, images (relative, missing, data), inline HTML/comments, hard breaks, entities, links |
| editing | typing, IME CJK, undo/redo (Cmd/Ctrl+Z, Shift), bold, list continuation, Tab/Shift+Tab, task toggle as one undo, image click reveals its line |
| tables | click a cell edits it in place while the grid stays; both inactive and active cells show inline rendered text and styles (bold/italic/code remain after leaving a cell; the active cell hides markers at its boundaries, reveals them around a caret inside a construct, and keeps its inspected source spelling); Tab/Shift+Tab move cells, Tab on the last cell adds a row; Enter goes down / adds a row at the end; Shift+Enter inserts `<br>`; Cmd/Ctrl+Enter adds a row; Cmd/Ctrl+Shift+Backspace deletes a row; toolbar add/delete row/column; right-click on the active cell offers cell Cut/Copy/Paste/Select All plus inserts rows/columns, deletes the table and sets alignment, while a right-click outside leaves the cell for the document menu; Escape returns to the editor; undo/redo inside and outside the cell; holding Shift/Ctrl and Cmd/Ctrl+B stay in the cell; pasted line breaks become `<br>`; save includes the active field; typing `|`, CJK and pasted newlines keep valid GFM |
| reveal | caret in a heading/quote/list/task/rule/image/HTML line shows the exact source; leaving hides it; a table boundary caret keeps the grid, a selection strictly inside a table falls back to its source |
| find/replace | Cmd/Ctrl+F, Cmd/Ctrl+Alt+F (Ctrl+H fallback), next/previous, one replace, Replace All, Escape, one undo |
| outline | Cmd/Ctrl+Shift+O and the status switch; headings list; click scrolls and keeps the caret; keyboard browse; hide returns typing |
| clipboard | Cmd/Ctrl+C selected source pieces, Cmd/Ctrl+Shift+C rendered copy; a whole table copies as TSV; link/HTML/image lines behave as documented |
| links | real OS Ctrl/Cmd+click a web/mail link opens it; F12; a relative path is left alone |
| recovery | kill the process with unsaved edits, reopen: the draft returns and the `.md` is unchanged; normal close saves and drops the draft; a refused save keeps it |
| accessibility | VoiceOver/Narrator: outline tree named with levels, task names/states, image alts, find bar fields, status Outline switch |
| narrow window | status row stays one line/elides; Outline switch remains reachable; a wide image clips rather than breaking layout |

The crash-recovery kill and the real OS Ctrl+click are manual by design; both
were checked by the owner (the #9 crash check is closed). The wider matrix stays
manual for each platform/MyGo pin.

## Known product limits

- Math and Mermaid stay source: the pinned MyGo has no math/diagram renderer and
  native UI has no safe path without a new rendering dependency. See ADR 0017.
- Raw HTML blocks (`div`, `details`, HTML `img`) stay source; inline HTML tags
  hide except tags whose effect cannot be drawn.
- A block image has no title tooltip and a narrow window clips a wide picture;
  the image cache is process-lifetime and destination-keyed.
- Rendered copy through the app uses the LF buffer snapshot, so a CRLF/CR file's
  copy is LF-normalized; direct `editing` tests cover CRLF/CR preservation.
- The outline is session-only and its rows are visually indented; task names can
  repeat when two tasks share text and state.
