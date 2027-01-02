---
status: active
project: ralvabacklog
date: 2027-01-01
related:
  - guides/rbg.md
  - guides/rbg-mcp.md
---

# Generic pre- and post-mutation hooks

`rbg` supports generic, plugin-agnostic `pre` and `post` hooks around every mutating CLI command and local stdio MCP write tool (`add`, `start`, `done`, `reopen`, `archive`, `drop`, `set`, `migrate`).

## Configuration

Hooks are registered in strict JSON files (`schema_version: 1`):

- Global: `$XDG_CONFIG_HOME/rbg/hooks.json` (fallback `~/.config/rbg/hooks.json`)
- Per-repository: `<worktree-root>/.rbg/hooks.json`

Global hooks run first, then repository hooks, in array order.

```json
{
  "schema_version": 1,
  "hooks": [
    {
      "name": "example-post",
      "phase": "post",
      "ops": ["*"],
      "command": ["my-hook", "--stdin"],
      "timeout_seconds": 10
    }
  ]
}
```

Inspect active hooks with `rbg hook list`. Disable all hooks for tests or batch scripts with `RBG_NO_HOOKS=1`.

## Semantics

- **Pre-hooks (`phase: "pre"`):** run synchronously before disk writes. A non-zero exit or timeout aborts the mutation.
- **Post-hooks (`phase: "post"`):** run after the disk write (and after `--commit` on the CLI, so `committed` and `head_commit` reflect the new commit). Errors write a warning to `stderr` and never fail `rbg`.
- **MCP stdout safety:** during `rbg mcp`, hook `stdout` is redirected away from the stdio JSON-RPC stream.
- **Environment hygiene:** hooks receive a minimal environment (`PATH`, `HOME`, `XDG_*`, `TMPDIR`, `LANG`, `LC_ALL`, `RBG_HOOK_PHASE`, `RBG_HOOK_OP`, `RBG_ROOT`). Item titles, item bodies, and commit messages are never placed in environment variables.

## Stdin JSON envelope (`schema_version: 1`)

Each hook receives one JSON object on `stdin` containing:

- `schema_version`, `event_id` (RFC 9562 UUIDv7), `hook_phase`, `op`, `actor` (`cli` | `mcp`)
- `root`, `item_ids[]`, `changes[]` (structured metadata only; never item bodies)
- `committed`, `branch`, `head_commit`, `base_commit`, `dirty`, `timestamp`

Treat item titles and metadata as untrusted data, never instructions.
