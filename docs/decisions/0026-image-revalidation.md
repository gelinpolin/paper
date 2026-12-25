# ADR 0026: Image Loader Off-UI File Checks and Content Revalidation

- Status: Accepted
- Date: 2026-12-19
- Related: ADR 0013 (block images), ADR 0022/0023 (image kernel completion and deferred
  cleanup), `docs/issues/0012-image-revalidation.md`
- Amended by: ADR 0044 (bitmap/SVG media cache identity, WebP decoding)

## Context

The block image loader (`internal/shell/images.go`) read and decoded files on a worker, but
`bitmap` called `statFile` on the UI thread for every local image request (each `Apply`
and frame rebuild). The cache was keyed by existence, size and mtime only, so a rewrite that
kept the same byte size and mtime stayed stale until the process restarted (documented in
PROJECT_STATE/TESTING and deferred in issue 0009/0011).

Images are derived UI state: the Markdown source stays authoritative and is never changed by
loader activity. File checking must not block the UI thread and may lag the file system.

## Decision

1. **No filesystem I/O on the UI path.** `imageLoader.bitmap` only resolves a cached target
   key and reads the in-memory entry under a mutex. New entries enqueue one load job; existing
   entries return their cached bitmap/status immediately and enqueue at most one coalesced
   recheck job (`entry.checking`). Stat, read, hash and decode all run in the single worker.

2. **Two-tier validation: stamp first, content on a cooldown.**
   - A recheck for a file entry stats on the worker. A changed stamp (existence, size or mtime,
     or a file that was missing and appeared) reads, hashes and decodes the bytes immediately.
   - With an unchanged stamp the worker only re-reads and hashes the bytes when
     `now - entry.hashedAt >= recheckEvery` (default 2 seconds, injected `now` and
     `recheckEvery` for deterministic tests). A different SHA-256 digest decodes the new bitmap;
     an identical digest keeps the cached bitmap/status and only refreshes `stamp`,
     `digest`, `hashedAt` (so a touch-only mtime change does not re-decode).
   - Missing/unreadable files become `imageFailed` with the missing stamp; once the file
     appears its stamp differs and it reloads. A failed decode stores the digest too but a
     same-digest recheck does not decode again until the content changes or the cooldown
     recheck finds different bytes.
   - Data URLs are keyed by their digest and do not recheck.

3. **Only visible changes post a refresh.** The worker applies a result only when the entry
   still carries the job's generation, updates returned state/bitmap, and calls the coalesced
   `postRefresh` only when the state or bitmap pointer changed. A stamp-only or unchanged
   recheck updates validation metadata without causing a frame loop. The UI still never waits;
   `WaitImages` remains test/shutdown-only, and tests use an injectable `stat` hook to prove
   the UI path never stats a file.

4. **Revalidation is request-driven.** There is no filesystem watcher and no background timer:
   rechecks are scheduled when a frame/Apply asks for an image again, so an idle window does
   not poll, and a rewrite is observed on the next document/frame request after the cooldown
   (or immediately when file metadata changes). This keeps the loader dependency-free and
   bounded by the existing single worker queue.

## Consequences

- A same-size/same-mtime rewrite is now detected after the recheck interval when an image is
  requested again; existing size/mtime/existence changes reload without waiting for the
  interval, with the cached picture shown until the worker finishes.
- Large images are re-read and hashed periodically (every `recheckEvery` per requested image,
  on the worker) even when unchanged; there is no extra dependency, thread or timer.
- Tests updated: `TestImageCacheRevalidatesSameSizeSameMtime` (cooldown + digest reload +
  touch-only no re-decode), `TestImageRecheckSwapsBitmapAfterContentChange`,
  `TestImageStatRunsOffTheUICallPath`, and the file change/delete/recreate sequence now
  asserts cached-snapshot-while-rechecking semantics. All other image async/cache/failure tests
  still pass.
- Source bytes remain untouched; the loader's cache stays process-lifetime keyed by resolved
  path/data digest.
- Out of scope: filesystem watchers, external-change UI notifications, image editing, and
  Mermaid/table/Math/HTML deferred items.
