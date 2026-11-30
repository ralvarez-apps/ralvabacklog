---
title: 'Write the guides and the CHANGELOG: push, config, MCP registration'
priority: p2
section: autobacklog
topics:
    - docs
blocked_by:
    - 9ntj3e
---
One guide per command group, in English, with frontmatter. Update the CHANGELOG on each relevant change.

Done when `task docs:lint` passes.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.
**2026-11-21: done.** `docs/guides/rdk.md` covers the push flags, the registry and the token; a new
`docs/guides/systemd.md` covers the timer and the same config; `docs/guides/rdk-mcp.md` covers `rdk mcp
install` and the two client shapes. The README and the CHANGELOG name `--dry-run`, `--watch` and the
systemd units, and `docs/README.md` indexes the new guide. `task docs:lint` passes with 0 errors.
