---
title: 'Add `rdk push`: build a snapshot per project and send it with the generated client'
priority: p1
section: autobacklog
topics:
    - push
    - backlog
blocked_by:
    - gn26hj
related:
    - ralvadocket#capbpx
    - ralvadocket#zfq9pn
---
Builds the snapshot of one project from the local estate and sends it to `PUT /v1/projects/{slug}/snapshot`
(ralvadocket#capbpx), idempotently: the same `head_commit` and payload must change nothing on the second
push. Adds `head_commit` and `indexed_at`. Auth is a service-account token from an environment variable,
never from a file in the repo.

The wire type is `portal.Item`, mapped by `portal.NewItem` (ADR 0011), so the push does not wait for
ralvadocket's generated client (ralvadocket#zfq9pn). When that client is tagged, a new ADR replaces the DTO
and `NewItem` is the only code that changes.

Keep the transport replaceable (2r6b12): the HTTP call sits in a thin client, not in `portal.Item`
or `NewItem`, so an RPC transport to the portal can be added without touching the mapping.

Done when a push against a dev portal shows the estate and a second push reports no change.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.