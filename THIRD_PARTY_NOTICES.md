# Third-Party Notices

Paper itself is licensed under the MIT License; see [LICENSE](LICENSE)
(Copyright (c) 2026 mew).

This file lists the direct and indirect dependencies declared in `go.mod`
and the third-party assets embedded in the Paper source tree. License
information was read from the `LICENSE`, `NOTICE`, `LICENSE-MIT`,
`LICENSE-APACHE` and font license files shipped in the Go module cache for
the exact versions below. Upstream license texts remain authoritative.

## Direct Go dependencies

| Module | Version | License | Notes |
|---|---|---|---|
| `github.com/egoist/mygo` | `v1.0.0-beta.19` | MIT | Copyright (c) 2026 MyGo contributors. Native UI, editor, Markdown parser and app runtime. |
| `github.com/caelyreth/untie` | `v0.5.1` | MIT OR Apache-2.0 | Copyright (c) 2026 Yu (Caelyreth). Used by `internal/math` for TeX layout. The module ships `NOTICE` and a `licenses/` directory with third-party texts (see below). |
| `github.com/dop251/goja` | `v0.0.0-20261213222414-9017140e7b25` | MIT | Copyright (c) 2016 Dmitry Panov; Copyright (c) 2012 Robert Krimen. Pure-Go JavaScript runtime used by `internal/mermaid` to run Pele. |
| `github.com/go-pdf/fpdf` | `v0.9.0` | MIT | Copyright (c) 2021 The Go-PDF authors; Copyright (c) 2020 David Barnes; Copyright (c) 2017 Kurt Jung and contributors. Pure-Go PDF document generator used by `internal/export` for PDF export. |
| `golang.org/x/image` | `v0.47.0` | BSD-3-Clause | Copyright 2009 The Go Authors; includes `PATENTS`. Used by `internal/export` (`font/sfnt`) to check glyph coverage of the embedded PDF fonts. |

## Indirect Go dependencies

| Module | Version | License | Notes |
|---|---|---|---|
| `github.com/cloudflare/circl` | `v1.6.2` | BSD-3-Clause | Copyright (c) 2019 Cloudflare. Declared indirect in `go.mod`. |
| `github.com/dlclark/regexp2/v2` | `v2.11.0` | MIT | Copyright (c) Doug Clark. |
| `github.com/ebitengine/purego` | `v0.11.1` | Apache-2.0 | Dynamic library loading used by MyGo. |
| `github.com/go-sourcemap/sourcemap` | `v2.1.3+incompatible` | BSD-2-Clause | Copyright (c) 2016 The github.com/go-sourcemap/sourcemap Contributors. |
| `github.com/go-text/typesetting` | `v0.3.5` | Unlicense OR BSD-3-Clause | Copyright 2021 The go-text authors. |
| `github.com/go-typeset/bidi` | `v0.3.1` | BSD-3-Clause | Copyright (c) 2026 the go-typeset/bidi authors. |
| `github.com/google/pprof` | `v0.0.0-20230207041349-798e818bf904` | Apache-2.0 | Declared indirect in `go.mod`. |
| `golang.org/x/crypto` | `v0.57.0` | BSD-3-Clause | Copyright 2009 The Go Authors; includes the Go patent grant (`PATENTS`). |
| `golang.org/x/net` | `v0.59.0` | BSD-3-Clause | Copyright 2009 The Go Authors; includes `PATENTS`. |
| `golang.org/x/sys` | `v0.50.0` | BSD-3-Clause | Copyright 2009 The Go Authors; includes `PATENTS`. |
| `golang.org/x/text` | `v0.43.0` | BSD-3-Clause | Copyright 2009 The Go Authors; includes `PATENTS`. |

Untie's `NOTICE` states that it is available under the MIT License or the
Apache License, Version 2.0, at your option, and that third-party material
remains under its own license. Its `licenses/` directory records the
texts for `golang.org/x/image`, `golang.org/x/sys`, `golang.org/x/text`,
`go-text/typesetting` and `go-typeset/bidi`; those modules are also listed
above with their versions from Paper's `go.mod`.

## Embedded assets

