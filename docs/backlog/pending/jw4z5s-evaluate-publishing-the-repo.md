---
title: Evaluate publishing the repo
priority: p3
section: autobacklog
topics:
    - oss
---
It holds no client data, so it could be shared. Check the license of the dependencies, strip anything personal from the history, and decide.

Done when the decision is recorded.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.

**2026-11-21: unblocked.** `exxx3f` has no item file in this backlog, so the old blocker is
stale; the decision is open.

**2026-11-30: what the decision needs.** Publishing is a checklist and a yes/no, not a code change:

1. Licenses of the direct and indirect dependencies, and of `go.ralva.dev/ralvadocket/client`, which the
   public module would then require.
2. History scan: personal paths, tokens, the `~/.config/rdk/portal-token` examples, and anything from the
   ralvadocket split that named internal hosts.
3. Whether `docs/backlog/`, `docs/adr/` and `docs/reviews/` stay in the public history: they name internal
   repos, machines and people.
4. GitHub visibility is effectively irreversible once forks exist.

The tag `v0.1.0` means the module path is already published; this item is about the repo behind it.
