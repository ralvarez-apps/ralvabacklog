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
---
The portal now validates identity JWTs and requires the `backlog.ingest` permission on `PUT /v1/projects/{slug}/snapshot` and `BacklogIngestService`, but `rbg push` still sends a static bearer from `RBG_PORTAL_TOKEN` and the guide assumes a service token. Against the current portal that token is rejected, so the live push path is unverified.

Scope:
- Define the service-account token flow in identity for the `ralvadocket` ingest permission, including file/env configuration and rotation.
- Update `rbg push` and its guide/systemd example to use that token; document any refresh step instead of a permanent static secret.
- Verify `rbg push` against the deployed portal: first push updates the snapshot, second push reports no change.

Done when `rbg push` authenticates to the identity-gated portal with the documented service-account credential and a rotation is exercised.

Status (2026-12-17, done): added `TokenSource` and `client.NewClientCredentialsSource` to `go.ralva.dev/ralvadocket/client` (tag `client/v0.1.1`); `ralvabacklog` consumes it, reading `identity-url` and `RBG_IDENTITY_CLIENT_ID(_FILE)` / `RBG_IDENTITY_CLIENT_SECRET(_FILE)`, and its systemd unit uses `LoadCredential` for both files. Portal `v0.1.0-rc.7` verifies service-account tokens live through identity `AuthenticateCaller` and authorizes generic account-id grants (`PORTAL_SERVICE_ACCOUNT_GRANTS`). Live: dedicated `rbg-ingest` service account (`01a28638-b51b-7dea-9d52-8ef544c18fda`) pushed `ralvabacklog` first `CHANGED yes` then `CHANGED no`; rotated its secret, old secret returned 401 from identity, updated credential file kept pushing (`CHANGED no`).
