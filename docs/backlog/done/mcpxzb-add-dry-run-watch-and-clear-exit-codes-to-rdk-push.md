---
title: Add `--dry-run`, `--watch` and clear exit codes to `rdk push`
priority: p2
section: autobacklog
topics:
    - push
    - cli
blocked_by:
    - 9ntj3e
---
Dry run prints what would change per project. Watch re-pushes on a debounce when files change. Exit codes follow the existing `rdk` convention.

Done when each flag has a test and is in the CLI guide.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.

**2026-11-21: the exit-code half is done.** Portal reasons map through `errkind` to 3/4/5/6
and are tested; `--dry-run` and `--watch` remain.

**2026-11-21: done.** `--dry-run` builds each snapshot without dialing and compares it with the
fingerprint of this machine's last successful push in `$XDG_STATE_HOME/rdk/push` (`unknown` before the
first), so `CHANGED` is `yes`, `no` or `unknown`. `--watch` pushes once, then re-pushes a changed backlog
or git ref after `--debounce` (default `500ms`); a failed push keeps the one-shot exit code, and the two
flags cannot be combined. Tests cover both flags, the conflict, a missing root and an unavailable portal;
`docs/guides/rdk.md` documents them.
