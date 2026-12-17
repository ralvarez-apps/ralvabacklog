---
title: Add the outbound-only change-request agent
priority: p3
section: autobacklog
topics:
    - edit
    - agent

---
Poll the portal for change requests, apply only the closed list of `rdk` write operations locally, push a new snapshot. No inbound port. Decision Q32; depends on the ralvadocket change-requests item.

Done when a request made in the portal reaches git as a reviewable commit.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.

**2026-11-30: blocked upstream and undesigned.** The endpoint lives in ralvadocket `d3f49g`, which is
itself blocked by `wfakzk` (mirror projects read-only), so there is nothing to poll yet. This repo also has
no design doc for the agent; the first step is one under `docs/designs/` that settles:

- the closed list of operations a request may ask for, and which are refused (`add`, `start`, `done`,
  `reopen`, `set`, `archive`, `drop`);
- what identity and authorization a request carries: the portal token proves the machine, not the person;
- where the poll loop lives, given pushes here are manual — a `rdk` subcommand under a timer, not a new
  daemon;
- what happens when the local item moved under the request: refuse, or rebase onto the new path by id;
- how the commit is authored, since the result must be a reviewable commit and never a silent rewrite.

Done stays as written: a portal request reaching git as a reviewable commit.
