---
title: Finish publishing the repository
priority: p2
section: ralvabacklog
topics:
    - oss
---
Publish the repository and roll out the new tag.

## Status 2026-12-29

- Repo is public at `github.com/ralvarez-apps/ralvabacklog`; `main` pushed with the prep commits (`20ffd7f`, `bd1a7a0`, `e79a1cc`, `a8417d3`), MIT-licensed.
- `docs/backlog/` stays in the public tree, sanitized (no private, personal or work-project references).
- `v0.3.0` tagged and pushed; `go install go.ralva.dev/ralvabacklog/cmd/rbg@v0.3.0` resolves and the local `rbg` is v0.3.0.
- `chezmoi` `dot_config/mise/config.toml` pin bumped to v0.3.0; every backlog repo's `mise.toml` pins rbg 0.3.0 (66 updated, 39 added, 9 created). These edits are uncommitted.
- Existing git history and old tags left as-is by decision.
