---
title: Fix the rdk shim and the MCP registration in the clients' config
priority: p1
section: autobacklog
topics:
    - mcp
    - dx
blocked_by:
    - exxx3f
---
Today `rdk` through the mise shim fails with "No version is set for shim", and the `rdk` MCP server shows as not connected in Claude Code. Build `rdk` to a stable path, register it in `.mcp.json` and `opencode.json` with `rdk mcp install`, and document it.

Done when `rdk list_projects` answers from the MCP in a new session.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.