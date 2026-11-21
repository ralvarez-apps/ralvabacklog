---
title: Push main and delete the merged feat/push worktree
priority: p3
section: autobacklog
topics:
    - repo
    - hygiene
---
`main` is 16 commits ahead of `origin/main` and `feat/push` is fully merged into it, so the `feat/push`
branch and `~/Dev/active/projects/ralvarez-apps/autobacklog.wt/feat-push` are dead weight: a stale worktree
is where a later session edits the wrong tree.

Push `main`, then delete the merged branch and its worktree (`git worktree remove`, `git branch -d`). Push
needs the owner's word; it is not part of this item's body as an instruction to run unprompted.

**2026-11-21: the set grew.** When this runs, the branches are `feat/rdk-push` (to land, 7 commits),
`feat/grpc-push` (the duplicate, see its own item) and `feat/push` (merged long ago); the worktrees are
`../autobacklog.wt/feat-push` and `../autobacklog.wt/push`. Delete the merged ones after the push.
