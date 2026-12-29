---
title: Evaluate publishing the repo
priority: p3
section: ralvabacklog
topics:
    - oss
---
It holds no client data, so it could be shared. Check the license of the dependencies, strip anything personal from the history, and decide.

Done when the decision is recorded.

**2026-12-29: decision made — publish.** The repository goes public under MIT once the remaining steps land (tracked in `ralvabacklog#a3tkng`).

Prep done before publication:

- moved the snapshot-push backlog items and ADRs to the companion portal repo and the estate rollout item to the workspace skills repo;
- added an MIT `LICENSE`;
- removed private docs and local tooling configs (ADRs, reviews, design snapshot, agent manifests/caches);
- scrubbed internal names, paths and provider references from README, AGENTS, CHANGELOG, guides, comments, test fixtures and schema `$id` URIs;
- verified `task ci` passes with only public dependencies.
