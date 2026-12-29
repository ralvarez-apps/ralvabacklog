---
title: Finish publishing the repository
priority: p2
section: ralvabacklog
topics:
    - oss
---
Decide and execute the remaining steps to publish the repository, after the working-tree prep recorded in `jw4z5s`.

## Remaining

1. Keep the `docs/backlog/` items free of internal repo names, private references or personal paths (scrubbed 2026-12-29); strip `docs/backlog/` from the public tree if it should not ship.
2. Publish a clean history (no removed ADRs, reviews, private docs or local tooling configs) and scan it for personal paths, tokens and internal hosts.
3. Reconcile the existing tags (`v0.1.0` still points at the old module path and an external client dependency) and tag the public release.
4. Push to the public remote and flip GitHub visibility.

Done when the repo is public, MIT-licensed, history and tags are clean, and `go install go.ralva.dev/ralvabacklog/cmd/rbg@latest` resolves from the public remote.
