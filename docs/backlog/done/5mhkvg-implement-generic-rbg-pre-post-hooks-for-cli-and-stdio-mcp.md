---
title: Implement generic rbg pre/post hooks for CLI and stdio MCP
priority: p2
section: ralvabacklog
topics:
    - ralvabacklog
    - hooks
---
Implemented in `internal/hooks`, `internal/cli/hook.go`, `internal/cli/commands.go` (post-hooks run after optional `commitBacklog()` and in `migrate`), `internal/mcp/{server,handlers}.go` (single + batch write tools with stdout isolated from MCP JSON-RPC), and documented in `docs/guides/hooks.md`.
- Config: `$XDG_CONFIG_HOME/rbg/hooks.json` and `<worktree>/.rbg/hooks.json` (`schema_version: 1`, strict JSON).
- Kill switch: `RBG_NO_HOOKS=1`; minimal env; zero item bodies or unrelated secrets exposed.
- Verified with `go test -race ./...`, `go vet ./...`, and `docs_lint.py` (0 errors, 0 warnings).
