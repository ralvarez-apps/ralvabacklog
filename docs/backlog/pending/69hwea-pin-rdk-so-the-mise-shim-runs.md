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
