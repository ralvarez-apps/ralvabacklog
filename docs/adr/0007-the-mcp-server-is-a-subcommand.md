---
adr: 7
status: accepted
date: 2026-11-02
project: ralvadocket
related: [adr/0002-go-module-at-root.md, adr/0001-backlog-one-file-per-item.md]
---

# The MCP server is a subcommand of rdk

## Context

The MCP server started as its own binary, `cmd/rdk-mcp`, with `cmd/rdk` as the CLI. It is the same library and the same rules: the server adds nothing the CLI does not have. Two binaries meant two `go install`s, two ways to be on `PATH`, and a client config that named a program a person never runs. [ADR 0002](0002-go-module-at-root.md) listed the three binaries of the module.

The skills kit solved the same shape with one entry point: `rsk mcp` serves and the server code lives in `internal/mcp`. One binary, one folder.

## Options considered

- **Two binaries (current)**: a client config that says `rdk-mcp`, a second install, and two names for one thing.
- **`rdk mcp` as a subcommand (chosen)**: the server runs from the CLI binary, the transport stays in `transport/mcp`, and registering a client is another subcommand (`rdk mcp install`) instead of a hand-edited JSON file.
- **A separate module for the server**: more isolation than the code needs; the server is a thin adapter over `core/backlog`.

## Decision

1. The MCP server is `rdk mcp`. There is no `cmd/rdk-mcp`.
2. The protocol code stays in `transport/mcp`, one package: the server, the handlers and the client-config registration. The CLI entry point only parses flags.
3. `rdk mcp install` writes the server into `.mcp.json` (Claude Code) and `opencode.json` (OpenCode), preserving other servers, idempotent, with `--for`, `--name` and `--read-only`.
4. Clients register `rdk mcp`, not an absolute path, so `rdk` has to be on `PATH`.

## Consequences

- One binary to install and one name in every config.
- The `--root` flag of the CLI is the root of the server too; `RDK_ROOT` still works.
- Closes the binary list of ADR 0002 down to `cmd/rdk` and `cmd/portal`; the rest of that ADR (the module at the root) stands.
- A client started before this change still points at `rdk-mcp`; `rdk mcp install` rewrites it.
