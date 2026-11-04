---
title: Add the outbound-only change-request agent
priority: p3
section: autobacklog
topics:
    - edit
    - agent
blocked_by:
    - 9ntj3e
---
Poll the portal for change requests, apply only the closed list of `rdk` write operations locally, push a new snapshot. No inbound port. Decision Q32; depends on the ralvadocket change-requests item.

Done when a request made in the portal reaches git as a reviewable commit.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.