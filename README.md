# ralvabacklog

CLI and local stdio MCP server (`rbg`) for per-item Markdown backlogs kept in git.

Site and docs: <https://rbg.ralva.dev>

Each backlog item is one Markdown file under `docs/backlog/<state>/<id>-<slug>.md`.
The folder is the state, dates come from git, and every change goes through one validated
write path. `rbg` exposes that path as a CLI and as a local MCP server.

## Why rbg

- **The folder is the state.** Items live in `pending/`, `active/`, `done/` or `archive/`;
  transitions are atomic renames that do not rewrite the item body.
- **Dates come from git.** `created_at` and `done_at` are derived from history, following
  renames; there are no date fields to maintain in frontmatter.
- **One write path.** The CLI and MCP server call the same `backlog` library, sharing
  validation, locking, transitions and errors.
- **Readable and agent-ready.** Plain Markdown in git for people; an optional local MCP
  server with a `--read-only` mode for agents.
- **Contract first.** JSON Schemas cover item and project frontmatter plus MCP tool
  arguments and outputs.

## Install

Requires Go 1.27+.

```sh
go install go.ralva.dev/ralvabacklog/cmd/rbg@latest
rbg --version
```

Or build from a checkout:

```sh
task build:rbg                    # writes bin/rbg
# or: go build -o rbg ./cmd/rbg
```

The backlog root defaults to `docs/backlog`; override it with `--root <dir>` or
`RBG_ROOT`. A root contains a `project.md` declaring its name and sections, alongside
the state folders and item files (see [this repository's project.md](docs/backlog/project.md)).

## Quick start

```sh
rbg list --root docs/backlog
rbg add "Export backlog to JSON" --section api --topic export --priority p1
rbg start <id>
rbg done <id>
rbg check --root docs/backlog
```

Add `--commit` to a command to commit the transition (`rbg done <id> --commit`); without
it, the change stays on disk. `rbg list` filters by `--state`, `--section`, `--topic`,
`--priority` and `--blocked`. Output is `table` (default), `json` or `yaml`.

## Commands

| Command | Purpose |
|---|---|
| `rbg add <title> --section <s>` | Create an item in `pending/` with a random base32 id |
| `rbg start <ref>` | Move `pending/` to `active/` |
| `rbg done <ref>` | Move `pending/` or `active/` to `done/` |
| `rbg reopen <ref>` | Move `done/` or `archive/` back to `pending/` |
| `rbg archive <ref>` | Move any non-archived item to `archive/` |
| `rbg drop <ref>` | Archive an item with `resolution: dropped` |
| `rbg set <ref> ...` | Change frontmatter fields without moving the item |
| `rbg list [filters]` | List items by state, priority, section, topic or blocked state |
| `rbg check` | Validate the backlog; exit 3 on problems |
| `rbg migrate <list.md>` | Convert a list-style backlog into item files |
| `rbg mcp` | Serve the backlog over MCP on stdio |

`<ref>` is an id such as `k7f3qz`, or `<project>#<id>` for another project.

## MCP server

```sh
rbg mcp --root docs/backlog --read-only   # read tools only
rbg mcp --root docs/backlog               # read and write tools
rbg mcp install --read-only               # write .mcp.json and opencode.json
```

Tools: `list_projects`, `list_items` and `check` (read); `add_item`, `transition` and
`set` (write). The server speaks MCP on stdio and logs to stderr. See
[The rbg MCP server](docs/guides/rbg-mcp.md) for client setup and tool contracts.

## Documentation and site

- Public site and docs: <https://rbg.ralva.dev>
- [Using the rbg CLI](docs/guides/rbg.md)
- [The rbg MCP server](docs/guides/rbg-mcp.md)
- [Running CI locally](docs/guides/ci-local.md)
- [Site README](site/README.md) — React 19 + Vite static site with the interactive
  Three.js backlog explorer

## Development

```sh
mise install
task ci            # fmt, vet, lint, build, tests, docs:lint, backlog:check, generators
task site:check    # site lint, build, axe-core, overflow, smoke tests, CSP headers
task site:install  # pnpm install; needs NODE_AUTH_TOKEN for @ralvarez-ts/* packages
```

## Layout

- `backlog/`: the library and only write path (`add`, `start`, `done`, `reopen`, `archive`,
  `drop`, `set`, `check`, `migrate`).
- `gitdates/`: dates from git via `go-git`; follows renames without needing the `git` binary.
- `contracts/`: JSON Schemas for item/project frontmatter and MCP arguments/outputs.
- `cmd/rbg/` and `internal/cli/`: CLI entry point and cobra wiring.
- `internal/mcp/`: MCP stdio server over the library.
- `site/`: public landing and documentation site (React 19, strict TypeScript, Vite,
  Three.js backlog explorer, Cloudflare Workers static assets).
- `docs/`: guides and this repository's own backlog under `docs/backlog/`.

## License

MIT: see [LICENSE](LICENSE).
