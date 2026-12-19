# Image loader off-UI revalidation and content-hash checks

- Status: **Done — implemented, tested and merged into local `main` as merge commit `453c8fa`
  (2026-12-19, feature commit `97ef979` on `feat/image-revalidation`).** GitHub Issue not created
  (no owner approval for GitHub mutation).
- Milestone: post-M5 deferred cleanup batch 2
- Type: Performance / correctness
- Decision: ADR 0026
- Related: ADR 0013, ADR 0022, ADR 0023, ADR 0025, `docs/PROJECT_STATE.md`.

## Context

Block images load asynchronously on a worker, but `imageLoader.bitmap` stats local files on
the UI thread on every request, and the cache keyed by size+mtime keeps a same-size same-mtime
rewrite stale until restart. Deferred cleanup lists both as remaining image limits.

## Scope

- Remove all filesystem I/O (`statFile`) from the UI request path; stat/read/hash/decode run
  only on the loader worker. Inject the stat hook for tests.
- Coalesce one recheck per entry; validate file stamps on the worker and reload on
  existence/size/mtime changes (including missing -> recreated) with cached-snapshot semantics
  while rechecking.
- Periodically re-read and SHA-256 hash file bytes after a recheck cooldown (default 2s,
  injectable clock) so same-size same-mtime rewrites with different content reload; identical
  bytes update metadata without re-decoding.
- Post a refresh only when state/bitmap changed; update tests for the new async semantics and
  add deterministic tests for off-UI stat, cooldown, digest reload and touch-only no-decode.
- Docs: ADR 0026, issue/state/roadmap/testing/handoff/work lock.

Out of scope: filesystem watchers/timers, image editing, Math, raw HTML details/div/sup-sub,
Mermaid clickable nodes/EOF fence, MyGo soft-wrap quote border, real-window manual matrix.
