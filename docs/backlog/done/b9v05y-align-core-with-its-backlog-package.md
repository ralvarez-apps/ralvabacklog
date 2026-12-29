---
title: 'Confirm `core/` is a layer, not a package bucket'
priority: p3
section: ralvabacklog
topics:
    - layout
    - naming
---

Checked 2026-11-09: `core/` is a layer directory, not a package. Its subpackages are named for
their concept (`core/backlog`, `core/gitdates`, ...), and the last element of each import path matches
the package name (`core/backlog` -> `backlog.X`). There is no directory/package mismatch, so no
rename is needed; the earlier audit counted the parent `core/` recursively and read the first
subpackage's name as if it were the directory's package. Keep `core/` as the layer.

Closed 2026-11-09 as a false positive; no code change.
