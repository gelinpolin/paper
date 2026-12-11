# MyGo Editor Capability Audit

- Audited at:
- MyGo module version / commit:
- Go version:
- Platform:

## Evidence Table

| Capability | API / source symbol | Verified behavior | Limitations | Test / evidence |
|---|---|---|---|---|
| Buffer | | | | |
| Edits / change notifications | | | | |
| Selection / caret | | | | |
| UTF coordinate convention | | | | |
| Undo / redo | | | | |
| IME composition | | | | |
| SetReplacements | | | | |
| SetBlocks | | | | |
| SetLineStyles | | | | |
| Viewport layout / virtualization | | | | |
| Clipboard | | | | |
| Async update safety | | | | |

## Required Experiments

- [ ] Hide delimiters while preserving source.
- [ ] Move caret across hidden delimiters in both directions.
- [ ] Select text across a replacement range.
- [ ] Type/delete while replacement ranges are recalculated.
- [ ] Chinese IME composition and candidate window.
- [ ] Undo/redo during and after composition.
- [ ] Rapid edits while background work is pending.
- [ ] Verify stale updates cannot replace newer projection state.

## Findings

### Safe to reuse

### Requires adapter

### Unsupported / risky

## Recommendation

- [ ] Use as-is for M0
- [ ] Add adapter around existing API
- [ ] Propose upstream contribution
- [ ] Reconsider platform choice

Explain the recommendation and link supporting code/tests.
