# Architecture Baseline

Status: proposed baseline; implementation details must be validated against the exact MyGo version in `go.mod`.

## 1. Source-First Data Flow

```text
User input / commands
        |
        v
MyGo editor Buffer (authoritative Markdown source)
        |
        +---- edit/version events
                  |
                  v
            Markdown parser
                  |
            syntax tree + source ranges
                  |
                  v
            Projection builder <---- caret / selection / editor state
                  |
            replacements / blocks / line styles
                  |
                  v
            MyGo Native editor layout and renderer
```

All parser, projection and layout output is derived state. The buffer is authoritative.

## 2. Responsibilities

- `document/`: document lifecycle and a narrow adapter around the verified MyGo editor Buffer. Do not duplicate the Buffer or undo stack without an ADR.
- `markdown/`: Markdown parsing, syntax nodes, source ranges and parser invalidation. Keep this package independent of MyGo UI.
- `projection/`: convert syntax + caret/selection state into visual decorations/replacements/blocks. Never mutate the source.
- `editor/`: editor controller, commands and mapping between user operations and source-buffer transactions.
- `layout/`: only custom layout behavior not already supplied by MyGo.
- `storage/`: load/save, atomic replacement where supported, recovery and external-change handling.

The exact package layout may change after the MyGo audit. Avoid creating empty abstractions merely to match this diagram.

## 3. MyGo Integration Strategy

Audit the exact dependency version and source before implementation. Candidate capabilities documented by MyGo `ui/editor` include:

- Buffer and editor state.
- Selection/caret management and editor commands.
- `SetReplacements` for showing ranges as text, elements or nothing.
- `SetBlocks` for elements between lines.
- `SetLineStyles` for line-specific typography.
- Viewport-oriented layout/painting.

These are candidate primitives, not proof that all Typora interactions work. In particular, test hidden ranges, cursor movement, selection crossing replacements, IME composition, undo/redo and update timing.

## 4. Source Coordinates

Choose and document a canonical source coordinate system. The initial candidate is UTF-8 byte offsets because Go strings and many parser APIs use byte indices. This does **not** mean cursor movement advances one byte.

Explicitly distinguish:

- UTF-8 byte offset: source slicing and parser ranges.
- Unicode scalar/rune index: code-point iteration.
- Grapheme cluster: user-perceived character movement/deletion.
- UTF-16 offset: APIs that require it.

All conversions must be explicit and tested with CJK, emoji, combining marks, ZWJ sequences and mixed line endings. Confirm MyGo's actual offset contract before relying on it.

## 5. Parser Strategy

Start with a correctness-first parser baseline and a narrow syntax subset. Goldmark can be evaluated as the Go parser/reference implementation. Preserve source fidelity deliberately: AST alone may not retain every formatting choice, delimiter or whitespace detail needed by an editor. Decide whether a CST, token/trivia side table, or source-slice strategy is required through an ADR.

Incremental parsing is a later optimization. A safe implementation must:

- Receive a precise edit description and source document version.
- Determine a conservative dirty region.
- Expand invalidation across structural boundaries when needed (for example fenced code boundaries or list nesting).
- Reuse unaffected nodes only when their ranges and identities can be updated safely.
- Fall back to full parse when uncertain.
- Reject stale asynchronous results whose source version is no longer current.

## 6. Projection and Mapping

Projection computes how source ranges appear without changing source. It must account for:

- Markers hidden outside the active editing context.
- Markers revealed around the caret or selection.
- Atomic ranges and cursor movement over hidden syntax.
- Replacements that render visible text or widgets.
- Mapping hit-test and visual caret positions back to source positions.

Do not assume that `SetReplacements` alone solves mapping semantics. Prove it in an executable spike.

## 7. Editing Transactions

All user-visible operations must become edits against the source buffer. Examples: toggle bold inserts/removes Markdown delimiters; heading commands update the source prefix; task checkbox changes the task marker in source.

Reuse MyGo transaction/history functionality where suitable. Any custom transaction layer must have a documented reason and tests for atomic undo/redo, selection restoration and IME interaction.

## 8. Async Work and Versioning

Each committed source change must advance a monotonically increasing document version or use an equivalent stable identity. Background parse/layout results carry the version they were computed from. Apply only if the version is still current; otherwise discard/recompute.

Never let older work overwrite a newer projection.

## 9. Persistence

- Keep `.md` source as the document format.
- Preserve line endings and encoding policy explicitly.
- Save through a safe temporary-file/replace strategy where supported.
- Do not clear dirty state until the saved version is known to match the current source.
- A save failure must not discard in-memory edits.
- Crash recovery must be separate from the normal Markdown file and must be tested.

## 10. Performance Philosophy

Measure before optimizing. Establish fixtures and benchmarks for small, medium and large documents. Track input latency, parse cost, projection cost, layout cost, scroll frame stability and memory. Avoid claiming performance targets without a reproducible test setup.
