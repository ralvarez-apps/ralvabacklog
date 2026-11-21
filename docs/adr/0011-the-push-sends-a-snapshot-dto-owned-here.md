---
adr: 11
status: superseded
superseded_by: 12
date: 2026-11-21
project: autobacklog
related: [adr/0008-autobacklog-is-the-file-adapter.md, adr/0010-packages-at-the-module-root.md, adr/0012-the-push-sends-the-generated-clients-item.md]
---

# The push sends a snapshot DTO owned here

## Context

[ADR 0008](0008-autobacklog-is-the-file-adapter.md) planned `rdk push` around the portal's generated
client: autobacklog depends on that client, never the other way, and a `go.work` outside every repo
wires the two until the contract is tagged. The push has to send the `Item` schema of the portal's
OpenAPI contract either way (`ralvadocket` `contracts/openapi/openapi.yaml`, the `Item` component).

Checked 2026-11-21: `ralvadocket` publishes the OpenAPI and no `client/` — not in its checkout, not in
its `split-backlog` or `generic-ingest` worktrees. Nothing in that repo tracks generating one: the plan
cites `ralvadocket#1d8j3y` for the job and no item with that id exists. The client is not "waiting to be
tagged"; it is not started and unowned.

Waiting has a cost this repo pays alone. The push stream (`9ntj3e`, `mcpxzb`, `mhqv0p`, `v7mrcx`,
`mwwmz8`), the snapshot mapping (`gn26hj`) and the change-request agent (`bk9gd2`) all stop on a
decision another repo has not made, and `rdk push` cannot be tested end to end in the meantime.

## Options considered

- **The generated client, once `ralvadocket` ships it**: one source of truth for the wire format, but it
  needs that repo to generate and tag, plus a `go.work` outside every repo until it does.
- **A snapshot DTO owned here, mapped in one place**: `portal.Item` already exists with the mapping and
  its tests; no new dependency and testable today, at the cost of duplicating the contract.
- **Send the parsed item as it is**: no second type, but `backlog.Item` is the file model — it has no
  notion of the wire (null dates, arrays that are never null) and would leak into the API.

## Decision

- `portal.Item`, in `portal/item.go`, is the wire model: a copy of the contract's `Item`, owned here.
  `portal.NewItem` stays the only place the file model and the wire model meet.
- The copy is pinned to the contract by `portal/contract_test.go`: the JSON keys of a marshalled `Item`
  must equal the contract's property list exactly, in both directions, so a field added on one side
  and not the other fails the test instead of the portal rejecting a snapshot.
- No dependency on `ralvadocket` and no `go.work` for the push. When that repo generates and tags a
  client, a new ADR replaces this one: delete `portal.Item`, map to the client's type inside
  `NewItem`, and adopt the `go.work` rule of ADR 0008.

## Consequences

- The push stream unblocks now, and its gate — a push fills the portal and a second push changes
  nothing — can run against a dev portal.
- The contract lives in two repos. The property list is repeated in the test with its source named, so
  a change to the portal's `Item` must be copied here in the same change; the failure is loud and the
  fix is one file.
- The wire type is public API of this module. Renaming or removing it later is a breaking change even
  if no other module imports it today.
- `resolution` is always sent though the contract does not require it, and `created_at` and `done_at`
  are null for an item no commit has seen. Both are behaviours the contract test does not cover; the
  portal's validation is the check.
- To revisit: the generated client (a new ADR), and whether the snapshot DTO grows a project-level
  companion for `head_commit` and `indexed_at`.
