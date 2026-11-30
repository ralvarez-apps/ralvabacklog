---
title: Merge feat/grpc-push and delete the old push branch
priority: p3
section: autobacklog
topics:
    - repo
    - hygiene
related:
    - autobacklog#h73se4
---
The push work is on `feat/grpc-push`; the client is tagged
`go.ralva.dev/ralvadocket/client v0.1.0`, the temporary `replace` is gone, and the tests and lint
pass. Push the branch and merge it to `main`, then delete any stale `feat/push` or `feat/rdk-push`
branch and its worktree. Nothing here should be run until the owner says to push.

Done when `main` carries the push and no stale branch or worktree remains.

Origin: the gRPC push session, 2026-11-21.

**2026-11-21: what is left, after `m0aj00`.** `feat/grpc-push` no longer exists: it was deleted at
`9fe44bc` and its two good ideas moved to `feat/rdk-push`, which was fast-forwarded onto `main` (`a0d9341`).
The client is required at `v0.1.0` with no `replace`, and the parent `go.work` is gone. What remains is the
owner's push of `main`, then deleting the merged `feat/rdk-push` branch and the `../autobacklog.wt/push`
worktree. The title above still names the deleted branch.

**2026-11-30: done.** `git ls-remote origin main` matches the local `main` at `2fae9dc`, so the push
happened; `feat/rdk-push`, `feat/grpc-push` and `../autobacklog.wt/push` are all gone, and
`git worktree list` shows only this checkout.
