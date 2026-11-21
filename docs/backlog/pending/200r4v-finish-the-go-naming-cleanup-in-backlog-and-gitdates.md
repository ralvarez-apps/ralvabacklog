---
title: Finish the Go naming cleanup in backlog and gitdates
priority: p3
section: autobacklog
topics:
    - naming
    - layout
---
Left over from the 2026-11-21 naming review, all in the library:

- `gitdates.Dates` stutters (`store.go` builds `map[string]gitdates.Dates`). Either accept it as mild and idiomatic, or rename the package to `gitlog` so the type reads `gitlog.Dates`.
- `backlog.GetItem` and `backlog.ListItems` sit next to the bare verbs `Add`, `Start`, `Done`, `Set`, `Drop`, `Archive`. Nothing in the package is named `Get` or `List`, so `Get` and `List` would match the rest; the `Items` suffix only mirrors `ListProjects`.
- `core/backlog/types.go` is the only category-named file. `item.go` and `project.go` would say what each half holds.

Cosmetic; one change per line, all of them exported API.
