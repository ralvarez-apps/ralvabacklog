---
adr: 1
status: accepted
date: 2026-11-01
project: ralvadocket
---

# Backlog: one file per item in state folders

## Context

The portal reads and writes the backlogs of several repos, with parallel agent sessions and branches. The design ([portal-design.md](../../portal-design.md), §4) fixes that the state is the folder, that the id is the prefix of the file name, and that dates come from git. docs-architect proposes a different convention for backlogs: a `docs/backlog/<project>.md` with `Next` and `Doing` lists (see the skill's `BACKLOG.md`).

## Options considered

- **One list per project** (docs-architect convention): one line per item in `<project>.md`. Two branches that add items at the same time conflict on merge. The state lives in the section, not in the folder. An item's creation date has to be extracted from the line history of the shared file. The `Next` (5) and `Doing` (2) limits do not fit a backlog of dozens of items.
- **One file per item in state folders**: `docs/backlog/{pending,active,done,archive}/<id>-<slug>.md`. Transitions are renames, and `git log --follow` keeps the thread. Two branches that add items do not conflict line by line. Each file has its own dates. The library validates each item.
- **Database as source of truth**: rejected. The portal is a disposable index (principle 2 of the design).

## Decision

Each backlog item is a file `<id>-<slug>.md` inside its state folder. The docs-architect list convention does not apply to `docs/backlog/` in the portal's repos.

## Consequences

- `docs_lint.py` does not validate item frontmatter. `rdk check` will (phases 1–2).
- The `Doing` and `Next` limits of `BACKLOG.md` do not apply.
- The id is a random 6-character prefix, defined in [ADR-0003](0003-random-id-and-item-schema.md).
- Changing the backlog format requires a new ADR that replaces this one (`supersedes`).
