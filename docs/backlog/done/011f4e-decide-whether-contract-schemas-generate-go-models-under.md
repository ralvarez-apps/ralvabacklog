---
title: Decide whether the contract schemas generate Go models in a co-located `gen`
priority: p2
section: ralvabacklog
topics:
  - codegen
  - contracts
---

`contracts/` holds `schema/mcp/*.json` (MCP tool schemas, embedded by `contracts/schema/mcp/schemas.go`) and `yaml/{item,project}.schema.yaml`. No Go models are generated today: the `backlog/` structs (`item.go`, `frontmatter.go`, `backlog.go`) are hand-written.

Decide one:

- **Generate:** produce Go types from the MCP JSON Schemas into a co-located `internal/mcp/gen/` (and, if useful, from `yaml/*.schema.yaml` into `internal/backlog/gen/`). Add a `generate` task and a staleness check, then switch `internal/mcp` to the generated types.
- **Keep hand-written:** record that `backlog/` is the source of truth and no `gen/` folder is expected here.

No files move in either case.

Done when the decision is recorded here and, if generation was chosen, the generated code lives under a `gen/` folder beside its owner and `Taskfile.yml` has the gate.

**2026-11-23: generation approved and implemented.** Added `mcp:generate`/`mcp:check` for `internal/mcp/gen/types.gen.go` and `contracts:generate`/`contracts:check` for `internal/gen/backlog/models.gen.go`; both checks are in `task ci`.

The MCP handlers decode the generated argument models (`ListItemsArguments`, `GetItemArguments`, `AddItemArguments`) and return the generated `ListItemsOutput`/`ListProjectsOutput`/`GetItemOutputJson`/`CheckOutput`. The project frontmatter decoder and the migration writer use the generated `backlogschema.Project`; item frontmatter stays local because the generated `blocked_by`/`related` unions do not map to the library's string refs.

Verified: `go test ./...` (174 tests), `task mcp:check`, `task contracts:check`. `task lint` only reports a pre-existing `errcheck` in `cmd/rdk/watch.go`.
