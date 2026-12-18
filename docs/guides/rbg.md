---
status: active
project: ralvabacklog
date: 2026-11-01
related: [adr/0001-backlog-one-file-per-item.md, adr/0003-random-id-and-item-schema.md, adr/0014-rename-to-ralvabacklog-and-rbg.md]
---

# Using the rbg CLI

`rbg` manages the per-item backlog of a repo under `docs/backlog/`. It is a thin
layer over the library in `backlog`, so every rule (ADR-0003, the transitions,
the checks) lives in one place.

## Setup

```sh
go build -o rbg ./cmd/rbg     # or: go run ./cmd/rbg <args>
```

The backlog root defaults to `docs/backlog`. Set it with `--root <dir>` or the
`RBG_ROOT` environment variable.

## Commands

| Command | What it does |
|---|---|
| `rbg add <title> --section <s>` | Create an item in `pending/` with a random id |
| `rbg start <ref>` | `pending` to `active` |
| `rbg done <ref>` | `pending` or `active` to `done` |
| `rbg reopen <ref>` | `done` or `archive` back to `pending`; clears `resolution` |
| `rbg archive <ref>` | Any state except `archive` to `archive` |
| `rbg drop <ref>` | `pending`, `active` or `done` to `archive`, with `resolution: dropped` |
| `rbg set <ref> ...` | Change frontmatter only; the file does not move |
| `rbg list [filters]` | List items by state, priority, section, topic or blocked |
| `rbg check` | Validate the whole backlog |
| `rbg migrate <list.md>` | Convert a list-style backlog (`Doing`/`Next`/`Done`) into item files |
| `rbg --version` | Print the module version and the short VCS revision |

`<ref>` is an id such as `k7f3qz`, or `<project>#<id>` for another project.

### Common flags

- `-o, --output table|json|yaml`: the output format. `table` is the default.
  Data goes to stdout and messages to stderr.
- `--commit`: after a change, commit the whole backlog root with a message such as
  `backlog: start k7f3qz Export backlog to JSON`. It needs a git repo and a
  `user.name` and `user.email`. It refuses when files outside the root are already
  staged. Without `--commit`, the change is only written to disk.

### Examples

```sh
rbg add "Export backlog to JSON" --section api --topic export --priority p1
rbg list --state pending,active --section api
rbg list --blocked
rbg set k7f3qz --priority p0 --topic export,cli
rbg start k7f3qz --commit
rbg check
```

## Migrating a list-style backlog

`rbg migrate` reads a backlog written as sections and checkboxes:

```md
## Doing
- [ ] Wire the outbox relay  #bus  P1

## Next
- [ ] Deploy the bus features  #bus  P2
  change: [fresh windows](../../libraries/go/identity/docs/changes/fresh.md)

## Done
- [x] Ported the bus features  #bus  P2 — done 2026-11-01
```

Rules:

- The first word of each `## ` heading, ignoring case, sets the state:
  `Doing` or `active` is `active`; `Next`, `Later`, `Someday`, `blocked`, `parked` and
  `waiting` are `pending`; `Done` and `Closed` (with or without a date) are `done`;
  `Dropped` is `archive`. Any other heading is an error.
- `P0` to `P3` sets the priority. The default is `P2`.
- `#tags` become topics. The item's section is its first topic, or `unsorted`.
- Indented lines under an item become its body. Relative links in them are copied as they are.

Always preview first:

```sh
rbg migrate docs/backlog/bus.md --dry-run
rbg migrate docs/backlog/bus.md --project bus --root /tmp/copy/docs/backlog
```

`migrate` refuses a root that already has `project.md` or items. It never deletes
the source file. Run it on a copy first, and remove the source yourself once the
result is right.

## Exit codes

Scripts can branch on these. The message goes to stderr.

| Code | Meaning |
|---|---|
| 0 | Success |
| 1 | Unexpected failure |
| 2 | Bad flags or arguments |
| 3 | The backlog data is invalid (`rbg check` reports it) |
| 4 | Root or item not found |
| 5 | Conflict: invalid transition, duplicate id, or a non-empty migration target |
| 6 | Lock held or the commit could not be made |

## Pre-commit

`.pre-commit-config.yaml` runs `rbg check` when files under `docs/backlog/` change.
