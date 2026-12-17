---
title: Authenticate rbg push with the identity ingest service account
priority: p1
section: ralvabacklog
topics:
    - auth
    - portal
    - ops
related:
    - ralvadocket#b2p2w7
    - autoreports#9njhew
---
The portal now validates identity JWTs and requires the `backlog.ingest` permission on `PUT /v1/projects/{slug}/snapshot` and `BacklogIngestService`, but `rbg push` still sends a static bearer from `RBG_PORTAL_TOKEN` and the guide assumes a service token. Against the current portal that token is rejected, so the live push path is unverified.

Scope:
- Define the service-account token flow in identity for the `ralvadocket` ingest permission, including file/env configuration and rotation.
- Update `rbg push` and its guide/systemd example to use that token; document any refresh step instead of a permanent static secret.
- Verify `rbg push` against the deployed portal: first push updates the snapshot, second push reports no change.

Done when `rbg push` authenticates to the identity-gated portal with the documented service-account credential and a rotation is exercised.
