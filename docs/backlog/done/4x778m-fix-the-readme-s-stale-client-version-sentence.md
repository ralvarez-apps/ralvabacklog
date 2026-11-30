---
title: Fix the README's stale client-version sentence
priority: p3
section: autobacklog
topics:
    - docs
---
`README.md` still says the portal client "is consumed as a pseudo-version until it is tagged", but
`go.mod` requires `go.ralva.dev/ralvadocket/client v0.1.0`, so the sentence describes a state that
ended when the tag landed. Rewrite it to name the tag, and check the same claim in
`docs/guides/rdk.md`.

**2026-11-30: done.** `README.md` names `go.ralva.dev/ralvadocket/client v0.1.0`, and the paragraph now
says a push is run by hand, with `--watch` and the timer as opt-ins. `docs/guides/rdk.md` made no
pseudo-version claim.
