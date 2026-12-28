---
title: Offer a git hook that pushes the backlog after a backlog commit
priority: p3
section: ralvabacklog
topics:
    - ralvabacklog
    - ops
    - repo-tooling
---
Offer a git hook that notifies or pushes the backlog after a backlog commit, so `rbg push` does not depend on remembering it.

## Why

`rbg` is the local Markdown-in-git backlog tool, and `rbg push` sends the snapshot to the portal over ingest. Today the push is a manual command or a scheduled job; nothing in the repo reacts to a backlog change when it is committed. A git hook is the local equivalent of a webhook: a backlog commit becomes the event that triggers the notification.

Note this is not a GitHub webhook receiver. The backlog lives in local git, and the server half is in `ralvadocket`, so the useful piece here is the client side.

## Shape

- `rbg hook install` (and `rbg hook uninstall`) writing a `post-commit` hook, idempotently, marked with a managed block so an existing hook is preserved.
- The hook runs `rbg push` only when the commit touched the backlog root, reads the configuration from `$XDG_CONFIG_HOME/rbg/rbg.toml`, and fails quietly (a network failure must never block a commit) while writing a short line to a log or the next `rbg status`.
- `--dry-run` support and an env switch to disable it per repository.
- No token in the hook: the hook inherits `RBG_PORTAL_TOKEN` from the environment or the external secret file, as `rbg push` already does.

## Open questions

- `post-commit` (fire and forget) versus a `pre-push` hook that pushes the snapshot before the branch leaves the machine.
- Whether to also debounce repeated commits, or push once per invocation is cheap enough.
- Whether the autobacklog server ingest endpoint should be described as a webhook in the portal docs; the client side is unchanged either way.

## Done when

A backlog commit on an opted-in repository pushes the snapshot (or logs why it could not), an existing user hook is untouched, and disabling it restores the previous state.
