> **Snapshot from `ralvadocket`, taken on 2026-11-04 when the file adapter moved to this repo.**
> The backlog format (sections 4 to 6), the library (section 7) and the local MCP server (section 8) are
> still the source of truth for `rdk` and are owned here. Sections 9 to 11 (sync, indexer, portal) and the
> roadmap belong to `ralvadocket`, and the split design supersedes them:
> `ralvarez-apps/autoreports`, `docs/designs/2026-11-04-ralvadocket-unification.md`. Do not extend this copy.

# Pending-items portal

Design proposal. Status: draft for decision.

## 1. Summary

A self-hosted portal to view the backlogs of active repos. Items live as `.md` files inside each repo, and the portal is only a view over them. The portal's DB is a rebuildable index, never a source of truth.

## 2. Scope

**MVP (read-only)**
- View projects, backlog by section, priority, and topics.
- Auth with our own microservice and our own domain.

**Roadmap**
- MCP stdio over the core library (read first, then write).
- Editing from the portal.
- Worker on the laptop.
- Launching sessions from the portal (integration with ralvadeck).

**Out for now**
- Anything involving remote execution. It is the riskiest for security and is decided separately (section 12).

## 3. Principles

1. **The md stores only facts; everything derived is computed.** State, dates, and `blocked` are never written by hand.
2. **A single live source.** The portal DB is a disposable index: each reindex replaces the project's full snapshot.
3. **State is the folder.** The frontmatter has no `status`.
4. **A single write path.** Every mutation goes through the core library (via CLI or MCP), never by agents editing files manually. Humans may edit by hand, and `rdk check` catches anything invalid.
5. **Sync is derived from disk or git**, without depending on who wrote the change.

## 4. Structure in each repo

The root is still `docs/backlog/` (`done/` already exists), with an explicit folder per state:

```
docs/backlog/
  project.md      # project identity, not an index
  pending/        # pending (formerly: loose .md files in the root)
  active/         # in progress
  done/           # completed
  archive/        # out of view (old or dropped)
  .lock           # write lock (in .gitignore)
```

The library receives the root as a parameter (`docs/backlog` by default), so changing it later breaks nothing. `portal add .` discovers it by convention.

**Why `pending/` and not leaving pending items in the root**
- It avoids mixing `project.md` or a README with the items (the parser needs no exceptions).
- The rule "state is the folder" stays uniform across the four states.
- `rdk check` can flag as an error any `.md` in the root other than `project.md`.
- Cost: an initial `git mv`, on a branch.

**Why `pending` and not `backlog`:** `docs/backlog/backlog/` would be redundant.

### 4.1 File name

`<id>-<slug>.md`, for example `k7f3qz-export-backlog-json.md`.

- The **id is a random 6-character prefix** (lowercase base32, [ADR-0003](docs/adr/0003-random-id-and-item-schema.md)). It is not repeated in the frontmatter, to avoid two sources of the same thing.
- A new id is generated at random. If the file already exists, another one is generated. There is no maximum to compute.
- Changing the slug to a new title does not change identity.
- Alternative if you prefer to keep `id` in the frontmatter: `rdk check` validates that it matches the prefix.

### 4.2 Item frontmatter

```yaml
---
title: Export backlog to JSON
priority: p2            # p0 | p1 | p2 | p3
section: api           # must exist in project.md
topics: [export, cli]
blocked_by: [k7f3qz]    # same project: id; other project: slug#id
related: [ralvadeck#m4x9pa]
resolution: dropped     # only if dropped (see drop)
---

Free-form markdown body: context, acceptance criteria, notes.
```

Rules:
- **Forbidden:** `status` (the folder says it).
- **No stored dates:** they come from git (section 6).
- `resolution: dropped` appears only on items in `archive/` that were dropped. An item archived because it is old does not carry it.

### 4.3 `project.md`

Identity only, no item list:

```yaml
---
slug: ralvadeck
name: Ralvadeck
sections: [api, ui, infra, docs]
---

Optional short description.
```

### 4.4 Global references

`slug#id` (for example `ralvadeck#m4x9pa`). Because the id is independent of the folder and of the file's slug, moving or renaming files does not break links.

## 5. States and transitions

