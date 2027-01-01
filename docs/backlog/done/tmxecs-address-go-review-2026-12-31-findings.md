---
title: Address Go review 2026-12-31 findings
priority: p2
section: tech-debt
topics:
    - go-review-2026-12-31
---
## Context
Portfolio Go review 2026-12-31: 5561 non-generated Go LOC across 1 module(s). Use go.ralva.dev/* personal libraries. Keep go-architect conventions; keep this task scoped.

## Findings
- [x] Add `go-architect` to `.rsk/rsk.mod` pinned list and re-pin adapters (currently missing).
- [x] After pinning, run `go fix`/modernizers and check new go-architect rules in this module.
- [x] Extract repeated string literals to constants/typed keys: `commit`x4, `done`x4, `priority`x4, `section`x4, `topic`x4.

## Progress (2026-12-31)
- `go-architect` 1.27.0 pinned via `rsk` in `23577cc` (`rsk list` ✓). Kept at 1.27.0: `1.29.0` exists in cache dir, but cached `index.json` lists `latest: 1.26.0`.
- Ran `go fix -diff ./...` (0 diffs), `go vet ./...`, `go test -race ./...` (133 passed in 8 packages), `golangci-lint run ./...` (0 issues), `golangci-lint fmt --diff ./...` (clean), and `gofmt -l .` (clean).
- Extracted CLI flag constants (`flagCommit`, `flagPriority`, `flagSection`, `flagTopic`) in `internal/cli/commands.go`; reused `backlog.StateDone`/`backlog.StateActive` (and `StatePending`/`StateArchive` in `backlog/store.go`) across `backlog/store.go`, `backlog/migrate.go`, and `internal/cli/cli.go`; switched `migrationSections` in `backlog/migrate.go` to `slices.Sorted(maps.Keys(seen))`.
- Blocked closing via `rbg done tmxecs`: `rbg start`, `rbg check`, `rbg done`, and `docs_lint.py` all fail on pre-existing invalid filename `docs/backlog/done/odyazd-site-aeo-fix-heading-skip-add-llms-txt-and-confirm-ai-policy.md` (added in `d8214a4`; `o` is excluded from base32 IDs). Fix that filename and run `rbg done tmxecs`.
