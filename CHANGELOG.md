# Changelog

## Unreleased

- Move `rdk`, `core/backlog`, `core/gitdates`, `contracts/yaml`, `contracts/mcp`, `transport/mcp` and ADRs 0001, 0003 and 0007 here from `ralvadocket`, with their history.
- Rename the module to `github.com/ralvarez-apps/autobacklog` and the schema `$id` URIs to `ralvarez.dev/autobacklog`.
- Move the module path to `go.ralva.dev/autobacklog`; the Go libraries it requires moved to `go.ralva.dev` too.
- Add the repo skeleton: Taskfile, mise pins, golangci-lint, CI workflow, pre-commit, docs skeleton, `AGENTS.md`.
- Add ADR 0008 (proposed): autobacklog is the file adapter, in its own repo.
