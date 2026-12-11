# Markdown Engine Research

- Audited at:
- Reference versions / commits:

## Parser comparison

| Project | Language | Full parse | Incremental parse | Source ranges | Source fidelity | License | Intended use here |
|---|---|---|---|---|---|---|---|
| Goldmark | Go | | | | | | Correctness baseline / parser candidate |
| Cindermark | Rust | | | | | | Incremental parsing design reference |
| CodeMirror / Lezer | TypeScript | | | | | | Decorations / transaction design reference |

## Source-Fidelity Questions

- How are exact delimiters preserved?
- How are whitespace and line endings preserved?
- How are reference links and definitions represented?
- How are malformed/incomplete constructs represented during typing?
- Is a CST, token/trivia layer or side table required?

## Incremental Parsing Questions

- What is the minimal dirty region?
- Which syntax boundaries require invalidation expansion?
- What is the safe full-parse fallback?
- How are node IDs and source ranges stabilized after edits?
- How are stale asynchronous parse results rejected?

## Recommendation

State what is being reused, what remains custom, and the smallest experiment needed to validate the approach. Do not add dependencies based only on a benchmark or README claim.
