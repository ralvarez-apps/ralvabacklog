# Changelog

## Unreleased

- Move `rdk`, `core/backlog`, `core/gitdates`, `contracts/yaml`, `contracts/mcp`, `transport/mcp` and ADRs 0001, 0003 and 0007 here from `ralvadocket`, with their history.
- Rename the module to `github.com/ralvarez-apps/autobacklog` and the schema `$id` URIs to `ralvarez.dev/autobacklog`.
- Move the module path to `go.ralva.dev/autobacklog`; the Go libraries it requires moved to `go.ralva.dev` too.
- Add the repo skeleton: Taskfile, mise pins, golangci-lint, CI workflow, pre-commit, docs skeleton, `AGENTS.md`.
- Add ADR 0008 (proposed): autobacklog is the file adapter, in its own repo.
- Fix `rdk list` and the MCP `list_items` and `get_item` tools hanging on repos with a commit that moves many files outside the backlog: `gitdates` now diffs only the backlog subtree. `backlog.ListItems`, `backlog.GetItem`, `gitdates.ForTree` and `gitdates.ForFile` take a `context.Context`, so a cancelled MCP request stops the history walk.
- Register the `rdk` MCP server in `.mcp.json` with `rdk mcp install --read-only`, move `opencode.json` to the `mcp.servers` layout OpenCode 2 writes, and document the install, `PATH` and shim caveats in the MCP guide.
- Add `portal` and its `NewItem` mapping: the parsed item becomes the portal's `Item`, with the state and path from the folder, the dates from git, empty arrays instead of null, and null dates for an item no commit has seen yet.
- Flatten the packages to the module root (`backlog/`, `gitdates/`, `portal/`), move the MCP adapter to `internal/mcp/` and the tool schemas to `contracts/schema/mcp/`, and rename `push` to `portal`, `ItemFromBacklog` to `NewItem` and the `backlog.NewItem` struct to `Draft` (ADR 0009).
- Add `rdk --version`: it prints the module version and the short VCS revision from `debug.ReadBuildInfo`, so a stale shim or `GOBIN` binary is visible.
- Cache the git dates of a listing by HEAD: the MCP server keeps them in `gitdates.Cache` (through `backlog.Reader`) and drops them when HEAD moves, so `list_items` and `get_item` walk the history once per commit instead of once per call.
- Bump `go.ralva.dev/lib/mcpserver` to v0.14.0: the client config package moved from `config` to `clientconfig` and `rdk mcp install` follows it.
