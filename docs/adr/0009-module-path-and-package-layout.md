---
adr: 9
status: superseded
superseded_by: 10
date: 2026-11-21
project: autobacklog
supersedes: 2
related: [adr/0002-go-module-at-root.md, adr/0007-the-mcp-server-is-a-subcommand.md, adr/0008-autobacklog-is-the-file-adapter.md, adr/0010-packages-at-the-module-root.md]
---

# The module path and the package layout of autobacklog

## Context

[ADR 0002](0002-go-module-at-root.md) was written inside `ralvadocket`, when the backlog lived there. It fixed one module at the root of that repo and listed its packages and its three binaries: `core/backlog`, `core/gitdates`, `index/`, `transport/rest`, `transport/mcp`, `cmd/rdk`, `cmd/rdk-mcp`, `cmd/portal`. Only the first part travelled: [ADR 0008](0008-autobacklog-is-the-file-adapter.md) split the file adapter into its own repo, and the code moved with it.

Three changes then altered the paths, and none of them reached an ADR:

- The module path moved to `go.ralva.dev/autobacklog` (commit `6df880a`). Neither ADR names it; ADR 0008 still says `github.com/ralvarez-apps/autobacklog`.
- `transport/mcp` became `mcp/` (commit `5ce659c`). The reason sits in backlog item `zz0j5w`, not in an ADR, while [ADR 0007](0007-the-mcp-server-is-a-subcommand.md) still has decision 2 keep the protocol code in `transport/mcp`.
- The schemas settled as `contracts/yaml` for the frontmatter and `contracts/schema/mcp` for the MCP tools (commit `cd3fa03`).

A reader looking for where a new package goes finds a list of folders that do not exist here.

## Options considered

- **Edit ADR 0002**: it is accepted, and an accepted body is immutable. It also describes another repository, whose copy must keep governing it.
- **Rely on the layout section of `AGENTS.md`**: it says where the code is, not why, and a decision does not belong in the agent guide.
- **A new ADR stating the layout as implemented** (chosen): one document to read before adding a package, and ADR 0002 becomes history.

## Decision

One module at the repo root, `go.ralva.dev/autobacklog`, named after the directory that holds `go.mod`. No `go.work`, and no `replace` that points at a worktree.

| Path | What it is |
|---|---|
| `core/backlog` | The library: parser, validation, transitions, errors. The only write path. |
| `core/gitdates` | Dates from the git history, following renames. |
| `contracts/yaml` | JSON Schemas of the item and `project.md` frontmatter, with their fixtures. |
| `contracts/schema/mcp` | Argument and output schemas of the MCP tools, embedded as `mcp.FS`. |
| `mcp` | The MCP stdio server: the inbound adapter over `core/backlog`. |
| `cmd/rdk` | The only binary. `main.go` parses flags; the logic is in the library. |

1. `core/` stays a layer directory, not a bucket: both children are library concerns and every import path ends in its package name (backlog item `b9v05y`). Code that is not part of the library does not go there.
2. The inbound adapter is `mcp/` at the root, not `transport/mcp`. There is one transport and one binary, so a `transport/` level would rank a second protocol that does not exist, and a protocol-only name is the convention for inbound handlers. This amends point 2 of ADR 0007; the rest of that ADR stands, so `rdk mcp` is a subcommand and there is no `cmd/rdk-mcp`.
3. The directory leaf is the package name everywhere. `contracts/schema/mcp` is `package mcp`, imported as `mcpschema` only where the importer is itself `mcp`.
4. Packages outside `internal/` are public: the CLI and the MCP server are not their only consumers, and a sibling tool may import the library.

## Consequences

- The package and binary lists of ADR 0002 no longer apply to this repo. Its still-true part, one module at the root without a `go.work`, is restated above; the copy in `ralvadocket` keeps governing that repo.
- A new package gets its home from the table: library concern in `core/<concept>`, contract in `contracts/`, inbound protocol as `<protocol>/` at the root, binary in `cmd/<name>`.
- Everything under `core/` is public API, so an incompatible change is visible outside this repo.
- `contracts/yaml` sits one level above `contracts/schema/mcp`. When `contracts/` gains a third schema, move the frontmatter schemas to `contracts/schema/yaml` and correct the table here.
- To revisit: whether `core/` still earns its level once the repo has a second adapter or an external consumer.
