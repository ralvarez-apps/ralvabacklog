---
title: rbg MCP audit follow-ups
priority: p2
section: ralvabacklog
topics:
    - mcp
---
Follow-up of the 2026-12-20 MCP audit.

## Recommendation
1. Add an include-body/details flag to list_items.
2. Trim the repeated dataNote.
3. No merges, batches, prompts or resources.

Status 2026-12-20: `list_items` gained `include_body` (default false) and the repeated `dataNote` left the 6 tool descriptions (kept once in instructions). Nothing remains.

Status 2026-12-20: `transition` now declares destructive (it can `drop`); test added. Nothing else remains.

**2027-01-02 done:** Verified already complete in code (`include_body` defaults false, single `dataNote` in `internal/mcp/server.go:28-29`, `Destructive: true` on `transition`). `go test -race ./...` (151 passed) and `rbg check` pass.
