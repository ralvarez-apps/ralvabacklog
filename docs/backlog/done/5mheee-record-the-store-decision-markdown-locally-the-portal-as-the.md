---
title: 'Record the store decision: Markdown locally, the portal as the only index'
priority: p3
section: autobacklog
topics:
    - architecture
    - storage
---
`rdk` keeps one store: the Markdown files in git. It does not get a local SQLite cache, and it never
reads ralvadocket's Backlog index back.

- The files plus git are the source of truth (ADR 0001); the portal is a disposable index rebuilt from a
  full snapshot (split design, "Two persistence modes in one app").
- The only expensive read, `gitdates`, is already cached in memory per HEAD, and the MCP server keeps that
  cache for its lifetime.
- The `github.com/ncruces/go-sqlite3` line in `go.mod` is indirect through the pinned `sqlc` tool, not a
  runtime dependency; no Go file here imports it.

Revisit only if `rdk` itself needs cross-repo queries or full-text search over the registry, and first ask
whether that belongs in ralvadocket's index instead. A local store would need its own ADR and a staleness
story; it is not part of the current split.

Decision taken 2026-11-21 while reviewing the split design and the push path.
