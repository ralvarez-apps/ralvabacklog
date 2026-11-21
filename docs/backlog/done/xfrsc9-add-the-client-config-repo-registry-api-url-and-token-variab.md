---
title: 'Add the client config: repo registry, API URL and token variable'
priority: p2
section: autobacklog
topics:
    - push
    - config
blocked_by:
    - 9ntj3e
---
Replaces `portal add`. A TOML file lists local repos by path or remote; the server never learns paths. Every path in it is relative or comes from the environment.

Done when `rdk push` with no flags reads the registry.

Origin: `docs/designs/2026-11-04-ralvadocket-unification.md` in `ralvarez-apps/autoreports` (the unification design), plus the master plan `docs/plans/2026-11-04-ralvadocket-split-plan.md` there.
**2026-11-21: done.** `rdk.toml` lives in `$XDG_CONFIG_HOME/rdk` and is read with the house loaders
(`lib/config/viper` for flag > env > TOML > default, `lib/config` for `<VAR>_FILE`), so there is no second
config convention (ADR 0013). Keys: `portal`, `token-env`, `timeout`, `[[repos]]` with `path`, `root` and
`visibility`. `rdk push` with no flags pushes every repo in the registry; `--root` keeps the single-backlog
form. Verified against a live portal with two repos: first push changed both, second changed neither.
