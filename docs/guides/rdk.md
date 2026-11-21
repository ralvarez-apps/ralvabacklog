---
status: active
project: autobacklog
date: 2026-11-01
related: [adr/0001-backlog-one-file-per-item.md, adr/0003-random-id-and-item-schema.md]
---

# Using the rdk CLI

`rdk` manages the per-item backlog of a repo under `docs/backlog/`. It is a thin
layer over the library in `backlog`, so every rule (ADR-0003, the transitions,
the checks) lives in one place.

## Setup

```sh
go build -o rdk ./cmd/rdk     # or: go run ./cmd/rdk <args>
```

The backlog root defaults to `docs/backlog`. Set it with `--root <dir>` or the
`RDK_ROOT` environment variable.

## Commands

| Command | What it does |
|---|---|
| `rdk add <title> --section <s>` | Create an item in `pending/` with a random id |
| `rdk start <ref>` | `pending` to `active` |
| `rdk done <ref>` | `pending` or `active` to `done` |
| `rdk reopen <ref>` | `done` or `archive` back to `pending`; clears `resolution` |
| `rdk archive <ref>` | Any state except `archive` to `archive` |
| `rdk drop <ref>` | `pending`, `active` or `done` to `archive`, with `resolution: dropped` |
| `rdk set <ref> ...` | Change frontmatter only; the file does not move |
| `rdk list [filters]` | List items by state, priority, section, topic or blocked |
| `rdk check` | Validate the whole backlog |
| `rdk migrate <list.md>` | Convert a list-style backlog (`Doing`/`Next`/`Done`) into item files |
| `rdk --version` | Print the module version and the short VCS revision |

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
rdk add "Export backlog to JSON" --section api --topic export --priority p1
rdk list --state pending,active --section api
rdk list --blocked
rdk set k7f3qz --priority p0 --topic export,cli
rdk start k7f3qz --commit
rdk check
```

## Migrating a list-style backlog

`rdk migrate` reads a backlog written as sections and checkboxes:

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
rdk migrate docs/backlog/bus.md --dry-run
rdk migrate docs/backlog/bus.md --project bus --root /tmp/copy/docs/backlog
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
| 3 | The backlog data is invalid (`rdk check` reports it) |
| 4 | Root or item not found |
| 5 | Conflict: invalid transition, duplicate id, or a non-empty migration target |
| 6 | Lock held, or the commit could not be made |

## Pre-commit

`.pre-commit-config.yaml` runs `rdk check` when files under `docs/backlog/` change.
