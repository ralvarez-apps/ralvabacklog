# ralvabacklog

CLI and local stdio MCP server (`rbg`, formerly `rdk`) for per-item Markdown backlogs kept in git.

Each backlog item is one Markdown file under `docs/backlog/<state>/<id>-<slug>.md`: the state is the folder, dates come from git, and every change goes through one write path. `rbg` is that write path, as a CLI and as a local MCP server.

## Status

The file adapter is here, with its history: `rbg` (formerly `rdk`), `backlog`, `gitdates`, the item contracts and the local MCP server were moved from `ralvadocket` with `git filter-repo`. They build and pass their tests under the module `go.ralva.dev/ralvabacklog`.

Portal snapshot pushing (`rdk backlog push`) and its systemd units live in `ralvadocket`, which integrates `ralvabacklog` as its file-adapter library. The plan is this repo's own backlog (`docs/backlog/`), managed with `rbg`.

```sh
task build:rbg                              # bin/rbg
bin/rbg list --root docs/backlog            # this repo's backlog
bin/rbg mcp --root docs/backlog --read-only # the local MCP server, read tools only
```

## Where this fits

- `ralvabacklog` (this repo, formerly `autobacklog`): the file adapter. It reads and writes the backlogs in git (`rbg` and local stdio `rbg mcp`).
- `ralvadocket`: the generic self-hosted portal and unified `rdk` CLI, which integrates `ralvabacklog` to push snapshots without `ralvabacklog` depending on `ralvadocket`.
