---
title: Remove temporary cmd/rdk shim and RDK_* environment fallbacks
priority: p3
section: ralvabacklog
topics:
    - cli
    - cleanup

---
Per [ADR 0014](../../adr/0014-rename-to-ralvabacklog-and-rbg.md), `cmd/rdk` and `RDK_*` environment fallbacks stay only as a temporary compatibility shim during the cut-over to `rbg`.

After one full release cycle on `rbg` (and once `j1h6fx` completes across `chezmoi`, hooks, and all active repositories):
- Remove `cmd/rdk/`, `internal/cli.RunShim` (plus `TestRunShimWarnsAndRuns`), and the `build:rdk` Taskfile target.
- Remove legacy `RDK_ROOT`, `RDK_PORTAL`, `RDK_PORTAL_TOKEN(_FILE)`, and `RDK_TIMEOUT` fallbacks (and their legacy-fallback test cases).
- Update docs and `AGENTS.md` to reflect `rbg`-only distribution.

Done when only `rbg` and `RBG_*` environment variables remain and `task check` passes.

**2026-12-18: done.** Removed `cmd/rdk/`, `cli.RunShim`, `TestRunShimWarnsAndRuns`, `build:rdk`, and `RDK_*` fallbacks alongside `portal/`, `rbg push`, `internal/config/`, `internal/pushstate/`, `contrib/systemd/`, and the `go.ralva.dev/ralvadocket/client` dependency (superseded by `ralvadocket`'s unified `rdk` CLI). `task ci` passes cleanly.
