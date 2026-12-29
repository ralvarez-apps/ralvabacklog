---
title: Complete the GitHub rename, mise pin and rollout
priority: p1
section: ralvabacklog
topics:
    - release
    - ops
    - cli
---
Complete the external cut-over after renaming the module to `go.ralva.dev/ralvabacklog` and the CLI to `rbg`:

1. Deploy the vanity import redirect so `go.ralva.dev/ralvabacklog` resolves.
2. Commit the repository changes, rename the GitHub repository to `ralvabacklog`, update the local checkout and `origin` remote, then tag and push.
3. Update the global mise config to pin `go:go.ralva.dev/ralvabacklog/cmd/rbg` and update the documented install commands.
4. Update consumer tooling pins across the affected repositories.

Done when the renamed repository is tagged and pushed, the vanity path resolves, the global mise config pins `rbg`, and consumers are updated.
