---
title: 'The `rdk` shim has no Go version pinned, so `rdk backlog add` cannot run'
priority: p3
section: autobacklog
topics:
    - tooling
    - rdk
---

`rdk` on PATH is a mise shim (`/mnt/secondary/dev-cache/mise/shims/rdk`) and every invocation dies with
`mise ERROR No version is set for shim: rdk`. That is the documented way to add an item (`rdk backlog add`), so the
workflow silently falls back to writing the frontmatter by hand.

Pin it where the shim can find it: a global `mise use -g` for this repo's tool, or a `mise.toml` entry in the repos that
call `rdk` (the apps do, through their backlog rules). Then check `rdk --version` and `rdk backlog add` on a scratch
repo, and note the pin in the README's setup section.

**2026-11-10: done, and the premise was wrong.** `rdk` is not a mise tool at all: `mise ls rdk` answers "not found in
mise tool registry", and the `rdk` on PATH was a leftover shim from an older install. `go install ./cmd/rdk` put the
binary in `$(go env GOBIN)` (already on PATH) and `mise reshim` dropped the stale shim, so `rdk` now runs and
`go run ./cmd/rdk check --root docs/backlog` reports `ok`.

The command in the item does not exist either: the CLI is `rdk add` (plus `done`, `start`, `set`, `list`, `check`, …),
not `rdk backlog add`. ralvafi's `AGENTS.md` said `rdk backlog add`, which is how the wrong form spread; fixed there.
The durable fix for a fresh machine is the repo's own `task install:rdk` (`go install ./cmd/rdk`), not a mise entry.

