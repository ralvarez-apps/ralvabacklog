---
adr: 10
status: accepted
date: 2026-11-21
project: autobacklog
related: [adr/0002-go-module-at-root.md, adr/0008-autobacklog-is-the-file-adapter.md, adr/0009-module-path-and-package-layout.md]
---

# Packages live at the module root

## Context

[ADR 0002](0002-go-module-at-root.md) put the libraries under `core/` while `rdk` lived inside
`ralvadocket`, so a sibling module could import `core/backlog`. After the split
([ADR 0008](0008-autobacklog-is-the-file-adapter.md)) the libraries are this module's whole point, and
`core/` distinguishes nothing: it only lengthens every import path. Go's layout conventions reserve
`cmd/` for binaries and `internal/` for packages no other module may import, and name root packages for
what they hold.

## Decision

- One module at the repo root, `go.ralva.dev/autobacklog`, named after the directory that holds
  `go.mod`. No `go.work`, and no `replace` that points at a worktree.
- `backlog/`, `gitdates/` and `portal/` at the module root. No `core/`.
- `internal/mcp/` holds the MCP stdio adapter: only `cmd/rdk` imports it.
- `contracts/schema/mcp/` holds the tool schemas and the `embed.FS` that serves them. The directory and
  the package are both `mcp`; the adapter imports it as `mcpschema` to keep the two apart.
- `portal` is named for the API it talks to, not for the push operation it serves. Its `NewItem` maps a
  `backlog.Item` to the wire `Item`.
- `backlog.Draft`, not `backlog.NewItem`, names the struct that `Add` turns into an item, so the `New`
  prefix stays reserved for constructors.

## Consequences

- Import paths lose a level, and the public API is everything outside `internal/`.
- A package that later becomes private moves under `internal/`; there is no generic bucket to hide in.
- ADR 0002 is superseded, through [ADR 0009](0009-module-path-and-package-layout.md). Its module
  path, its `backend/` alternative and its `core/` list no longer describe this repo.
