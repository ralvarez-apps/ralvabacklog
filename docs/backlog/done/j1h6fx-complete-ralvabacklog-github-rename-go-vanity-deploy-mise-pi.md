---
title: Complete ralvabacklog GitHub rename, go-vanity deploy, mise pin and rsk rollout
priority: p1
section: ralvabacklog
topics:
    - release
    - ops
    - cli
related:
    - ralvadocket#s70vyv
---
Complete the external cut-over after renaming `go.ralva.dev/autobacklog` (`rdk`) to `go.ralva.dev/ralvabacklog` (`rbg`, [ADR 0014](../../adr/0014-rename-to-ralvabacklog-and-rbg.md)):

1. Commit, push, and deploy `ralvarez-infra/go-vanity` (`wrangler deploy`) so `go.ralva.dev/ralvabacklog` resolves.
2. Commit `ralvabacklog` changes, rename the GitHub repository `ralvarez-apps/autobacklog` -> `ralvarez-apps/ralvabacklog`, `mv` the local checkout directory and update its `origin` remote, then tag and push.
3. Commit and push `ralvarez-ai/ralvaskills`, `ralvarezdev/skills`, `ralvadocket`, and the swept estate repositories.
4. Update `projects/ralvarezdev/chezmoi/dot_config/mise/config.toml` (plus `docs/guides/packages.md`) to `go:go.ralva.dev/ralvabacklog/cmd/rbg`, and update `autoreports/config/worklog-repos.toml`.
5. Confirm and run `rsk update` across consumer repositories once `docs-architect` `1.3.1`, `go-cli-house` `0.1.1`, and `go-house-libs` `0.9.1` publish (closing `ralvadocket#s70vyv`).

Done when the renamed repository is tagged/pushed, `go-vanity` resolves `go.ralva.dev/ralvabacklog`, `chezmoi` pins `rbg`, and consumer `.rsk/` caches are updated.