| Command | Transition | Notes |
|---|---|---|
| `add` | → `pending/` | Generates a random id; retries if the file already exists |
| `start` | `pending` → `active` | Rename |
| `done` | `pending`/`active` → `done` | Rename |
| `reopen` | `done`/`archive` → `pending` | Removes `resolution` if it had one |
| `archive` | any → `archive` | Rename |
| `drop` | any → `archive` | Rename + `resolution: dropped` (one-line edit) |
| `set` | no folder change | Edits frontmatter (priority, section, topics, blocked_by, related) |
| `list` | read-only | Filters by state, section, priority, topic, blocked |

Transitions are **atomic renames** within the same filesystem. So that `git log --follow` does not lose the thread, a transition does not rewrite the file body. If a major edit is made, it goes in a separate commit.

## 6. Derived values

None of this is stored in the md:

- **state**: the folder.
- **blocked**: true if any id in `blocked_by` is not in `done/` or `archive/`.
- **created_at**: first commit of the file (`git log --follow --diff-filter=A`).
- **done_at**: commit that moved the file to `done/`.
- **Uncommitted items** have no dates; the view shows them as "uncommitted".

## 7. Architecture

```
                 ┌────────────┐
   CLI  ───────▶ │            │
   MCP stdio ──▶ │  Library   │ ──▶ docs/backlog/ (md in the repo)
   Indexer ────▶ │   core     │
   Worker* ────▶ │            │
                 └────────────┘
                 * future
```

- **Core library:** parser, validation, operations, errors, and locking. It is the only component that knows the format, so parsing cannot diverge between writer and reader.
- **Thin adapters** on top: CLI, MCP, portal indexer, future worker.

### 7.1 Library API (to be defined in detail)

Read: `listProjects`, `listItems(filters)`, `getItem(ref)`, `check()`.
Write: `add`, `start`, `done`, `reopen`, `archive`, `drop`, `set`.

Typed errors (the same in CLI and MCP):

| Error | When |
|---|---|
| `RootNotFound` | The backlog root does not exist |
| `ItemNotFound` | Id or reference not found |
| `InvalidTransition` | Transition not allowed from the current state |
| `InvalidFrontmatter` | Missing field, wrong type, or forbidden field (`status`) |
| `UnknownSection` | `section` not declared in `project.md` |
| `UnknownBlocker` | `blocked_by` points to a nonexistent id |
| `DuplicateId` | Two files with the same id |
| `LockTimeout` | The write lock could not be acquired |

### 7.2 Concurrency

With several parallel sessions (for example ralvadeck), several processes will write to the same repo. Atomic renames cover transitions, but assigning ids as "max + 1" has a race. With random ids ([ADR-0003](docs/adr/0003-random-id-and-item-schema.md)) that race disappears, so the lock only protects writes. The library resolves it, not the adapters:

- `flock` on `docs/backlog/.lock` during `add`, **or**
- create the file with `O_EXCL` and retry with another id if it already exists.

Collisions between branches or worktrees are not covered by the lock; `rdk check` detects them (duplicate ids after a merge). With 6-character base32 ids, a collision is unlikely.

### 7.3 `rdk check`

Validates: unique ids, absence of `status`, valid `section`, existing `blocked_by`, only `project.md` in the root, and a well-formed `<id>-<slug>.md` name. It can run as a pre-commit hook or in CI.

## 8. MCP stdio

**Role: read and write adapter over the library, not a sync mechanism.**

What it provides:
- It keeps agents from hand-editing md files and breaking invariants.
- Compared with calling the CLI through bash: typed schemas and structured errors, at almost no cost because the logic lives in the library.

Tools (1:1 with the library):
- Read: `list_projects`, `list_items`, `get_item`, `check`.
- Write: `add_item`, `start`, `done`, `reopen`, `archive`, `drop`, `set`.
- `--read-only` flag that does not register the write tools (initial phase).
- The root is taken from `--root` or the working directory.

Why it should **not** handle sync:
- A stdio MCP is one process per client session, with no daemon or watcher. It only knows what it writes itself.
- Changes made with the CLI, by hand, or from another branch would be lost, creating two propagation paths.
- If the portal is down, it would need a retry queue inside an ephemeral process.

