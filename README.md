# ralvabacklog

CLI and local stdio MCP server (`rbg`) for per-item Markdown backlogs kept in git.

Each backlog item is one Markdown file under `docs/backlog/<state>/<id>-<slug>.md`: the state is the folder, dates come from git, and every change goes through one write path. `rbg` is that write path, as a CLI and as a local MCP server.

## Install and use

```sh
go install go.ralva.dev/ralvabacklog/cmd/rbg@latest
rbg list --root docs/backlog
rbg add "Export backlog to JSON" --section api --topic export --priority p1
rbg mcp --root docs/backlog --read-only   # local MCP server
```

Or build from a checkout:

```sh
task build:rbg                              # bin/rbg
bin/rbg list --root docs/backlog
bin/rbg mcp --root docs/backlog --read-only
```

## Layout

- `backlog/`: the library and the only write path (add, start, done, reopen, archive, drop, set, check, migrate).
- `gitdates/`: dates from git (`go-git`, no `git` binary needed), following renames.
- `contracts/`: JSON Schemas for item and project frontmatter and for the MCP tool arguments and outputs.
- `internal/cli/`: cobra command wiring; `cmd/rbg/` is the entry point.
- `internal/mcp/`: the MCP stdio server over the library.
- `docs/`: guides and this repository's own backlog (`docs/backlog/`).

Guides: [Using the rbg CLI](docs/guides/rbg.md), [The rbg MCP server](docs/guides/rbg-mcp.md), [Running CI locally](docs/guides/ci-local.md).

Site: [site/README.md](site/README.md) — the public landing and documentation site, including the interactive Three.js backlog explorer.

## License

MIT: see [LICENSE](LICENSE).
