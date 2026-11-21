---
title: Reconcile main and feat/push after the two ADR 0009s
priority: p1
section: autobacklog
topics:
    - adr
    - layout
    - merge
related:
    - autobacklog#xjkb37
---
`main` and `feat/push` forked at `e142b84` and each landed an accepted "ADR 0009": `main` kept `core/` and
`mcp/`, `feat/push` flattened the packages. `main` was pushed, so the collision was real, not local.

Merged `main` into `feat/push` keeping the flat tree. One decision per number: `main`'s 0009 stays as the
record of the module path and its `core/` layout, now `superseded_by: 10`, and the flat-layout ADR became
0010, which restates the module path. The snapshot DTO ADR became 0011. `backlog.List`/`Get` (main's names)
kept the dates cache from `feat/push`, and the list output schemas took main's object wrapper with the `$id`
corrected. `task ci` green, 130 tests.
