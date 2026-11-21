---
title: 'Record the decision: where autobacklog lives and what it is called'
priority: p0
section: autobacklog
topics:
    - adr
---
Location: the `ralvarez-apps` organization, not the `automation-labs` family, because `rdk` uses `mcpkit`, `termkit`, `sqlitekit`. The `auto*` prefix is an `automation-labs` pattern, so decide whether the repo keeps `autobacklog` or is simply `rdk`. The binary stays `rdk` either way.

Done when ADR-0001 records the choice.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.

Closed 2026-11-21: [ADR 0008](../../adr/0008-autobacklog-is-the-file-adapter.md) records the repo in
`ralvarez-apps`, the binary `rdk` and the `autobacklog` name; [ADR 0009](../../adr/0009-module-path-and-package-layout.md)
records the module path `go.ralva.dev/autobacklog` and the package layout.