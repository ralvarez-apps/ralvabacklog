---
title: 'Flatten `transport/mcp` into `mcp/`'
priority: p3
section: ralvabacklog
topics:
    - autobacklog
---

The app has one inbound server package, `transport/mcp` (`server.go` and `handlers.go`). The house shape names the
protocol at the parent and drops the `transport` level: the package is the server, the folder names it, and the root has
no generic role bucket. `git mv transport/mcp mcp`, rewrite the imports and the docs; no behavior change.

**2026-11-10: done.** `transport/mcp` moved to `mcp/` (`5ce659c`); the `cmd/rdk` import and `AGENTS.md` follow.
