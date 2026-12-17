# ralvabacklog

CLI and MCP server (`rbg`, formerly `rdk`) for per-item Markdown backlogs kept in git, with a push of snapshots to a `ralvadocket` portal.

Each backlog item is one Markdown file under `docs/backlog/<state>/<id>-<slug>.md`: the state is the folder, dates come from git, and every change goes through one write path. `rbg` is that write path, as a CLI and as an MCP server; `rbg push` sends a snapshot of a repo's backlog to a portal, which only shows it.

## Status

The file adapter is here, with its history: `rbg` (formerly `rdk`), `backlog`, `gitdates`, the item contracts and the local MCP server were moved from `ralvadocket` with `git filter-repo`. They build and pass their tests under the module `go.ralva.dev/ralvabacklog`.

`rbg push` sends a project's snapshot to a `ralvadocket` portal over gRPC with that repo's generated client (ADR 0012), required at `go.ralva.dev/ralvadocket/client v0.1.0`. The registry and the client config are `rbg.toml` (ADR 0013, ADR 0014), and a repo marked `titles-only` never sends a body. A push is run by hand: `--dry-run` reports what would change without dialing, and `--watch` re-pushes on a debounced change while you work. `contrib/systemd/` keeps an optional user service and timer for a machine that should stay in step on its own; nothing installs it by default. The plan is this repo's own backlog (`docs/backlog/`), managed with `rbg`.

```sh
task build:rbg                              # bin/rbg
bin/rbg list --root docs/backlog            # this repo's backlog
bin/rbg mcp --root docs/backlog --read-only # the local MCP server, read tools only
```

## Where this fits

- `ralvadocket`: the generic self-hosted app (a Backlog module and a Reports module). It never reads files or git.
- `ralvabacklog` (this repo, formerly `autobacklog`): the file adapter. It reads and writes the backlogs in git and pushes snapshots to the portal.
- `autoreports`: the personal pipeline around the Reports module and a DevTrack timesheet.

The design and the phased plan for the three repos live in `ralvarez-apps/autoreports`: `docs/designs/2026-11-04-ralvadocket-unification.md` and `docs/plans/2026-11-04-ralvadocket-split-plan.md`.
