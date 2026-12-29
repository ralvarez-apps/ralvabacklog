---
title: Align contracts/ and gen/ with the shared layout
priority: p3
section: ralvabacklog
topics:
    - contracts
    - layout
    - tooling
---
`contracts/` holds only hand-written specifications (`yaml/`, `schema/`), and there is no `gen/` there: generated Go lives in `internal/gen/` and `internal/mcp/gen/`.

Decide whether generated code belongs under `contracts/gen/...` beside its source or stays with the Go code that consumes it, and write the answer down. If it stays, say so in `contracts/README.md` so the next reader does not move it.

Compare with the shared contracts layout of the sibling API repos: sources under `<module>/proto` and `<module>/openapi`, generated code under `<module>/gen/{language}/{proto|openapi}`, one buf workspace, and a per-module generation task.
