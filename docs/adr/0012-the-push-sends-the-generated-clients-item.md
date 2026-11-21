---
adr: 12
status: accepted
date: 2026-11-21
project: autobacklog
related: [adr/0008-autobacklog-is-the-file-adapter.md, adr/0010-packages-at-the-module-root.md, adr/0011-the-push-sends-a-snapshot-dto-owned-here.md]
---

# The push sends the generated client's Item over gRPC

## Context

[ADR 0011](0011-the-push-sends-a-snapshot-dto-owned-here.md) copied the portal's `Item` into
`portal.Item` because `ralvadocket` published an OpenAPI contract and no client, and nothing there tracked
generating one. The copy was pinned by a test that compared JSON keys in both directions.

That changed. `ralvadocket`'s `design/grpc` branch now carries `go.ralva.dev/ralvadocket/client`: the
generated protobuf types, `BacklogIngestService.PushSnapshot`, token authentication in metadata, the
`ErrorInfo` reasons, and protovalidate rules server-side. The module is **not tagged**, so it resolves as a
pseudo-version (`v0.0.0-…-20a5940f8077`) fetched directly from the private repository, which `GOPRIVATE`
already covers.

Three ways to consume it:

- **Keep the copy, wait for REST**: two models to keep in step, and `PUT /v1/projects/{slug}/snapshot` — the
  endpoint the copy was written for — still does not exist (`ralvadocket#capbpx`).
- **Wait for the tag**: nothing can be pushed until another repository makes a release decision.
- **Use the generated client through a pseudo-version now** (chosen): one model, generated from the source of
  truth, with the contract suite on the other side already exercising the same shape.

## Decision

- `portal.NewItem` maps `backlog.Item` to `backlogv1.Item`. The enums are checked, not defaulted: an unknown
  priority or state fails here, where the error can name the item, instead of reaching the portal as
  `STATE_UNSPECIFIED`.
- `portal.Snapshot` reads `project.md`, the whole item list with its git dates, and `gitdates.Head`, and
  returns the `PushSnapshotRequest`: project identity, `SOURCE_MIRROR`, the HEAD commit and every item.
- `portal.Client` wraps the generated ingest client. `Options` carries the service token and extra dial
  options, so TLS, a dialer or an interceptor is additive and the call sites do not change.
- The copied JSON type and `portal/contract_test.go` are deleted. The type is generated, so there is no
  second copy left to pin.

## Consequences

- ADR 0011 is superseded. Its premise — that the client does not exist — no longer holds.
- The dependency is a pseudo-version until `ralvadocket` tags `client/`. Then `go.mod` takes a plain
  `require` and the pseudo-version disappears; no `replace` and no `go.work` is committed either way.
- gRPC is the transport, which settles the question parked in `2r6b12`. The seam is `Client` and `Options`:
  a change of protocol touches `portal/client.go`, not the mapping.
- A snapshot is the whole estate. An item left out of the request is deleted in the portal, which is what
  makes a second push of the same estate report no change.
- `PUT /v1/projects/{slug}/snapshot` (`ralvadocket#capbpx`) is still worth having for REST consumers and for
  parity in the contract suite; this ADR does not remove it.
- To revisit: whether the portal's read API (list, get, watch) also reaches `rdk`, for example so the CLI can
  show what the portal holds without a push.
