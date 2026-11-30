---
title: Add a systemd timer example for periodic pushes
priority: p2
section: autobacklog
topics:
    - push
    - ops
blocked_by:
    - 9ntj3e
resolution: dropped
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

**2026-11-30: the units are committed.** `37f3293` puts `contrib/systemd/rdk-push.{service,timer}` and
`docs/guides/systemd.md` on `main`. What is left is the live install, which writes outside the repo and
needs a portal token, so it waits for the owner:

1. `task install`, then set `ExecStart=` to `go env GOBIN`'s path — on this machine
   `/mnt/secondary/dev-cache/mise/installs/go/1.27.4/bin/rdk`, not `%h/go/bin/rdk`.
2. `install -d -m 700 ~/.config/rdk` and write the token to `~/.config/rdk/portal-token`, mode 600.
   `~/.config/rdk` does not exist yet, and neither does the `rdk.toml` the unit pins.
3. Copy the two units into `~/.config/systemd/user/`, `systemctl --user daemon-reload`, then
   `enable --now rdk-push.timer` and read `journalctl --user -u rdk-push.service` for one row per repo.

Blocked in practice on `xzqdhp`: the `rdk` on `PATH` is a stale build whose `--version` exits 2, so fix
that first or the unit may run the wrong binary.

**2026-11-30: dropped.** The owner runs pushes by hand: a timer walks every repo in the registry and
rebuilds each estate on every tick, which is real CPU and network on a laptop. The units and the guide
stay in `contrib/systemd/` as an optional example, and both now say so; nothing is installed here.
