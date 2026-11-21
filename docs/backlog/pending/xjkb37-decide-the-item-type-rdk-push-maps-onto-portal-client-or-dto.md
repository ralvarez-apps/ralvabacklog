---
title: 'Decide the Item type rdk push maps onto: portal client or DTO here'
priority: p1
section: autobacklog
topics:
    - contract
    - design
    - push
---
`rdk push` has to send the JSON `Item` of the portal contract (`ralvadocket` `contracts/openapi/openapi.yaml:362`). Two ways to get a Go type for it:

- the portal's generated client, which ADR 0008 and the split plan assume (`autoreports` `docs/plans/2026-11-04-ralvadocket-split-plan.md:186`, cited there as `ralvadocket#1d8j3y`);
- a snapshot DTO owned here, mapped in one place, with the push adapter converting it to the wire.

Checked 2026-11-21: `ralvadocket` has the OpenAPI but no `client/` in its checkout or in the `split-backlog` and `generic-ingest` worktrees, no pending item about generating one, and no file for the id the plan cites. The first option therefore does not exist and nothing tracks it, while the second adds a model ADR 0008 did not plan for.

Done when the choice is written down and `gn26hj` is unblocked: either `ralvadocket` generates and tags the client (and gets an item for it), or an ADR here names the DTO and where it lives.
