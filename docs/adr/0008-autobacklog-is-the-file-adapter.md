---
adr: 8
status: accepted
date: 2026-11-04
project: autobacklog
related: [adr/0001-backlog-one-file-per-item.md, adr/0003-random-id-and-item-schema.md, adr/0007-the-mcp-server-is-a-subcommand.md, adr/0011-the-push-sends-a-snapshot-dto-owned-here.md]
---

# autobacklog is the file adapter, in its own repo

## Context

`rdk`, `core/backlog`, `core/gitdates` and the item contracts were written inside `ralvadocket`,
the portal. The portal is becoming a generic app with a Backlog and a Reports module that never
reads files or git (see `ralvarez-apps/autoreports`: `docs/designs/2026-11-04-ralvadocket-unification.md`).
A server that cannot read files still needs something that does: a local tool that reads and writes the
backlogs in git and pushes a snapshot of each project to the portal.

## Options considered

- **Keep rdk inside ralvadocket**: one repo, but the server keeps importing the file parser, so it can never be hosted without it.
- **A package inside autoreports**: autoreports is the personal pipeline around DevTrack, and the backlog tool is useful without any of that.
- **Its own repo, `autobacklog`, in the `ralvarez-apps` organization**: a clean dependency direction (autobacklog depends on the portal's generated client, never the other way), at the cost of one more repo.
- **Name the repo `rdk`**: the binary is `rdk` either way. The `auto*` prefix is an `automation-labs` pattern, but `autoreports` already uses it inside `ralvarez-apps`.

## Decision

A separate repo, `ralvarez-apps/autobacklog`, with the module `go.ralva.dev/autobacklog` (see [ADR 0010](0010-packages-at-the-module-root.md)). The binary stays `rdk`.
It owns the file format, the single write path, the CLI, the local MCP server and `rdk push`. The history of those paths was
moved from `ralvadocket` with `git filter-repo` on a fresh clone, so `git log` and `git blame` still reach the first commit.
ADRs 0001, 0003 and 0007 were copied as they were and keep their numbers.

## Consequences

- The portal can drop its file, git and lock dependencies; that is `ralvadocket`'s own change and its own gate.
- `rdk push` needs the portal's wire model. The generated client this ADR assumed does not exist yet;
  until it does, `portal.Item` is a copy of the contract owned here
  ([ADR 0011](0011-the-push-sends-a-snapshot-dto-owned-here.md)).
- Two repos hold related ADRs. References across repos are written as `<repo>#adr/<name>`.
- To revisit: whether the repo should be public, and whether `rdk` should be its own name (item `jw4z5s`).
