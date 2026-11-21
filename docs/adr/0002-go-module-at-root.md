---
adr: 2
status: superseded
date: 2026-11-01
project: ralvadocket
superseded_by: 10
---

# A single Go module at the root, with an importable `core/`

## Context

The handoff proposed `backend/` with its own `go.mod`, a `go.work` pointing to a single module, and `frontend/`. The reference convention, `finance-platform`, has `go.mod` at the root, no `go.work`, and the frontend in `web/`. The phase 6 worker needs to import `core/backlog` without moving code.

## Options considered

- **`backend/` with `go.mod` and `go.work`** (original handoff): one more level in the paths, and a `go.work` that adds nothing while there is a single module.
- **`go.mod` at the root and a public `core/`** (chosen): same as `finance-platform`. No `internal/`, so a sibling module (the worker, or a different repo) can import `core/backlog`.
- **Separate module for `core/`**: more isolation, but two `go.mod` files to version while the API is not stable. Revisit if the worker lives in another repo.

## Decision

- `go.mod` at the root, module `github.com/ralvarezdev/ralvadocket`.
- No `go.work`. It is in `.gitignore`, as in `finance-platform`.
- Packages outside `internal/`: `core/backlog`, `core/gitdates`, `index/`, `transport/rest`, `transport/mcp`.
- Binaries in `cmd/rdk`, `cmd/rdk-mcp`, and `cmd/portal`.
- Frontend in `web/`, outside the Go module.

## Consequences

- Everything under `core/` is public API: an incompatible change shows up outside the repo. That is why the signatures of `core/backlog` are fixed before they are implemented.
- `task build`, `task test`, and the CI do not separate backend and frontend. The frontend (phase 4) will have its own tasks.
- This ADR replaces decision 3 of the original handoff (`backend/` + `go.work`).
