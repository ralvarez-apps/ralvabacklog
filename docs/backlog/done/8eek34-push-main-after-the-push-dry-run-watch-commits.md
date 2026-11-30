---
title: Push main after the push dry-run/watch commits
priority: p2
section: autobacklog
topics:
    - repo
    - hygiene
related:
    - autobacklog#h73se4
---
`main` is at `7abc702`, five commits ahead of `origin/main`: the push flags and store (`fe38b0b`),
the systemd units (`37f3293`), the rsk pin (`f18be52`), the lock-test race fix (`ec30059`) and the
backlog moves (`7abc702`). `task ci` and `go test -race ./...` pass, and `main` fast-forwards
`origin/main`, so the push changes nothing.

Done when `git ls-remote origin main` matches the local tip and `git status` is clean.

**2026-11-30: done.** `git push origin main` moved `origin/main` to `b16fde6`; `git ls-remote origin main`
matches and the two sides are 0/0.
