# internal/mermaid

A backend-neutral Mermaid renderer for `paper`. It turns Mermaid source into
SVG bytes and display dimensions without a browser, DOM, network, filesystem or
external process. `paper` never rewrites the Markdown source.

## Pinned backend

| Component | Version | Notes |
| --- | --- | --- |
| [Pele](https://pele.run) | 1.13.0 | MIT; targets Mermaid 12.1.0 syntax |
| [goja](https://github.com/dop251/goja) | `v0.0.0-20261213222414-9017140e7b25` | Pure Go ECMAScript engine |
| esbuild | 0.25.0 | Used only to generate the vendored bundle |

`pele.min.iife.js` is a generated, vendored asset. It is embedded with
`//go:embed` and loaded into a goja runtime; Node.js is **not** required at
runtime or at build time.

Exact generation command, run in `/tmp/pele-spike` after
`npm install pele@1.13.0`:

```sh
npx esbuild@0.25.0 node_modules/pele/dist/pele.js \
  --bundle --minify --format=iife --global-name=Pele \
  --platform=neutral --main-fields=module,main \
  --outfile=pele.min.iife.js
```

Asset identity:

```text
SHA-256 dec4a70848b70495e489274dfcf879dd08f54960e40358466a042d90624e8ea3
```

Pele's MIT license is vendored as `LICENSE-pele`. Pele's parsers derive from
Mermaid, also MIT licensed.

## Runtime model

- One `Engine` owns one `goja.Runtime`. `goja.Runtime` is not goroutine-safe,
  so `Render` serializes on a mutex: calls are safe from multiple goroutines
  but never run in parallel.
- The bundle is evaluated once per `Engine` at construction. A timeout
  interrupts goja with `Runtime.Interrupt`, discards the runtime, and the next
  `Render` lazily evaluates the bundle again. A discarded runtime is never
  reused.
- The engine calls `Pele.render(source, options)` with `fontFamily`,
  `maxWidth`, `links:false`, `images:false`, `limit`, `maxEdges` and
  `outputLimit`. The result is `{svg, width, height, type}`.
- Theme colors are injected as CSS custom properties into the root `<svg>`
  `style` attribute inside this package. The variable names are private; the
  rest of `paper` only sends a `Theme`. No `ui`, `style`, `editor`,
  `projection` or `shell` package is imported here.

## Limits and errors

`Request.Limits` bounds source bytes, output bytes, edges, diagram pixels
(`width * height`) and wall time. Zero fields use defaults: 100 KiB source,
4 MiB output, 5000 edges, 16 MP and 2 seconds. `MaxWidth` defaults to 720.

Failures are `*RenderError` values with the stable codes `syntax`,
`unsupported-diagram`, `timeout`, `too-large`, `internal` or
`unsupported-format` (PNG is reserved and currently rejected). Pele's raw
message, goja values and stack coordinates do not cross the API. `syntax`
errors retain the one-based source line and column.

## Updating the backend

Treat a Pele or goja bump as a reviewed change: rebuild the bundle, record the
new SHA-256 and esbuild command, update `backendVersion`, replace
`LICENSE-pele`, and run the full `internal/mermaid` test suite plus the MyGo
`ui.ParseSVG` compatibility corpus.
