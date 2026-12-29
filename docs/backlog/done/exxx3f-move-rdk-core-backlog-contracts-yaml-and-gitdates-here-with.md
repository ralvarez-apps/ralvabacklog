---
title: Move rdk, core/backlog, contracts/yaml and gitdates here with history
priority: p1
section: ralvabacklog
topics:
    - migration
blocked_by:
    - 11a725
    - xxdem7
    - 1mdj0m
---
Use `git filter-repo --path` on a fresh clone, never on a worktree. Move only after the portal stops importing `core/backlog` (ralvadocket item about the depguard check). Keep the `rdk` binary name and the MCP tool names.

Done when `rdk check` and the existing tests pass here and ralvadocket still builds without them.

Needs: ralvadocket › Enforce that the server imports no file, git or lock package.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.