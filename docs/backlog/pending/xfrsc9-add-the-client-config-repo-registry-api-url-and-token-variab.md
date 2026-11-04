---
title: 'Add the client config: repo registry, API URL and token variable'
priority: p2
section: autobacklog
topics:
    - push
    - config
blocked_by:
    - 9ntj3e
---
Replaces `portal add`. A TOML file lists local repos by path or remote; the server never learns paths. Every path in it is relative or comes from the environment.

Done when `rdk push` with no flags reads the registry.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.