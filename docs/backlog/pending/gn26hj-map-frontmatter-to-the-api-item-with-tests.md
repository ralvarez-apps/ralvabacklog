---
title: Map frontmatter to the API Item, with tests
priority: p1
section: autobacklog
topics:
    - push
    - backlog
blocked_by:
    - xjkb37
related:
    - autobacklog#xjkb37
---
Turn the parsed item into the JSON `Item` of the OpenAPI contract. Derived fields (`state`, `blocked`, `created_at`, `done_at`) come from the folder and from git. The mapping is the only place the two models meet.

Done when a table test covers every field, a forbidden key and a rename.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.
**2026-11-21: blocked.** Checked: the target type does not exist. `ralvadocket` publishes the OpenAPI
(`contracts/openapi/openapi.yaml:362`) but no `client/`, in its checkout or in the `split-backlog` and
`generic-ingest` worktrees, and nothing in that repo tracks generating it. `xjkb37` decides whether to wait
for that client or to own the snapshot DTO here; the mapping waits on the answer.
