---
title: Map frontmatter to the API Item, with tests
priority: p1
section: autobacklog
topics:
    - push
    - backlog
blocked_by:
    - exxx3f
---
Turn the parsed item into the JSON `Item` of the OpenAPI contract. Derived fields (`state`, `blocked`, `created_at`, `done_at`) come from the folder and from git. The mapping is the only place the two models meet.

Done when a table test covers every field, a forbidden key and a rename.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.