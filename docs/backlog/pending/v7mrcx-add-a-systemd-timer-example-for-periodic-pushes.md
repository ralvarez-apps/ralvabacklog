---
title: Add a systemd timer example for periodic pushes
priority: p2
section: autobacklog
topics:
    - push
    - ops
blocked_by:
    - 9ntj3e
---
On demand plus a timer, hooks later (Q30). Ship the unit files and a guide; the credentials come from `LoadCredential`, per secrets-architect.

Done when the timer runs a push on the dev machine and logs one line per project.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.