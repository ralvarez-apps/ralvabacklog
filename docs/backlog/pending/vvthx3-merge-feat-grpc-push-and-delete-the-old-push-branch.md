---
title: Merge feat/grpc-push and delete the old push branch
priority: p3
section: autobacklog
topics:
    - repo
    - hygiene
---
The push work is on `feat/grpc-push`; the client is tagged
`go.ralva.dev/ralvadocket/client v0.1.0`, the temporary `replace` is gone, and the tests and lint
pass. Push the branch and merge it to `main`, then delete any stale `feat/push` or `feat/rdk-push`
branch and its worktree. Nothing here should be run until the owner says to push.

Done when `main` carries the push and no stale branch or worktree remains.

Origin: the gRPC push session, 2026-11-21.
