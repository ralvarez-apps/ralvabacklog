---
title: Finish publishing the repository
priority: p2
section: ralvabacklog
topics:
    - oss
---
Decide and execute the remaining steps to publish the repository, after the working-tree prep recorded in `jw4z5s`.

## Remaining

1. Decide what happens to the remaining `docs/backlog/` items before publication: the open items (`cxz806`, this one) are clean, but the done history and `jw4z5s` still name former names, the portal repo, employer repos and personal paths. Options: ship a sanitized backlog, strip `docs/backlog/` from the public tree, or keep it private.
2. Rewrite git history (or publish a clean branch/repo) so removed ADRs, reviews, `.rsk/`, `portal-design.md` and renamed docs do not survive in public history; scan history for personal paths, tokens and internal hosts.
3. Reconcile tags: `v0.1.0` still points at module `go.ralva.dev/autobacklog` and requires `go.ralva.dev/ralvadocket/client`; decide how to handle it and `v0.2.0` on the public remote.
4. Commit/push to the public remote, add the MIT license check and flip GitHub visibility.

Done when the repo is public, MIT-licensed, history and tags are clean, and `go install go.ralva.dev/ralvabacklog/cmd/rbg@latest` resolves from the public remote.
