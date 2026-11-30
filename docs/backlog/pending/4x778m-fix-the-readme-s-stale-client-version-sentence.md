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
