---
adr: 14
status: accepted
date: 2026-12-17
project: ralvabacklog
related:
  - adr/0007-the-mcp-server-is-a-subcommand.md
  - adr/0008-autobacklog-is-the-file-adapter.md
  - adr/0013-rdk-reads-its-registry-from-rdk-toml.md
---

# Rename autobacklog to ralvabacklog and the CLI binary from rdk to rbg

## Context

[ADR 0008](0008-autobacklog-is-the-file-adapter.md) split this repo out of `ralvadocket` as `autobacklog` (`go.ralva.dev/autobacklog`), keeping `rdk` as its CLI binary. In practice, `rdk` sounded like **R**alva**D**oc**k**et rather than the standalone Markdown-in-git backlog tool, and `autobacklog` broke the house `ralva*` naming family (`ralvadocket`, `ralvaskills`/`rsk`, `ralvafi`, `ralvapass`, `ralvagym`, `ralvasend`).

`ralvadocket` ADR 0023 reaffirmed that this repo stays independent and reserved `rdk` for any future `ralvadocket` server CLI.

## Options considered

- **Fold the backlog CLI into `ralvadocket` as `cmd/rdk`**: rejected because `ralvadocket` is strictly the generic server hub with no local git/file adapter, while this repo is a standalone local backlog tool.
- **Keep `autobacklog` and rename only the binary (`abg`)**: leaves the repository and Go module outside the `ralva*` naming convention (`ralvaskills`/`rsk`, `ralvadocket`).
- **Rename the project/module to `ralvabacklog` (`go.ralva.dev/ralvabacklog`) and the CLI to `rbg` with a staged `rdk` shim (chosen)**: aligns with the `ralva*` family (`rsk`, `rdk`, `rbg`), avoids `$PATH` collisions, and preserves compatibility via a deprecated `rdk` shim and `RDK_*` env fallbacks while estate configs migrate.

## Decision

1. Rename the project and Go module path from `go.ralva.dev/autobacklog` to `go.ralva.dev/ralvabacklog` (and keep both entries in `go-vanity` during migration so existing commit pins keep resolving).
2. Move the primary CLI binary from `cmd/rdk` to `cmd/rbg` (`rbg`), with shared CLI logic under `internal/cli`.
3. Switch configuration, state, and MCP defaults to `rbg`:
   - Config file `rbg.toml` under `$XDG_CONFIG_HOME/rbg` (`~/.config/rbg`) and `CONFIG_FILE_rbg`.
   - Environment variables `RBG_ROOT`, `RBG_PORTAL`, `RBG_PORTAL_TOKEN`, and `RBG_TIMEOUT`.
   - Push fingerprint state under `$XDG_STATE_HOME/rbg/push`.
   - MCP server implementation name `"rbg"` and `rbg mcp install` default key `"rbg"`.
4. Provide a temporary compatibility transition until the estate rollout completes:
   - Keep `cmd/rdk` as a thin shim printing `rdk: warning: deprecated, use rbg instead` to `stderr` before executing `rbg`.
   - Fall back to `RDK_ROOT`, `RDK_PORTAL`, `RDK_TIMEOUT`, and `RDK_PORTAL_TOKEN` when the corresponding `RBG_*` setting is unset.

## Consequences

- New installs, docs, guides, systemd units, and `.mcp.json` / `opencode.json` entries target `go.ralva.dev/ralvabacklog` and `rbg`.
- Existing scripts and hooks using `rdk` and `RDK_*` keep working until the estate sweep removes live references and a follow-up change retires `cmd/rdk` and the `RDK_*` fallbacks.
