---
title: Map the snapshot to ralvadocket's generated client when it is tagged
priority: p2
section: autobacklog
topics:
    - push
    - contract
related:
    - ralvadocket#zfq9pn
    - autobacklog#9ntj3e
---
ADR 0011 makes `portal.Item` a copy of the contract's `Item`, pinned by `portal/contract_test.go`, until
`ralvadocket` generates and tags a client (`ralvadocket#zfq9pn`). This item is that replacement.

Delete `portal.Item`, map `backlog.Item` to the generated type inside `portal.NewItem`, and keep the
contract test working against the generated type's JSON keys. If the push needs a `go.work` or a `replace`
to consume the client before it is tagged, write it outside every repo — never commit one.

Done when `rdk push` sends the generated type, the contract test still passes, and ADR 0011 is superseded by
an ADR recording the switch.

**2026-11-21: done with the push itself.** ADR 0012 deleted `portal.Item` and `portal/contract_test.go`; the
push maps `backlog.Item` to the generated `backlogv1.Item` in `NewItem`, and the mode is gRPC rather than
REST. The remaining tag work is ralvadocket's: until then the dependency is a pseudo-version.
