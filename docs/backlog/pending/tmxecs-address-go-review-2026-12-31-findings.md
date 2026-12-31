---
title: Address Go review 2026-12-31 findings
priority: p2
section: tech-debt
topics:
    - go-review-2026-12-31
---
## Context
Portfolio Go review 2026-12-31: 5561 non-generated Go LOC across 1 module(s). Use go.ralva.dev/* personal libraries. Keep go-architect conventions; keep this task scoped.

## Findings
- [x] Add `go-architect` to `.rsk/rsk.mod` pinned list and re-pin adapters (currently missing).
- [ ] After pinning, run `go fix`/modernizers and check new go-architect rules in this module.
- [ ] Extract repeated string literals to constants/typed keys: `commit`x4, `done`x4, `priority`x4, `section`x4, `topic`x4.

## Progress (2026-12-31)
- `go-architect` 1.27.0 pinned via `rsk` in `23577cc` (`rsk list` ✓). Re-pin to 1.29.0 after registry publish if needed.
- Remaining: run `go fix`/modernizers + adopted rules, extract repeated literals below.