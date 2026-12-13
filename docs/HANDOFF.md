# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-14 05:20 (Asia/Shanghai)
- Agent role: Lead orchestration; Developer and Reviewer subagents for the M3 fuzz/performance
  slice; the lead applied the lone-CR definition follow-up before merging
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `main`
- Related Issue / PR: no new GitHub issue; #2 is closed and #9 remains open only for its manual
  crash-recovery check.

## Outcome

- Merged **M3 correctness/fuzz/performance**:
  - `FuzzParse`/`FuzzProjection`, seed tests over the corpus and awkward constructs, reproducible
    crashers in `testdata`, invariant checks for source, ranges, lines, replacement order/overlap
    and descriptors, all reveal modes.
  - Five real bugs fixed: setext/ATX misclassification (`#a\n-`), empty-quote End (`>`), lone-CR
    line indexing (`>\r\r>0`), quadratic definition detection, quadratic projection runs. The
    review independently reproduced the fixes and found projections byte-identical on the corpus
    and generated documents.
  - Performance: 1 MB Parse ~42.8 ms (from ~0.6–1 s), Build ~9.25 ms (from ~0.1 s); benchmarks and
    a deterministic 1 MB invariant test; incremental parsing measured and deferred in ADR 0016.
  - Follow-up fix: a lone-CR definition line ending now hides; ADR 0016 numbers softened and the
    multi-line definition/nested-empty-quote limits recorded.

## Evidence

- Commits merged into `main`:
  - `438d9c8` test: add M3 fuzz/property tests, benchmarks and performance fixes
  - `d8f6289` fix: hide a lone-CR definition line ending; correct the M3 notes
  - `524b889` Merge branch `feat/m3-fuzz`
- Files: `internal/markdown/{fuzz_test,fuzz_regression_test,bench_test}.go`,
  `internal/projection/{fuzz_test,fuzz_regression_test,bench_test,large_test,runs_internal_test}.go`,
  `internal/markdowntest/`, production fixes in `markdown/definition/item/quote/markdown.go` and
  `projection/projection.go`, `docs/decisions/0016-parser-tests-and-performance.md`.
- Commands: gofmt/build/vet clean; `go test -count=1 ./...` all 9 packages ok; `-race` all ok;
  fuzz 10–40 s PASS; 1 MB invariant test ~0.2 s; benchmarks recorded in ADR 0016; no
  main.go/recovery/all-features/go.mod changes.

## Working Tree

- `git status --short --branch`: `## main` plus the owner's `M all-features.md` (the `asdasdas`
  line; backup at `/tmp/owner-all-features.patch`, preserved and not committed).
- Pushed: yes (`524b889`).
- Untracked files: none; `paper` is ignored.

## Decisions and Risks

- ADR 0016: fuzz/property strategy, seeds/invariants, benchmark method/numbers, five bugs,
  incremental-parsing decision (full parse stays; revisit after cache/version guard), limits.
- M3 limits: Parse ~86 MB/1 MB allocation; multi-line reference definitions hide only the first
  line; nested empty quotes can leave the outer bar in span mode; fuzz is not a conformance oracle.
- **Deferred MyGo visual gaps** remain (soft-wrap quote indent, quote text color; ADR 0011).
- Risk: preserve the owner's uncommitted `all-features.md`; verify after every merge.

## Exact Next Action

Finish M3 with the projection/layout cache and stale-async audit: there is no projection/layout
cache today, and the image loader's cache/posts are keyed and refresh the latest state — verify
both with tests or document why no cache is right. Then audit M4: implement or explicitly defer
math/Mermaid, rich clipboard, accessibility depth, recovery fault injection and cross-platform CI.

## Work Lock

- Owner: none
- Issue: #9 (manual check only)
- Branch/worktree: `main`
- Lock released? Yes (free)