| Asset | Location | License | Attribution |
|---|---|---|---|
| STIX Two Math font (`STIXTwoMath-Regular.otf`) | `internal/math/fonts/STIXTwoMath-Regular.otf` | SIL Open Font License 1.1 | Copyright 2001-2021 The STIX Fonts Project Authors (https://github.com/stipub/stixfonts), with Reserved Font Name "TM Math". STIX Fonts™ is a trademark of The Institute of Electrical and Electronics Engineers, Inc. The license text is in `internal/math/fonts/STIX-OFL-1.1.txt`. |
| Pele Mermaid renderer bundle | `internal/mermaid/pele.min.iife.js` | MIT (Pele), MIT (Mermaid), ISC (Lucide reset icon) | Pele Copyright (c) 2026 kepano; Mermaid Copyright (c) 2014 - 2022 Knut Sveidqvist; the bundle includes the Lucide v1.14.0 "rotate-ccw" icon under the ISC License. Full texts are in `internal/mermaid/LICENSE-pele` (which includes the Lucide ISC notice) and `internal/mermaid/LICENSE-mermaid`. |
| Droid Sans family (`DroidSans.ttf`, `DroidSans-Bold.ttf`, `DroidSansFallbackFull.ttf`, `DroidSansThai.ttf`, `DroidSansDevanagari-Regular.ttf`, `DroidSansHebrew-Regular.ttf`, `DroidSansArmenian.ttf`, `DroidSansGeorgian.ttf`, `DroidSansTamil-Regular.ttf`, `DroidSansEthiopic-Regular.ttf`) | `internal/export/fonts/` | Apache-2.0 | Copyright (c) 2005-2008, The Android Open Source Project. Embedded for PDF export: Droid Sans regular/bold for Latin and symbols, Droid Sans Fallback for CJK, and Thai/Devanagari/Hebrew/Armenian/Georgian/Tamil/Ethiopic script fallbacks. The license/NOTICE text is in `internal/export/fonts/NOTICE-DroidSans.txt`. |
| Liberation Mono (`LiberationMono-Regular.ttf`) | `internal/export/fonts/` | SIL Open Font License 1.1 | Digitized data copyright (c) 2010 Google Corporation with Reserved Font Arimo, Tinos and Cousine; Copyright (c) 2012 Red Hat, Inc. with Reserved Font Name Liberation. Embedded for PDF code blocks and monospace fallback; the full license text is in `internal/export/fonts/LICENSE-LiberationMono.txt`. |
| DejaVu Sans (`DejaVuSans.ttf`) | `internal/export/fonts/` | Bitstream Vera Fonts License (permissive) with public-domain DejaVu changes; Arev-derived glyphs under the Bitstream Vera license | Fonts are (c) Bitstream; DejaVu changes are in the public domain; glyphs imported from Arev fonts are (c) Tavmjong Bah. Embedded for PDF Latin Extended, Greek/Cyrillic, math and symbol fallback; the full license text is in `internal/export/fonts/LICENSE-DejaVuSans.txt`. |
| Noto Sans Symbols 2 (`NotoSansSymbols2-Regular.ttf`) | `internal/export/fonts/` | SIL Open Font License 1.1 | Copyright 2013 Google LLC. Embedded for PDF symbol/math/arrow/emoji-adjacent fallback; license text in `internal/export/fonts/OFL-NotoSansSymbols2.txt`. |
| Noto Sans Symbols (`NotoSansSymbols-Regular.ttf`, derived from NotoSansSymbols[wght].ttf) | `internal/export/fonts/` | SIL Open Font License 1.1 | Copyright 2022 The Noto Project Authors (https://github.com/notofonts/symbols). Embedded for PDF supplemental arrows/symbols fallback; license text in `internal/export/fonts/OFL-NotoSansSymbols.txt`. |
| Noto Emoji (`NotoEmoji.ttf`, derived from NotoEmoji[wght].ttf) | `internal/export/fonts/` | SIL Open Font License 1.1 | Copyright 2013 Google LLC. Embedded as a monochrome vector emoji fallback for PDF export (no color/bitmap glyphs); license text in `internal/export/fonts/OFL-NotoEmoji.txt`. |
| NanumGothic (`NanumGothic-Regular.ttf`) | `internal/export/fonts/` | SIL Open Font License 1.1 | Copyright (c) 2010, NHN Corporation (http://www.nhncorp.com), with Reserved Font Name Nanum, Naver Nanum, NanumGothic, Naver NanumGothic, NanumMyeongjo, Naver NanumMyeongjo, NanumBrush, Naver NanumBrush, NanumPen, Naver NanumPen. Embedded for PDF Korean (Hangul) fallback; license text in `internal/export/fonts/OFL-NanumGothic.txt`. |
| Paper icon | `assets/icon.png`, `assets/icon.svg` | MIT (same as Paper) | Created for this project. |

No WebView or browser runtime is required at runtime. Mermaid code runs in
the embedded goja interpreter (listed above) without network or DOM access;
no separate JavaScript runtime is installed or launched. PDF export uses the
pure-Go fpdf module and the embedded fonts listed above.

**Modified font copies for PDF UTF-8 fonts:** fpdf v0.9.0's UTF-8 font maps only
support Basic Multilingual Plane code points. The embedded copies
\`DroidSansFallbackFull.ttf\`, \`DejaVuSans.ttf\`, \`NotoSansSymbols2-Regular.ttf\`,
\`NotoSansSymbols-Regular.ttf\` and \`NotoEmoji.ttf\` are derivative copies whose
\`cmap\` tables were rewritten to map non-BMP code points to BMP Private Use
Area slots (U+E000+), without changing glyph outlines or other tables. The
corresponding remap tables are generated in \`internal/export/pdf_font_remaps.go\`.
These modified copies remain under each font's original license.
