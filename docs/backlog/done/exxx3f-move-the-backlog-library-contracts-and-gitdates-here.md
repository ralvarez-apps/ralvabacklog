---
title: Move the backlog library, contracts and gitdates here with history
priority: p1
section: ralvabacklog
topics:
    - migration
blocked_by:
    - 11a725
    - xxdem7
    - 1mdj0m
---
Use `git filter-repo --path` on a fresh clone, never on a worktree. Move only after the server stops importing the backlog core library. Keep the MCP tool names.

Done when `rbg check` and the existing tests pass here and the server builds without them.

Needs: the server enforces that it imports no file, git or lock package.

Origin: the project split design.