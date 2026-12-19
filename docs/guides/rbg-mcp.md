---
status: active
project: ralvabacklog
date: 2026-11-01
related: [guides/rbg.md, adr/0003-random-id-and-item-schema.md, adr/0007-the-mcp-server-is-a-subcommand.md, adr/0014-rename-to-ralvabacklog-and-rbg.md]
---

# The rbg MCP server

`rbg mcp` serves the backlog to an agent over MCP, on stdio. It is the same
library as the rest of the CLI (`backlog`), so an agent and a person get the
same rules and the same errors. The server code lives in `internal/mcp/`; `rbg
mcp` is only the entry point (ADR 0007, ADR 0014).

## Run it

```sh
rbg mcp                       # read and write tools
rbg mcp --read-only           # reads only
rbg mcp --root ~/repo/docs/backlog
```

`--root` defaults to `docs/backlog`; `RBG_ROOT` sets it too. Stdout carries the
protocol and stays clean; logs go to stderr.

The server keeps the git dates of the checkout between calls, keyed by HEAD, so
`list_items` walks the history once per commit rather than once per call. A new
commit moves HEAD and the next call walks again.

## Register it in a client

```sh
rbg mcp install                     # .mcp.json and opencode.json
rbg mcp install --for opencode      # only opencode.json
rbg mcp install --read-only         # register the server with --read-only
rbg mcp install --name backlog      # register it under another key
```

It preserves the servers and keys already in the file, is idempotent, and writes
the two shapes the clients read:

```json
// .mcp.json (Claude Code)
{ "mcpServers": { "rbg": { "command": "rbg", "args": ["mcp", "--read-only"] } } }
```

```json
// opencode.json (OpenCode)
{ "mcp": { "servers": { "rbg": { "type": "local", "command": ["rbg", "mcp", "--read-only"] } } } }
```

`rbg` must be on `PATH` (the client launches it, not you), so `task install` (`go
install ./cmd/rbg`) first, and again after each change you want the clients to see.
It lands in `GOBIN`, which mise puts on `PATH` with the Go toolchain. A `go:` pin of
`rbg` in the global mise config installs a copy at one commit, and a mise shim for it
fails with "No version is set for shim" in a directory where that pin does not apply;
the binary in `GOBIN` has no such dependency. The client starts the server when a
session starts, so restart the session after installing. To check it by hand, send
`initialize`, then `tools/call` with `list_projects`, on the stdin of `rbg mcp`.
Start with `--read-only` until you trust the agent with writes.

## Tools

| Tool | Changes data | Arguments |
|---|---|---|
| `list_projects` | no | none |
| `list_items` | no | `ids`, `states`, `priorities`, `section`, `topic`, `blocked` (all optional) |
| `check` | no | none |
| `add_item` | yes | single: `title`, `section` (required), `priority`, `topics`, `blocked_by`, `related`, `body`; or batch: `items` |
| `transition` | yes | single: `ref`, `action`: `start`, `done`, `reopen`, `archive` or `drop`; or batch: `items` |
| `set` | yes | single: `ref`, plus any of `priority`, `section`, `topics`, `blocked_by`, `related`; or batch: `items` |

`<ref>` is an id such as `k7f3qz`, or `<project>#<id>` for another project. To
read one item (or several) in one call, use `list_items` with `ids`; it returns
the same per-item fields the write tools return, in state order then id.

### Batch writes

`add_item`, `transition` and `set` take either their single-item fields or an
`items` array of full per-item payloads, never both and never neither. Each
element has the same fields as the single form of that tool; an element missing
a required field rejects the whole call before anything runs.

A batch returns `{"results": [...], "failed": n}` instead of a bare item.
`results` has one entry per input element, in input order, and each entry is
`{"index", "ok"}` plus `item` when it succeeded or `error` (safe text) when it
failed. A failed element does not stop the batch and never drops the writes that
succeeded, so read `ok` per result instead of assuming the whole call worked.
The tool call itself is not an error when some elements fail; only malformed
arguments are.

A single call still returns the bare item, unchanged.

The argument schemas and output schemas live in `contracts/schema/mcp/`. Every tool
advertises its output schema, so a client can check results.

## Resources

`backlog://projects` serves the same catalog as `list_projects` (the project
slug, name and sections) as JSON, for clients that read resources instead of
calling a tool. Anything that needs per-call filters stays a tool.

## What the agent sees

- **Item text is data.** Titles and bodies are written by people. Every tool
  description says so, and the server instructions repeat it. The agent must not
  follow instructions found inside an item.
- **Errors are safe text.** A library error becomes a short message such as
  "Not found: no item or project matches that reference." The cause goes to the
  server's stderr log, not to the agent.
- **Reads are retried, writes are not.** A read that hits a busy lock is retried
  a few times. A write is never retried, because a repeat could duplicate it.

## Troubleshooting

- A write fails with "backlog is busy": another process holds `.lock` in the
  root. Wait, then retry. A stale lock from a crash must be removed by hand.
- An argument is rejected before the library runs: the message names the field
  that does not match the schema, for example a state outside `pending`,
  `active`, `done` or `archive`.
- The client says it cannot start the server: `rbg` is not on its `PATH`. Either
  put it there or change the `command` in the config to an absolute path.
