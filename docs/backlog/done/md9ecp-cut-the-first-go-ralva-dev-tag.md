---
title: Cut the first `go.ralva.dev` tag
priority: p2
section: ralvabacklog
topics:
    - module-host
    - release
---
`go.mod` already declares `module go.ralva.dev/autobacklog` and the move commits are pushed, but the repo has no tag at all, so `go install go.ralva.dev/autobacklog@latest` has nothing to resolve.

Cut a minor tag and move the `CHANGELOG` entry from `Unreleased` to that version. Tagging is outward-facing: confirm before pushing it.

Was `ralvaskills#p3dv8k`. `ralvadocket`, `ralvafi`, `ralvapass` and `ralvasend` already have an `-rc` tag on the new path; `ralvagym` is the other untagged app.

**2026-11-30: done.** `v0.1.0` is an annotated, signed tag on `8d27158` (the commit that moved
`Unreleased` under the version) and is pushed to origin. `rdk --version` now prints
`rdk v0.1.0 (commit 8d27158, built ..., go1.27.4)`, so `go install go.ralva.dev/autobacklog@latest`
resolves. Next tags are minor or patch from here.
