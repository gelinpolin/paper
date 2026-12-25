---
title: "扩展测试 Extensions"
author: Paper
---

# Markdown Extensions Fixture

[TOC]

## Footnotes

正文引用[^note]与[^中文]以及再次引用[^note].

[^note]: First footnote with **bold** and `code`.
    Continuation line on an indented line.

[^中文]: 中文脚注，支持 CJK 与 **粗体**。

## Alerts

> [!NOTE]
> A note with **bold** and [link](https://example.com).
>
> Second paragraph.

> [!TIP]
> Tip body.

> [!IMPORTANT]
> Important body.

> [!WARNING]
> Warning body.

> [!CAUTION]
> Caution body.

> [!UNKNOWN]
> Stays a normal quote.

## Code

```markdown
> [!NOTE]
> Not an alert in a fence.
[^note]: Not a footnote in a fence.
[TOC]
```
