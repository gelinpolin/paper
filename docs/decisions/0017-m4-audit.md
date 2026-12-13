# ADR 0017: M4 Audit — No Layout Cache, Latest-Source Image Refresh, Clipboard and Accessibility Evidence, Recovery Fault Injection

- Status: Accepted for M4 (polish audit)
- Date: 2026-12-14
- Related: ADR 0001 (source is authoritative), ADR 0007 (rendered copy),
  ADR 0013 (block images), ADR 0015 (outline), ADR 0016 (M3 performance/parser),
  ROADMAP M3/M4

## Context

M3 left its cache/async item as an audit, not an implementation: `Apply` still
parses the whole source and builds the whole projection on every call, and the
only asynchronous work in the app is block-image decoding. M4 also needs
evidence for rich clipboard behavior, accessibility, and recovery failure
paths. This ADR records what the audit found, the few changes made, and what
remains open. It does not add a cache, a dependency, a WebView or a second
document model.

## 1. Projection and layout: no cache, and an async result cannot apply one

There is **no projection or layout cache**. `App.Apply` (`internal/shell`)
reads `document.Src()`, parses it, computes the run list, builds
`projection.Build`, and replaces the editor's replacements, blocks and line
styles wholesale. The editor owns only the current derived state; the buffer
remains the version authority. Rebuilding is the invalidation strategy:
dropping the projection and rebuilding from the same source is identical
(`TestApplyRebuildsFromSource`).

The image loader never carries a projection across the decode boundary. A
finished decode stores its bitmap in the loader cache, then posts one UI-thread
refresh; that refresh (`refreshImages`) calls `Apply`, which reads the **latest**
buffer and selections. The test `TestImageDecodeFollowsMovedLine` holds a
decode, inserts a line above the image, releases the decode, and asserts the
block is on the new line with the ready height, with no block on the old line
and no source change. `TestImageDecodeDoesNotResurrectDeletedLine` deletes the
image line while its decode is held and asserts no block comes back;
`TestImageDecodeUsesLatestDestination` changes `one.png` to `two.png` during the
decode and asserts the block takes the new file's size. All three drive the
real coalesced `Context.Post` refresh, not a direct `Apply`.

`TestImageDecodeCoalescesOneRefresh` adds the coalescing evidence directly:
three decodes finish before any posted refresh runs, and the real callback is
called exactly once. The test wraps the callback `Mount` itself installed and
calls it through, so it exercises the real wiring rather than a copy of it; the
wrapper only counts and signals. A counter, not a channel, is the evidence: a
channel can absorb a duplicate and still look like one call, while the counter
reads 3 if the per-batch `posting` guard is removed, so the assertion fails
against that regression. The pending refresh then reads a source edited after
the decodes, and one frame draws all three pictures on their current lines.

**Decision: keep the full rebuild.** A projection cache would need a source
version and a precise invalidation rule to be safe; the current cost is
measured in ADR 0016 and the correctness argument is trivial. Revisit only
with a versioned cache, not as a side effect of async images.

## 2. Image cache identity and refresh

`imageTarget` keys a local image by its cleaned resolved path
(`file:<path>`) and a `data:` URL by its SHA-256 digest
(`data:<sha256>`). The loader has one worker, caches loading/ready/failed
states, and coalesces posts. Tests already cover decoding once for two blocks
on the same file, cached failures, one decode at a time, and off-UI decoding
(`TestImageCacheDecodesOnce`, `TestImageFailureIsCached`,
`TestImageDecodesOneAtATime`, `TestImageLoadIsOffTheUICallPath`,
`TestImageTarget`, `TestImageTargetDataURL`).

No stale-projection case was found, so no production change was made. Limits,
recorded in ADR 0013 and unchanged here:

- The cache is process-lifetime; replacing the file on disk needs a restart.
- The per-destination target cache is keyed by the destination alone, which is
  safe because one `App` has one `Document` and its path is fixed for the
  session. A future multi-file window must key it by document path too.
- A decode result is data, not a projection: its only effect is to invalidate
  and refresh, so it cannot overwrite newer source.

## 3. Rich clipboard evidence

`editing.RenderedText` is the whole rendered-copy filter; source copy is the
selected bytes. The shipped constructs are now covered directly
(`TestRenderedTextShippedConstructs`) and through the real app for both modes
(`TestCopyRenderedAndSourceAcrossConstructs`: Cmd+C and Cmd+Shift+C): headings
(ATX closing hashes, setext), unordered and ordered lists, quotes (nested),
tasks, thematic breaks, tables, fenced code, block images, inline HTML, raw
HTML blocks, inline and block comments, two-space and backslash hard breaks,
entities, inline/angle/bare/reference links, CJK, and partial selections.
Rendered copy excludes markers; source copy stays byte-exact.

