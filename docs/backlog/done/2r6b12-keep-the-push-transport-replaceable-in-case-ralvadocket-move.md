---
title: Keep the push transport replaceable in case ralvadocket moves to gRPC
priority: p3
section: autobacklog
topics:
    - push
    - transport
related:
    - autobacklog#9ntj3e
    - ralvadocket#capbpx
---
Today the only contract for the push is REST: `PUT /v1/projects/{slug}/snapshot` carrying the `Item` JSON
schema (`ralvadocket#capbpx`), with `portal.Item` as the wire model (ADR 0011). gRPC is a live option for
the same conversation later — a `Push`-style RPC over protobuf, whether for a whole snapshot or for
streaming, and possibly the shape collectors use when they talk to the portal.

Holding the option open costs almost nothing now, because nothing is committed to HTTP yet: `portal` has no
client, only the model and `NewItem`, which already maps file → wire in one place.

What to hold when `9ntj3e` is built, so the choice stays additive:

- keep the transport in a thin client behind a small interface: URL, auth header, retries and status codes
  stay there, not in the model;
- keep `Item` and `NewItem` transport-neutral: no `net/http` types, no REST-only fields in the DTO;
- keep the request shape one snapshot per project, which maps to one RPC as easily as to one PUT.

If gRPC wins, the generated protobuf messages replace the copied JSON type: add them, keep `NewItem` the
only mapping, and record the switch in a new ADR that supersedes the "copy of the contract" clause of 0011.

Done when either the push ships with that seam in place and this item closes as its record, or gRPC is chosen
and the ADR names the transport, its auth and its versioning.

**2026-11-21: decided — gRPC, with the seam kept.** ADR 0012 makes the generated gRPC client the transport.
The model and `NewItem` stay free of it: `portal.Client` and `portal.Options` are the only place a dial,
TLS or an interceptor appears.
