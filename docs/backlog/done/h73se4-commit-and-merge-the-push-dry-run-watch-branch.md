---
title: Commit and merge the push dry-run/watch branch
priority: p2
section: autobacklog
topics:
    - repo
    - hygiene
    - push
---
`mcpxzb`, `mwwmz8`, the `v7mrcx` units and the `5mheee` decision are done in the working tree of
`feat/push-dry-run-watch` (off `main` at 593bbdd), and nothing is committed. The branch also carries the
backlog renames for `m0aj00`, `mcpxzb`, `mwwmz8` and the new `5mheee` item.

`task ci` is green on the working tree: 0 lint issues, tests and `-race` clean, docs 50/0 errors, backlog
ok. The branch is not pushed and `main` has not moved.

Done when the work is committed (a `feat` for the push flags and store, a `chore(backlog)` for the item
moves), `task ci` passes on the commits, the branch is merged to `main` (a fast-forward is expected), and
the branch is deleted. `vvthx3` only runs after this.

**2026-11-23:** the co-located `gen/` migration is committed on this branch too: `0b50629` (`feat(mcp): use generated contract models`) and `215300a` (`docs(backlog): track the unpinned contract generator`). The branch is pushed and still fast-forwards `main`; the merge and branch deletion remain open.

**2026-11-23: branch merged and deleted.** `feat/push-dry-run-watch` fast-forwarded `main` to `44d9692`, and the branch was deleted locally and on the remote. The uncommitted push work was stashed before the switch and restored onto `main`; it still needs the `feat` and `chore(backlog)` commits this item describes.

**2026-11-23 (later):** `main` is now at `72a4226` and the branch no longer exists locally or on the remote. The uncommitted push work is still on `main`; this item stays open until it is split into the `feat` and `chore(backlog)` commits and `task ci` passes.

**2026-11-30: done.** The work is committed on `feat/push-watch` off `main` at `2fae9dc`:
`fe38b0b` (`feat(rdk): add --dry-run and --watch to push`), `37f3293` (`feat(systemd): add the
push timer units and guide`), `f18be52` (`chore(rsk): bump rest-api-architect to 1.2.4`) and
`ec30059` (`fix(backlog): stop the lock test racing on timing`). `task ci` passes (0 lint issues,
56 docs / 0 errors, backlog ok) and `go test -race ./...` is clean. `main` fast-forwards to the
branch and the branch is deleted. Two gates needed a fix first: `watch.go` discarded fsnotify's
error under `check-blank`, and the lock test wrote the timing globals while parallel tests read
them.