A table is one whole-line marker in the projection, so it needed a copy rule of
its own. A selection that contains the **whole** table now copies its cell
text as TSV: the header and body rows, cells separated by tabs, rows by
newlines, each cell in the source's spelling (Markdown inside a cell stays as
written, and CJK is copied as-is). Empty cells are empty fields, a container
prefix (`> ` or a list marker) is not part of any cell, and every row uses the
table's own first line ending, so CRLF and CR tables stay consistent; the final
line ending stays when the table has one, so pasting separates from what
follows. A CRLF or CR table at the end of the source keeps its separator and
drops only the absent final newline. The rule is in `editing.RenderedText`
through `Doc.Tables()`, so the `editing` package stays UI-free and the table
layout is untouched. A selection that cuts through the table keeps its source
bytes, as before, and Cmd+Shift+C is byte-exact for every selection.

One outcome is **verified, not changed**: a block image's Markdown syntax is
not a marker in the parse, so rendered copy keeps `![alt](dest)` rather than
inventing an image for a text-only clipboard.

Through the app, copy uses `Document.Src()`, whose buffer snapshot is LF, so a
CRLF/CR file's Cmd+C and Cmd+Shift+C are LF-normalized. Direct `editing` tests
pin CRLF/CR preservation; file-byte-exact copy would need `Document.Bytes` and a
file-ending-preserving snapshot.

## 4. Accessibility

The audit found three real gaps, all fixed without visual change:

1. The outline's `ui.Sidebar` tree had no accessible name. It is now
   `Label("Outline")`.
2. Outline rows were flat tree items with level 1. MyGo's `Element.Level` is
   the hook the shell was missing, so each row now carries its heading level
   (1–6) for assistive technology.
3. A task box's accessible name was only its action ("Done"/"Not done"), so
   every row shared a name. It now includes the task's own text: the source
   line after the box, trimmed, as in `Done: buy milk`; an empty task keeps
   just `Done`/`Not done`. The checked state, the visual box, the toggle and
   the projection are unchanged. `TestAccessibilityTasksAndImages`,
   `TestTaskBoxesReachEditor`, and `TestAccessibilityTaskNameWithoutText` (a
   task whose text is only U+00A0 or U+2003) pin the names and states, and
   `TestTaskLabelWithoutText` pins the bare fallback.

The rest of the accessible tree was already sound and is now pinned by tests:
the status switch is a named pressed button; a block image is a named image
using its alt text (or `Image`); and the editor's own find/replace bar exposes
a named group, labelled query/replace fields, and named buttons.
`TestAccessibilityOutlineTree` covers heading levels 1–6, including the 4–6
levels that were previously untested; `TestAccessibilityTasksAndImages` adds
an empty-alt image named `Image`; and `TestAccessibilityFindBar` asserts the
find/replace names and roles.

## 5. Recovery fault injection

The keeper's write/clear decisions are tested directly with an injectable
`copyStore` and a controlled clock, with no sleeps or permission tricks:

- `TestKeeperRetriesFailedWrite`: a rejected `Save` is reported and retried;
  nothing is marked written after a failure.
- `TestKeeperRetriesFailedClear`: a rejected `Remove` leaves `wrote` true and
  is retried; the first success clears the copy.
- `TestStoreWriteFailureLeavesNoCopy`: a store whose directory is gone fails
  the write and leaves no loadable copy.
- `TestRestoreIgnoresCorruptCopy` and `TestRestoreRefusesStaleModTime`: corrupt
  JSON is ignored, and a same-size file with a newer modification time refuses
  the stale draft.

The clean-exit refusal already had `TestFinishKeepsCopyWhenSaveIsRefused`;
`TestFinishKeepsCopyWhenFileIsRemoved` adds the removed-file case. No
production seam was added: `newKeeper`/`copyStore` already existed for tests,
and the remaining failure paths are filesystem-level and deterministic.

Limits: the keeper timers (`quiet`, `maxWait`) and the `OnError` callback's
forbidden `Stop` re-entry are still not fault-injected; the real crash and a
permission-denied write are manual checks.

## 6. What remains for M4

- **Math and Mermaid stay deferred.** The pinned MyGo has no math or diagram
  renderer, and the app has no safe native path for either. Adding one means
  a MyGo feature or a rendering dependency and a parser extension; neither is
  in this audit. Source-first behavior means the syntax remains editable
  source until then.
- **Cross-platform CI and the manual test matrix** (Linux/macOS/Windows,
  IME, OS clipboard, Ctrl+click, crash recovery) are not automated here.

## Consequences

- No new dependency; `markdown` and `projection` still import no UI package,
  and the `internal/boundary` test still holds.
- No cache means each `Apply` pays the ADR 0016 cost; the async path is still
  correct because it refreshes rather than applies an old result.
- Production behavior changes are confined to four points: a whole-table
  rendered copy is now TSV, task boxes are named with their text, the outline
  tree is named, and outline rows carry their heading level. Table layout, the
  visual box, the toggle, the projection and recovery behavior are unchanged;
  all are covered by tests.

## Evidence

- `internal/shell/images_async_test.go`
- `internal/shell/rich_copy_test.go`, `internal/editing/copy_test.go`
- `internal/shell/accessibility_test.go`, `internal/shell/outline_test.go`
- `internal/shell/task_internal_test.go`
- `internal/recovery/fault_test.go`, `main_test.go`
- ADR 0016 for the measured full-rebuild cost; ADR 0013 for image limits.