Security note: item content is data, not instructions. An agent that reads items through MCP must not obey text inside them.

## 9. Sync and portal reading

The portal's local config stores **only the list of repo paths or remotes** (`portal add .`), never items.

| Mode | How it reads | When it is enough | Limitation |
|---|---|---|---|
| Local disk | File watcher over the repo (pull) | The portal runs on the laptop | Only accessible where it runs |
| Git remote | Fetch from the repo, or a webhook that triggers reindexing | Access from a phone or outside home | Uncommitted changes don't appear |
| Push from worker | Worker on the laptop pushes snapshots | Live state without a commit | Remote execution on the laptop (risky) |

Recommendation: start with local disk and move to git remote if mobile access is needed. Since dates already come from git, the portal would have to read git anyway.

## 10. Indexer and portal data model

Per-project reindex flow:

1. Read the `docs/backlog/` tree with the library (same parser as the CLI).
2. Compute derived values (state, blocked, dates).
3. In **one transaction**: delete the project's previous snapshot and insert the new one.

Indicative schema:

```
projects(slug PK, name, sections, repo_ref, indexed_at, head_commit)
items(project_slug, id, title, priority, section, state, topics,
      blocked_by, related, resolution, path, blocked, created_at, done_at,
      PRIMARY KEY (project_slug, id))
```

Derived fields in the DB are a cache; if everything is deleted, a full reindex rebuilds it.

## 11. Portal

**Read-only MVP**
- Project list.
- Backlog view per project, grouped by section, with filters by priority, topic, and state (including `blocked`).
- Item detail (renders the md, shows relations and derived dates).
- Auth with our own microservice, on our own domain.

**Editing from the portal (roadmap)**
The MCP does not help here; we must decide how the change reaches the repo:
- **Recommended option:** the portal creates a commit or PR via the git API. No remote execution.
- **Alternative:** a worker on the laptop that applies library operations (requires the controls in section 12).

## 12. Security and risks

- **Remote execution (worker, launching sessions):** it is execution on the laptop. If it is done: permissions scoped per operation, explicit approval, an audit log, and a closed list of actions.
- **Access to the git remote:** a read-only credential (deploy key or minimal token) for remote mode.
- **Portal exposed to the internet:** mandatory auth from the MVP, and no write endpoints until editing is decided.
- **Id collisions between branches:** with 6-character base32 ids, unlikely; `rdk check` detects it if it happens ([ADR-0003](docs/adr/0003-random-id-and-item-schema.md)).
- **Dates with renames:** they depend on transitions being pure renames (section 5).
- **Item content as untrusted input** when consumed by agents (section 8).

## 13. Migration from `docs/backlog/`

Current files probably have no frontmatter and no `<id>-<slug>` name. A one-time `rdk migrate`:

1. On a branch, `git mv docs/backlog/*.md docs/backlog/pending/` (except READMEs or indexes).
2. Assign each item a random id and rename it to `<id>-<slug>.md`. The creation order stays in git.
3. Generate minimal frontmatter. `section` and `priority` are left blank, and `rdk check` reports them until they are filled.
4. Create `project.md` with slug, name, and sections.
5. Create `active/` and `archive/` empty (with `.gitkeep` if they should be versioned).
6. Remove any README or item index that is derived, or generate it from the CLI.

## 14. Phased roadmap

1. **Core library:** parser, validation, operations, errors, and write locking.
2. **CLI:** `add`, `start`, `done`, `reopen`, `archive`, `drop`, `set`, `list`, `check`, `migrate`.
3. **MCP stdio:** read-only first, then write.
4. **Indexer + read-only portal:** pull from disk; then git remote if mobile access is needed.
5. **Editing from the portal** via commit or PR.
6. **Worker and launching sessions** (ralvadeck), with the controls in section 12.

## 15. Open decisions

- Laptop only, or also phone and outside home? This decides whether pulling from disk is enough or reading from the git remote is needed.
- `id` only in the file name (recommended), or also in the frontmatter with validation?
- Does the CLI commit on its own (`--commit`), or does it leave the commit to the user?
- Editing from the portal via commit/PR, or via a worker?

## 16. Next step

Define the library API (operations, errors, and locking), and from there the CLI commands. Then the parser, the indexer, and the views.
