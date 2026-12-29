---
title: Remove temporary legacy CLI shim and environment fallbacks
priority: p3
section: ralvabacklog
topics:
    - cli
    - cleanup

---
The legacy shim command and `RDK_*` environment fallbacks stay only as a temporary compatibility shim during the cut-over to `rbg`.

After one full release cycle on `rbg` (and once `j1h6fx` completes across tooling, hooks, and all active repositories):
- Remove the legacy shim command, `internal/cli.RunShim` (plus `TestRunShimWarnsAndRuns`), and its Taskfile target.
- Remove legacy `RDK_ROOT`, `RDK_PORTAL`, `RDK_PORTAL_TOKEN(_FILE)`, and `RDK_TIMEOUT` fallbacks (and their legacy-fallback test cases).
- Update docs and `AGENTS.md` to reflect `rbg`-only distribution.

Done when only `rbg` and `RBG_*` environment variables remain and `task check` passes.

**2026-12-18: done.** Removed the legacy shim command, `cli.RunShim`, `TestRunShimWarnsAndRuns`, its Taskfile target and the `RDK_*` fallbacks, together with the snapshot-push code (`portal/`, push configuration and state, systemd units) and the external client dependency. `task ci` passes cleanly.
