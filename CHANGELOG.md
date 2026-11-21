# Changelog

## Unreleased

- Move `rdk`, `core/backlog`, `core/gitdates`, `contracts/yaml`, `contracts/mcp`, `transport/mcp` and ADRs 0001, 0003 and 0007 here from `ralvadocket`, with their history.
- Rename the module to `github.com/ralvarez-apps/autobacklog` and the schema `$id` URIs to `ralvarez.dev/autobacklog`.
- Move the module path to `go.ralva.dev/autobacklog`; the Go libraries it requires moved to `go.ralva.dev` too.
- Add the repo skeleton: Taskfile, mise pins, golangci-lint, CI workflow, pre-commit, docs skeleton, `AGENTS.md`.
- Add ADR 0008 (proposed): autobacklog is the file adapter, in its own repo.
- Fix `rdk list` and the MCP `list_items` and `get_item` tools hanging on repos with a commit that moves many files outside the backlog: `gitdates` now diffs only the backlog subtree. `backlog.List`, `backlog.Get`, `gitdates.ForTree` and `gitdates.ForFile` take a `context.Context`, so a cancelled MCP request stops the history walk.
- Register the `rdk` MCP server in `.mcp.json` with `rdk mcp install --read-only`, move `opencode.json` to the `mcp.servers` layout OpenCode 2 writes, and document the install, `PATH` and shim caveats in the MCP guide.
- Move the MCP tool schemas to `contracts/schema/mcp` and name the package `mcp`, so directory and package agree; `mcp/server.go` aliases the import as `mcpschema` because it is itself package `mcp`.
- Rename the `backlog.NewItem` input type to `backlog.Draft`: `New*` stays for constructors.
- Fix the `list_projects` and `list_items` MCP tools: they return an object (`{"projects": [...]}`, `{"items": [...]}`) because `structuredContent` must be a record, and a spec-compliant client rejected the bare arrays. The output schemas follow, `check` returns a typed record instead of a map, and a test asserts every read tool's result is an object.
- Rename `backlog.ListItems` to `backlog.List` and `backlog.GetItem` to `backlog.Get`, so the reads use the same bare verbs as `Add`, `Start`, `Done` and `Set`; move the types from `types.go` into `item.go` and `project.go`.
