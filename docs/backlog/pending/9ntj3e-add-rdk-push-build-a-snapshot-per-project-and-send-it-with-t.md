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
Uses ralvadocket's `client/` and the `PUT snapshot` endpoint. Idempotent: pushing twice changes nothing. Adds `head_commit` and `indexed_at`. Auth is a service-account token from an environment variable, never from a file in the repo.

Done when a push against a dev portal shows the estate and a second push reports no change.

Needs: ralvadocket › Add PUT snapshot, › Generate the typed Go client.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.