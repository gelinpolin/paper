# Latest Session Handoff

> Replace this template at the end of a work session. Keep only the latest handoff here; older
> handoffs can be moved to `docs/handoffs/` if useful.

## Session

- Date/time: 2026-12-19 (Asia/Shanghai)
- Agent role: lead following the repository's team workflow — research/architecture selection
- Workspace / repository path: `/home/nikki/Documents/go/paper`
- Branch: `research/math-rendering` (merged into local `main`)
- Related Issue / PR: no GitHub Issue created; research task requested by owner

## Outcome

Math rendering technical selection is documented in
`docs/research/MATH_RENDERING_RESEARCH.md`. No production code changed; the recommendation
awaits owner approval.

**Recommendation:** use **Untie v0.5.1** (`github.com/caelyreth/untie`, MIT OR Apache-2.0)
as the math engine core behind a new backend-neutral `internal/math` boundary, with our own
thin MyGo `v1.0.0-beta.12` painter adapter and an embedded unmodified STIX Two Math font
(SIL OFL 1.1, 819 KB). Prefer direct display-list drawing through MyGo `Painter`/`Path`;
Untie's SVG export is verified as a fallback (all probe SVGs parsed by `ui.ParseSVG` with
`Unsupported()==[]`).

Key findings:
- Untie is pure Go (`CGO_ENABLED=0`, Go 1.27.3), 203 non-test Go files with 194 test files,
  host-supplied OpenType MATH fonts, framework-neutral display list, TeX + Typst, source hits,
  caret stops, diagnostics/ranges/recovery, accessibility Alt trees, Presentation MathML,
  line breaking, bounded caches and streaming transitions. Direct deps:
  `go-text/typesetting v0.3.5` (already in paper), `go-typeset/bidi v0.3.1`,
  `x/image v0.47.0` (minor bump from paper's v0.46.0).
- Untie's `contrib/mygo` adapter (v0.5.1) pins MyGo `v0.7.4` and uses old APIs
  (`ui.Box(c)`, `ui.Text(c, ...)`, `ui.Color`); it must be ported/reimplemented against
  pinned beta.12 rather than added as a dependency (small ~152 KB/600–700-line surface).
- Probe results (Linux x86_64, Go 1.27.3, STIX font SHA-256
  `3a5f3f26f40d5698b3c62dd085d48d6663696a3f80825aab8b553d5097518e8c`): font load
  ~29.8 ms; first renders 0.19–0.57 ms for 6 formulas (incl. matrix, integral, `\ce`), while
  1000 steady cached renders took 29.1 ms (~29 µs each); standalone probe binary 10 MB
  (upper bound; paper already links MyGo/go-text).
- Alternatives: go-tex (pure Go RaTeX port, ~99% KaTeX parser parity, MIT, but pseudo-version
  and display-list comment warns many box variants emit nothing; lacks editor/cache stack);
  RaTeX (Rust/C ABI/WASM, active, highest parity claim, but no Go SDK and license metadata
  ambiguity); okage/texmath (pure Go OpenType MATH layout, simpler feature set); MathJax/KaTeX
  via goja (DOM/HTML mismatch/JS bundle cost); go-latex/latex (archived, incomplete);
  bdf/formula (broad BDF document converter).
- Proposed integration: `internal/math` engine boundary (like `internal/mermaid`), MyGo parser's
  existing ExtMath (`MathBlock`/`Math` nodes; single-dollar `ExtDollarMath` a later product
  decision), projection descriptors preserving exact source and reveal, async coalesced
  worker + bounded caches keyed by source/dialect/mode/size/width/font/version, theme paint
  resolver at draw time, display math first, inline math after an editor geometry spike.
- Risks recorded: Untie pre-1.0 API pin/wrap; adapter port; tall inline formulas in MyGo editor
  replacements; CJK fallback for `\text{中文}`; KaTeX corner coverage; dependency/license notices.

## Evidence

- Research document: `docs/research/MATH_RENDERING_RESEARCH.md`
- Temporary probes in `/tmp/untie-core-probe`, `/tmp/untie-mygo-probe`,
  `/tmp/gotex-probe` (outside the repo; no source files modified).
- Docs-only branch; no Go code changed. Local gates remain clean from the prior merged work;
  no new tests required for a research document.

## Working Tree

- Branch `research/math-rendering`: commit `a82ed6d`, merged into local `main` as merge
  commit `83d01e4`. Working tree clean; nothing pushed; no remote mutation.
- `docs/WORK_LOCK.md` released (FREE).

## Decisions and Risks

- Recommended: Untie v0.5.1 core + own beta.12 adapter + STIX Two Math OFL; direct display list.
- Pending owner approval before creating implementation issue/ADR 0028 and starting P0 spike.
- Main technical unknowns: inline math baseline/overflow in MyGo editor replacements, actual
  integrated binary delta (x/image bump + Untie tables), CJK text fallback policy.

## Exact Next Action

Owner reviews `docs/research/MATH_RENDERING_RESEARCH.md` and approves or changes the
recommendation. On approval: create a local issue + ADR for the math engine, then run the P0
spike (Untie core behind `internal/math`, STIX font embed, MyGo beta.12 painter adapter,
display-math block projection/render/reveal) before inline math. Remaining deferred items:
raw HTML details/div centering/folding, Mermaid clickable nodes/EOF fence, MyGo soft-wrap quote
border, real-window manual matrix. GitHub #10–#13 untouched.

## Work Lock

- Owner: none
- Issue: none
- Branch/worktree: `main` / `/home/nikki/Documents/go/paper`
- Lock released? Yes (FREE)
