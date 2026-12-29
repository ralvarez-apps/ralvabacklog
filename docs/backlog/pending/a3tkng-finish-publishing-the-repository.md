---
title: Finish publishing the repository
priority: p2
section: ralvabacklog
topics:
    - oss
---
Decide and execute the remaining steps to publish the repository.

## Status 2026-12-29

Working-tree prep is committed: `ralvabacklog` `20ffd7f` (MIT license; private docs and local tooling configs removed; internal references scrubbed from docs, CI, comments, fixtures and schema `$id` URIs) and `bd1a7a0` (remaining `docs/backlog/` items sanitized and slugs renamed). Snapshot-push items and ADRs 0028-0030 moved to the companion portal repo (`61315ec`); estate rollout item moved to the workspace skills repo (`d0f6403`). `task ci` passes, deps at HEAD resolve publicly, and `git status` is clean in all three repos.

## Remaining

1. Publish a clean tree and history: HEAD has no removed ADRs/reviews/design snapshot/agent configs, but the existing 168-commit history and both tags still do. Scan the published history for personal paths, tokens and internal hosts.
2. Reconcile tags: `v0.1.0` points at the old module path and an external client dependency; `v0.2.0` predates the scrub. Tag the public release from the clean tree.
3. Decide whether the sanitized `docs/backlog/` ships or is stripped from the public tree.
4. Push to the public remote and flip GitHub visibility.

Done when the repo is public, MIT-licensed, history and tags are clean, and `go install go.ralva.dev/ralvabacklog/cmd/rbg@latest` resolves from the public remote.
