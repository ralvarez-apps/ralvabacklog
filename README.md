# autobacklog

CLI and MCP server (`rdk`) for per-item Markdown backlogs kept in git, with a push of snapshots to a `ralvadocket` portal.

Each backlog item is one Markdown file under `docs/backlog/<state>/<id>-<slug>.md`: the state is the folder, dates come from git, and every change goes through one write path. `rdk` is that write path, as a CLI and as an MCP server; `rdk push` sends a snapshot of a repo's backlog to a portal, which only shows it.

## Status

The file adapter is here, with its history: `rdk`, `backlog`, `gitdates`, the item contracts and the local MCP server were moved from `ralvadocket` with `git filter-repo`. They build and pass their tests under the module `go.ralva.dev/autobacklog`.

Not done yet: `rdk push` (it needs the portal's `PUT /v1/projects/{slug}/snapshot`, `ralvadocket#capbpx`; the wire type is `portal.Item` until that repo tags its generated client, ADR 0011), the client config and the timer example. The plan is this repo's own backlog (`docs/backlog/`), managed with `rdk`.

```sh
task build:rdk                              # bin/rdk
bin/rdk list --root docs/backlog            # this repo's backlog
bin/rdk mcp --root docs/backlog --read-only # the local MCP server, read tools only
```

## Where this fits

- `ralvadocket`: the generic self-hosted app (a Backlog module and a Reports module). It never reads files or git.
- `autobacklog` (this repo): the file adapter. It reads and writes the backlogs in git and pushes snapshots to the portal.
- `autoreports`: the personal pipeline around the Reports module and a DevTrack timesheet.

The design and the phased plan for the three repos live in `ralvarez-apps/autoreports`: `docs/designs/2026-11-04-ralvadocket-unification.md` and `docs/plans/2026-11-04-ralvadocket-split-plan.md`.
