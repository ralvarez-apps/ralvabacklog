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
