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
`RBG_ROOT` environment variable (`RDK_ROOT` is read as a fallback).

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
| `rbg push` | Send this repo's backlog snapshot to a portal (see below) |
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

## Pushing to a portal

`rbg push` sends the whole estate of the project under the root to a `ralvadocket` portal: its identity,
every item with its state, path and git dates, and the HEAD commit they were read at. The portal replaces
what it holds for that project with the request, so an item deleted here disappears there.

```sh
export RBG_IDENTITY_CLIENT_ID_FILE=...      # service-account client id file
export RBG_IDENTITY_CLIENT_SECRET_FILE=...  # service-account client secret file
rbg push                      # every repo in rbg.toml
rbg push --root docs/backlog  # or just this backlog, ignoring the registry
```

`rbg push` authenticates to the portal with a short-lived identity access token minted through the
`client_credentials` grant from the configured service account; it never sends a static portal token.
`rbg` refreshes the token automatically before it expires.

The client config is `rbg.toml`, in `$XDG_CONFIG_HOME/rbg` (or `~/.config/rbg`); `CONFIG_FILE_rbg` points
at another file. The loader is the house one, so the precedence is flag > environment > file > default, and a
key it does not know fails instead of being ignored.

```toml
portal = "portal.example:9090"
identity-url = "http://ralvapass.localhost"
identity-client-id = "..."
identity-client-secret = "..."
timeout = "30s"

[[repos]]
path = "~/Dev/active/projects/ralvarez-apps/ralvabacklog"

[[repos]]
path = "~/Dev/active/projects/acme"
employer = true              # defaults to titles-only

[[repos]]
path = "/srv/private"
visibility = "titles-only"   # never sends a body
```

- `path` is a repo root: `~` and `$VAR`/`${VAR}` are expanded, an unset variable is an error, and a relative
  path means relative to the working directory. A git remote is rejected: clone it and name the checkout.
  `root` is the backlog inside it (`docs/backlog` by default). The portal never learns a path.
- `employer = true` marks a repo whose content belongs to an employer: it defaults to `titles-only`, while
  every other repo defaults to `full`. An explicit `visibility` wins, so `employer = true` with
  `visibility = "full"` still sends bodies. The flag lives in this file and never leaves the laptop, so a
  push does not need the portal to decide what may leave it.
- `visibility = "titles-only"` empties the body at the mapping, so it cannot leak.
- `identity-url` is the identity service base URL (env `RBG_IDENTITY_URL`, default `http://ralvapass.localhost`);
  the token endpoint is `<identity-url>/oauth/token`.
- `identity-client-id` and `identity-client-secret` are the service account credentials. The environment
  variables `RBG_IDENTITY_CLIENT_ID` / `RBG_IDENTITY_CLIENT_SECRET` and their `<VAR>_FILE` forms override
  them, so systemd's `LoadCredential=` works without putting the secret in the environment or the file.
  Rotate the service account secret in identity, replace the credential file, and the next token fetch uses it.

- The call is idempotent: pushing the same estate twice reports `CHANGED no` the second time.
- `--identity-url` overrides `identity-url` for one run.
- `--timeout` bounds the dial and the call together (default `30s`).
- `--dry-run` builds each snapshot but never dials: the token is not read and the portal is not contacted.
  It compares the snapshot with the fingerprint this machine recorded for the last push of that portal and
  project, so `CHANGED` is `yes`, `no`, or `unknown` before the first push. The cache is
  `$XDG_STATE_HOME/rbg/push` (`~/.local/state/rbg/push`); deleting it only costs an `unknown`.
- `--watch` pushes once, then again after a change under a backlog root or in the git refs that date it.
  A burst of saves coalesces: `--debounce` (default `500ms`) sets the quiet period. A later commit is a
  second change, and pushes again so the git dates in the portal stay current. A failed push ends the
  watch with the same exit code as a one-shot push, so a supervisor can restart it.
- `--dry-run` and `--watch` cannot be combined.

```sh
rbg push --dry-run             # what would change, without a portal
rbg push --watch --debounce 2s # keep the portal in step with the files
```
- The wire type is the portal's generated client (`go.ralva.dev/ralvadocket/client`), so a field the file
  model gains has to be mapped in `portal.NewItem`; the enums are checked there and an unknown one fails
  before anything is sent.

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
| 6 | Lock held, the commit could not be made, the portal refused (a bad token included) or did not answer |

A portal failure is classified from the reason the server attaches, not from the message, so a rejected
snapshot exits 3, a missing project 4, a conflict 5 and an unreachable or unauthorised portal 6.

## Pre-commit

`.pre-commit-config.yaml` runs `rbg check` when files under `docs/backlog/` change.
