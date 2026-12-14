# internal/mermaid

A backend-neutral Mermaid renderer for `paper`. It turns Mermaid source into
SVG bytes and display dimensions without a browser, DOM, network, filesystem or
external process. `paper` never rewrites the Markdown source.

## Pinned backend

| Component | Version | Notes |
| --- | --- | --- |
| [Pele](https://pele.run) | 1.13.0 | MIT; targets Mermaid 12.1.0 syntax |
| [goja](https://github.com/dop251/goja) | `v0.0.0-20261213222414-9017140e7b25` | Pure Go ECMAScript engine |
| esbuild | 0.25.0 | Used only to regenerate the vendored bundle |

`pele.min.iife.js` is a generated, vendored asset. It is embedded with
`//go:embed` and loaded into a goja runtime. Node.js and esbuild are **not**
needed to build or run the Go application; they are only needed to regenerate
the asset.

Exact generation command, run in `/tmp/pele-spike` after
`npm install pele@1.13.0`:

```sh
npx esbuild@0.25.0 node_modules/pele/dist/pele.js \
  --bundle --minify --format=iife --global-name=Pele \
  --platform=neutral --main-fields=module,main \
  --outfile=pele.min.iife.js
```

Asset identity: **729,865 bytes**, SHA-256:

```text
dec4a70848b70495e489274dfcf879dd08f54960e40358466a042d90624e8ea3
```

## Licenses

- `LICENSE-pele` contains Pele's MIT license and its Lucide icon notice.
- `LICENSE-mermaid` contains the MIT license for Mermaid-derived grammar and
  parser code in the bundle: Copyright (c) 2014 - 2022 Knut Sveidqvist,
  obtained from
  <https://github.com/mermaid-js/mermaid/blob/develop/LICENSE> on 2026-12-14.

## Runtime model

- The embedded bundle is **compiled once per process** with `goja.Compile`.
  Each `Engine` owns one `goja.Runtime` and evaluates that precompiled program
  once at construction. `goja.Runtime` is not goroutine-safe, so `Render`
  serializes on a mutex: calls are safe from multiple goroutines but never run
  in parallel.
- The render timeout and context cover both bundle evaluation after a discard
  and the `Pele.render` call. A watchdog is started before the runtime is
  loaded. A timeout interrupts goja, discards the runtime, and the next
  `Render` evaluates the cached program in a fresh runtime. Because the bundle
  is not recompiled, a post-timeout reload costs a few milliseconds rather than
  a second cold compile.
- The engine calls `Pele.render(source, options)` with `fontFamily`,
  `maxWidth`, `links:false`, `images:false`, `limit`, `maxEdges` and
  `outputLimit`. The result is `{svg, width, height, type}`.
- Theme colors are injected as CSS custom properties into the root `<svg>`
  `style` attribute inside this package. The SVG payload still contains
  `--pele-*` variables and `pele-*` class names, but the shell treats the
  payload as opaque and never depends on those names. The `Theme` → variable
  mapping stays private here. No `ui`, `style`, `editor`, `projection` or
  `shell` package is imported by this package.

## Limits and errors

`Request.Limits` bounds source bytes, output bytes, edges, diagram pixels
(`width * height`) and wall time. Zero fields use defaults: 100 KiB source,
4 MiB output, 5000 edges, 16 MP and 2 seconds. `MaxWidth` defaults to 640 to
match the app shell's `imageMaxWidth`; the shell may pass its own width.

All render failures are `*RenderError` values with the stable codes `syntax`,
`unsupported-diagram`, `timeout`, `too-large`, `internal` or
`unsupported-format` (PNG is reserved and currently rejected). Pele's raw
message, goja values and stack coordinates do not cross the API. `syntax`
errors retain the one-based source line and column.

Lifecycle errors are the documented exceptions: `New` returns a constructor
error if the pinned bundle cannot be compiled or loaded, and `Render` after
`Close` returns `ErrClosed`. Those are not rendering failures.

## Compatibility and corpus

MyGo's `ui.ParseSVG` / `Unsupported()` compatibility gate belongs to the shell
and M5b. This package must not import `ui`, so it does not run that check; the
shell must parse the returned SVG and treat any `Unsupported()` entry as a
failure for this path.

`Capabilities.Kinds` advertises all 33 Pele diagram kinds. The current test
corpus exercises 13 families (flowchart, sequence, class, state, ER, pie,
gantt, mindmap, journey, gitGraph, timeline, quadrant and a CJK flowchart).
The remaining kinds are untested until the visual corpus grows.

## Measurements

Measured on the development host on 2026-12-14 (review values in parentheses):

- Cold first `New` (compile + evaluate): ~230–250 ms (~232 ms).
- Steady render: 0.8–2.4 ms depending on diagram size (~1.8–2.4 ms).
- Post-timeout reload: ~1–5 ms with the cached program.
- Minimal program linked against this package: +14.48 MB unstripped
  (+10.47 MB with `-s -w`); the review measured ~15.15 MB when linked into the
  app.
- App plus a blank import: 35.62 MB (review measurement).
- Embedded asset: 729,865 bytes.

## Updating the backend

Treat a Pele or goja bump as a reviewed change: rebuild the bundle, record the
new SHA-256 and esbuild command, update `backendVersion`, replace
`LICENSE-pele` and `LICENSE-mermaid`, and run the full `internal/mermaid` test
suite plus the shell's `ui.ParseSVG` visual corpus.
