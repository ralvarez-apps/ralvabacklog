# Changelog

## Unreleased

- Move `rdk`, `core/backlog`, `core/gitdates`, `contracts/yaml`, `contracts/mcp`, `transport/mcp` and ADRs 0001, 0003 and 0007 here from `ralvadocket`, with their history.
- Rename the module to `github.com/ralvarez-apps/autobacklog` and the schema `$id` URIs to `ralvarez.dev/autobacklog`.
- Move the module path to `go.ralva.dev/autobacklog`; the Go libraries it requires moved to `go.ralva.dev` too.
- Add the repo skeleton: Taskfile, mise pins, golangci-lint, CI workflow, pre-commit, docs skeleton, `AGENTS.md`.
- Add ADR 0008 (proposed): autobacklog is the file adapter, in its own repo.
- Fix `rdk list` and the MCP `list_items` and `get_item` tools hanging on repos with a commit that moves many files outside the backlog: `gitdates` now diffs only the backlog subtree. `backlog.ListItems`, `backlog.GetItem`, `gitdates.ForTree` and `gitdates.ForFile` take a `context.Context`, so a cancelled MCP request stops the history walk.
- Register the `rdk` MCP server in `.mcp.json` with `rdk mcp install --read-only`, move `opencode.json` to the `mcp.servers` layout OpenCode 2 writes, and document the install, `PATH` and shim caveats in the MCP guide.
- Add `core/push` and its `ItemFromBacklog` mapping: the parsed item becomes the portal's `Item`, with the state and path from the folder, the dates from git, empty arrays instead of null, and null dates for an item no commit has seen yet.
