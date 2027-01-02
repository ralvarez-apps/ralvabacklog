---
title: Duplication -> reusable functions (audit 2026-12-27)
priority: p2
section: tech-debt
topics:
    - audit-2026-12-27
---
Audit 2026-12-27 — Duplication -> reusable functions.

- `backlog/write.go:39-59` + `backlog/migrate.go:324-339` — ID-alloc retry loop + identical `"backlog: no free id after %d attempts"` — extract `allocID(taken)` helper in `backlog`.
- `internal/mcp/handlers.go:384-393` `parseRefAt` vs `internal/cli/commands.go:351-364` `parseRef` — ref parsing duplicated verbatim — move to `backlog.ParseRef`, both call it.
- `internal/mcp/handlers.go:149,208,253` — `"items must contain at least one entry"` ×3 — const.
- `backlog/frontmatter.go:121,133` vs `internal/cli/commands.go:212,361` vs `handlers.go:393` — priority/ref validation messages duplicated lib↔CLI↔MCP — single source in `backlog`.
- `internal/mcp/handlers.go:420` `outputItem` + `:452` `listOutputItem` — ~60-line field mapping over two generated types, near-identical — one shared converter.
- `internal/mcp/handlers.go:346,372` — `"The backend failed to handle this item."` ×2 — const.

Source: repo-audit-2026-12-27/cluster reports

**2027-01-02 done:** Resolved all 6 duplication findings (`allocIDWith`, `backlog.ParseRef`, `backlog.ValidatePriority`, `errItemsEmpty`/`errBackendFailed`, `outputItem` normalization reuse) with tests. `go test -race ./...` (151 passed) passes.
