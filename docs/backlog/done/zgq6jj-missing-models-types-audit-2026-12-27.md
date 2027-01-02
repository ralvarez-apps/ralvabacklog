---
title: Missing models/types (audit 2026-12-27)
priority: p2
section: tech-debt
topics:
    - audit-2026-12-27
---
Audit 2026-12-27 — Missing models/types.

- `internal/mcp/handlers.go` addItem/transition/set — single-vs-batch branching repeated per handler — generic `oneOrBatch` helper.

Source: repo-audit-2026-12-27/cluster reports

**2027-01-02 done:** Added generic `writeMode[T]` + `oneOrBatch[T]` and ctx-passing `runPre`/`runPost`/`postBatch` in `internal/mcp/handlers.go` with tests. `go test -race ./...` (151 passed) passes.
