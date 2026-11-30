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
**2026-11-21: the units and the guide are in.** `contrib/systemd/rdk-push.service` and
`rdk-push.timer` run a user oneshot every 15 minutes; `docs/guides/systemd.md` covers the install, the
registry pinned with `CONFIG_FILE_rdk`, and the token staged with `LoadCredential` through
`RDK_PORTAL_TOKEN_FILE`. `systemd-analyze --user verify` passes once `ExecStart` names a real binary.
Not yet run: enabling the timer writes `~/.config/systemd/user` and needs a portal token at
`~/.config/rdk/portal-token`, so it waits for the owner. On this machine `GOBIN` is the mise Go bin,
so `ExecStart=%h/go/bin/rdk` must be changed to that path.
