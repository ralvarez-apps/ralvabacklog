---
title: Check which repos import `core/backlog` before moving it
priority: p1
section: ralvabacklog
topics:
    - migration
---
`core/` is public so the future worker could import it. Search the estate for imports of `github.com/ralvarezdev/ralvadocket/core/...`. Anything that imports it needs a new path or a module alias.

Done when the list is written in the item and each consumer has a follow-up.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.