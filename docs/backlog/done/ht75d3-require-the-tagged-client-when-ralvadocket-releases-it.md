---
title: Require the tagged client when ralvadocket releases it
priority: p3
section: autobacklog
topics:
    - push
    - deps
---
`go.mod` requires `go.ralva.dev/ralvadocket/client v0.0.0-20261121172607-20a5940f8077`, a pseudo-version of
`design/grpc`, because that module is not tagged. It works and keeps CI green, but it pins a commit of a
branch that will be rebased.

When ralvadocket tags `client/`, replace the pseudo-version with the tag (`go get
go.ralva.dev/ralvadocket/client@vX`), run `task ci`, and note the version in the CHANGELOG. `buf breaking`
and a published server module are that repo's own work, not this item's.

Done when `go.mod` names a tag instead of a pseudo-version.

**2026-11-21: done, earlier than expected.** `ralvadocket` tagged `client/v0.1.0` and `go.mod` now requires
`go.ralva.dev/ralvadocket/client v0.1.0`; the pseudo-version is gone and CI resolves the tag.
