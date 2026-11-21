---
title: Respect per-project visibility when building snapshots
priority: p2
section: autobacklog
topics:
    - push
    - privacy
blocked_by:
    - 9ntj3e
---
A project marked `titles-only` sends no bodies. Decision Q31 in the design.

Done when a test proves a body never leaves for such a project.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.
**2026-11-21: done.** A repo with `visibility = "titles-only"` in `rdk.toml` maps every item with an empty
body, and the emptying happens in `portal.NewItem` rather than at the call site. `TestTitlesOnlySendsNoBody`
proves the body is empty while the title survives, and the registry test pushes a titles-only repo and
asserts no body left.
