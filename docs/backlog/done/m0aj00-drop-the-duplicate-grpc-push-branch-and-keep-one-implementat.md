---
title: Drop the duplicate gRPC push branch and keep one implementation
priority: p1
section: autobacklog
topics:
    - push
    - hygiene
related:
    - autobacklog#9ntj3e
---
While `feat/rdk-push` was being written, a second session implemented the same push on `feat/grpc-push`,
which is checked out in the main worktree. Two implementations of one command is the duplication the repo
rules forbid, and the second one cannot land: it commits
`replace go.ralva.dev/ralvadocket/client => ../ralvadocket.wt/design-grpc/client`, a path outside the repo,
so CI fails and the worktree-replace rule is broken. It also keeps a second mapping (`portal/proto.go`) and
carries no config, no visibility and no docs.

`feat/rdk-push` is the one to keep: the same feature resolved by pseudo-version with no `replace`, one
mapping (`portal.NewItem`), the registry read through the house loaders, `titles-only` visibility, ADRs
0012 and 0013, tests and guides.

Done when `feat/grpc-push` is deleted (or reduced to anything uniquely worth keeping), the main worktree is
back on `main`, and one push implementation is all `git grep` finds.

**2026-11-21: done.** Kept `feat/rdk-push` and took the two ideas worth having from the other branch: the
`errkind` classification of the portal's reasons, and `$VAR` expansion plus remote rejection for registry
paths. Deleted `feat/grpc-push` at `9fe44bc`; the commits remain in the reflog for recovery. `feat/push`
was merged long ago and its worktree is tracked by `vvthx3`.
